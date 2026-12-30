package orm

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

var errFirst = errors.New("orm: FirstPer only reads: All, Each, First, One, Page, Count, Exists, Select and Get go with it")

// unread is what OrderBy and GroupBy were given that is no column of T. Select may
// read something of that name.
type unread struct {
	// order is the error of the first such name in OrderBy.
	order error
	group []string
}

// pick is how FirstPer chooses a row.
type pick struct {
	by    string
	order Order
}

func (p *pick) rank() string {
	return "ROW_NUMBER() OVER (PARTITION BY " + p.by + " ORDER BY ?) AS orm_rank"
}

// FirstPer keeps one row of all rows alike in these columns, "person_id" or several
// with a comma: the first by OrderBy, which there must be. The last admission of
// each patient:
//
//	last, err := db.From[Admission]().Eq("hosp", hosp).
//		FirstPer("person_id").OrderBy("day DESC").All(ctx)
//
// The conditions choose the rows that are compared. A row with NULL in a column of
// OrderBy comes after those with a value, and of rows alike in it the one by the
// primary key is taken, on every database. NULL in a column of FirstPer counts as a
// value like the others, as in GROUP BY. OrderBy sorts the result too, so Limit(20)
// gives the 20 latest of these admissions, and Count counts the patients.
//
// It goes after the joins, and not together with GroupBy, a lock or a CursorPage.
func (t Table[T]) FirstPer(columns constSQL) Table[T] {
	fail := func(err error) Table[T] { return t.failed(fmt.Errorf("orm: FirstPer(%q): %w", string(columns), err)) }
	if t.db == nil {
		return t.failed(errNoFrom)
	}
	if t.first {
		return fail(errors.New("it is there already; name all the columns in one"))
	}
	if t.grouping() {
		return fail(errors.New("GroupBy makes one row of a group already; use one of them"))
	}
	m, err := t.model()
	if err != nil {
		return t.failed(err)
	}
	for part := range strings.SplitSeq(string(columns), ",") {
		name := strings.TrimSpace(part)
		ci, ok := m.byName[strings.ToLower(name)]
		if err := m.knows(name); err != nil {
			return fail(err)
		}
		if !ok {
			return fail(fmt.Errorf("%q is not a column of %s", name, m.typ))
		}
		if !slices.Contains(t.group, ci) {
			t.group = append(slices.Clip(t.group), ci)
		}
	}
	t.first = true
	return t
}

// picks checks what FirstPer needs.
func (t Table[T]) picks() (*pick, *model, error) {
	fail := func(text string) (*pick, *model, error) { return nil, nil, errors.New("orm: FirstPer " + text) }
	if t.err != nil {
		return nil, nil, t.err
	}
	if t.other != nil && t.other.order != nil {
		return nil, nil, fmt.Errorf("%w; FirstPer chooses by columns, and by an expression with OrderExpr", t.other.order)
	}
	m, err := t.model()
	if err != nil {
		return nil, nil, err
	}
	if err := m.softDelete(); err != nil {
		return nil, nil, err
	}
	switch {
	case !t.having.Empty():
		return fail("does not go with Having; Where is for the rows that are compared")
	case t.lock != (rowLock{}):
		return fail("does not go with ForUpdate and the like, as another transaction can write a newer row meanwhile; lock the rows with a query of its own")
	case len(t.order.terms) == 0:
		return fail(`needs an OrderBy that says which row is the first, such as OrderBy("created_at DESC")`)
	case t.order.terms[0].pages || slices.ContainsFunc(t.where.conds, func(c cond) bool { return c.after != nil }):
		return fail("does not go with a CursorPage, which would leave out rows before one is chosen; use Page")
	}
	d := t.db.dialect
	p := &pick{}
	names := make([]string, len(t.group))
	for i, ci := range t.group {
		names[i] = m.cols[ci].quoted.in(d)
	}
	p.by = strings.Join(names, ", ")
	tells := false
	order := m.settled(t.order)
	for _, o := range order.terms {
		if o.expr != nil {
			tells = true
			if o.expr.nulls == "" {
				p.order.terms = append(p.order.terms, isNullTerm(string(o.expr.text), o.expr.args))
			}
			p.order.terms = append(p.order.terms, o)
			continue
		}
		ci, ok := m.byName[strings.ToLower(o.column)]
		if !ok {
			return nil, nil, fmt.Errorf("orm: FirstPer chooses by columns, and %q is not one of %s; for an expression use OrderExpr", o.column, m.typ)
		}
		if slices.Contains(t.group, ci) {
			continue
		}
		tells = tells || slices.ContainsFunc(t.order.terms, func(own term) bool { return own.expr == nil && own.column == o.column })
		if slices.Contains(m.pk, ci) && !m.cols[ci].left {
			p.order.terms = append(p.order.terms, o)
			continue
		}
		p.order.terms = append(p.order.terms, nullsLast(d, m.cols[ci].quoted.in(d), o)...)
	}
	if !tells {
		return fail("needs an OrderBy with a column besides its own, as rows are alike in those")
	}
	return p, m, nil
}

