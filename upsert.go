package orm

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"
)

// Conflict says what Upsert does when a row already exists: which unique key
// decides that (OnConflict, OnConflictIndex) and what happens then (DoUpdate,
// DoUpdateAll, DoNothing). Both halves are required; nothing is guessed.
type Conflict struct {
	cols    []string
	index   string
	update  []string
	all     bool
	nothing bool
	actions int
}

// OnConflict names the columns of the unique key that decides whether a row
// exists: exactly the primary key or a unique index declared in the struct.
// No columns means the primary key.
func OnConflict(columns ...string) *Conflict {
	return &Conflict{cols: columns}
}

// OnConflictIndex names a unique index declared in the struct, by tag group
// or in Indexes(), for indexes on LOWER/UPPER or partial ones.
func OnConflictIndex(name string) *Conflict {
	return &Conflict{index: name}
}

// DoUpdate writes these columns of the new row over the existing one.
// UpdatedAt is written as well, and UpdatedBy with WithUser. It returns a new
// Conflict; c is unchanged.
func (c *Conflict) DoUpdate(columns ...string) *Conflict {
	n := *c
	n.update = append([]string(nil), columns...)
	n.actions++
	return &n
}

// DoUpdateAll writes every column of the new row over the existing one,
// except the key, the conflict columns, CreatedAt, CreatedBy and read-only
// columns. A version goes up by one; an upsert does not check it.
func (c *Conflict) DoUpdateAll() *Conflict {
	n := *c
	n.all = true
	n.actions++
	return &n
}

// DoNothing keeps the existing row.
func (c *Conflict) DoNothing() *Conflict {
	n := *c
	n.nothing = true
	n.actions++
	return &n
}

// Upsert inserts v, or when its key already exists, does what c says.
// Columns follow Insert's rules. The conflict key must be exactly the primary
// key or a unique index declared in the struct (tag orm:"unique" or
// orm:"unique=group", GORM's unique / uniqueIndex, or Indexes()); anything
// else is an error before SQL is sent, with the keys that exist. On MySQL and
// MariaDB, where any unique key can trigger the update, a struct with more
// than one unique key that rows could collide on is an error too. Keys the
// database gives are not read back.
func Upsert[T any](ctx context.Context, db *DB, v *T, c *Conflict) error {
	if v == nil {
		return errors.New("orm: Upsert of a nil pointer")
	}
	return upsert[T](ctx, db, []reflect.Value{reflect.ValueOf(v).Elem()}, c)
}

// UpsertAll is Upsert for many rows, split and run in one transaction as
// InsertAll does. Two rows with the same conflict key are an error.
func UpsertAll[T any](ctx context.Context, db *DB, rows []T, c *Conflict) error {
	rvs := make([]reflect.Value, len(rows))
	for i := range rows {
		rvs[i] = reflect.ValueOf(&rows[i]).Elem()
	}
	return upsert[T](ctx, db, rvs, c)
}

