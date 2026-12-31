package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"iter"
	"math"
	"reflect"
	"slices"
	"strings"
)

// NoLimit is the limit of a List that reads every row.
const NoLimit = -1

// List reads the rows of T's table that meet every Filter, in the order of sort,
// limit of them at most, or all with NoLimit. No rows is an empty slice.
//
//	var f orm.Filter
//	f.Eq("hosp", hosp)
//	patients, err := orm.List[Patient](ctx, db, orm.Sort(input, "name", "id"), 20, f)
//
// For the next page pass the Order and After of a CursorPage:
//
//	p := orm.CursorPage[Patient](orm.Sort(input, "name"), cursor)
//	patients, err := orm.List[Patient](ctx, db, p.Order(), 20, f, p.After())
func List[T any](ctx context.Context, db *DB, sort Order, limit int, where ...Filter) ([]T, error) {
	if limit < 1 && limit != NoLimit {
		return nil, fmt.Errorf("orm: List with a limit of %d; use orm.NoLimit to read every row", limit)
	}
	query, args, _, err := tableQuery[T](db, "", where)
	if err != nil {
		return nil, err
	}
	query += " ORDER BY ?"
	args = append(args, sort)
	if limit != NoLimit {
		if err := checkAfter(sort, where); err != nil {
			return nil, err
		}
		query += " LIMIT ?"
		args = append(args, limit)
	}
	return Select[T](ctx, db, constSQL(query), args...)
}