func isNullTerm(expression string, args []any) term {
	return term{expr: &orderExpr{cond: cond{text: constSQL("(" + expression + ") IS NULL"), args: args}}}
}

// nullsLast is o, a column, with NULL after every value. Postgres takes NULL for the
// highest value and the others for the lowest.
func nullsLast(d Dialect, quoted string, o term) []term {
	switch {
	case o.thai:
		return []term{isNullTerm(quoted, nil), o}
	case o.desc == (d.kind != kindPostgres):
		return []term{o}
	case d.kind == kindMySQL:
		return []term{isNullTerm(quoted, nil), o}
	}
	return []term{{desc: o.desc, expr: &orderExpr{cond: cond{text: constSQL(quoted)}, nulls: " NULLS LAST"}}}
}

// rows is tableQuery with the conditions, and with those of FirstPer when p is one.
func (t Table[T]) rows(p *pick, what string) (string, []any, *model, error) {
	where := []Filter{t.where}
	if p == nil {
		return tableQuery[T](t.from(), what, where)
	}
	query, _, m, err := tableQuery[T](t.from(), what, nil)
	if err != nil {
		return "", nil, nil, err
	}
	d := t.db.dialect
	keys, bare := make([]string, len(m.pk)), make([]string, len(m.pk))
	for i, ci := range m.pk {
		keys[i], bare[i] = m.cols[ci].quoted.in(d), quoteIdent(d, bareName(m.cols[ci].name))
	}
	key := strings.Join(keys, ", ")
	inner, args, _, err := tableQuery[T](t.from(), key+", "+p.rank(), where)
	if err != nil {
		return "", nil, nil, err
	}
	if len(keys) > 1 {
		key = "(" + key + ")"
	}
	query += " WHERE " + key + " IN (SELECT " + strings.Join(bare, ", ") + " FROM (" + inner + ") AS orm_first WHERE orm_rank = 1)"
	return query, append([]any{p.order}, args...), m, nil
}

