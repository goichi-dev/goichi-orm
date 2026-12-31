package orm

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"reflect"
	"slices"
	"strings"
)

var (
	// ErrTable is returned when the name given to UseTable is not in its list.
	ErrTable = errors.New("orm: not a table to pick")

	errNoFrom  = errors.New("orm: a Table comes from DB.From")
	errOffset  = errors.New("orm: Offset needs a Limit")
	errGrouped = errors.New("orm: GroupBy, Group and Having are for Select and Get, which read a row for each group")
)

// Table is the rows of T's table that meet its conditions, for reading, changing
// or deleting them without writing the whole statement. It comes from DB.From:
//
//	q := db.From[Patient]().Where("hosp = ?", hosp)
//	if name != "" {
//		q = q.Contains("name", name)
//	}
//	patients, err := q.OrderBy("id DESC").Limit(20).All(ctx)
//
// Every method that adds something returns a new Table and leaves the one it was
// called on as it was, so one can be the start of several queries. Keep what it
// returns, as with append: q.Where(...) on a line of its own adds nothing, and an
// Update or Delete of q after it reaches more rows than meant.
//
// Conditions and orders are constants, so text from a request does not compile;
// values go in the arguments. A mistake in them is the error of the call that
// runs the statement.
type Table[T any] struct {
	db     *DB
	where  Filter
	order  Order
	limit  int
	offset int
	group  []int
	having Filter
	lock   rowLock
	// first says that group is of FirstPer and not of GroupBy.
	first bool
	err   error
	// named is T's model with the name of another table, or nil.
	named *model
	// on is the condition of its last join, or nil.
	on *joinOn
	// other is what OrderBy and GroupBy name that is not a column of T, or nil.
	other *unread
}

// From starts a query on T's table. T is a struct with TableName.
func (db *DB) From[T any]() Table[T] { return Table[T]{db: db} }

// WithDB runs the query on another DB. A query runs on the DB it was started from, so
// one started before a transaction is no part of it; inside, write
// tx.From[T]() or q.WithDB(tx):
//
//	err := db.Tx(ctx, func(tx *orm.DB) error {
//		_, err := q.WithDB(tx).Delete(ctx)
//		return err
//	})
func (t Table[T]) WithDB(db *DB) Table[T] { t.db = db; return t }

// UseTable runs the query on another table that has T's columns, for the same work
// on several. name is one of tables, which are constants, and may come from a
// variable; any other name, also an empty one, is ErrTable and runs nothing:
//
//	q := tx.From[Paper]().UseTable(name, "withdraw_papers", "receive_papers").Eq("id", id)
//
// Without it the table is that of T's TableName. Check looks at that one only.
func (t Table[T]) UseTable(name string, tables ...constSQL) Table[T] {
	if err := t.joined("UseTable"); err != nil {
		return t.failed(fmt.Errorf("%w; it goes before them", err))
	}
	m, err := modelOf(reflect.TypeFor[T]())
	switch {
	case err != nil:
		return t.failed(err)
	case name == "" || !slices.Contains(tables, constSQL(name)):
		return t.failed(fmt.Errorf("%w: %q is not in the list for %s", ErrTable, name, m.typ))
	}
	t.named = m.withTable(name)
	return t
}

// from is the DB to run on, which knows the table that UseTable picked.
func (t Table[T]) from() *DB {
	if t.named == nil {
		return t.db
	}
	db := *t.db
	db.named, db.on = t.named, t.on
	return &db
}

// Where keeps the rows that meet condition, written as for Filter.Where: values in
// place of ?, a slice for IN (?), and an OR if it needs one. Conditions of
// several calls must all be met.
func (t Table[T]) Where(condition constSQL, args ...any) Table[T] {
	t.where.Where(condition, args...)
	return t
}

// Filter keeps the rows that meet every one of filters.
func (t Table[T]) Filter(filters ...Filter) Table[T] {
	for _, f := range filters {
		t.where.conds = append(slices.Clip(t.where.conds), f.conds...)
	}
	return t
}

// Eq keeps the rows whose column is v. A nil v is an error, as nothing equals
// NULL: use IsNull. v must be of the kind the field of the column holds. This and
// the methods below are those of Filter.
func (t Table[T]) Eq(column constSQL, v any) Table[T] { t.where.Eq(column, v); return t }

// NotEq keeps the rows whose column is another value than v, those with NULL left out.
func (t Table[T]) NotEq(column constSQL, v any) Table[T] { t.where.NotEq(column, v); return t }

