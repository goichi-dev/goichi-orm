package orm

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	sqliteTimeLayout = "2006-01-02 15:04:05.000000"
	sqliteParams     = 32766
	uniqueFailed     = "UNIQUE constraint failed: "
	checkFailed      = "CHECK constraint failed: "
)

var (
	errSQLiteThai = errors.New("orm: SQLite has no Thai order; sort the rows in Go")

	nullTimeType  = reflect.TypeFor[sql.NullTime]()
	nullVTimeType = reflect.TypeFor[sql.Null[time.Time]]()
	timePtrType   = reflect.TypeFor[*time.Time]()

	sqliteTimeLayouts = []string{
		time.DateTime, "2006-01-02T15:04:05", "2006-01-02 15:04:05Z07:00", time.RFC3339, time.DateOnly,
	}
	sqliteErrors = map[int64]error{
		1555: ErrDuplicate, 2067: ErrDuplicate, 2579: ErrDuplicate, 787: ErrForeignKey,
		5: ErrRetry, 6: ErrRetry, 261: ErrRetry, 262: ErrRetry, 517: ErrRetry, 773: ErrRetry,
		18: ErrValue, 20: ErrValue, 275: ErrValue, 1299: ErrValue, 3091: ErrValue,
	}
)

func (db *DB) driverValues(values []any) ([]any, error) {
	if db.dialect.kind != kindSQLite {
		return uuidValues(values)
	}
	values, err := uuidValues(values)
	if err != nil {
		return values, err
	}
	if values, err = sqliteValues(values); err != nil || !db.dialect.d1 {
		return values, err
	}
	return d1Values(values)
}

func (d Dialect) maxParams() int {
	if d.d1 {
		return d1Params
	}
	if d.kind == kindSQLite {
		return sqliteParams
	}
	return maxParams
}

// sqliteValues writes times as text of one width in UTC, so that SQLite, which
// has no type for them, sorts and compares them right. It refuses NaN, which
// SQLite stores as NULL.
func sqliteValues(values []any) ([]any, error) {
	out, copied := values, false
	for i, v := range values {
		if val, ok := v.(driver.Valuer); ok {
			if rv := reflect.ValueOf(v); rv.Kind() == reflect.Pointer && rv.IsNil() {
				continue
			}
			held, err := val.Value()
			if err != nil {
				return nil, err
			}
			v = held
		}
		switch x := v.(type) {
		case time.Time:
			text, err := sqliteTime(x)
			if err != nil {
				return nil, fmt.Errorf("orm: value %d: %w", i+1, err)
			}
			v = text
		case *time.Time:
			if x == nil {
				continue
			}
			text, err := sqliteTime(*x)
			if err != nil {
				return nil, fmt.Errorf("orm: value %d: %w", i+1, err)
			}
			v = text
		default:
			if f := reflect.Indirect(reflect.ValueOf(v)); f.IsValid() && f.CanFloat() && math.IsNaN(f.Float()) {
				return nil, valueErr(fmt.Errorf("orm: value %d is NaN, which SQLite stores as NULL", i+1))
			}
			if _, ok := values[i].(driver.Valuer); !ok {
				continue
			}
		}
		if !copied {
			out, copied = append([]any(nil), values...), true
		}
		out[i] = v
	}
	return out, nil
}

func sqliteTime(t time.Time) (string, error) {
	t = t.UTC()
	if y := t.Year(); y < 0 || y > 9999 {
		return "", valueErr(fmt.Errorf("the year %d would not sort as text", y))
	}
	return t.Format(sqliteTimeLayout), nil
}

func isTimeDest(t reflect.Type) bool {
	return t == timeType || t == timePtrType || t == nullTimeType || t == nullVTimeType
}

// timeDest reads a time SQLite holds as text. Text without a zone is UTC, as
// CURRENT_TIMESTAMP is.
type timeDest struct {
	to   reflect.Value
	text bool
}

