package orm

import (
	"context"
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

	stateErrors = map[string]error{
		"23505": ErrDuplicate, "23503": ErrForeignKey, "23001": ErrForeignKey, "40001": ErrRetry, "40P01": ErrRetry, "55P03": ErrRetry,
	}
	numberErrors = map[uint64]error{
		1062: ErrDuplicate, 1586: ErrDuplicate, 1216: ErrForeignKey, 1217: ErrForeignKey, 1451: ErrForeignKey, 1452: ErrForeignKey,
		1020: ErrRetry, 1205: ErrRetry, 1213: ErrRetry, 3572: ErrRetry,
	}
)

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
	return nil
}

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
// (ErrDuplicate, ErrForeignKey), or "" when the database did not say. On MySQL
// and MariaDB the primary key is "PRIMARY", and SQLite names the columns, as in
// "users.email".
func Constraint(err error) string {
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