// Gt keeps the rows whose column is greater than v.
func (t Table[T]) Gt(column constSQL, v any) Table[T] { t.where.Gt(column, v); return t }

// Gte keeps the rows whose column is v or greater.
func (t Table[T]) Gte(column constSQL, v any) Table[T] { t.where.Gte(column, v); return t }

// Lt keeps the rows whose column is less than v.
func (t Table[T]) Lt(column constSQL, v any) Table[T] { t.where.Lt(column, v); return t }

// Lte keeps the rows whose column is v or less.
func (t Table[T]) Lte(column constSQL, v any) Table[T] { t.where.Lte(column, v); return t }

// In keeps the rows whose column is one of values, a slice. An empty one is
// ErrEmptyList. The slice is read when the query runs.
func (t Table[T]) In(column constSQL, values any) Table[T] { t.where.In(column, values); return t }

// NotIn keeps the rows whose column is none of values, a slice, those with NULL left out.
func (t Table[T]) NotIn(column constSQL, values any) Table[T] {
	t.where.NotIn(column, values)
	return t
}

// IsNull keeps the rows whose column is NULL.
func (t Table[T]) IsNull(column constSQL) Table[T] { t.where.IsNull(column); return t }

// IsNotNull keeps the rows whose column is not NULL.
func (t Table[T]) IsNotNull(column constSQL) Table[T] { t.where.IsNotNull(column); return t }

// Contains keeps the rows whose column has text in it; % and _ match only
// themselves. An empty text is an error: leave the condition out.
func (t Table[T]) Contains(column constSQL, text string) Table[T] {
	t.where.Contains(column, text)
	return t
}

// ContainsIgnoreCase is Contains that takes a and A for the same.
func (t Table[T]) ContainsIgnoreCase(column constSQL, text string) Table[T] {
	t.where.ContainsIgnoreCase(column, text)
	return t
}

// StartsWithIgnoreCase is StartsWith that takes a and A for the same.
func (t Table[T]) StartsWithIgnoreCase(column constSQL, text string) Table[T] {
	t.where.StartsWithIgnoreCase(column, text)
	return t
}

// StartsWith keeps the rows whose column begins with text, as Contains does.
func (t Table[T]) StartsWith(column constSQL, text string) Table[T] {
	t.where.StartsWith(column, text)
	return t
}

// Search keeps the rows that have text in one of columns, for a search box, and all of them
// when text is empty; see Filter.Search:
//
//	db.From[Patient]().Eq("hosp", hosp).Search(input, "name", "hn").Page(ctx, page, 20)
func (t Table[T]) Search(text string, columns ...constSQL) Table[T] {
	t.where.Search(text, columns...)
	return t
}

// OrderBy sorts by columns of T: "name", "id DESC", or several with a comma. A
// second call sorts the rows that are alike in the first. For Select a name that it
// gives with AS will do too. For an order that a
// client picks use Sort, and for an expression OrderExpr.
func (t Table[T]) OrderBy(columns constSQL) Table[T] {
	m, err := t.model()
	if err != nil {
		return t.failed(err)
	}
	var terms []term
	for part := range strings.SplitSeq(string(columns), ",") {
		name, desc := sortTerm(strings.TrimSpace(part), nil)
		if ci, ok := m.byName[strings.ToLower(name)]; ok {
			name = m.asWritten(ci, name)
		} else if t.err == nil && (t.other == nil || t.other.order == nil) {
			other := unread{}
			if t.other != nil {
				other = *t.other
			}
			if name != "" && !isColumnName(name) {
				other.order = fmt.Errorf("orm: OrderBy(%q) takes columns; sort by an expression with OrderExpr, one at a time", string(columns))
			} else if err := m.knows(name); err != nil {
				other.order = fmt.Errorf("%w (in OrderBy(%q))", err, string(columns))
			} else {
				other.order = fmt.Errorf("orm: OrderBy(%q): %q is not a column of %s; write it as \"name\" or \"name DESC\"", string(columns), strings.TrimSpace(part), m.typ)
			}
			t.other = &other
		}
		terms = append(terms, term{column: name, desc: desc})
	}
	return t.sorted(terms)
}

// isColumnName reports whether name can be that of a column, and no expression.
func isColumnName(name string) bool {
	return name != "" && !isDigit(name[0]) && !strings.ContainsFunc(name, func(r rune) bool { return r < 0x80 && r != '.' && !isIdent(byte(r)) })
}