func (d *timeDest) Scan(src any) error {
	var at time.Time
	switch v := src.(type) {
	case nil:
		if d.to.Type() == timeType {
			return errors.New("orm: NULL in a time.Time; use *time.Time")
		}
		d.to.SetZero()
		return nil
	case time.Time:
		at = v
	case string:
		t, err := parseSQLiteTime(v)
		if err != nil {
			return err
		}
		at = t
	case []byte:
		t, err := parseSQLiteTime(string(v))
		if err != nil {
			return err
		}
		at = t
	default:
		return fmt.Errorf("orm: cannot read %T into a time.Time; keep times as text", src)
	}
	switch to := d.to.Addr().Interface().(type) {
	case *time.Time:
		*to = at
	case **time.Time:
		*to = &at
	case *sql.NullTime:
		*to = sql.NullTime{Time: at, Valid: true}
	case *sql.Null[time.Time]:
		*to = sql.Null[time.Time]{V: at, Valid: true}
	}
	return nil
}

func parseSQLiteTime(s string) (time.Time, error) {
	for _, layout := range sqliteTimeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, errors.New("orm: the text in the column is not a time such as 2026-12-23 10:30:00")
}

// sqliteCode is the extended result code of an error of modernc.org/sqlite (a
// Code method) or mattn/go-sqlite3 (an ExtendedCode field).
func sqliteCode(err error) (int64, bool) {
	for err != nil {
		t := reflect.TypeOf(err)
		if t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		if t.Name() == "Error" && strings.Contains(t.PkgPath(), "sqlite") {
			if c, ok := err.(interface{ Code() int }); ok {
				return int64(c.Code()), true
			}
			if v := reflect.Indirect(reflect.ValueOf(err)); v.Kind() == reflect.Struct {
				if f, ok := ownField(v, "ExtendedCode"); ok && f.CanInt() {
					return f.Int(), true
				}
			}
		}
		if many, ok := err.(interface{ Unwrap() []error }); ok {
			for _, e := range many.Unwrap() {
				if code, ok := sqliteCode(e); ok {
					return code, true
				}
			}
			return 0, false
		}
		err = errors.Unwrap(err)
	}
	return 0, false
}

// holdsTx reports whether q is one connection with a transaction. A Querier that
// has no Commit may stand for a pool, where BEGIN and ROLLBACK would reach
// different connections.
func holdsTx(q Querier) bool {
	switch q.(type) {
	case *sql.Conn, interface{ Commit() error }:
		return true
	}
	return false
}

// sqliteEnded marks the transaction when SQLite has rolled it back by itself,
// as it can for a full disk, a cancelled write or ON CONFLICT ROLLBACK: every
// statement after that would be committed on its own. BEGIN is refused while a
// transaction is open, so one that works says that it was gone; it is undone at
// once, so that a Commit of the caller's own *sql.Tx fails.
func (db *DB) sqliteEnded(err error) {
	if db.ended.cause.Load() != nil || !holdsTx(db.q) {
		return
	}
	ctx := context.Background()
	if _, open := db.q.ExecContext(ctx, "BEGIN"); open != nil {
		return
	}
	_, _ = db.q.ExecContext(ctx, "ROLLBACK")
	known, ok := errors.AsType[*dbError](err)
	if !ok {
		known = &dbError{err: err, kind: err}
	}
	db.ended.cause.CompareAndSwap(nil, known)
}

// sqliteConstraint is the columns, or the index, in "UNIQUE constraint failed:
// users.email".
func sqliteConstraint(msg string) string {
	name := sqliteFailed(msg, uniqueFailed)
	if index, ok := strings.CutPrefix(name, "index '"); ok {
		return strings.TrimSuffix(index, "'")
	}
	return name
}

// sqliteFailed is what stands after failed in an error, without the code.
func sqliteFailed(msg, failed string) string {
	i := strings.Index(msg, failed)
	if i < 0 {
		return ""
	}
	name := msg[i+len(failed):]
	if j := strings.LastIndex(name, " ("); j >= 0 {
		name = name[:j]
	}
	return strings.TrimSuffix(name, ": SQLITE_CONSTRAINT")
}

