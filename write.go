package orm

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"uuid"
)

// All in Update's column list writes every column except the primary key,
// read-only ones, CreatedAt and CreatedBy; list those two by name to change
// them.
const All = "*"

const maxParams = 65535

var (
	// ErrNoCondition is returned by UpdateWhere and DeleteWhere without a
	// condition. To change every row, say so: "TRUE" or "1 = 1".
	ErrNoCondition = errors.New("orm: no condition; write one, such as \"1 = 1\" to mean every row")
	// ErrNoColumns is returned by Update without a column list.
	ErrNoColumns = errors.New("orm: Update needs the columns to write, or orm.All")
	// ErrStale is returned by Update and Delete of a struct with a field tagged
	// orm:"version" when the row was changed or deleted since it was read. Read
	// it again and decide: a 409 in an API.
	ErrStale = errors.New("orm: the row was changed or deleted since it was read")

	errNoKey = errors.New("orm: insert returned no key")
)

type userKey struct{}

// Insert writes v as a new row. Every column is written, zero values
// included, except: a zero integer primary key, which the database numbers
// and which is then set in v; an empty UUID primary key (uuid.UUID, or a string
// tagged type=uuid), which gets a new one of version 7; a zero column tagged
// orm:"omitzero", and a time.Time never set of one tagged orm:"default=...", which get the
// column's default; and read-only columns. A value that the database chose this way for a column with
// default=... is set in v too, except on MySQL, which cannot return it, and in a D1 batch. A zero value tagged orm:"nullzero" is written as NULL, by
// Update too, and one tagged orm:"nullread" as it is. A CreatedAt or UpdatedAt without a value
// (time.Time, *time.Time, sql.NullTime) is set to now first, and CreatedBy and UpdatedBy to the user
// given with WithUser. A zero version (orm:"version") is set to 1.
func Insert[T any](ctx context.Context, db *DB, v *T) error {
	m, err := modelIn[T](db)
	if err != nil {
		return err
	}
	if v == nil {
		return errors.New("orm: Insert of a nil pointer")
	}
	rv := reflect.ValueOf(v).Elem()
	user, hasUser, err := m.userOf(ctx)
	if err != nil {
		return err
	}
	if err := stampInsert(m, rv, db.stamp(), user, hasUser); err != nil {
		return err
	}
	m.newKey(rv)
	if err := m.checkKey(rv, true); err != nil {
		return err
	}
	var b strings.Builder
	values := make([]any, 0, len(m.writes))
	if db.dialect.kind == kindSQLite {
		m.insertRows(db.dialect, &b, func(int) reflect.Value { return rv }, 0, 1, &values)
	} else {
		m.insertHead(db.dialect, &b, 1)
		writeRow(db.dialect, &b, m, rv, &values)
	}
	returning := m.autoPK >= 0 && rv.FieldByIndex(m.cols[m.autoPK].index).IsZero()
	if len(m.defaults) > 0 && (db.dialect.kind != kindMySQL || db.dialect.maria) && db.batch == nil {
		if left := m.leftToDefault(rv); len(left) > 0 {
			if returning {
				left = append(left, m.autoPK)
			}
			return m.insertReturning(ctx, db, &b, rv, left, values)
		}
	}
	if !returning {
		_, err := db.run(ctx, b.String(), values)
		return err
	}
	field := rv.FieldByIndex(m.cols[m.autoPK].index)
	if db.batch != nil {
		return fmt.Errorf("orm: the key of %s is numbered by the database and would not be known in a batch; give it a key, or use InsertAll, which does not read keys back", m.typ)
	}
	if db.dialect.kind != kindMySQL {
		b.WriteString(" RETURNING ")
		b.WriteString(m.cols[m.autoPK].quoted.in(db.dialect))
		rows, err := db.query(ctx, b.String(), values)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			if err := rows.Err(); err != nil {
				return db.failed(err)
			}
			return errNoKey
		}
		if err := rows.Scan(field.Addr().Interface()); err != nil {
			return err
		}
		// A deferred constraint is checked after the row was sent.
		if err := rows.Close(); err != nil {
			field.SetZero()
			return db.failed(err)
		}
		db.filled.add(field, 0)
		return nil
	}
	res, err := db.run(ctx, b.String(), values)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	if err := setInt(field, id); err != nil {
		return err
	}
	db.filled.add(field, 0)
	return nil
}