// Sort sorts by an order from orm.Sort, for one that a client picks from a list,
// or one in Thai order:
//
//	q.Sort(orm.Sort(input, "name", "created_at").Thai("name")).OrderBy("id")
func (t Table[T]) Sort(order Order) Table[T] {
	if order.err != nil {
		return t.failed(order.err)
	}
	if len(order.terms) == 0 {
		return t.failed(errors.New("orm: an Order comes from orm.Sort"))
	}
	if order.terms[0].pages && t.on != nil {
		return t.failed(errJoinPages)
	}
	return t.sorted(order.terms)
}

// SortBy sorts by what a client asks for, "name" or "-created_at", when it is one
// of columns, and by the first of them when it asks for nothing. Anything else is
// ErrSort. It is Sort(orm.Sort(input, columns...)).
func (t Table[T]) SortBy(input string, columns ...constSQL) Table[T] {
	return t.Sort(Sort(input, columns...))
}

// sorted adds terms after those there are. A column that is there already would
// change nothing.
func (t Table[T]) sorted(terms []term) Table[T] {
	all := slices.Clone(t.order.terms)
	for _, n := range terms {
		if n.expr != nil || !slices.ContainsFunc(all, func(o term) bool { return strings.EqualFold(o.column, n.column) }) {
			all = append(all, n)
		}
	}
	t.order.terms = all
	return t
}

// Limit reads n rows at most. Without OrderBy they are the first by the primary
// key, and rows alike in OrderBy are in the order of that key.
func (t Table[T]) Limit(n int) Table[T] {
	if n < 1 {
		return t.failed(fmt.Errorf("orm: Limit(%d); leave Limit out to read every row", n))
	}
	t.limit = n
	return t
}

// Offset leaves out the first n rows, with Limit. Page does the sum for a screen
// with page numbers.
func (t Table[T]) Offset(n int) Table[T] {
	if n < 0 {
		return t.failed(fmt.Errorf("orm: Offset(%d)", n))
	}
	t.offset = n
	return t
}

func (t Table[T]) failed(err error) Table[T] {
	if t.err == nil {
		t.err = err
	}
	return t
}

// mistake is the first error of the steps so far.
func (t Table[T]) mistake() error {
	switch {
	case t.db == nil:
		return errNoFrom
	case t.other != nil && t.other.order != nil:
		return t.other.order
	case t.err != nil:
		return t.err
	case t.first:
		return errFirst
	case t.grouping() || !t.having.Empty():
		return errGrouped
	}
	return softDelete[T]()
}

// All reads the rows. None is an empty slice. Without OrderBy and Limit they come
// in no order that can be counted on.
func (t Table[T]) All(ctx context.Context) ([]T, error) {
	query, args, err := t.query()
	if err != nil {
		return nil, err
	}
	return Select[T](ctx, t.db, query, args...)
}

// Each reads the rows one at a time, for more than fit in memory; see orm.Each.
func (t Table[T]) Each(ctx context.Context) iter.Seq2[T, error] {
	query, args, err := t.query()
	if err != nil {
		return func(yield func(T, error) bool) { yield(*new(T), err) }
	}
	return Each[T](ctx, t.db, query, args...)
}

// First reads the first row by OrderBy, or by the primary key without one. No row
// is ErrNoRows.
func (t Table[T]) First(ctx context.Context) (T, error) {
	t.limit = 1
	query, args, err := t.query()
	if err != nil {
		return *new(T), err
	}
	return Get[T](ctx, t.db, query, args...)
}

// One reads the one row there is. No row is ErrNoRows, more than one is
// ErrManyRows, and no condition at all is ErrNoCondition.
func (t Table[T]) One(ctx context.Context) (T, error) {
	if t.first {
		return t.firstOne(ctx)
	}
	if err := t.whole("One"); err != nil {
		return *new(T), err
	}
	if err := t.readable(); err != nil {
		return *new(T), err
	}
	if t.where.Empty() {
		return *new(T), ErrNoCondition
	}
	if t.lock == (rowLock{}) {
		return One[T](ctx, t.from(), t.where)
	}
	lock, err := t.lockSQL()
	if err != nil {
		return *new(T), err
	}
	query, args, _, err := tableQuery[T](t.from(), "", []Filter{t.where})
	if err != nil {
		return *new(T), err
	}
	return Get[T](ctx, t.db, constSQL(query+" LIMIT 2"+lock), args...)
}