// ListPage reads page number page, counted from 1, of size rows, and how many
// rows there are in all, for a screen with page numbers. The primary key is put
// at the end of the order, so rows that sort alike do not change places between
// pages. A far page costs as much as reading all before it, and a row written
// meanwhile moves the others: a list that is only scrolled is better read with
// CursorPage. The total comes from a query of its own, which
// a last page that is not full does without.
func ListPage[T any](ctx context.Context, db *DB, sort Order, page, size int, where ...Filter) (rows []T, total int64, err error) {
	if err := checkPage(page, size); err != nil {
		return nil, 0, err
	}
	query, args, m, err := tableQuery[T](db, "", where)
	if err != nil {
		return nil, 0, err
	}
	sort = m.settled(sort)
	if err := checkAfter(sort, where); err != nil {
		return nil, 0, err
	}
	rows, err = Select[T](ctx, db, constSQL(query+" ORDER BY ? LIMIT ? OFFSET ?"), append(args, sort, size, (page-1)*size)...)
	if err != nil {
		return nil, 0, err
	}
	if total, ok := totalOf(page, size, len(rows)); ok {
		return rows, total, nil
	}
	if total, err = Count[T](ctx, db, where...); err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func checkPage(page, size int) error {
	if page < 1 || size < 1 || page-1 > math.MaxInt/size {
		return fmt.Errorf("orm: ListPage counts pages from 1 and needs a size, not page %d of %d rows", page, size)
	}
	return nil
}

// settled is sort with the primary key after it, so that rows alike in sort are
// in the same order every time and no page repeats or leaves out one.
func (m *model) settled(sort Order) Order {
	if sort.err != nil || len(sort.terms) == 0 {
		return sort
	}
	sort.terms = slices.Clone(sort.terms)
	desc := sort.terms[len(sort.terms)-1].desc
	for _, ci := range m.rowKey() {
		if name := m.cols[ci].name; !slices.ContainsFunc(sort.terms, func(t term) bool { return t.column == name }) {
			sort.terms = append(sort.terms, term{column: name, desc: desc})
		}
	}
	return sort
}

// One reads the one row of T's table that meets every Filter. No row is
// ErrNoRows, more than one is ErrManyRows, and no condition at all is
// ErrNoCondition.
func One[T any](ctx context.Context, db *DB, where ...Filter) (T, error) {
	query, args, _, err := tableQuery[T](db, "", where)
	if err == nil && len(args) == 0 {
		err = ErrNoCondition
	}
	if err != nil {
		return *new(T), err
	}
	return Get[T](ctx, db, constSQL(query+" LIMIT 2"), args...)
}

// FindAll reads the rows of T's table with these primary keys, in the order of
// the key and not of keys. A key without a row is left out, so compare the
// number of rows when each must exist. No keys runs no query. T has one column
// as its key.
func FindAll[T, K any](ctx context.Context, db *DB, keys []K) ([]T, error) {
	m, err := modelOf(reflect.TypeFor[T]())
	if err != nil {
		return nil, err
	}
	if len(m.pk) != 1 {
		return nil, fmt.Errorf("orm: FindAll needs one column as the primary key of %s, which is (%s)", m.typ, m.keyNames())
	}
	if len(keys) == 0 {
		return []T{}, nil
	}
	key := constSQL(m.cols[m.pk[0]].name)
	var f Filter
	f.In(key, keys)
	return List[T](ctx, db, Sort("", key), NoLimit, f)
}

// Count returns how many rows of T's table meet every Filter.
func Count[T any](ctx context.Context, db *DB, where ...Filter) (int64, error) {
	query, args, _, err := tableQuery[T](db, "COUNT(*)", where)
	if err != nil {
		return 0, err
	}
	return Get[int64](ctx, db, constSQL(query), args...)
}

// Exists reports whether a row of T's table meets every Filter.
func Exists[T any](ctx context.Context, db *DB, where ...Filter) (bool, error) {
	query, args, _, err := tableQuery[T](db, "1", where)
	if err != nil {
		return false, err
	}
	return Get[bool](ctx, db, constSQL("SELECT EXISTS ("+query+")"), args...)
}

// tableQuery is the SELECT of what, or of T's columns, with the conditions of
// where. Filters with nothing in them are left out.
func tableQuery[T any](db *DB, what string, where []Filter) (string, []any, *model, error) {
	m, err := modelIn[T](db)
	if err != nil {
		return "", nil, nil, err
	}
	var b strings.Builder
	if what == "" {
		b.WriteString(m.sel.in(db.dialect))
	} else {
		b.WriteString("SELECT " + what + " FROM " + m.quoted.in(db.dialect))
	}
	var args []any
	if db.on != nil {
		args = db.on.write(db.dialect, &b, m.tables[1:])
	}
	word := " WHERE ?"
	for _, f := range where {
		if f.Empty() {
			continue
		}
		if err := m.checkFilter(db.dialect, f); err != nil {
			return "", nil, nil, err
		}
		b.WriteString(word)
		args = append(args, f)
		word = " AND ?"
	}
	return b.String(), args, m, nil
}

// checkAfter refuses the After of a CursorPage next to another order than its own,
// where the pages would leave rows out.
func checkAfter(sort Order, where []Filter) error {
	if sort.err != nil {
		return nil
	}
	for _, f := range where {
		for _, c := range f.conds {
			if c.after == nil || c.after.err != nil {
				continue
			}
			if n := len(c.after.terms); len(sort.terms) < n || !slices.EqualFunc(sort.terms[:n], c.after.terms, sameTerm) {
				return errAfterOrder
			}
		}
	}
	return nil
}

func sameTerm(a, b term) bool {
	a.pages = b.pages
	return a == b
}

// checkFilter compares the values of Eq and the like with the fields of the
// struct. MySQL would read '12abc' as 12 for an integer column.
func (m *model) checkFilter(d Dialect, f Filter) error {
	if err := m.checkJoined(d, f); err != nil {
		return err
	}
	for _, c := range f.conds {
		if c.anyOf != nil {
			if err := m.checkFilter(d, *c.anyOf); err != nil {
				return err
			}
			continue
		}
		dot := strings.LastIndexByte(c.column, '.')
		ci, ok := m.lookup(c.column[:max(dot, 0)], c.column[dot+1:])
		if !c.typed || !ok {
			continue
		}
		t := m.field(ci)
		for _, v := range c.args {
			if c.text == likeOp {
				if valueType(t).Kind() != reflect.String {
					return fmt.Errorf("orm: column %s of %s is %s, not text to search in", c.column, m.typ, t)
				}
				continue
			}
			items, isList := listItems(v)
			if !isList {
				items = []any{v}
			}
			if m.cols[ci].tag.nullZero {
				if err := m.cols[ci].checkZeros(c, items); err != nil {
					return err
				}
			}
			for _, item := range items {
				if !valueFits(t, item) {
					return fmt.Errorf("orm: column %s of %s is %s, not %T; convert the value first", c.column, m.typ, t, item)
				}
			}
		}
	}
	return nil
}

// checkFilters is checkFilter for the Filters among args.
func (m *model) checkFilters(d Dialect, args []any) error {
	for v := range argValues(args) {
		if f, ok := asFragment(v); ok && f.kind == filterFragment {
			if err := m.checkFilter(d, f.filter); err != nil {
				return err
			}
		}
	}
	return nil
}

// argValues gives the values of args, those with a name included.
func argValues(args []any) iter.Seq[any] {
	return func(yield func(any) bool) {
		for _, v := range args {
			switch a := v.(type) {
			case sql.NamedArg:
				v = a.Value
			case map[string]any:
				for _, v := range a {
					if !yield(v) {
						return
					}
				}
				continue
			}
			if !yield(v) {
				return
			}
		}
	}
}

func valueFits(field reflect.Type, v any) bool {
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer && !rv.IsNil() {
		rv = rv.Elem()
	}
	if !rv.IsValid() || rv.Kind() == reflect.Pointer {
		return true
	}
	f := valueType(field)
	switch f.Kind() {
	case reflect.Float32, reflect.Float64:
		return rv.CanFloat() || rv.CanInt() || rv.CanUint()
	case reflect.Bool:
		return rv.Kind() == reflect.Bool
	}
	return rv.Type() == field || keyFits(f, rv.Interface())
}

var (
	errNull = errors.New("orm: a comparison with NULL finds no rows; use IsNull or IsNotNull")

	errAfterOrder = errors.New("orm: the After of a CursorPage goes with the Order of the same CursorPage; in another order the pages leave rows out")
)
