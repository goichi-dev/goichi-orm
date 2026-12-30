package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
)

var (
	plans       sync.Map
	scannerType = reflect.TypeFor[sql.Scanner]()
	timeType    = reflect.TypeFor[time.Time]()
	byteType    = reflect.TypeFor[byte]()
	rawType     = reflect.TypeFor[sql.RawBytes]()
	mapType     = reflect.TypeFor[map[string]any]()
	binaryTypes = []string{"BYTEA", "BLOB", "TINYBLOB", "MEDIUMBLOB", "LONGBLOB", "BINARY", "VARBINARY", "BIT", "GEOMETRY", "VECTOR"}
	errRaw      = errors.New("sql.RawBytes is overwritten by the next row; use []byte")
	nullTexts   = []string{"converting NULL to ", "driver.Value type <nil> into type ", "convert <nil> (<nil>) into type ", "cannot scan NULL into "}
)

type typePlan struct {
	typ    reflect.Type
	scalar bool
	ptr    bool
	isMap  bool
	fields map[string]fieldRef
	err    error
}

type fieldRef struct {
	index     []int
	depth     int
	ambiguous bool
	json      bool
	nullZero  bool
	allNull   bool
}

// Select runs a query and returns every row as a T: a struct (columns go to
// fields by the name in their `orm` or `db` tag, or else the field name in
// snake_case), a pointer to one, a single-column value such as int64,
// string or time.Time, or a pointer to that, which is nil for NULL, or a
// map[string]any keyed by column name. A column that
// has no field is an error, not dropped, and so is one returned twice, as SELECT *
// of a JOIN does with id.
//
// In a map[string]any, NULL is nil and text is a string, also where the driver
// returns bytes, as MySQL's does; only binary columns (BYTEA, BLOB, BINARY) stay
// []byte. Numbers are what the driver returns: int64, float64 (float32 for a
// MySQL FLOAT), and DECIMAL / NUMERIC, or a BIGINT UNSIGNED above the int64
// range, as a string, so no digit is lost.
// No rows is an empty slice, not an error. The query must be a constant, so
// text from a request does not compile; see Unsafe for queries made at run
// time.
func Select[T any](ctx context.Context, db *DB, query constSQL, args ...any) ([]T, error) {
	rows, err := db.Rows(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	s, err := newScanner[T](db, rows)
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
		return nil, db.failed(err)
	}
	return out, nil
}

// Get runs a query that finds one row and returns it as a T (see Select). No
// rows is ErrNoRows, and more than one is ErrManyRows.
func Get[T any](ctx context.Context, db *DB, query constSQL, args ...any) (T, error) {
	rows, err := db.Rows(ctx, query, args...)
	if err != nil {
		return *new(T), err
	}
	return one[T](db, rows)
}

type scanner struct {
	plan  *typePlan
	index [][]int
	dest  []any
	more  *scanMore
}

type scanMore struct {
	json   []jsonDest
	times  []timeDest
	nulls  []nullDest
	walls  []wallDest
	clock  *time.Location
	onWall []bool
	exact  bool
	cols   []string
	vals   []any
	binary []bool
}