// Page reads page number page, counted from 1, of size rows, and how many rows
// there are in all, as ListPage does. Without OrderBy the order is the primary key.
func (t Table[T]) Page(ctx context.Context, page, size int) (rows []T, total int64, err error) {
	if t.first {
		return t.firstPage(ctx, page, size)
	}
	if err := t.unlocked("Page"); err != nil {
		return nil, 0, err
	}
	if err := t.readable(); err != nil {
		return nil, 0, err
	}
	if len(t.order.terms) == 0 {
		m, err := t.model()
		if err != nil {
			return nil, 0, err
		}
		if t.order, err = m.keyOrder(); err != nil {
			return nil, 0, err
		}
	}
	return ListPage[T](ctx, t.from(), t.order, page, size, t.where)
}

// Count returns how many rows there are.
func (t Table[T]) Count(ctx context.Context) (int64, error) {
	if t.first {
		return t.firstCount(ctx, "Count")
	}
	if err := t.unlocked("Count"); err != nil {
		return 0, err
	}
	return Count[T](ctx, t.from(), t.where)
}

// Exists reports whether there is a row.
func (t Table[T]) Exists(ctx context.Context) (bool, error) {
	if t.first {
		if _, _, err := t.picks(); err != nil {
			return false, err
		}
		t.first, t.group = false, nil
	}
	if err := t.unlocked("Exists"); err != nil {
		return false, err
	}
	return Exists[T](ctx, t.from(), t.where)
}

// Update sets columns on every row and returns the number changed. No condition
// is ErrNoCondition; Where("1 = 1") means the whole table. What may be in set, and
// what is set by itself, is as for UpdateWhere.
func (t Table[T]) Update(ctx context.Context, set map[string]any) (int64, error) {
	if err := t.changes("Update"); err != nil {
		return 0, err
	}
	return UpdateWhere[T](ctx, t.from(), set, "?", t.where)
}

// Delete removes every row and returns the number removed. No condition is
// ErrNoCondition; Where("1 = 1") means the whole table.
func (t Table[T]) Delete(ctx context.Context) (int64, error) {
	if err := t.changes("Delete"); err != nil {
		return 0, err
	}
	return DeleteWhere[T](ctx, t.from(), "?", t.where)
}

// Insert writes v as a new row, as DB.Insert does, into the table that UseTable
// picked. A condition, an order, a limit or a lock is an error, as an insert has
// no use for one.
func (t Table[T]) Insert(ctx context.Context, v *T) error {
	if err := t.bare("Insert"); err != nil {
		return err
	}
	return Insert(ctx, t.from(), v)
}

// InsertValues writes a new row with the columns in set, as DB.InsertValues does,
// into the table that UseTable picked, with what Insert says.
func (t Table[T]) InsertValues(ctx context.Context, set map[string]any) error {
	if err := t.bare("InsertValues"); err != nil {
		return err
	}
	return InsertValues[T](ctx, t.from(), set)
}

// bare refuses everything but UseTable.
func (t Table[T]) bare(what string) error {
	if err := t.unlocked(what); err != nil {
		return err
	}
	if err := t.joined(what); err != nil {
		return err
	}
	if !t.where.Empty() || len(t.order.terms) > 0 {
		return fmt.Errorf("orm: %s writes a new row and takes no condition or order", what)
	}
	return nil
}

// whole refuses Limit and Offset where they would change nothing.
func (t Table[T]) whole(what string) error {
	if err := t.mistake(); err != nil {
		return err
	}
	return t.all(what)
}

func (t Table[T]) all(what string) error {
	if t.limit != 0 || t.offset != 0 {
		return fmt.Errorf("orm: %s is for every row that meets the conditions and takes no Limit or Offset", what)
	}
	return nil
}

// unlocked is whole for what cannot lock rows either.
func (t Table[T]) unlocked(what string) error {
	if err := t.whole(what); err != nil {
		return err
	}
	if t.lock != (rowLock{}) {
		return fmt.Errorf("orm: %s does not lock the rows it reads; ForUpdate and the like go before All, Each, First, One or Select", what)
	}
	return nil
}

// softDelete refuses a struct made for GORM's soft delete, which would read the
// deleted rows here and delete the others for good.
func softDelete[T any]() error {
	m, err := modelOf(reflect.TypeFor[T]())
	if err != nil {
		return err
	}
	return m.softDelete()
}

func (m *model) softDelete() error {
	if m.softCol != "" {
		return fmt.Errorf("orm: %s has a DeletedAt for GORM's soft delete, which there is none of here; make the field a *time.Time, read with IsNull(%q) and set it with Update", m.typ, m.softCol)
	}
	return nil
}

