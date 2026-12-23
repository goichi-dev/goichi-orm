package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"iter"
	"reflect"
	"strings"
)

// ErrManyRows is returned by Get when the query matches more than one row.
// Which of them comes first is up to the database, so write the condition that
// finds one, or ORDER BY and LIMIT 1 to take the first.
var ErrManyRows = errors.New("orm: Get found more than one row; narrow the condition, or add ORDER BY and LIMIT 1")

// Find reads the row of T's table with this primary key, or sql.ErrNoRows. A
// composite key takes its values in the order of the struct's fields. A key of
// another kind than the field, such as a string for an int64, is an error:
// MySQL would read '12abc' as 12 and find the wrong row.
func Find[T any](ctx context.Context, db *DB, key ...any) (T, error) {
	var out T
	m, err := modelOf(reflect.TypeFor[T]())
	if err != nil {
		return out, err
	}
	if len(key) != len(m.pk) {
		return out, fmt.Errorf("orm: %d values given for the primary key of %s, which is (%s)", len(key), m.typ, m.keyNames())
	}
	for i, ci := range m.pk {
		f := m.typ.FieldByIndex(m.cols[ci].index).Type
		if !keyFits(f, key[i]) {
			return out, fmt.Errorf("orm: primary key %s of %s is %s, not %T; convert it first", m.cols[ci].name, m.typ, f, key[i])
		}
	}
	rows, err := db.query(ctx, m.find.in(db.dialect), key)
	if err != nil {
		return out, err
	}
	return one[T](db, rows)
}

// Each runs a query and gives its rows one at a time, for results too large to
// hold at once. The rows are closed however the loop ends:
//
//	for p, err := range orm.Each[Patient](ctx, db, "SELECT * FROM patients") {
//		if err != nil {
//			return err
//		}
//		...
//	}
//
// The query runs when the loop starts, and an error ends it. The loop holds a
// connection, so inside a transaction run nothing else until it ends.
func Each[T any](ctx context.Context, db *DB, query constSQL, args ...any) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		rows, err := db.Rows(ctx, query, args...)
		if err != nil {
			yield(zero, err)
			return
		}
		defer rows.Close()
		s, err := newScanner[T](db.dialect, rows)
		if err != nil {
			yield(zero, err)
			return
		}
		for rows.Next() {
			var v T
			if err := s.scan(rows, &v); err != nil {
				yield(zero, err)
				return
			}
			if !yield(v, nil) {
				return
			}
		}
		if err := rows.Err(); err != nil {
			yield(zero, db.failed(err))
		}
	}
}

func one[T any](db *DB, rows *sql.Rows) (T, error) {
	var out, zero T
	defer rows.Close()
	s, err := newScanner[T](db.dialect, rows)
	if err != nil {
		return zero, err
	}
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return zero, db.failed(err)
		}
		return zero, sql.ErrNoRows
	}
	if err := s.scan(rows, &out); err != nil {
		return zero, err
	}
	if rows.Next() {
		return zero, ErrManyRows
	}
	if err := rows.Err(); err != nil {
		return zero, db.failed(err)
	}
	return out, rows.Close()
}

func keyFits(f reflect.Type, v any) bool {
	t := reflect.TypeOf(v)
	switch {
	case t == nil:
		return false
	case t == f:
		return true
	case isInteger(f.Kind()):
		return isInteger(t.Kind())
	case f.Kind() == reflect.String:
		return t.Kind() == reflect.String || isUUID(t)
	case f == dateType && t.Kind() == reflect.String:
		_, err := ParseDate(reflect.ValueOf(v).String())
		return err == nil
	case f == timeOfDayType && t.Kind() == reflect.String:
		_, err := ParseTimeOfDay(reflect.ValueOf(v).String())
		return err == nil
	}
	return reflect.PointerTo(f).Implements(scannerType) && (t.Kind() == reflect.String || t.Implements(valuerType))
}

func isInteger(k reflect.Kind) bool { return k >= reflect.Int && k <= reflect.Uint64 }

func (m *model) keyNames() string {
	names := make([]string, len(m.pk))
	for i, ci := range m.pk {
		names[i] = m.cols[ci].name
	}
	return strings.Join(names, ", ")
}

func (m *model) selectSQL(d Dialect) string {
	var b strings.Builder
	b.WriteString("SELECT ")
	for i, c := range m.cols {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(c.quoted.in(d))
	}
	b.WriteString(" FROM ")
	b.WriteString(m.quoted.in(d))
	return b.String()
}

func (m *model) findSQL(d Dialect) string {
	var b strings.Builder
	b.WriteString(m.sel.in(d))
	b.WriteString(" WHERE ")
	for i, ci := range m.pk {
		if i > 0 {
			b.WriteString(" AND ")
		}
		b.WriteString(m.cols[ci].quoted.in(d))
		b.WriteString(" = ")
		writePlaceholder(d, &b, i+1)
	}
	return b.String()
}
