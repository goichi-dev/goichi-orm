package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

const (
	firstRetryWait = 5 * time.Millisecond
	maxRetryWait   = time.Second
)

var (
	// ErrNoRows is a read of one row that found none: a 404 in an API. It is
	// sql.ErrNoRows itself, so errors.Is takes either.
	ErrNoRows = sql.ErrNoRows
	// ErrDuplicate is a row refused because a primary key or unique index already
	// has its value: a 409 in an API. Constraint says which one.
	ErrDuplicate = errors.New("orm: duplicate key")
	// ErrForeignKey is a row that points at one that does not exist, or a delete
	// of one that others point at.
	ErrForeignKey = errors.New("orm: foreign key")
	// ErrRetry is a transaction the database ended to let another go on: a
	// deadlock, a lock wait that took too long or a serialization failure. It can
	// succeed when run again from its start; TxRetry does that.
	ErrRetry = errors.New("orm: transaction must be run again")
	// ErrValue is a value the database does not take: text that is too long, not
	// UTF-8 or no date or UUID where one is wanted, a number out of range, a NULL
	// where there can be none, or a row that breaks a CHECK, which Constraint
	// names. When the value came with a request it is a 400 or 422 in an API.
	ErrValue = errors.New("orm: value refused")

	stateErrors = map[string]error{
		"23505": ErrDuplicate, "23503": ErrForeignKey, "23001": ErrForeignKey, "40001": ErrRetry, "40P01": ErrRetry, "55P03": ErrRetry,
		"22001": ErrValue, "22003": ErrValue, "22007": ErrValue, "22008": ErrValue, "22021": ErrValue, "22P02": ErrValue, "22P05": ErrValue,
		"23502": ErrValue, "23514": ErrValue,
	}
	numberErrors = map[uint64]error{
		1062: ErrDuplicate, 1586: ErrDuplicate, 1216: ErrForeignKey, 1217: ErrForeignKey, 1451: ErrForeignKey, 1452: ErrForeignKey,
		1020: ErrRetry, 1205: ErrRetry, 1213: ErrRetry, 3572: ErrRetry,
		1048: ErrValue, 1264: ErrValue, 1265: ErrValue, 1292: ErrValue, 1300: ErrValue, 1366: ErrValue, 1406: ErrValue, 1525: ErrValue,
		3140: ErrValue, 3819: ErrValue, 4025: ErrValue,
	}
)

// OrZero is for a row that may be missing without that being an error: it turns
// ErrNoRows into the zero value and nil, and gives back everything else as it is.
//
//	config, err := orm.OrZero(db.From[Config]().Where("hosp = ?", hosp).First(ctx))
//
// Use it where the zero value says enough, as nothing else tells a missing row apart.
func OrZero[T any](row T, err error) (T, error) {
	if errors.Is(err, ErrNoRows) {
		return *new(T), nil
	}
	return row, err
}

// endedTx remembers that the database rolled a whole transaction back by itself.
type endedTx struct {
	cause atomic.Pointer[dbError]
	stmts txStatements
}

type dbError struct {
	err  error
	kind error
	d1   bool
}

// Error is the driver's text, unchanged.
func (e *dbError) Error() string { return e.err.Error() }

// Unwrap gives both the driver's error and its kind to errors.Is and errors.As.
func (e *dbError) Unwrap() []error { return []error{e.err, e.kind} }

// dbErr marks an error from a driver with the kind it is. Drivers are known by
// what their errors have, so none is imported: pgx and lib/pq an SQLState
// method, go-sql-driver/mysql a Number field.
func dbErr(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := errors.AsType[*dbError](err); ok {
		return err
	}
	if kind := errorKind(err); kind != nil {
		return &dbError{err: err, kind: kind}
	}
	return err
}

// fromServer reports whether err is a server's answer, by the same marks as errorKind.
func fromServer(err error) bool {
	var state interface{ SQLState() string }
	if errors.As(err, &state) {
		return true
	}
	v, ok := driverError(err)
	if !ok {
		return false
	}
	n, ok := ownField(v, "Number")
	return ok && n.CanUint()
}

// failed is dbErr for a statement of db. A deadlock on MySQL and MariaDB rolls the
// whole transaction back and leaves the connection committing every statement on
// its own, so the transaction is marked: nothing more runs in it, and Tx returns
// the error even when fn does not.
func (db *DB) failed(err error) error {
	if err == nil {
		return nil
	}
	if db.dialect.d1 {
		return d1Error(err)
	}
	err = dbErr(err)
	if db.ended != nil && db.dialect.kind == kindSQLite {
		db.sqliteEnded(err)
		return err
	}
	if db.ended == nil || db.dialect.kind != kindMySQL {
		return err
	}
	if known, ok := errors.AsType[*dbError](err); ok && known.kind == ErrRetry && endsTx(known.err) {
		db.ended.cause.CompareAndSwap(nil, known)
	}
	return err
}

func endsTx(err error) bool {
	v, ok := driverError(err)
	if !ok {
		return false
	}
	n, ok := ownField(v, "Number")
	return ok && n.CanUint() && (n.Uint() == 1213 || n.Uint() == 1020)
}

func mysqlNumber(err error) uint64 {
	v, ok := driverError(err)
	if !ok {
		return 0
	}
	if n, ok := ownField(v, "Number"); ok && n.CanUint() {
		return n.Uint()
	}
	return 0
}

func (db *DB) endedErr() error {
	if db.ended == nil {
		return nil
	}
	if cause := db.ended.cause.Load(); cause != nil {
		return fmt.Errorf("orm: the database has rolled this transaction back: %w", cause)
	}
	return nil
}

