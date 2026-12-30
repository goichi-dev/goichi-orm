package orm

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const maxCursor = 4096

// ErrCursor is a cursor that Pages.Next did not make for this sort order: cut,
// changed, or kept from before the client sorted by something else. It is the
// client's mistake: 400, or start again at the first page.
var ErrCursor = errors.New("orm: not a cursor for this list")

// Pages reads a list one page at a time by where the last page ended and not
// by how many rows to skip. It comes from CursorPage.
type Pages[T any] struct {
	order  Order
	fields []pageField
	values []any
	err    error
}

type pageField struct {
	index    []int
	typ      reflect.Type
	nullable bool
	enum     bool
}

// CursorPage reads a list page by page without OFFSET: page 1000 costs what page 1
// does, and rows written meanwhile neither repeat a row nor hide one. T is the
// struct the rows are read into, sort the order, and cursor what Next returned
// for the page before, "" for the first page:
//
//	p := orm.CursorPage[Patient](orm.Sort(sort, "name", "created_at"), cursor)
//	rows, err := orm.Select[Patient](ctx, db,
//		"SELECT * FROM patients WHERE hosp = ? AND ? ORDER BY ? LIMIT ?",
//		hosp, p.After(), p.Order(), 20)
//	next, err := p.Next(rows, 20)
//
// Rows that sort alike are told apart by key, columns that together are unique;
// without it, by the primary key of T. A cursor is readable text holding the
// sort values of the last row. It is not a permission: what a client may see is
// for the rest of the WHERE to say.
func CursorPage[T any](sort Order, cursor string, key ...constSQL) Pages[T] {
	p := Pages[T]{}
	p.order, p.fields, p.err = pageOrder(reflect.TypeFor[T](), sort, key)
	if p.err == nil && cursor != "" {
		p.values, p.err = readCursor(cursor, p.order, p.fields)
	}
	return p
}

func pageOrder(t reflect.Type, sort Order, key []constSQL) (Order, []pageField, error) {
	if sort.err != nil {
		return Order{}, nil, sort.err
	}
	if len(sort.terms) == 0 {
		return Order{}, nil, errors.New("orm: an Order comes from orm.Sort")
	}
	if t.Kind() != reflect.Struct {
		return Order{}, nil, fmt.Errorf("orm: CursorPage reads rows into a struct, not %s", t)
	}
	names := make([]string, len(key))
	for i, k := range key {
		names[i] = string(k)
	}
	if len(key) == 0 {
		m, err := modelOf(t)
		if err != nil {
			return Order{}, nil, fmt.Errorf("orm: CursorPage needs the columns that make a row of %s unique: %w", t, err)
		}
		for _, ci := range m.pk {
			names = append(names, m.cols[ci].name)
		}
	}
	o := Order{terms: slices.Clone(sort.terms), allowed: sort.allowed}
	desc := o.terms[len(o.terms)-1].desc
	for _, n := range names {
		if !slices.ContainsFunc(o.terms, func(t term) bool { return t.column == n }) {
			o.terms = append(o.terms, term{column: n, desc: desc})
		}
	}
	o.terms[0].pages = true
	plan := planFor(t)
	if plan.err != nil {
		return Order{}, nil, plan.err
	}
	fields := make([]pageField, len(o.terms))
	for i, tm := range o.terms {
		name := tm.column[strings.LastIndexByte(tm.column, '.')+1:]
		ref, ok := plan.fields[strings.ToLower(name)]
		if !ok || ref.ambiguous {
			return Order{}, nil, fmt.Errorf("orm: CursorPage needs one field in %s for column %s, to read where a page ended", t, tm.column)
		}
		f := t.FieldByIndex(ref.index)
		pf := pageField{index: ref.index, typ: valueType(f.Type)}
		pf.nullable = pf.typ != f.Type
		if ref.nullZero {
			return Order{}, nil, fmt.Errorf("orm: CursorPage cannot continue after column %s, whose field is tagged nullzero or nullable: NULL and the zero value look the same there; use a pointer, or notnull if it is never NULL", tm.column)
		}
		if tag, err := readTag(f); err == nil {
			pf.enum = tag.enum != nil || strings.HasPrefix(strings.ToLower(tag.typ), "enum")
		}
		if ref.json || !sortable(pf.typ) {
			return Order{}, nil, fmt.Errorf("orm: CursorPage cannot continue after column %s, a %s; sort by text, integers, bool, times or a UUID", tm.column, f.Type)
		}
		if pf.nullable && slices.Contains(names, tm.column) {
			return Order{}, nil, fmt.Errorf("orm: CursorPage key %s can be NULL, so it does not tell rows apart", tm.column)
		}
		fields[i] = pf
	}
	return o, fields, nil
}