func (t Table[T]) changes(what string) error {
	if err := t.unlocked(what); err != nil {
		return err
	}
	if err := t.joined(what); err != nil {
		return fmt.Errorf("%w; write a condition with IN or EXISTS", err)
	}
	return t.where.narrows()
}

func (t Table[T]) query() (constSQL, []any, error) {
	if t.first {
		return t.firstQuery()
	}
	if err := t.mistake(); err != nil {
		return "", nil, err
	}
	if err := t.readable(); err != nil {
		return "", nil, err
	}
	if t.offset > 0 && t.limit == 0 {
		return "", nil, errOffset
	}
	lock, err := t.lockSQL()
	if err != nil {
		return "", nil, err
	}
	query, args, m, err := tableQuery[T](t.from(), "", []Filter{t.where})
	if err != nil {
		return "", nil, err
	}
	if t.limit > 0 {
		if len(t.order.terms) == 0 {
			if t.order, err = m.keyOrder(); err != nil {
				return "", nil, err
			}
		}
		t.order = m.settled(t.order)
	}
	if len(t.order.terms) > 0 {
		query += " ORDER BY ?"
		args = append(args, t.order)
	}
	if t.limit > 0 {
		if err := checkAfter(t.order, []Filter{t.where}); err != nil {
			return "", nil, err
		}
		query += " LIMIT ?"
		args = append(args, t.limit)
	}
	if t.offset > 0 {
		query += " OFFSET ?"
		args = append(args, t.offset)
	}
	return constSQL(query + lock), args, nil
}

// keyOrder is the order of the primary key.
func (m *model) keyOrder() (Order, error) {
	if len(m.pk) == 0 {
		return Order{}, fmt.Errorf("orm: %s has no primary key to sort by; add OrderBy", m.typ)
	}
	key := m.rowKey()
	terms := make([]term, len(key))
	for i, ci := range key {
		terms[i] = term{column: m.cols[ci].name}
	}
	return Order{terms: terms}, nil
}

// Find reads the row of T's table with this primary key; see orm.Find.
//
//	p, err := db.Find[Patient](ctx, 7)
func (db *DB) Find[T any](ctx context.Context, key ...any) (T, error) {
	if err := softDelete[T](); err != nil {
		return *new(T), err
	}
	return Find[T](ctx, db, key...)
}

// Insert writes v as a new row and reads back the key the database gives; see
// orm.Insert.
func (db *DB) Insert[T any](ctx context.Context, v *T) error { return Insert(ctx, db, v) }

// InsertAll writes rows in as few statements as the database allows; see
// orm.InsertAll.
func (db *DB) InsertAll[T any](ctx context.Context, rows []T) error { return InsertAll(ctx, db, rows) }

// InsertValues writes a new row with the columns in set, some of which orm.Expr can
// compute; see orm.InsertValues.
//
//	err := db.InsertValues[Visit](ctx, map[string]any{"hosp": hosp, "seen_at": orm.Expr("NOW()")})
func (db *DB) InsertValues[T any](ctx context.Context, set map[string]any) error {
	return InsertValues[T](ctx, db, set)
}

// Update writes the named columns of v, or those of orm.All, to the row with its
// primary key; see orm.Update.
func (db *DB) Update[T any](ctx context.Context, v *T, columns ...string) (int64, error) {
	return Update(ctx, db, v, columns...)
}

// Delete removes the row with v's primary key; see orm.Delete.
func (db *DB) Delete[T any](ctx context.Context, v *T) (int64, error) {
	if err := softDelete[T](); err != nil {
		return 0, err
	}
	return Delete(ctx, db, v)
}

// Upsert inserts v, or updates the row it conflicts with; see orm.Upsert.
func (db *DB) Upsert[T any](ctx context.Context, v *T, c *Conflict) error {
	return Upsert(ctx, db, v, c)
}

// UpsertAll is Upsert for many rows; see orm.UpsertAll.
func (db *DB) UpsertAll[T any](ctx context.Context, rows []T, c *Conflict) error {
	return UpsertAll(ctx, db, rows, c)
}

// Select runs a query and reads every row into a T; see orm.Select.
//
//	totals, err := db.Select[Total](ctx, "SELECT hosp, COUNT(*) AS n FROM patients GROUP BY hosp")
func (db *DB) Select[T any](ctx context.Context, query constSQL, args ...any) ([]T, error) {
	return Select[T](ctx, db, query, args...)
}

// Get runs a query that finds one row, or one value; see orm.Get.
func (db *DB) Get[T any](ctx context.Context, query constSQL, args ...any) (T, error) {
	return Get[T](ctx, db, query, args...)
}