// leftToDefault is the columns of rv that Insert leaves to their DEFAULT.
func (m *model) leftToDefault(rv reflect.Value) []int {
	var left []int
	for _, ci := range m.defaults {
		if rv.FieldByIndex(m.cols[ci].index).IsZero() {
			left = append(left, ci)
		}
	}
	return left
}

// insertReturning runs the INSERT in b and reads the columns back into rv.
func (m *model) insertReturning(ctx context.Context, db *DB, b *strings.Builder, rv reflect.Value, cols []int, values []any) error {
	b.WriteString(" RETURNING ")
	for i, ci := range cols {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(m.cols[ci].quoted.in(db.dialect))
	}
	rows, err := db.query(ctx, b.String(), values)
	if err != nil {
		return err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return db.failed(err)
		}
		return errNoKey
	}
	walls, err := db.wallColumns(rows)
	if err != nil {
		return err
	}
	row := reflect.New(m.typ).Elem()
	dest := make([]any, len(cols))
	for i, ci := range cols {
		c := &m.cols[ci]
		f := row.FieldByIndex(c.index)
		if c.tag.json {
			dest[i] = &jsonDest{to: f}
			continue
		}
		null := &nullDest{to: f, text: db.dialect.kind == kindSQLite && isTimeDest(f.Type())}
		if walls != nil && walls[i] {
			null.wall = db.cfg.wall
		}
		dest[i] = null
	}
	if err := rows.Scan(dest...); err != nil {
		return scanErr(err)
	}
	for _, ci := range cols {
		index := m.cols[ci].index
		if db.dialect.d1 && changedNumber(row.FieldByIndex(index)) {
			return errRounded("of field " + m.typ.FieldByIndex(index).Name)
		}
	}
	if err := rows.Close(); err != nil {
		return db.failed(err)
	}
	for _, ci := range cols {
		field := rv.FieldByIndex(m.cols[ci].index)
		was := reflect.New(field.Type()).Elem()
		field.Set(row.FieldByIndex(m.cols[ci].index))
		db.filled.addKey(field, was)
	}
	return nil
}

// InsertAll writes rows in as few statements as the database allows, inside
// one transaction (a savepoint when db is already in one), and on D1 always in
// one statement. Columns follow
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
	at := db.stamp()
	user, hasUser, err := m.userOf(ctx)
	if err != nil {
		return err
	}
	for i := range rows {
		rv := reflect.ValueOf(&rows[i]).Elem()
		if err := stampInsert(m, rv, at, user, hasUser); err != nil {
			return err
		}
		m.newKey(rv)
		if err := m.checkKey(rv, true); err != nil {
			return fmt.Errorf("row %d: %w", i, err)
		}
	}
	return m.insertChunks(ctx, db, func(i int) reflect.Value { return reflect.ValueOf(&rows[i]).Elem() }, len(rows), "")
}

// insertChunks sends n rows and suffix in one INSERT, or in several in one
// transaction when the database cannot take them at once.
func (m *model) insertChunks(ctx context.Context, db *DB, row rowAt, n int, suffix string) error {
	first := m.together(db.dialect, row, 0, n)
	write := func(db *DB) error {
		send := db.run
		if n > first {
			send = db.send
		}
		for start, end := 0, first; start < n; {
			var b strings.Builder
			values := make([]any, 0, (end-start)*len(m.writes))
			m.insertRows(db.dialect, &b, row, start, end, &values)
			b.WriteString(suffix)
			if _, err := send(ctx, b.String(), values); err != nil {
				return err
			}
			if start = end; start < n {
				end += m.together(db.dialect, row, start, n)
			}
		}
		return nil
	}
	if n <= first {
		return write(db)
	}
	if db.dialect.d1 {
		var b strings.Builder
		text, err := m.insertJSON(&b, row, n)
		if err != nil {
			return err
		}
		b.WriteString(suffix)
		_, err = db.run(ctx, b.String(), []any{text})
		return err
	}
	return db.Tx(ctx, write)
}