func newScanner[T any](db *DB, rows *sql.Rows) (*scanner, error) {
	d := db.dialect
	plan := planFor(reflect.TypeFor[T]())
	if plan.err != nil {
		return nil, plan.err
	}
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	s := &scanner{plan: plan, dest: make([]any, len(cols))}
	if d.d1 {
		s.more = &scanMore{exact: true}
	}
	onWall, err := db.wallColumns(rows)
	if err != nil {
		return nil, err
	}
	if plan.isMap {
		if err := s.forMap(rows, cols); err != nil {
			return nil, err
		}
		if onWall != nil {
			s.more.onWall, s.more.clock = onWall, db.cfg.wall
		}
		return s, nil
	}
	if onWall != nil {
		if s.more == nil {
			s.more = &scanMore{}
		}
		s.more.walls = make([]wallDest, len(cols))
		for i, on := range onWall {
			if on {
				s.more.walls[i].loc = db.cfg.wall
			}
		}
	}
	if plan.scalar {
		if len(cols) != 1 {
			return nil, fmt.Errorf("orm: %d columns cannot be read into %s; select one column or use a struct", len(cols), plan.typ)
		}
		if d.kind == kindSQLite && isTimeDest(plan.typ) {
			s.more = &scanMore{times: make([]timeDest, 1)}
			s.more.times[0].text = true
		}
		return s, nil
	}
	s.index = make([][]int, len(cols))
	for i, col := range cols {
		ref, ok := plan.fields[strings.ToLower(col)]
		switch {
		case !ok:
			return nil, fmt.Errorf("orm: column %q has no field in %s; add one, or name one with orm:%q", col, plan.typ, col)
		case ref.ambiguous:
			return nil, fmt.Errorf("orm: column %q matches more than one field in %s", col, plan.typ)
		}
		for j := range i {
			if len(s.index[j]) == len(ref.index) && &s.index[j][0] == &ref.index[0] {
				return nil, fmt.Errorf("orm: the query returns column %q twice, and %s has one field for it; list the columns, or name one with AS", col, plan.typ)
			}
		}
		s.index[i] = ref.index
		if ref.json {
			if s.more == nil {
				s.more = &scanMore{}
			}
			if s.more.json == nil {
				s.more.json = make([]jsonDest, len(cols))
			}
			s.more.json[i].json = true
		} else if ref.nullZero {
			if s.more == nil {
				s.more = &scanMore{}
			}
			if s.more.nulls == nil {
				s.more.nulls = make([]nullDest, len(cols))
			}
			s.more.nulls[i].null = true
			s.more.nulls[i].text = d.kind == kindSQLite && isTimeDest(plan.fieldType(ref.index))
			if onWall != nil && onWall[i] {
				s.more.nulls[i].wall = db.cfg.wall
			}
		} else if d.kind == kindSQLite && isTimeDest(plan.fieldType(ref.index)) {
			if s.more == nil {
				s.more = &scanMore{}
			}
			if s.more.times == nil {
				s.more.times = make([]timeDest, len(cols))
			}
			s.more.times[i].text = true
		}
	}
	return s, nil
}

func (s *scanner) forMap(rows *sql.Rows, cols []string) error {
	for i, col := range cols {
		if col == "" {
			return fmt.Errorf("orm: column %d of the query has no name, and a map needs one; name it with AS", i+1)
		}
		if slices.Contains(cols[:i], col) {
			return fmt.Errorf("orm: the query returns column %q twice, and a map has one key for it; list the columns, or name one with AS", col)
		}
	}
	types, err := rows.ColumnTypes()
	if err != nil {
		return err
	}
	m := &scanMore{cols: cols, vals: make([]any, len(cols)), binary: make([]bool, len(cols)), exact: s.more != nil}
	s.more = m
	for i, ct := range types {
		m.binary[i] = slices.Contains(binaryTypes, strings.ToUpper(ct.DatabaseTypeName()))
		s.dest[i] = &m.vals[i]
	}
	return nil
}

func (s *scanner) scanMap(rows *sql.Rows, out *map[string]any) error {
	sm := s.more
	clear(sm.vals)
	if err := rows.Scan(s.dest...); err != nil {
		return err
	}
	if sm.exact {
		for i := range sm.vals {
			if changedNumber(reflect.ValueOf(sm.vals[i])) {
				return errRounded(sm.cols[i])
			}
		}
	}
	m := make(map[string]any, len(sm.cols))
	for i, col := range sm.cols {
		v := sm.vals[i]
		if b, ok := v.([]byte); ok && !sm.binary[i] {
			v = string(b)
		}
		if sm.onWall != nil && sm.onWall[i] {
			v = onClock(v, sm.clock)
		}
		m[col] = v
	}
	*out = m
	return nil
}

func (s *scanner) scan(rows *sql.Rows, out any) error {
	if s.plan.isMap {
		return s.scanMap(rows, out.(*map[string]any))
	}
	v := reflect.ValueOf(out).Elem()
	if s.plan.ptr {
		elem := reflect.New(v.Type().Elem())
		v.Set(elem)
		v = elem.Elem()
	}
	if s.plan.scalar {
		s.dest[0] = s.to(0, v)
	} else if s.more == nil {
		for i, index := range s.index {
			s.dest[i] = v.FieldByIndex(index).Addr().Interface()
		}
	} else {
		for i, index := range s.index {
			if s.more.json != nil && s.more.json[i].json {
				s.more.json[i].to = v.FieldByIndex(index)
				s.dest[i] = &s.more.json[i]
				continue
			}
			if s.more.nulls != nil && s.more.nulls[i].null {
				s.more.nulls[i].to = v.FieldByIndex(index)
				s.dest[i] = &s.more.nulls[i]
				continue
			}
			s.dest[i] = s.to(i, v.FieldByIndex(index))
		}
	}
	if err := rows.Scan(s.dest...); err != nil {
		return scanErr(err)
	} else if s.more == nil || !s.more.exact {
		return nil
	}
	if s.plan.scalar {
		if changedNumber(v) {
			return errRounded("of the query")
		}
		return nil
	}
	for _, index := range s.index {
		if f := v.FieldByIndex(index); changedNumber(f) {
			return errRounded("of field " + v.Type().FieldByIndex(index).Name)
		}
	}
	return nil
}