func errorKind(err error) error {
	if code, ok := sqliteCode(err); ok {
		return sqliteErrors[code]
	}
	var state interface{ SQLState() string }
	if errors.As(err, &state) {
		return stateErrors[state.SQLState()]
	}
	if v, ok := driverError(err); ok {
		if n, ok := ownField(v, "Number"); ok && n.CanUint() {
			return numberErrors[n.Uint()]
		}
	}
	if pgxRange(err.Error()) {
		return ErrValue
	}
	return nil
}

// pgxRange reports a number that pgx itself did not send, as the column is a
// smaller integer. Its error has no type, only the text.
func pgxRange(msg string) bool {
	_, after, ok := strings.Cut(msg, "failed to encode args[")
	return ok && (strings.Contains(after, " is greater than maximum value for ") || strings.Contains(after, " is less than minimum value for "))
}

// valueErr is an ErrValue for what the database would take but change.
func valueErr(err error) error { return &dbError{err: err, kind: ErrValue} }

// driverError finds the struct a driver's error is, in what err wraps.
func driverError(err error) (reflect.Value, bool) {
	for ; err != nil; err = errors.Unwrap(err) {
		v := reflect.Indirect(reflect.ValueOf(err))
		if v.Kind() == reflect.Struct && slices.Contains([]string{"MySQLError", "PgError", "Error"}, v.Type().Name()) {
			return v, true
		}
		if many, ok := err.(interface{ Unwrap() []error }); ok {
			for _, e := range many.Unwrap() {
				if v, ok := driverError(e); ok {
					return v, true
				}
			}
			return reflect.Value{}, false
		}
	}
	return reflect.Value{}, false
}

// ownField leaves out fields of embedded structs, which may be nil.
func ownField(v reflect.Value, name string) (reflect.Value, bool) {
	f, ok := v.Type().FieldByName(name)
	if !ok || len(f.Index) != 1 {
		return reflect.Value{}, false
	}
	return v.Field(f.Index[0]), true
}

// Constraint returns the name of the index or constraint that refused a row
// (ErrDuplicate, ErrForeignKey, or ErrValue for a CHECK), or "" when the database
// did not say. On MySQL and MariaDB the primary key is "PRIMARY". SQLite names the
// columns, as in "users.email", and gives the condition of a CHECK without a name.
func Constraint(err error) string {
	if errors.Is(err, ErrValue) {
		return checkName(err)
	}
	if !errors.Is(err, ErrDuplicate) && !errors.Is(err, ErrForeignKey) {
		return ""
	}
	known, _ := errors.AsType[*dbError](err)
	if _, ok := sqliteCode(err); ok || known != nil && known.d1 {
		return sqliteConstraint(err.Error())
	}
	v, ok := driverError(err)
	if !ok {
		return ""
	}
	for _, field := range []string{"ConstraintName", "Constraint"} {
		if f, ok := ownField(v, field); ok && f.Kind() == reflect.String {
			return f.String()
		}
	}
	text, ok := ownField(v, "Message")
	if !ok || text.Kind() != reflect.String {
		return ""
	}
	msg := text.String()
	if i := strings.LastIndex(msg, " for key '"); i >= 0 {
		name := strings.TrimSuffix(msg[i+len(" for key '"):], "'")
		return name[strings.LastIndexByte(name, '.')+1:]
	}
	if _, after, ok := strings.Cut(msg, " CONSTRAINT `"); ok {
		name, _, _ := strings.Cut(after, "`")
		return name
	}
	return ""
}

// checkName is the name of the CHECK that err is about, or "" for another error.
func checkName(err error) string {
	known, _ := errors.AsType[*dbError](err)
	if _, ok := sqliteCode(err); ok || known != nil && known.d1 {
		return sqliteFailed(err.Error(), checkFailed)
	}
	var state interface{ SQLState() string }
	if errors.As(err, &state) && state.SQLState() != "23514" {
		return ""
	}
	v, ok := driverError(err)
	if !ok {
		return ""
	}
	for _, field := range []string{"ConstraintName", "Constraint"} {
		if f, ok := ownField(v, field); ok && f.Kind() == reflect.String {
			return f.String()
		}
	}
	text, ok := ownField(v, "Message")
	if !ok || text.Kind() != reflect.String {
		return ""
	}
	switch mysqlNumber(err) {
	case 3819:
		if _, after, ok := strings.Cut(text.String(), "Check constraint '"); ok {
			name, _, _ := strings.Cut(after, "'")
			return name
		}
	case 4025:
		if _, after, ok := strings.Cut(text.String(), "CONSTRAINT `"); ok {
			name, _, _ := strings.Cut(after, "`")
			return name[strings.LastIndexByte(name, '.')+1:]
		}
	}
	return ""
}

// TxRetry is Tx run again, up to attempts times in all, when the database ended
// it with ErrRetry, after a short wait that grows. fn starts over each time, so
// it must not change anything outside the transaction, must read the rows it
// updates itself, and must return the errors it gets. It is an error inside a transaction: the outermost one is what
// has to start over.
func (db *DB) TxRetry(ctx context.Context, attempts int, fn func(tx *DB) error) error {
	if db.dialect.d1 {
		return errD1Tx
	}
	if db.inTx {
		return errors.New("orm: TxRetry inside a transaction; the whole transaction has to run again")
	}
	if attempts < 1 {
		return errors.New("orm: TxRetry needs at least one attempt")
	}
	wait := firstRetryWait
	for n := 1; ; n++ {
		err := db.Tx(ctx, fn)
		if n == attempts || !errors.Is(err, ErrRetry) {
			return err
		}
		timer := time.NewTimer(wait/2 + rand.N(wait/2+1))
		select {
		case <-ctx.Done():
			timer.Stop()
			return errors.Join(ctx.Err(), err)
		case <-timer.C:
		}
		wait = min(wait*2, maxRetryWait)
	}
}