func upsert[T any](ctx context.Context, db *DB, rows []reflect.Value, c *Conflict) error {
	m, err := modelOf(reflect.TypeFor[T]())
	if err != nil {
		return err
	}
	if c == nil {
		return errors.New("orm: Upsert needs orm.OnConflict(...) with DoUpdate, DoUpdateAll or DoNothing")
	}
	if len(rows) == 0 {
		return nil
	}
	at := now()
	user, hasUser, err := m.userOf(ctx)
	if err != nil {
		return err
	}
	for i, rv := range rows {
		if err := stampInsert(m, rv, at, user, hasUser); err != nil {
			return err
		}
		if err := m.checkKey(rv, true); err != nil {
			return fmt.Errorf("row %d: %w", i, err)
		}
	}
	target, err := m.conflictTarget(db.dialect, c, rows)
	if err != nil {
		return err
	}
	set, err := m.conflictSet(c, target)
	if err != nil {
		return err
	}
	if hasUser && m.updatedBy >= 0 && len(set) > 0 && !slices.Contains(set, m.updatedBy) {
		set = append(set, m.updatedBy)
	}
	suffix := m.conflictSQL(db.dialect, target, set)
	perStatement := max(1, maxParams/max(1, len(m.writes)))
	write := func(db *DB) error {
		send := db.run
		if len(rows) > perStatement {
			send = db.send
		}
		for start := 0; start < len(rows); start += perStatement {
			chunk := rows[start:min(start+perStatement, len(rows))]
			var b strings.Builder
			values := make([]any, 0, len(chunk)*len(m.writes))
			m.insertHead(db.dialect, &b, len(chunk))
			for i, rv := range chunk {
				if i > 0 {
					b.WriteString(", ")
				}
				writeRow(db.dialect, &b, m, rv, &values)
			}
			b.WriteString(suffix)
			if _, err := send(ctx, b.String(), values); err != nil {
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

func (m *model) conflictTarget(d Dialect, c *Conflict, rows []reflect.Value) (*uniqueKey, error) {
	if c.actions != 1 || (!c.all && !c.nothing && len(c.update) == 0) {
		return nil, errors.New("orm: say once what happens on conflict: DoUpdate(columns...), DoUpdateAll() or DoNothing()")
	}
	var target *uniqueKey
	switch {
	case c.index != "":
		for i := range m.uniques {
			if strings.EqualFold(m.uniques[i].name, c.index) {
				target = &m.uniques[i]
			}
		}
		if target == nil {
			return nil, fmt.Errorf("orm: %s declares no unique index %s; it has: %s", m.typ, c.index, m.uniqueList())
		}
	case len(c.cols) == 0:
		target = &m.uniques[0]
	default:
		want := map[int]bool{}
		for _, name := range c.cols {
			ci, err := m.column(name)
			if err != nil {
				return nil, err
			}
			want[ci] = true
		}
		for i := range m.uniques {
			u := &m.uniques[i]
			if u.where != "" || u.opaque || len(u.parts) != len(want) || len(want) != len(c.cols) {
				continue
			}
			match := true
			for _, p := range u.parts {
				if p.fn != "" || !want[p.col] {
					match = false
				}
			}
			if match {
				target = u
				break
			}
		}
		if target == nil {
			return nil, fmt.Errorf("orm: no primary key or unique index of %s is exactly (%s); it has: %s",
				m.typ, strings.Join(c.cols, ", "), m.uniqueList())
		}
	}
	if target.opaque {
		return nil, fmt.Errorf("orm: index %s of %s has an expression or condition in its gorm tag; declare it with Indexes() to use it in Upsert", target.name, m.typ)
	}
	if target.where != "" && d.kind == kindMySQL {
		return nil, fmt.Errorf("orm: %s has a condition, and %s has no partial indexes", target.name, d)
	}
	newKeys := m.autoPK >= 0
	for _, rv := range rows {
		if m.autoPK >= 0 && !rv.FieldByIndex(m.cols[m.autoPK].index).IsZero() {
			newKeys = false
		}
	}
	if target.pk && m.autoPK >= 0 && newKeys {
		return nil, fmt.Errorf("orm: the conflict key is the primary key %s, which the database numbers for these rows, so every row would be inserted", m.cols[m.autoPK].name)
	}
	if d.kind == kindMySQL {
		for i := range m.uniques {
			u := &m.uniques[i]
			if u == target || (u.pk && newKeys) {
				continue
			}
			return nil, fmt.Errorf("orm: on %s any unique key starts the update, and %s has %s besides %s; rows could update the wrong row",
				d, m.typ, m.describe(*u), m.describe(*target))
		}
	}
	seen := make(map[string]int, len(rows))
rows:
	for i, rv := range rows {
		var key strings.Builder
		for _, p := range target.parts {
			v, null := keyValue(rv.FieldByIndex(m.cols[p.col].index))
			if null {
				continue rows
			}
			if at, ok := v.(time.Time); ok {
				v = at.UTC().Truncate(time.Microsecond).String()
			}
			s := fmt.Sprintf("%T %#v", v, v)
			switch p.fn {
			case "lower":
				s = strings.ToLower(s)
			case "upper":
				s = strings.ToUpper(s)
			}
			key.WriteString(s)
			key.WriteByte(0)
		}
		if j, dup := seen[key.String()]; dup {
			return nil, fmt.Errorf("orm: rows %d and %d have the same %s", j, i, m.describe(*target))
		}
		seen[key.String()] = i
	}
	return target, nil
}

func keyValue(f reflect.Value) (any, bool) {
	for f.Kind() == reflect.Pointer {
		if f.IsNil() {
			return nil, true
		}
		if f.Type().Implements(valuerType) {
			break
		}
		f = f.Elem()
	}
	v := f.Interface()
	if valuer, ok := v.(driver.Valuer); ok {
		dv, err := valuer.Value()
		if err != nil || dv == nil {
			return nil, err == nil
		}
		return dv, false
	}
	return v, false
}

func (m *model) uniqueList() string {
	list := make([]string, 0, len(m.uniques))
	for _, u := range m.uniques {
		list = append(list, m.describe(u))
	}
	return strings.Join(list, "; ")
}

func (m *model) conflictSet(c *Conflict, target *uniqueKey) ([]int, error) {
	if c.nothing {
		return nil, nil
	}
	inTarget := map[int]bool{}
	for _, p := range target.parts {
		inTarget[p.col] = true
	}
	var set []int
	seen := map[int]bool{}
	if c.all {
		for i, col := range m.cols {
			if !col.pk && !col.readOnly && !inTarget[i] && i != m.created && i != m.createdBy && i != m.version {
				seen[i] = true
				set = append(set, i)
			}
		}
	}
	for _, name := range c.update {
		ci, err := m.column(name)
		if err != nil {
			return nil, err
		}
		switch col := m.cols[ci]; {
		case col.pk:
			return nil, fmt.Errorf("orm: Upsert cannot change primary key %s", col.name)
		case ci == m.version:
			return nil, fmt.Errorf("orm: %s is the version, which goes up by itself", col.name)
		case col.readOnly:
			return nil, fmt.Errorf("orm: column %s is read-only", col.name)
		case seen[ci]:
			return nil, fmt.Errorf("orm: column %s listed twice", col.name)
		}
		seen[ci] = true
		set = append(set, ci)
	}
	if m.updated >= 0 && !seen[m.updated] {
		set = append(set, m.updated)
	}
	if len(set) == 0 {
		return nil, fmt.Errorf("orm: %s has no columns to update on conflict; use DoNothing", m.typ)
	}
	return set, nil
}

func (m *model) conflictSQL(d Dialect, target *uniqueKey, set []int) string {
	var b strings.Builder
	if d.kind == kindPostgres {
		b.WriteString(" ON CONFLICT (")
		for i, p := range target.parts {
			if i > 0 {
				b.WriteString(", ")
			}
			col := m.cols[p.col].quoted.in(d)
			if p.fn != "" {
				col = "(" + p.fn + "(" + col + "))"
			}
			b.WriteString(col)
		}
		b.WriteByte(')')
		if target.where != "" {
			b.WriteString(" WHERE ")
			b.WriteString(target.where)
		}
		if len(set) == 0 {
			b.WriteString(" DO NOTHING")
			return b.String()
		}
		b.WriteString(" DO UPDATE SET ")
		for i, ci := range set {
			if i > 0 {
				b.WriteString(", ")
			}
			col := m.cols[ci].quoted.in(d)
			b.WriteString(col + " = EXCLUDED." + col)
		}
		if m.version >= 0 {
			b.WriteString(", ")
			m.nextVersion(d, &b, m.quoted.in(d))
		}
		return b.String()
	}
	if !d.maria && len(set) > 0 {
		b.WriteString(" AS goichi_new")
	}
	b.WriteString(" ON DUPLICATE KEY UPDATE ")
	if len(set) == 0 {
		col := m.cols[target.parts[0].col].quoted.in(d)
		b.WriteString(col + " = " + col)
		return b.String()
	}
	for i, ci := range set {
		if i > 0 {
			b.WriteString(", ")
		}
		col := m.cols[ci].quoted.in(d)
		if d.maria {
			b.WriteString(col + " = VALUES(" + col + ")")
		} else {
			b.WriteString(col + " = goichi_new." + col)
		}
	}
	if m.version >= 0 {
		b.WriteString(", ")
		m.nextVersion(d, &b, m.quoted.in(d))
	}
	return b.String()
}