// Update writes the listed columns of v to its row, found by primary key, and
// returns the number of rows changed. List columns by name, or pass orm.All;
// UpdatedAt is set to now and written as well, and UpdatedBy
// with WithUser. A zero key part is
// an error. On MySQL a row whose values did not change counts as 0. With a
// field tagged orm:"version" the row must still have v's version, or it is
// ErrStale, and so is a version of 0; it goes up by one in the row and in v,
// and back in v when Tx rolls back.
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
	user, hasUser, err := m.userOf(ctx)
	if err != nil {
		return 0, err
	}
	if hasUser && m.updatedBy >= 0 {
		if err := setUser(rv.FieldByIndex(m.cols[m.updatedBy].index), user); err != nil {
			return 0, err
		}
		if !slices.Contains(set, m.updatedBy) {
			set = append(set, m.updatedBy)
		}
	}
	if m.updated >= 0 {
		setTime(rv.FieldByIndex(m.cols[m.updated].index), db.stamp())
	}
	d := db.dialect
	var b strings.Builder
	b.Grow(m.sqlSize(d, len(set)+len(m.pk)))
	values := make([]any, 0, len(set)+len(m.pk))
	b.WriteString("UPDATE ")
	b.WriteString(m.quoted.in(d))
	b.WriteString(" SET ")
	for i, ci := range set {
		if i > 0 {
			b.WriteString(", ")
		}
		c := &m.cols[ci]
		v := rv.FieldByIndex(c.index).Interface()
		if c.altered {
			v = c.alter(v)
		}
		values = append(values, v)
		b.WriteString(c.quoted.in(d))
		b.WriteString(" = ")
		writePlaceholder(d, &b, len(values))
	}
	if m.version >= 0 {
		b.WriteString(", ")
		m.nextVersion(d, &b, "")
	}
	m.whereKey(d, &b, rv, &values)
	if err := m.whereVersion(d, &b, rv, &values); err != nil {
		return 0, err
	}
	n, err := m.changed(db.ofRow(m).run(ctx, b.String(), values))
	if err == nil && m.version >= 0 {
		field := rv.FieldByIndex(m.cols[m.version].index)
		was := intOf(field)
		bump(field)
		db.filled.add(field, was)
	}
	return n, err
}

// Expression is SQL that computes a value in UpdateWhere and InsertValues; see Expr.
type Expression struct {
	query string
	args  []any
}

// Expr is a value of UpdateWhere's and InsertValues's set that the database computes,
// such as orm.Expr("stock - ?", n) or orm.Expr("NOW()"). query is a constant (see
// Unsafe) with ? placeholders for args, which are parameters as everywhere.
// Anywhere else it is an error.
func Expr(query constSQL, args ...any) Expression {
	return Expression{query: string(query), args: args}
}

// check refuses what would reach past the value: a comment, which would hide
// the WHERE that follows, and a semicolon. Strings and quoted names may hold
// anything.
func (e Expression) check(d Dialect) error {
	q := e.query
	if strings.TrimSpace(q) == "" {
		return errors.New("empty")
	}
	pg, my := d.kind == kindPostgres, d.kind == kindMySQL
	for i := 0; i < len(q); {
		c := q[i]
		switch {
		case c == '\'':
			end, ok := skipString(q, i, d.kind)
			if !ok {
				return errors.New("unterminated string literal")
			}
			i = end
		case c == '"' || (c == '`' && !pg):
			end, ok := skipQuoted(q, i, c, c == '"' && my)
			if !ok {
				return errors.New("unterminated quoted identifier")
			}
			i = end
		case c == '$' && pg && (i == 0 || !isIdent(q[i-1])):
			if end, ok := skipDollarQuote(q, i); ok {
				i = end
				continue
			}
			i++
		case c == '-' && i+1 < len(q) && q[i+1] == '-', c == '/' && i+1 < len(q) && q[i+1] == '*', c == '#' && my:
			return errors.New("a comment would hide the rest of the statement")
		case c == '[' && d.kind == kindSQLite:
			end := strings.IndexByte(q[i:], ']')
			if end < 0 {
				return errors.New("unterminated quoted identifier")
			}
			i += end + 1
		case c == ';':
			return errors.New("a semicolon ends the statement")
		default:
			i++
		}
	}
	return nil
}