// ofJoin is the query of FirstPer with a join, whose rows have no key of one table.
// It reads columns, which give names, and what sorts them, and then the first rows.
func (t Table[T]) ofJoin(p *pick, m *model, columns string, names []string, args []any) (constSQL, []any, error) {
	d := t.db.dialect
	list := make([]string, len(names))
	for i, name := range names {
		if name == "" {
			return "", nil, errors.New("orm: with FirstPer and a join each column needs a name; write AS after an expression, and the columns for *")
		}
		if strings.HasPrefix(strings.ToLower(name), "orm_") || slices.ContainsFunc(names[:i], func(s string) bool { return strings.EqualFold(s, name) }) {
			return "", nil, fmt.Errorf("orm: with FirstPer and a join each column needs a name of its own, not one more %s; write AS", name)
		}
		list[i] = quoteIdent(d, name)
	}
	args = slices.Clone(args)
	order := t.order
	if t.limit > 0 {
		order = m.settled(order)
	}
	var outer Order
	for i, o := range order.terms {
		name := "orm_" + strconv.Itoa(i+1)
		if o.expr != nil {
			columns += ", (" + string(o.expr.text) + ") AS " + name
			args = append(args, o.expr.args...)
			o.expr = &orderExpr{cond: cond{text: constSQL(name)}, nulls: o.expr.nulls}
		} else {
			columns += ", " + m.cols[m.byName[strings.ToLower(o.column)]].quoted.in(d) + " AS " + name
			o.column = name
		}
		outer.terms = append(outer.terms, o)
	}
	inner, where, _, err := tableQuery[T](t.from(), columns+", "+p.rank(), []Filter{t.where})
	if err != nil {
		return "", nil, err
	}
	args = append(append(args, p.order), where...)
	query := "SELECT " + strings.Join(list, ", ") + " FROM (" + inner + ") AS orm_first WHERE orm_rank = 1 ORDER BY ?"
	return constSQL(query), append(args, outer), nil
}

// firstQuery is query for FirstPer.
func (t Table[T]) firstQuery() (constSQL, []any, error) {
	p, m, err := t.picks()
	if err != nil {
		return "", nil, err
	}
	if err := t.readable(); err != nil {
		return "", nil, err
	}
	if t.offset > 0 && t.limit == 0 {
		return "", nil, errOffset
	}
	var query constSQL
	var args []any
	if t.on != nil {
		var columns, names []string
		for _, c := range m.cols {
			if c.at == 0 {
				columns, names = append(columns, c.quoted.in(t.db.dialect)), append(names, bareName(c.name))
			}
		}
		query, args, err = t.ofJoin(p, m, strings.Join(columns, ", "), names, nil)
	} else {
		var text string
		if text, args, _, err = t.rows(p, ""); err == nil {
			order := t.order
			if t.limit > 0 {
				order = m.settled(order)
			}
			query, args = constSQL(text+" ORDER BY ?"), append(args, order)
		}
	}
	if err != nil {
		return "", nil, err
	}
	query, args = t.cut(query, args)
	return query, args, nil
}

// cut adds Limit and Offset.
func (t Table[T]) cut(query constSQL, args []any) (constSQL, []any) {
	if t.limit > 0 {
		query += " LIMIT ?"
		args = append(args, t.limit)
	}
	if t.offset > 0 {
		query += " OFFSET ?"
		args = append(args, t.offset)
	}
	return query, args
}

// firstCount is how many rows FirstPer keeps.
func (t Table[T]) firstCount(ctx context.Context, what string) (int64, error) {
	if err := t.all(what); err != nil {
		return 0, err
	}
	p, _, err := t.picks()
	if err != nil {
		return 0, err
	}
	query, args, _, err := tableQuery[T](t.from(), "1 AS n", []Filter{t.where})
	if err != nil {
		return 0, err
	}
	return Get[int64](ctx, t.db, constSQL("SELECT COUNT(*) FROM ("+query+" GROUP BY "+p.by+") AS orm_first"), args...)
}

func (t Table[T]) firstOne(ctx context.Context) (T, error) {
	if err := t.all("One"); err != nil {
		return *new(T), err
	}
	if t.where.Empty() {
		return *new(T), ErrNoCondition
	}
	t.limit = 2
	query, args, err := t.query()
	if err != nil {
		return *new(T), err
	}
	return Get[T](ctx, t.db, query, args...)
}

func (t Table[T]) firstPage(ctx context.Context, page, size int) (rows []T, total int64, err error) {
	if err := checkPage(page, size); err != nil {
		return nil, 0, err
	}
	if err := t.all("Page"); err != nil {
		return nil, 0, err
	}
	part := t
	part.limit, part.offset = size, (page-1)*size
	if rows, err = part.All(ctx); err != nil {
		return nil, 0, err
	}
	if total, ok := totalOf(page, size, len(rows)); ok {
		return rows, total, nil
	}
	if total, err = t.firstCount(ctx, "Page"); err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}
