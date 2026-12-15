package orm

import (
	"context"
	"database/sql"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"
	"unicode"
)

var (
	plans       sync.Map
	scannerType = reflect.TypeFor[sql.Scanner]()
	timeType    = reflect.TypeFor[time.Time]()
)

type typePlan struct {
	typ    reflect.Type
	scalar bool
	ptr    bool
	fields map[string]fieldRef
}

type fieldRef struct {
	index     []int
	depth     int
	ambiguous bool
}

// Select runs a query and returns every row as a T: a struct (columns go to
// fields by `db` tag, then `gorm:"column:..."`, then the field name in
// snake_case), a pointer to one, or a single-column value such as int64,
// string or time.Time. A column that has no field is an error, not dropped.
// No rows is an empty slice, not an error. The query must be a constant, so
// text from a request does not compile; see Unsafe for queries made at run
// time.
func Select[T any](ctx context.Context, db *DB, query constSQL, args ...any) ([]T, error) {
	rows, err := db.Rows(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	s, err := newScanner[T](rows)
	if err != nil {
		return nil, err
	}
	out := make([]T, 0)
	for rows.Next() {
		out = append(out, *new(T))
		if err := s.scan(rows, &out[len(out)-1]); err != nil {
			return nil, err
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// Get runs a query and returns its first row as a T (see Select). No rows is
// sql.ErrNoRows.
func Get[T any](ctx context.Context, db *DB, query constSQL, args ...any) (T, error) {
	var out T
	rows, err := db.Rows(ctx, query, args...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	s, err := newScanner[T](rows)
	if err != nil {
		return out, err
	}
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return out, err
		}
		return out, sql.ErrNoRows
	}
	if err := s.scan(rows, &out); err != nil {
		return out, err
	}
	return out, rows.Close()
}

type scanner struct {
	plan  *typePlan
	index [][]int
	dest  []any
}

func newScanner[T any](rows *sql.Rows) (*scanner, error) {
	plan := planFor(reflect.TypeFor[T]())
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	s := &scanner{plan: plan, dest: make([]any, len(cols))}
	if plan.scalar {
		if len(cols) != 1 {
			return nil, fmt.Errorf("orm: %d columns cannot be read into %s; select one column or use a struct", len(cols), plan.typ)
		}
		return s, nil
	}
	s.index = make([][]int, len(cols))
	for i, col := range cols {
		ref, ok := plan.fields[strings.ToLower(col)]
		switch {
		case !ok:
			return nil, fmt.Errorf("orm: column %q has no field in %s; add one or a db:%q tag", col, plan.typ, col)
		case ref.ambiguous:
			return nil, fmt.Errorf("orm: column %q matches more than one field in %s", col, plan.typ)
		}
		s.index[i] = ref.index
	}
	return s, nil
}

func (s *scanner) scan(rows *sql.Rows, out any) error {
	v := reflect.ValueOf(out).Elem()
	if s.plan.ptr {
		elem := reflect.New(v.Type().Elem())
		v.Set(elem)
		v = elem.Elem()
	}
	if s.plan.scalar {
		s.dest[0] = v.Addr().Interface()
	} else {
		for i, index := range s.index {
			s.dest[i] = v.FieldByIndex(index).Addr().Interface()
		}
	}
	return rows.Scan(s.dest...)
}

func planFor(t reflect.Type) *typePlan {
	if p, ok := plans.Load(t); ok {
		return p.(*typePlan)
	}
	p := &typePlan{typ: t}
	base := t
	if t.Kind() == reflect.Pointer && t.Elem().Kind() == reflect.Struct {
		p.ptr = true
		base = t.Elem()
	}
	if base.Kind() != reflect.Struct || base == timeType || reflect.PointerTo(base).Implements(scannerType) {
		p.scalar = true
	} else {
		p.fields = make(map[string]fieldRef)
		collectFields(base, nil, p.fields)
	}
	actual, _ := plans.LoadOrStore(t, p)
	return actual.(*typePlan)
}

func collectFields(t reflect.Type, prefix []int, fields map[string]fieldRef) {
	for i := range t.NumField() {
		f := t.Field(i)
		index := append(append([]int(nil), prefix...), i)
		tag, hasTag := f.Tag.Lookup("db")
		if tag == "-" {
			continue
		}
		if f.Anonymous && !hasTag {
			ft := f.Type
			if ft.Kind() == reflect.Struct && ft != timeType && !reflect.PointerTo(ft).Implements(scannerType) {
				collectFields(ft, index, fields)
				continue
			}
		}
		if !f.IsExported() {
			continue
		}
		name := columnName(f, tag)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		ref := fieldRef{index: index, depth: len(index)}
		if old, ok := fields[key]; ok {
			switch {
			case old.depth < ref.depth:
				continue
			case old.depth == ref.depth:
				old.ambiguous = true
				fields[key] = old
				continue
			}
		}
		fields[key] = ref
	}
}

func columnName(f reflect.StructField, dbTag string) string {
	if name, _, _ := strings.Cut(dbTag, ","); name != "" {
		return name
	}
	name := snakeCase(f.Name)
	for part := range strings.SplitSeq(f.Tag.Get("gorm"), ";") {
		part = strings.TrimSpace(part)
		if part == "-" || part == "-:all" {
			return ""
		}
		if k, v, ok := strings.Cut(part, ":"); ok && strings.EqualFold(strings.TrimSpace(k), "column") {
			name = strings.TrimSpace(v)
		}
	}
	return name
}

// snakeCase names a field as GORM does by default: UserID -> user_id,
// HTTPCode -> http_code, CreatedAt -> created_at.
func snakeCase(s string) string {
	r := []rune(s)
	var b strings.Builder
	b.Grow(len(s) + 4)
	for i, c := range r {
		if unicode.IsUpper(c) {
			if i > 0 {
				prev := r[i-1]
				nextLower := i+1 < len(r) && unicode.IsLower(r[i+1])
				if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextLower) {
					b.WriteByte('_')
				}
			}
			b.WriteRune(unicode.ToLower(c))
			continue
		}
		b.WriteRune(c)
	}
	return b.String()
}