// sortable leaves out floats, whose text or width can change on the way and
// then equal no row, and types that write themselves in a way of their own.
func sortable(t reflect.Type) bool {
	if t == timeType || t == dateType || t == timeOfDayType || t == uuidType {
		return true
	}
	for _, own := range []reflect.Type{valuerType, reflect.TypeFor[json.Marshaler](), reflect.TypeFor[interface{ MarshalText() ([]byte, error) }]()} {
		if t.Implements(own) || reflect.PointerTo(t).Implements(own) {
			return false
		}
	}
	return t.Kind() == reflect.String || t.Kind() == reflect.Bool || isInteger(t.Kind())
}

func (o Order) signature() string {
	var b strings.Builder
	for i, t := range o.terms {
		if i > 0 {
			b.WriteByte(',')
		}
		if t.desc {
			b.WriteByte('-')
		}
		b.WriteString(t.column)
		if t.thai {
			b.WriteString(" thai")
		}
	}
	return b.String()
}

func readCursor(cursor string, o Order, fields []pageField) ([]any, error) {
	if len(cursor) > maxCursor || strings.ContainsAny(cursor, "\r\n") {
		return nil, ErrCursor
	}
	text, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	if err != nil {
		return nil, ErrCursor
	}
	var parts []json.RawMessage
	var sig string
	if json.Unmarshal(text, &parts) != nil || len(parts) != len(fields)+1 || json.Unmarshal(parts[0], &sig) != nil || sig != o.signature() {
		return nil, ErrCursor
	}
	values := make([]any, len(fields))
	for i, f := range fields {
		raw := parts[i+1]
		if string(raw) == "null" {
			if !f.nullable {
				return nil, ErrCursor
			}
			continue
		}
		v := reflect.New(f.typ)
		if json.Unmarshal(raw, v.Interface()) != nil {
			return nil, ErrCursor
		}
		if values[i] = pageValue(v.Elem()); values[i] == nil {
			return nil, ErrCursor
		}
	}
	return values, nil
}

// pageValue is what a driver gets for v, nil when no column can hold it.
func pageValue(v reflect.Value) any {
	switch x := v.Interface().(type) {
	case time.Time:
		if x.Year() < 1 || x.Year() > 9999 {
			return nil
		}
		return x
	case Date:
		if !x.Valid() {
			return nil
		}
		return x
	case TimeOfDay:
		if !x.Valid() {
			return nil
		}
		return x
	}
	switch {
	case v.Type() == uuidType:
		if v.IsZero() {
			return nil
		}
		return v.Interface()
	case v.Kind() == reflect.String:
		if s := v.String(); utf8.ValidString(s) && !strings.Contains(s, "\x00") {
			return s
		}
		return nil
	case v.Kind() == reflect.Bool:
		return v.Bool()
	case v.CanInt():
		return v.Int()
	}
	return v.Uint()
}

// After is the condition that leaves out the rows up to the end of the page
// before, a value for a ? in the WHERE. On the first page it leaves out none.
func (p Pages[T]) After() Filter {
	if p.err == nil && p.values == nil {
		return Filter{}
	}
	return Filter{conds: []cond{{after: &afterRow{terms: p.order.terms, fields: p.fields, values: p.values, err: p.err}}}}
}

// Order is the sort order with the key at its end, the value for the ? after
// ORDER BY. Use it and not the Sort given to CursorPage.
func (p Pages[T]) Order() Order {
	if p.err != nil {
		return Order{err: p.err}
	}
	return p.order
}

