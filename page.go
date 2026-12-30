package orm

import (
	"context"
	"errors"
	"reflect"
)

// SelectPage is Select for a screen with page numbers: page number page, counted from 1, of
// size rows, and how many rows there are in all, as Page counts them.
//
//	type Row struct{ Name, Ward string }
//
//	rows, total, err := db.From[Patient]().As("p").
//		Join[Ward]("w", "w.id = p.ward_id").
//		Search(input, "p.name", "w.name").
//		OrderBy("p.name").
//		SelectPage[Row](ctx, page, 20, "p.name, w.name AS ward")
//
// After GroupBy it counts the groups, and with DISTINCT the rows that differ. Rows alike in
// OrderBy are put in the order of the primary key, or of the group, so none is on two pages.
// The total comes from a query of its own, which a last page that is not full does without.
func (t Table[T]) SelectPage[R any](ctx context.Context, page, size int, columns constSQL, args ...any) (rows []R, total int64, err error) {
	if err := checkPage(page, size); err != nil {
		return nil, 0, err
	}
	if err := t.all("SelectPage"); err != nil {
		return nil, 0, err
	}
	if t.lock != (rowLock{}) {
		return nil, 0, errors.New("orm: SelectPage does not lock the rows it reads; ForUpdate and the like go before Select")
	}
	part := t
	part.limit, part.offset = size, (page-1)*size
	if rows, err = part.Select[R](ctx, columns, args...); err != nil {
		return nil, 0, err
	}
	if total, ok := totalOf(page, size, len(rows)); ok {
		return rows, total, nil
	}
	if total, err = t.countOf(ctx, reflect.TypeFor[R](), columns, args); err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// totalOf is the number of all rows where a page says it: it is the last one, as it is not
// full. An empty page after the first may be any number of pages after the last.
func totalOf(page, size, n int) (int64, bool) {
	return int64((page-1)*size + n), n < size && (n > 0 || page == 1)
}

// countOf is how many rows Select reads without a Limit.
func (t Table[T]) countOf(ctx context.Context, to reflect.Type, columns constSQL, args []any) (int64, error) {
	if !t.first {
		t.order = Order{}
	}
	if !t.grouping() {
		m, err := t.model()
		if err != nil {
			return 0, err
		}
		r, _, err := m.readColumns(t.db.dialect, string(columns), args, false, nil)
		if err != nil {
			return 0, err
		}
		if !r.distinct {
			t.other = nil
			return t.Count(ctx)
		}
	}
	query, args, err := t.into(to, columns, args, false)
	if err != nil {
		return 0, err
	}
	return Get[int64](ctx, t.db, "SELECT COUNT(*) FROM ("+query+") AS orm_page", args...)
}