// sqliteParam refuses the placeholders only SQLite knows, which would be NULL
// or another value than meant without an error.
func sqliteParam(q string, i int, named bool) error {
	next, _ := utf8.DecodeRuneInString(q[i+1:])
	word := i+1 < len(q) && (isIdent(q[i+1]) || next >= utf8.RuneSelf)
	switch q[i] {
	case '?':
		if i+1 < len(q) && q[i+1] == '?' {
			return errors.New("orm: SQLite has no ? operator, so ?? has no meaning")
		}
		if i+1 < len(q) && isDigit(q[i+1]) {
			return errors.New("orm: write ? without a number, or @name")
		}
	case ':', '#', '$':
		if word && (q[i] != '$' || i == 0 || !isIdent(q[i-1])) {
			return fmt.Errorf("orm: %c is not a placeholder here; use ? or @name", q[i])
		}
	case '@':
		switch {
		case word && !named:
			return errors.New("orm: @name needs named values")
		case word && i > 0 && (isIdent(q[i-1]) || q[i-1] == '<' || q[i-1] == '>'):
			return errors.New("orm: put a space before @name")
		}
	}
	return nil
}

// likeEscapes refuses LIKE ? without ESCAPE: SQLite has no escape character
// until one is named, so text from EscapeLike would find nothing.
func likeEscapes(d Dialect, before, after string) error {
	if d.kind != kindSQLite {
		return nil
	}
	if last, _ := lastWord(strings.TrimRight(before, asciiSpace)); last != "LIKE" {
		return nil
	}
	if next, _ := nextWord(d, after); !strings.EqualFold(next, "ESCAPE") {
		return errors.New(`orm: SQLite has no escape character for LIKE by itself; write LIKE ? ESCAPE '\'`)
	}
	return nil
}

func (m *model) leftOut(rv reflect.Value, ci int) bool {
	c := &m.cols[ci]
	return (c.omitZero || ci == m.autoPK) && rv.FieldByIndex(c.index).IsZero()
}

// rowAt gives the rows of an insert by their index.
type rowAt func(i int) reflect.Value

// together is how many of the rows from start up to end one INSERT can hold. SQLite
// has no DEFAULT in VALUES, so rows that leave out other columns need another.
func (m *model) together(d Dialect, row rowAt, start, end int) int {
	n := min(end-start, max(1, d.maxParams()/max(1, len(m.writes))))
	if d.kind != kindSQLite {
		return n
	}
	first := row(start)
	for i := 1; i < n; i++ {
		rv := row(start + i)
		for _, ci := range m.writes {
			if m.leftOut(rv, ci) != m.leftOut(first, ci) {
				return i
			}
		}
	}
	for _, ci := range m.writes {
		if !m.leftOut(first, ci) {
			return n
		}
	}
	return 1
}

func (m *model) insertRows(d Dialect, b *strings.Builder, row rowAt, start, end int, values *[]any) {
	if d.kind != kindSQLite {
		m.insertHead(d, b, end-start)
		for i := start; i < end; i++ {
			if i > start {
				b.WriteString(", ")
			}
			writeRow(d, b, m, row(i), values)
		}
		return
	}
	b.WriteString("INSERT INTO ")
	b.WriteString(m.quoted.in(d))
	first, n := row(start), 0
	for _, ci := range m.writes {
		if m.leftOut(first, ci) {
			continue
		}
		b.WriteString([...]string{", ", " ("}[btoi(n == 0)])
		b.WriteString(m.cols[ci].quoted.in(d))
		n++
	}
	if n == 0 {
		b.WriteString(" DEFAULT VALUES")
		return
	}
	b.WriteString(") VALUES ")
	for i := start; i < end; i++ {
		rv := row(i)
		if i > start {
			b.WriteString(", ")
		}
		b.WriteByte('(')
		k := 0
		for _, ci := range m.writes {
			if m.leftOut(rv, ci) {
				continue
			}
			if k++; k > 1 {
				b.WriteString(", ")
			}
			b.WriteByte('?')
			*values = append(*values, m.cols[ci].arg(rv.FieldByIndex(m.cols[ci].index)))
		}
		b.WriteByte(')')
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