// scanErr adds what to do about it to the error for a NULL, which database/sql and
// pgx word in four ways, and to the one for a time that comes as text.
func scanErr(err error) error {
	text := err.Error()
	if slices.ContainsFunc(nullTexts, func(s string) bool { return strings.Contains(text, s) }) {
		return fmt.Errorf("orm: %w; a column can be NULL here, as that of a LEFT JOIN or the SUM of no rows: read it into a pointer, tag the field orm:\"nullable\" or orm:\"nullzero\" to read it as the zero value, or write COALESCE", err)
	}
	if strings.Contains(text, "type []uint8 into type *time.Time") {
		return fmt.Errorf("orm: %w; MySQL and MariaDB give times as text without parseTime=true in the DSN, and MariaDB also out of an expression with a value in it, such as COALESCE(at, ?): write CAST(... AS DATETIME(6))", err)
	}
	return err
}

func (s *scanner) to(i int, f reflect.Value) any {
	if s.more != nil && s.more.times != nil && s.more.times[i].text {
		s.more.times[i].to = f
		return &s.more.times[i]
	}
	if s.more != nil && s.more.walls != nil && s.more.walls[i].loc != nil {
		s.more.walls[i].to = f
		return &s.more.walls[i]
	}
	return f.Addr().Interface()
}

func (p *typePlan) fieldType(index []int) reflect.Type {
	t := p.typ
	if p.ptr {
		t = t.Elem()
	}
	return t.FieldByIndex(index).Type
}

func planFor(t reflect.Type) *typePlan {
	if p, ok := plans.Load(t); ok {
		return p.(*typePlan)
	}
	p := &typePlan{typ: t, isMap: t == mapType}
	base := t
	if isRaw(t) {
		p.err = errRaw
	}
	if t.Kind() == reflect.Pointer && t.Elem().Kind() == reflect.Struct {
		p.ptr = true
		base = t.Elem()
	}
	if base.Kind() != reflect.Struct || base == timeType || reflect.PointerTo(base).Implements(scannerType) {
		p.scalar, p.ptr = true, false
	} else {
		p.fields = make(map[string]fieldRef)
		keyed := false
		p.err = collectFields(base, nil, p.fields, false, &keyed)
		if id, ok := p.fields["id"]; ok && id.allNull && !keyed {
			id.nullZero = false
			p.fields["id"] = id
		}
	}
	actual, _ := plans.LoadOrStore(t, p)
	return actual.(*typePlan)
}

func collectFields(t reflect.Type, prefix []int, fields map[string]fieldRef, all bool, keyed *bool) error {
	own, err := allNullable(t)
	if err != nil {
		return err
	}
	all = all || own
	for i := range t.NumField() {
		f := t.Field(i)
		if f.Name == "_" {
			continue
		}
		index := append(append([]int(nil), prefix...), i)
		tag, err := readTag(f)
		if tag.skip {
			continue
		}
		if err != nil && (f.IsExported() || f.Anonymous) {
			return fmt.Errorf("orm: %s.%s: %w", t, f.Name, err)
		}
		if f.Anonymous && !tag.tagged {
			ft := f.Type
			if ft.Kind() == reflect.Struct && ft != timeType && !reflect.PointerTo(ft).Implements(scannerType) {
				if err := collectFields(ft, index, fields, all, keyed); err != nil {
					return err
				}
				continue
			}
		}
		if !f.IsExported() {
			if _, ok := f.Tag.Lookup("orm"); ok {
				return fmt.Errorf("orm: %s.%s: %w", t, f.Name, errHidden)
			}
			continue
		}
		if isRaw(f.Type) {
			return fmt.Errorf("orm: %s.%s: %w", t, f.Name, errRaw)
		}
		tag.inherit(all, f.Type)
		*keyed = *keyed || tag.pk
		key := strings.ToLower(tag.name)
		ref := fieldRef{index: index, depth: len(index), json: tag.json, nullZero: tag.nullZero, allNull: tag.allNull}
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
	return nil
}

// isRaw finds sql.RawBytes, memory of the driver that the next row or query writes over.
func isRaw(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t == rawType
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
