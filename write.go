package orm

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

// All in Update's column list writes every column except the primary key
// and read-only ones.
const All = "*"

const maxParams = 65535

var (
	// ErrNoCondition is returned by UpdateWhere and DeleteWhere without a
	// condition. To change every row, say so: "TRUE" or "1 = 1".
	ErrNoCondition = errors.New("orm: no condition; write one, such as \"1 = 1\" to mean every row")
	// ErrNoColumns is returned by Update without a column list.
	ErrNoColumns = errors.New("orm: Update needs the columns to write, or orm.All")
)

// Insert writes v as a new row. Every column is written, zero values
// included, except: a zero integer primary key, which the database numbers
// and which is then set in v; a zero column tagged db:",default", which gets
// the column's default; and read-only columns. A zero CreatedAt or UpdatedAt
// (time.Time) is set to now first.
func Insert[T any](ctx context.Context, db *DB, v *T) error {
	m, err := modelOf(reflect.TypeFor[T]())
	if err != nil {
		return err
	}
	if v == nil {
		return errors.New("orm: Insert of a nil pointer")
	}
	rv := reflect.ValueOf(v).Elem()
	stampInsert(m, rv, time.Now())
	if err := m.checkKey(rv, true); err != nil {
		return err
	}
	cols := m.writable()
	var b strings.Builder
	values := make([]any, 0, len(cols))
	m.insertHead(db.dialect, &b, cols)
	writeRow(db.dialect, &b, m, cols, rv, &values)
	returning := m.autoPK >= 0 && rv.FieldByIndex(m.cols[m.autoPK].index).IsZero()
	if !returning {
		_, err := db.run(ctx, b.String(), values)
		return err
	}
	field := rv.FieldByIndex(m.cols[m.autoPK].index)
	if db.dialect.kind == kindPostgres {
		b.WriteString(" RETURNING ")
		b.WriteString(quoteIdent(db.dialect, m.cols[m.autoPK].name))
		rows, err := db.query(ctx, b.String(), values)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			if err := rows.Err(); err != nil {
				return err
			}
			return errors.New("orm: insert returned no key")
		}
		if err := rows.Scan(field.Addr().Interface()); err != nil {
			return err
		}
		return rows.Close()
	}
	res, err := db.run(ctx, b.String(), values)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	return setInt(field, id)
}

// InsertAll writes rows in as few statements as the database allows, inside
// one transaction (a savepoint when db is already in one). Columns follow
// Insert's rules; a zero integer key becomes DEFAULT, but the keys the
// database gives are not read back.
func InsertAll[T any](ctx context.Context, db *DB, rows []T) error {
	m, err := modelOf(reflect.TypeFor[T]())
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	now := time.Now()
	for i := range rows {
		rv := reflect.ValueOf(&rows[i]).Elem()
		stampInsert(m, rv, now)
		if err := m.checkKey(rv, true); err != nil {
			return fmt.Errorf("row %d: %w", i, err)
		}
	}
	cols := m.writable()
	perStatement := max(1, maxParams/max(1, len(cols)))
	write := func(db *DB) error {
		for start := 0; start < len(rows); start += perStatement {
			chunk := rows[start:min(start+perStatement, len(rows))]
			var b strings.Builder
			values := make([]any, 0, len(chunk)*len(cols))
			m.insertHead(db.dialect, &b, cols)
			for i := range chunk {
				if i > 0 {
					b.WriteString(", ")
				}
				writeRow(db.dialect, &b, m, cols, reflect.ValueOf(&chunk[i]).Elem(), &values)
			}
			if _, err := db.run(ctx, b.String(), values); err != nil {
				return err
			}
		}
		return nil
	}
	if len(rows) <= perStatement {
		return write(db)
	}
	return db.Tx(ctx, write)
}