// Next returns the cursor for the page after rows, or "" when rows is shorter
// than limit, the number the query was limited to, and so the last page.
func (p Pages[T]) Next(rows []T, limit int) (string, error) {
	switch {
	case p.err != nil:
		return "", p.err
	case limit < 1:
		return "", errors.New("orm: Next needs the LIMIT of the query")
	case len(rows) > limit:
		return "", fmt.Errorf("orm: Next got %d rows for a LIMIT of %d", len(rows), limit)
	case len(rows) < limit:
		return "", nil
	}
	last := reflect.ValueOf(&rows[len(rows)-1]).Elem()
	out := make([]any, len(p.fields)+1)
	out[0] = p.order.signature()
	for i, f := range p.fields {
		v, err := last.FieldByIndexErr(f.index)
		if err != nil {
			return "", fmt.Errorf("orm: Next: %w", err)
		}
		v, ok := heldValue(v)
		if !ok {
			continue
		}
		if pageValue(v) == nil {
			return "", fmt.Errorf("orm: Next: column %s of the last row holds a value no cursor can carry", p.order.terms[i].column)
		}
		out[i+1] = v.Interface()
	}
	text, err := json.Marshal(out)
	if err != nil {
		return "", fmt.Errorf("orm: Next: %w", err)
	}
	cursor := base64.RawURLEncoding.EncodeToString(text)
	if len(cursor) > maxCursor {
		return "", fmt.Errorf("orm: Next: the last row's sort values make a cursor over %d bytes; sort by a shorter column", maxCursor)
	}
	return cursor, nil
}

// heldValue takes a value out of its pointer or sql.Null; false is NULL.
func heldValue(v reflect.Value) (reflect.Value, bool) {
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return v, false
		}
		v = v.Elem()
	}
	if v.Type() != valueType(v.Type()) {
		return v.Field(0), v.FieldByName("Valid").Bool()
	}
	return v, true
}

type afterRow struct {
	terms  []term
	fields []pageField
	values []any
	err    error
}

// compared is one comparison of a row with the cursor's.
type compared struct {
	col, open, close string
	value            any
	desc, nullable   bool
}

func (c compared) write(d Dialect, b *strings.Builder, out *[]any, op string) {
	b.WriteString(c.col + " " + op + " " + c.open)
	*out = append(*out, c.value)
	if d.kind == kindPostgres {
		writeNumber(b, len(*out))
	} else {
		b.WriteByte('?')
	}
	b.WriteString(c.close)
}

// past writes that a row sorts after the cursor's in this column, and reports
// false when none can. Postgres sorts NULL as the largest value, MySQL and
// MariaDB as the smallest.
func (c compared) past(d Dialect, b *strings.Builder, out *[]any) bool {
	nullsLast := (d.kind == kindPostgres) != c.desc
	if c.value == nil {
		if nullsLast {
			return false
		}
		b.WriteString(c.col + " IS NOT NULL")
		return true
	}
	op := ">"
	if c.desc {
		op = "<"
	}
	if !c.nullable || !nullsLast {
		c.write(d, b, out, op)
		return true
	}
	b.WriteByte('(')
	c.write(d, b, out, op)
	b.WriteString(" OR " + c.col + " IS NULL)")
	return true
}

func (c compared) same(d Dialect, b *strings.Builder, out *[]any) {
	if c.value == nil {
		b.WriteString(c.col + " IS NULL")
		return
	}
	c.write(d, b, out, "=")
}

func (a *afterRow) writeSQL(d Dialect, b *strings.Builder, out *[]any) error {
	if a.err != nil {
		return a.err
	}
	var cs []compared
	for i, t := range a.terms {
		if a.fields[i].enum && d.kind == kindMySQL {
			return fmt.Errorf("orm: %s sorts the ENUM column %s by position but compares it as text, so CursorPage cannot continue after it", d, t.column)
		}
		c := compared{col: quoteIdent(d, t.column), value: a.values[i], desc: t.desc, nullable: a.fields[i].nullable}
		if t.thai && d.kind == kindSQLite {
			return errSQLiteThai
		}
		if t.thai {
			th := c
			th.col, th.open, th.close = thaiCompare(d, c.col)
			cs = append(cs, th)
			if d.kind == kindPostgres {
				continue
			}
		}
		cs = append(cs, c)
	}
	b.WriteByte('(')
	if first := cs[0]; len(cs) > 1 && !first.nullable {
		op := ">="
		if first.desc {
			op = "<="
		}
		first.write(d, b, out, op)
		b.WriteString(" AND (")
		writeAfter(d, b, out, cs)
		b.WriteByte(')')
	} else {
		writeAfter(d, b, out, cs)
	}
	b.WriteByte(')')
	return nil
}

func writeAfter(d Dialect, b *strings.Builder, out *[]any, cs []compared) {
	open := 0
	for i, c := range cs {
		past := c.past(d, b, out)
		if i == len(cs)-1 {
			if !past {
				b.WriteString("1 = 0")
			}
			break
		}
		if past {
			b.WriteString(" OR (")
			open++
		}
		c.same(d, b, out)
		b.WriteString(" AND (")
		open++
	}
	b.WriteString(strings.Repeat(")", open))
}