// Value refuses an Expression used elsewhere, where it would be sent as a value.
func (e Expression) Value() (driver.Value, error) {
	return nil, errors.New("orm: orm.Expr is only a value of the set of UpdateWhere and InsertValues")
}

// UpdateWhere sets columns of T's table on the rows matching where and
// returns the number changed. A column T does not have, a read-only one and the
// primary key are errors. Do not fill set with whatever names a request holds:
// they would be safe as SQL, but the client would choose which columns to
// change. Values are always parameters; orm.Expr computes one in SQL. where is a constant
// (see Unsafe), uses ? placeholders and cannot be empty. UpdatedAt is set to
// now unless set lists it, and UpdatedBy as in Update. A version goes up by one
// and cannot be set; add "version = ?" to where to check it.
func UpdateWhere[T any](ctx context.Context, db *DB, set map[string]any, where constSQL, args ...any) (int64, error) {
	m, err := modelIn[T](db)
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(string(where)) == "" {
		return 0, ErrNoCondition
	}
	if err := m.checkFilters(db.dialect, args); err != nil {
		return 0, err
	}
	if len(set) == 0 {
		return 0, errors.New("orm: UpdateWhere with nothing to set")
	}
	vals := make(map[int]any, len(set)+1)
	idx, err := m.mapValues(ctx, db, "UpdateWhere", set, false, make([]int, 0, len(set)+1), vals)
	if err != nil {
		return 0, err
	}
	d := db.dialect
	var b strings.Builder
	all := make([]any, 0, len(idx)+len(args))
	b.WriteString("UPDATE ")
	b.WriteString(m.quoted.in(d))
	b.WriteString(" SET ")
	for i, ci := range idx {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(m.cols[ci].quoted.in(d))
		if e, ok := vals[ci].(Expression); ok {
			b.WriteString(" = (")
			b.WriteString(e.query)
			b.WriteString(")")
			all = append(all, e.args...)
			continue
		}
		b.WriteString(" = ?")
		all = append(all, Array(vals[ci]))
	}
	if m.version >= 0 {
		b.WriteString(", ")
		m.nextVersion(d, &b, "")
	}
	b.WriteString(" WHERE ")
	b.WriteString(string(where))
	all = append(all, args...)
	res, err := db.Exec(ctx, constSQL(b.String()), all...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// mapValues checks the columns and values of set for who, puts them in vals with
// those that are set by themselves, and returns idx with the columns in the order of
// the struct. The caller makes idx and vals, so that they need not be on the heap.
func (m *model) mapValues(ctx context.Context, db *DB, who string, set map[string]any, inserting bool, idx []int, vals map[int]any) ([]int, error) {
	d := db.dialect
	for name, v := range set {
		ci, err := m.column(name)
		if err != nil {
			return nil, err
		}
		switch c := m.cols[ci]; {
		case c.pk && !inserting:
			return nil, fmt.Errorf("orm: %s cannot change primary key %s", who, c.name)
		case ci == m.version && inserting:
			return nil, fmt.Errorf("orm: %s is the version, which starts at 1 by itself", c.name)
		case ci == m.version:
			return nil, fmt.Errorf("orm: %s is the version, which goes up by itself", c.name)
		case c.readOnly:
			return nil, fmt.Errorf("orm: column %s is read-only", c.name)
		}
		if _, dup := vals[ci]; dup {
			return nil, fmt.Errorf("orm: column %s given twice", m.cols[ci].name)
		}
		e, isExpr := v.(Expression)
		if isExpr {
			if err := e.check(d); err != nil {
				return nil, fmt.Errorf("orm: orm.Expr for column %s: %w", m.cols[ci].name, err)
			}
		}
		idx = append(idx, ci)
		if m.cols[ci].tag.json && !isExpr {
			ft := m.typ.FieldByIndex(m.cols[ci].index).Type
			if v == nil && !slices.Contains(nullableKinds, ft.Kind()) || v != nil && !reflect.TypeOf(v).AssignableTo(ft) {
				return nil, fmt.Errorf("orm: column %s is JSON of %s; give %s that type, not %T", m.cols[ci].name, ft, who, v)
			}
			v = jsonArg{v}
		} else if !isExpr && m.cols[ci].tag.writesNull() && m.cols[ci].isNullZero(v) {
			v = nil
		}
		vals[ci] = v
	}
	for _, ci := range [...]int{m.created, m.updated} {
		if _, listed := vals[ci]; ci >= 0 && !listed && (inserting || ci == m.updated) {
			idx = append(idx, ci)
			vals[ci] = db.stamp()
		}
	}
	user, hasUser, err := m.userOf(ctx)
	if err != nil {
		return nil, err
	}
	for _, ci := range [...]int{m.createdBy, m.updatedBy} {
		if ci < 0 || !hasUser || !inserting && ci == m.createdBy {
			continue
		}
		if _, listed := vals[ci]; !listed {
			idx = append(idx, ci)
		}
		f := reflect.New(m.typ.FieldByIndex(m.cols[ci].index).Type).Elem()
		if err := setUser(f, user); err != nil {
			return nil, err
		}
		vals[ci] = m.cols[ci].arg(f)
	}
	slices.Sort(idx)
	return idx, nil
}

// InsertValues writes a new row of T's table with the columns in set, for a row
// that has a value the database computes, or whose other columns are the
// database's to fill. A column that is not in set gets its default, or NULL, and
// one that can have neither is the database's error. orm.Expr computes a value,
// such as orm.Expr("NOW()"). What may be in set is as for UpdateWhere, and the
// primary key too, except a zero one: leave out a key that the database numbers.
// A UUID key that is left out gets a new one, and any other is an error.
// CreatedAt and UpdatedAt are set to now unless set lists them, CreatedBy and
// UpdatedBy as in Insert, and a version to 1. The key is not read back; Insert
// does that. Do not fill set with whatever names a request holds: the client would
// choose which columns to write, the primary key among them.
func InsertValues[T any](ctx context.Context, db *DB, set map[string]any) error {
	m, err := modelIn[T](db)
	if err != nil {
		return err
	}
	if len(set) == 0 {
		return errors.New("orm: InsertValues with no values")
	}
	vals := make(map[int]any, len(set)+4)
	idx, err := m.mapValues(ctx, db, "InsertValues", set, true, make([]int, 0, len(set)+4), vals)
	if err != nil {
		return err
	}
	if m.version >= 0 {
		idx = append(idx, m.version)
		vals[m.version] = 1
	}
	for _, ci := range m.pk {
		c := &m.cols[ci]
		switch v, listed := vals[ci]; {
		case listed && (v == nil || reflect.ValueOf(v).IsZero()):
			return fmt.Errorf("orm: primary key %s of %s is empty", c.name, m.typ)
		case listed || ci == m.autoPK || c.readOnly || c.tag.def != "":
		case ci == m.uuidPK:
			f := reflect.New(m.typ.FieldByIndex(c.index).Type).Elem()
			setNewUUID(f)
			idx = append(idx, ci)
			vals[ci] = f.Interface()
		default:
			return fmt.Errorf("orm: InsertValues needs primary key %s of %s", c.name, m.typ)
		}
	}
	slices.Sort(idx)
	var b, row strings.Builder
	all := make([]any, 0, len(idx))
	b.WriteString("INSERT INTO ")
	b.WriteString(m.quoted.in(db.dialect))
	for i, ci := range idx {
		b.WriteString([...]string{", ", " ("}[btoi(i == 0)])
		b.WriteString(m.cols[ci].quoted.in(db.dialect))
		if i > 0 {
			row.WriteString(", ")
		}
		if e, ok := vals[ci].(Expression); ok {
			row.WriteString("(" + e.query + ")")
			all = append(all, e.args...)
			continue
		}
		row.WriteByte('?')
		all = append(all, Array(vals[ci]))
	}
	b.WriteString(") VALUES (" + row.String() + ")")
	_, err = db.Exec(ctx, constSQL(b.String()), all...)
	return err
}

// Delete removes v's row, found by primary key, and returns the number of
// rows removed. A zero key part is an error. With a field tagged orm:"version"
// the row must still have v's version, or it is ErrStale.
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
	b.Grow(m.sqlSize(db.dialect, len(m.pk)))
	values := make([]any, 0, len(m.pk))
	b.WriteString("DELETE FROM ")
	b.WriteString(m.quoted.in(db.dialect))
	m.whereKey(db.dialect, &b, rv, &values)
	if err := m.whereVersion(db.dialect, &b, rv, &values); err != nil {
		return 0, err
	}
	return m.changed(db.ofRow(m).run(ctx, b.String(), values))
}

// DeleteWhere removes the rows of T's table matching where and returns the
// number removed. where is a constant (see Unsafe), uses ? placeholders and
// cannot be empty.
func DeleteWhere[T any](ctx context.Context, db *DB, where constSQL, args ...any) (int64, error) {
	m, err := modelIn[T](db)
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(string(where)) == "" {
		return 0, ErrNoCondition
	}
	if err := m.checkFilters(db.dialect, args); err != nil {
		return 0, err
	}
	res, err := db.Exec(ctx, constSQL("DELETE FROM "+m.quoted.in(db.dialect)+" WHERE ")+where, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// WithUser returns a context that says who makes the changes run with it, for
// structs with fields named CreatedBy and UpdatedBy: Insert, InsertAll, InsertValues and
// Upsert write user to both, Update and UpdateWhere to UpdatedBy, whatever the
// struct or map holds, so a name sent in a request cannot pass for another.
// The fields may hold text, an integer or a UUID; a user they cannot hold is an
// error, and so is "". Set it once, where the request is authenticated, and
// give jobs a name of their own: a change made without WithUser leaves the
// fields to you.
func WithUser(ctx context.Context, user string) context.Context {
	return context.WithValue(ctx, userKey{}, user)
}

func (m *model) userOf(ctx context.Context) (user string, ok bool, err error) {
	if m.createdBy < 0 && m.updatedBy < 0 {
		return "", false, nil
	}
	user, ok = ctx.Value(userKey{}).(string)
	if ok && user == "" {
		return "", false, errors.New("orm: WithUser was given an empty user")
	}
	return user, ok, nil
}

func setUser(f reflect.Value, user string) error {
	v := f
	if f.Kind() == reflect.Pointer {
		v = reflect.New(f.Type().Elem()).Elem()
	}
	misfit := func() error {
		return fmt.Errorf("orm: the user of WithUser does not fit the %s in CreatedBy or UpdatedBy", v.Type())
	}
	switch v.Kind() {
	case reflect.String:
		v.SetString(user)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(user, 10, v.Type().Bits())
		if err != nil {
			return misfit()
		}
		v.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(user, 10, v.Type().Bits())
		if err != nil {
			return misfit()
		}
		v.SetUint(n)
	default:
		if !isUUID(v.Type()) {
			return fmt.Errorf("orm: WithUser cannot write the %s in CreatedBy or UpdatedBy; use text, an integer or a UUID", f.Type())
		}
		u, err := uuid.Parse(user)
		if err != nil {
			return misfit()
		}
		reflect.Copy(v, reflect.ValueOf(u))
	}
	if f.Kind() == reflect.Pointer {
		f.Set(v.Addr())
	}
	return nil
}

// newKey gives an unset UUID primary key a value.
func (m *model) newKey(rv reflect.Value) {
	if m.uuidPK >= 0 {
		if f := rv.FieldByIndex(m.cols[m.uuidPK].index); f.IsZero() {
			setNewUUID(f)
		}
	}
}

func stampInsert(m *model, rv reflect.Value, at time.Time, user string, hasUser bool) error {
	for _, ci := range []int{m.createdBy, m.updatedBy} {
		if ci >= 0 && hasUser {
			if err := setUser(rv.FieldByIndex(m.cols[ci].index), user); err != nil {
				return err
			}
		}
	}
	for _, ci := range []int{m.created, m.updated} {
		if ci < 0 {
			continue
		}
		if f := rv.FieldByIndex(m.cols[ci].index); f.IsZero() {
			setTime(f, at)
		}
	}
	if m.version >= 0 {
		if f := rv.FieldByIndex(m.cols[m.version].index); f.IsZero() {
			bump(f)
		}
	}
	return nil
}

// setTime fills a field of a type for which isTimeDest holds. A pointer is a new one:
// the old may be shared with a copy of the struct.
func setTime(f reflect.Value, at time.Time) {
	switch p := f.Addr().Interface().(type) {
	case *time.Time:
		*p = at
	case **time.Time:
		*p = new(at)
	case *sql.NullTime:
		*p = sql.NullTime{Time: at, Valid: true}
	case *sql.Null[time.Time]:
		*p = sql.Null[time.Time]{V: at, Valid: true}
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

func (m *model) updateColumns(columns []string) ([]int, error) {
	set := make([]int, 0, min(len(columns), len(m.cols))+1)
	for _, name := range columns {
		if name == All {
			for i, c := range m.cols {
				if !c.pk && !c.readOnly && i != m.created && i != m.createdBy && i != m.version && !slices.Contains(set, i) {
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
		case ci == m.version:
			return nil, fmt.Errorf("orm: %s is the version, which goes up by itself", c.name)
		case c.readOnly:
			return nil, fmt.Errorf("orm: column %s is read-only", c.name)
		case slices.Contains(set, ci):
			return nil, fmt.Errorf("orm: column %s listed twice", c.name)
		}
		set = append(set, ci)
	}
	if m.updated >= 0 && !slices.Contains(set, m.updated) {
		set = append(set, m.updated)
	}
	if len(set) == 0 {
		return nil, fmt.Errorf("orm: %s has no columns to update", m.typ)
	}
	return set, nil
}

func (m *model) insertHead(d Dialect, b *strings.Builder, rows int) {
	head := m.head.in(d)
	width := 1
	if d.kind == kindPostgres {
		width += len(strconv.Itoa(rows * len(m.writes)))
	}
	b.Grow(len(head) + rows*(len(m.writes)*(width+2)+2) + 32)
	b.WriteString(head)
}

func writeRow(d Dialect, b *strings.Builder, m *model, rv reflect.Value, values *[]any) {
	b.WriteByte('(')
	for i, ci := range m.writes {
		if i > 0 {
			b.WriteString(", ")
		}
		c := &m.cols[ci]
		f := rv.FieldByIndex(c.index)
		if (c.omitZero || ci == m.autoPK) && f.IsZero() {
			b.WriteString("DEFAULT")
			continue
		}
		v := f.Interface()
		if c.altered {
			v = c.alter(v)
		}
		*values = append(*values, v)
		writePlaceholder(d, b, len(*values))
	}
	b.WriteByte(')')
}

// sqlSize is room for an UPDATE or DELETE of n columns written as
// "col = $n": the table, each column at the widest name with its placeholder
// and separator, the version and the keywords.
func (m *model) sqlSize(d Dialect, n int) int {
	size := len(m.quoted.in(d)) + 32 + n*(m.widest+12)
	if m.version >= 0 {
		size += 3*m.widest + 24
	}
	return size
}

func (m *model) whereKey(d Dialect, b *strings.Builder, rv reflect.Value, values *[]any) {
	b.WriteString(" WHERE ")
	for i, ci := range m.pk {
		if i > 0 {
			b.WriteString(" AND ")
		}
		*values = append(*values, rv.FieldByIndex(m.cols[ci].index).Interface())
		b.WriteString(m.cols[ci].quoted.in(d))
		b.WriteString(" = ")
		writePlaceholder(d, b, len(*values))
	}
}

// nextVersion writes "version = version + 1"; table qualifies the old value
// where an upsert would find it ambiguous.
func (m *model) nextVersion(d Dialect, b *strings.Builder, table string) {
	col := m.cols[m.version].quoted.in(d)
	b.WriteString(col)
	b.WriteString(" = ")
	if table != "" {
		b.WriteString(table)
		b.WriteByte('.')
	}
	b.WriteString(col)
	b.WriteString(" + 1")
}

// whereVersion refuses a zero version: versions start at 1, so zero is one the
// client did not send, and must not match a row.
func (m *model) whereVersion(d Dialect, b *strings.Builder, rv reflect.Value, values *[]any) error {
	if m.version < 0 {
		return nil
	}
	c := &m.cols[m.version]
	f := rv.FieldByIndex(c.index)
	if f.IsZero() {
		return fmt.Errorf("%w: %s of %s is 0, which is not a version read from a row; they start at 1", ErrStale, c.name, m.typ)
	}
	*values = append(*values, f.Interface())
	b.WriteString(" AND ")
	b.WriteString(c.quoted.in(d))
	b.WriteString(" = ")
	writePlaceholder(d, b, len(*values))
	return nil
}

func (m *model) changed(res sql.Result, err error) (int64, error) {
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 && m.version >= 0 {
		return 0, ErrStale
	}
	return n, err
}

// filledFields are the versions that Update raised in the structs of a transaction
// and the keys that Insert and Upsert read back into them. Undone, they must go back: the
// database gives the same version, and SQLite the same key, to the next writer,
// whose row an Update with this struct would then change.
type filledFields struct {
	mu   sync.Mutex
	list []filledField
}

type filledField struct {
	field   reflect.Value
	was, is uint64
	key     *filledKey
}

// filledKey is for a key that is not an integer.
type filledKey struct{ was, is reflect.Value }

func intOf(f reflect.Value) uint64 {
	if f.CanInt() {
		return uint64(f.Int())
	}
	return f.Uint()
}

func (l *filledFields) add(f reflect.Value, was uint64) {
	if l != nil {
		l.mu.Lock()
		l.list = append(l.list, filledField{field: f, was: was, is: intOf(f)})
		l.mu.Unlock()
	}
}

func (l *filledFields) addKey(f, was reflect.Value) {
	if l == nil {
		return
	}
	if isInteger(f.Kind()) {
		l.add(f, intOf(was))
		return
	}
	is := reflect.New(f.Type()).Elem()
	is.Set(f)
	l.mu.Lock()
	l.list = append(l.list, filledField{field: f, key: &filledKey{was: was, is: is}})
	l.mu.Unlock()
}

func (l *filledFields) len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.list)
}

// undo puts back what was filled in after the first keep. A field that holds
// another value by now is left as it is.
func (l *filledFields) undo(keep int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, v := range slices.Backward(l.list[keep:]) {
		switch {
		case v.key != nil:
			if reflect.DeepEqual(v.field.Interface(), v.key.is.Interface()) {
				v.field.Set(v.key.was)
			}
		case intOf(v.field) != v.is:
		case v.field.CanInt():
			v.field.SetInt(int64(v.was))
		default:
			v.field.SetUint(v.was)
		}
	}
	l.list = l.list[:keep]
}

func bump(f reflect.Value) {
	if f.CanInt() {
		f.SetInt(f.Int() + 1)
		return
	}
	f.SetUint(f.Uint() + 1)
}

// stamp is the time for CreatedAt and UpdatedAt, on the clock that reads them back and
// cut to what the databases keep, so a stamped struct equals its row.
func (db *DB) stamp() time.Time {
	t := time.Now().Truncate(time.Microsecond)
	if db.cfg != nil && db.cfg.wall != nil {
		return t.In(db.cfg.wall)
	}
	return t
}

func writePlaceholder(d Dialect, b *strings.Builder, n int) {
	if d.kind != kindPostgres {
		b.WriteByte('?')
		return
	}
	var buf [20]byte
	b.WriteByte('$')
	b.Write(strconv.AppendInt(buf[:0], int64(n), 10))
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