// Update writes the listed columns of v to its row, found by primary key, and
// returns the number of rows changed. List columns by name, or pass orm.All;
// UpdatedAt (time.Time) is set to now and written as well. A zero key part is
// an error. On MySQL a row whose values did not change counts as 0.
func Update[T any](ctx context.Context, db *DB, v *T, columns ...string) (int64, error) {
	m, err := modelOf(reflect.TypeFor[T]())
	if err != nil {
		return 0, err
	}
	if v == nil {
		return 0, errors.New("orm: Update of a nil pointer")
	}
	if len(columns) == 0 {
		return 0, ErrNoColumns
	}
	rv := reflect.ValueOf(v).Elem()
	if err := m.checkKey(rv, false); err != nil {
		return 0, err
	}
	set, err := m.updateColumns(columns)
	if err != nil {
		return 0, err
	}
	if m.updated >= 0 {
		rv.FieldByIndex(m.cols[m.updated].index).Set(reflect.ValueOf(time.Now()))
	}
	d := db.dialect
	var b strings.Builder
	values := make([]any, 0, len(set)+len(m.pk))
	b.WriteString("UPDATE ")
	b.WriteString(quoteIdent(d, m.table))
	b.WriteString(" SET ")
	for i, ci := range set {
		if i > 0 {
			b.WriteString(", ")
		}
		values = append(values, rv.FieldByIndex(m.cols[ci].index).Interface())
		b.WriteString(quoteIdent(d, m.cols[ci].name))
		b.WriteString(" = ")
		b.WriteString(placeholder(d, len(values)))
	}
	m.whereKey(d, &b, rv, &values)
	res, err := db.run(ctx, b.String(), values)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// UpdateWhere sets columns of T's table on the rows matching where and
// returns the number changed. Column names are checked against T, so they
// can come from a request; values are always parameters. where uses ?
// placeholders and cannot be empty. UpdatedAt is set to now unless set lists
// it.
func UpdateWhere[T any](ctx context.Context, db *DB, set map[string]any, where string, args ...any) (int64, error) {
	m, err := modelOf(reflect.TypeFor[T]())
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(where) == "" {
		return 0, ErrNoCondition
	}
	if len(set) == 0 {
		return 0, errors.New("orm: UpdateWhere with nothing to set")
	}
	idx := make([]int, 0, len(set)+1)
	vals := make(map[int]any, len(set)+1)
	for name, v := range set {
		ci, err := m.column(name)
		if err != nil {
			return 0, err
		}
		if m.cols[ci].readOnly {
			return 0, fmt.Errorf("orm: column %s is read-only", m.cols[ci].name)
		}
		if _, dup := vals[ci]; dup {
			return 0, fmt.Errorf("orm: column %s given twice", m.cols[ci].name)
		}
		idx = append(idx, ci)
		vals[ci] = v
	}
	if _, listed := vals[m.updated]; m.updated >= 0 && !listed {
		idx = append(idx, m.updated)
		vals[m.updated] = time.Now()
	}
	slices.Sort(idx)
	d := db.dialect
	var b strings.Builder
	all := make([]any, 0, len(idx)+len(args))
	b.WriteString("UPDATE ")
	b.WriteString(quoteIdent(d, m.table))
	b.WriteString(" SET ")
	for i, ci := range idx {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(quoteIdent(d, m.cols[ci].name))
		b.WriteString(" = ?")
		all = append(all, Array(vals[ci]))
	}
	b.WriteString(" WHERE ")
	b.WriteString(where)
	all = append(all, args...)
	res, err := db.Exec(ctx, b.String(), all...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Delete removes v's row, found by primary key, and returns the number of
// rows removed. A zero key part is an error.
func Delete[T any](ctx context.Context, db *DB, v *T) (int64, error) {
	m, err := modelOf(reflect.TypeFor[T]())
	if err != nil {
		return 0, err
	}
	if v == nil {
		return 0, errors.New("orm: Delete of a nil pointer")
	}
	rv := reflect.ValueOf(v).Elem()
	if err := m.checkKey(rv, false); err != nil {
		return 0, err
	}
	var b strings.Builder
	values := make([]any, 0, len(m.pk))
	b.WriteString("DELETE FROM ")
	b.WriteString(quoteIdent(db.dialect, m.table))
	m.whereKey(db.dialect, &b, rv, &values)
	res, err := db.run(ctx, b.String(), values)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// DeleteWhere removes the rows of T's table matching where and returns the
// number removed. where uses ? placeholders and cannot be empty.
func DeleteWhere[T any](ctx context.Context, db *DB, where string, args ...any) (int64, error) {
	m, err := modelOf(reflect.TypeFor[T]())
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(where) == "" {
		return 0, ErrNoCondition
	}
	res, err := db.Exec(ctx, "DELETE FROM "+quoteIdent(db.dialect, m.table)+" WHERE "+where, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func stampInsert(m *model, rv reflect.Value, now time.Time) {
	for _, ci := range []int{m.created, m.updated} {
		if ci < 0 {
			continue
		}
		if f := rv.FieldByIndex(m.cols[ci].index); f.IsZero() {
			f.Set(reflect.ValueOf(now))
		}
	}
}

func (m *model) checkKey(rv reflect.Value, inserting bool) error {
	for _, ci := range m.pk {
		if inserting && ci == m.autoPK {
			continue
		}
		if rv.FieldByIndex(m.cols[ci].index).IsZero() {
			return fmt.Errorf("orm: primary key %s of %s is empty", m.cols[ci].name, m.typ)
		}
	}
	return nil
}

func (m *model) writable() []int {
	cols := make([]int, 0, len(m.cols))
	for i, c := range m.cols {
		if !c.readOnly {
			cols = append(cols, i)
		}
	}
	return cols
}

func (m *model) updateColumns(columns []string) ([]int, error) {
	var set []int
	seen := map[int]bool{}
	for _, name := range columns {
		if name == All {
			for i, c := range m.cols {
				if !c.pk && !c.readOnly && !seen[i] {
					seen[i] = true
					set = append(set, i)
				}
			}
			continue
		}
		ci, err := m.column(name)
		if err != nil {
			return nil, err
		}
		switch c := m.cols[ci]; {
		case c.pk:
			return nil, fmt.Errorf("orm: Update cannot change primary key %s", c.name)
		case c.readOnly:
			return nil, fmt.Errorf("orm: column %s is read-only", c.name)
		case seen[ci]:
			return nil, fmt.Errorf("orm: column %s listed twice", c.name)
		}
		seen[ci] = true
		set = append(set, ci)
	}
	if m.updated >= 0 && !seen[m.updated] {
		set = append(set, m.updated)
	}
	if len(set) == 0 {
		return nil, fmt.Errorf("orm: %s has no columns to update", m.typ)
	}
	return set, nil
}

func (m *model) insertHead(d Dialect, b *strings.Builder, cols []int) {
	b.WriteString("INSERT INTO ")
	b.WriteString(quoteIdent(d, m.table))
	b.WriteString(" (")
	for i, ci := range cols {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(quoteIdent(d, m.cols[ci].name))
	}
	b.WriteString(") VALUES ")
}

func writeRow(d Dialect, b *strings.Builder, m *model, cols []int, rv reflect.Value, values *[]any) {
	b.WriteByte('(')
	for i, ci := range cols {
		if i > 0 {
			b.WriteString(", ")
		}
		c := m.cols[ci]
		f := rv.FieldByIndex(c.index)
		if (c.omitZero || ci == m.autoPK) && f.IsZero() {
			b.WriteString("DEFAULT")
			continue
		}
		*values = append(*values, f.Interface())
		b.WriteString(placeholder(d, len(*values)))
	}
	b.WriteByte(')')
}

func (m *model) whereKey(d Dialect, b *strings.Builder, rv reflect.Value, values *[]any) {
	b.WriteString(" WHERE ")
	for i, ci := range m.pk {
		if i > 0 {
			b.WriteString(" AND ")
		}
		*values = append(*values, rv.FieldByIndex(m.cols[ci].index).Interface())
		b.WriteString(quoteIdent(d, m.cols[ci].name))
		b.WriteString(" = ")
		b.WriteString(placeholder(d, len(*values)))
	}
}

func placeholder(d Dialect, n int) string {
	if d.kind == kindPostgres {
		return "$" + strconv.Itoa(n)
	}
	return "?"
}

func setInt(f reflect.Value, id int64) error {
	switch f.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if f.OverflowInt(id) {
			return fmt.Errorf("orm: new key %d does not fit %s", id, f.Type())
		}
		f.SetInt(id)
	default:
		if id < 0 || f.OverflowUint(uint64(id)) {
			return fmt.Errorf("orm: new key %d does not fit %s", id, f.Type())
		}
		f.SetUint(uint64(id))
	}
	return nil
}
