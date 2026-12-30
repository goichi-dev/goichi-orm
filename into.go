package orm

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

var (
	// totalNames are the functions that make one value of many rows.
	totalNames = []string{
		"COUNT", "SUM", "MIN", "MAX", "AVG", "TOTAL", "ANY_VALUE", "GROUP_CONCAT", "STRING_AGG", "ARRAY_AGG",
		"JSON_AGG", "JSONB_AGG", "JSON_OBJECT_AGG", "JSONB_OBJECT_AGG", "JSON_ARRAYAGG", "JSON_OBJECTAGG",
		"JSON_GROUP_ARRAY", "JSON_GROUP_OBJECT", "JSONB_GROUP_ARRAY", "JSONB_GROUP_OBJECT", "BIT_AND", "BIT_OR", "BIT_XOR", "BOOL_AND", "BOOL_OR", "EVERY",
		"STD", "STDDEV", "STDDEV_POP", "STDDEV_SAMP", "VARIANCE", "VAR_POP", "VAR_SAMP",
		"MEDIAN", "PERCENTILE", "PERCENTILE_CONT", "PERCENTILE_DISC", "MODE", "ST_COLLECT",
	}
	// plainNames are what can stand before a parenthesis on Postgres without making
	// one value of many rows of what is inside.
	plainNames = []string{
		"AND", "OR", "NOT", "IN", "CASE", "WHEN", "THEN", "ELSE", "BETWEEN", "LIKE", "DISTINCT",
		"ABS", "CAST", "CEIL", "CEILING", "CHAR_LENGTH", "COALESCE", "CONCAT", "CONCAT_WS", "DATE", "DATE_FORMAT",
		"FLOOR", "GREATEST", "IF", "IFNULL", "IIF", "LEAST", "LEFT", "LENGTH", "LOWER", "LPAD", "MOD", "NULLIF",
		"REPLACE", "RIGHT", "ROUND", "STRFTIME", "SUBSTR", "SUBSTRING", "TO_CHAR", "TRIM", "UPPER", "YEAR", "MONTH", "DAY",
	}
	afterColumns = []string{"SELECT", "FROM", "WHERE", "GROUP", "HAVING", "WINDOW", "ORDER", "LIMIT", "OFFSET", "UNION", "INTERSECT", "EXCEPT", "INTO"}
	// beforeValue are the words of SQL that can stand where a value begins, and
	// ownValues are values themselves. Neither is a column.
	beforeValue = []string{"ALL", "AND", "BETWEEN", "CASE", "DISTINCT", "ELSE", "FOR", "FROM", "IN", "IS", "LIKE", "NOT", "OR", "THEN", "TO", "WHEN", "WHERE"}
	ownValues   = []string{
		"NULL", "TRUE", "FALSE", "UNKNOWN", "CURRENT_DATE", "CURRENT_TIME", "CURRENT_TIMESTAMP", "CURRENT_USER", "CURRENT_ROLE",
		"LOCALTIME", "LOCALTIMESTAMP", "UTC_DATE", "UTC_TIME", "UTC_TIMESTAMP",
	}
	// beforeText are words that make one value with the text after them.
	beforeText = []string{"DATE", "TIME", "TIMESTAMP", "INTERVAL", "BINARY", "B", "N", "X", "LEADING", "TRAILING", "BOTH", "ROWS", "RANGE", "GROUPS"}
	// endValue are words after a value that leave it one.
	endValue = []string{"NOT", "END", "ASC", "DESC", "ISNULL", "NOTNULL", "PRECEDING", "FOLLOWING", "SECOND", "MINUTE", "HOUR", "DAY", "WEEK", "MONTH", "QUARTER", "YEAR"}
	// afterTable are what can stand after a table that has no other name.
	afterTable = []string{
		"WHERE", "ON", "USING", "JOIN", "INNER", "LEFT", "RIGHT", "FULL", "CROSS", "NATURAL", "STRAIGHT_JOIN", "GROUP", "HAVING",
		"ORDER", "LIMIT", "OFFSET", "FETCH", "UNION", "EXCEPT", "INTERSECT", "WINDOW", "FOR", "LOCK", "INDEXED", "NOT", "USE",
		"FORCE", "IGNORE", "PARTITION", "TABLESAMPLE",
	}
)

// Select reads columns of the rows into another struct, or into one value a row:
// what is written between SELECT and FROM, a constant, with values in place of ?.
// Every column needs a field in R, by the name it has after AS.
//
//	type Contact struct{ Name, Phone string }
//
//	list, err := q.Select[Contact](ctx, "name, COALESCE(phone, '') AS phone")
//	hosps, err := q.Select[string](ctx, "DISTINCT hosp")
//
// After GroupBy it reads a row for each group, and columns holds the totals only.
// OrderBy also takes a name given with AS. After Join the columns can be those of
// every table of the query. A UNION is written whole,
// for db.Select.
func (t Table[T]) Select[R any](ctx context.Context, columns constSQL, args ...any) ([]R, error) {
	query, args, err := t.into(reflect.TypeFor[R](), columns, args, false)
	if err != nil {
		return nil, err
	}
	return Select[R](ctx, t.db, query, args...)
}

// Get is Select for the one row there is, such as a total. No row is
// ErrNoRows and more than one is ErrManyRows.
//
//	type Sums struct{ Visits, Price int64 }
//
//	s, err := q.Get[Sums](ctx, "COUNT(*) AS visits, COALESCE(SUM(price), 0) AS price")
//
// Most totals of no rows are NULL, which an int64 cannot hold: write COALESCE, or
// read them into a pointer.
func (t Table[T]) Get[R any](ctx context.Context, columns constSQL, args ...any) (R, error) {
	query, args, err := t.into(reflect.TypeFor[R](), columns, args, true)
	if err != nil {
		return *new(R), err
	}
	return Get[R](ctx, t.db, query, args...)
}

// Into is Select by its first name.
//
// Deprecated: use Select. v0.11.0 removes it.
func (t Table[T]) Into[R any](ctx context.Context, columns constSQL, args ...any) ([]R, error) {
	return t.Select[R](ctx, columns, args...)
}

// IntoOne is Get by its first name.
//
// Deprecated: use Get. v0.11.0 removes it.
func (t Table[T]) IntoOne[R any](ctx context.Context, columns constSQL, args ...any) (R, error) {
	return t.Get[R](ctx, columns, args...)
}

// GroupBy makes one row of all rows alike in these columns of T, "hosp" or several
// with a comma, for Select and Get, which read them before the totals unless they
// are written there:
//
//	type HospTotal struct {
//		Hosp   string
//		Visits int64
//	}
//
//	totals, err := db.From[Visit]().Gte("day", from).GroupBy("hosp").
//		OrderBy("visits DESC").Select[HospTotal](ctx, "COUNT(*) AS visits")
//
// It takes a name that Select gives with AS too, to group by an expression:
//
//	q.GroupBy("year").Select[YearTotal](ctx, "EXTRACT(YEAR FROM day) AS year, COUNT(*) AS n")
//
// For columns that a client picks use Group, and for one row of each group FirstPer.
func (t Table[T]) GroupBy(columns constSQL) Table[T] {
	var terms []term
	for part := range strings.SplitSeq(string(columns), ",") {
		terms = append(terms, term{column: strings.TrimSpace(part)})
	}
	return t.grouped("GroupBy", terms)
}

// Group is GroupBy with the columns a client picked from a list, from orm.GroupBy.
// Those not picked keep their zero value in R.
//
//	by := orm.GroupBy(input, "hosp", "ward")
//	totals, err := q.Group(by).Sort(by.Sort(sort, "visits")).Select[Total](ctx, "COUNT(*) AS visits")
func (t Table[T]) Group(by Group) Table[T] {
	if by.order.err != nil {
		return t.failed(by.order.err)
	}
	if len(by.order.terms) == 0 {
		return t.failed(errors.New("orm: a Group comes from orm.GroupBy"))
	}
	return t.grouped("Group", by.order.terms)
}

func (t Table[T]) grouped(what string, terms []term) Table[T] {
	m, err := t.model()
	if err != nil {
		return t.failed(err)
	}
	if t.first {
		return t.failed(fmt.Errorf("orm: %s does not go with FirstPer; write totals of its rows as a whole query for db.Select", what))
	}
	group := slices.Clone(t.group)
	var named []string
	for _, g := range terms {
		ci, ok := m.byName[strings.ToLower(g.column)]
		if g.column != "" && !ok && !isColumnName(g.column) {
			return t.failed(fmt.Errorf("orm: %s takes columns, and names that Select gives with AS, not %q; for an expression write GroupBy(\"year\") and Select(ctx, \"YEAR(day) AS year, COUNT(*) AS n\")", what, g.column))
		}
		if err := m.knows(g.column); err != nil {
			return t.failed(fmt.Errorf("%w (in %s)", err, what))
		}
		if !ok && (g.column == "" || strings.Contains(g.column, ".")) {
			return t.failed(fmt.Errorf("orm: %s: %q is not a column of %s", what, g.column, m.typ))
		}
		if !ok {
			named = append(named, g.column)
		} else if !slices.Contains(group, ci) {
			group = append(group, ci)
		}
	}
	t.group = group
	if len(named) > 0 {
		other := unread{}
		if t.other != nil {
			other = *t.other
		}
		other.group = slices.Concat(other.group, named)
		t.other = &other
	}
	return t
}

// grouping reports whether there is a GroupBy or Group.
func (t Table[T]) grouping() bool {
	return !t.first && len(t.group) > 0 || t.other != nil && len(t.other.group) > 0
}

// Having keeps the groups of GroupBy that meet condition, written as for Where:
//
//	q.GroupBy("hosp").Having("COUNT(*) >= ?", 10)
func (t Table[T]) Having(condition constSQL, args ...any) Table[T] {
	t.having.Add(condition, args...)
	return t
}

func (t Table[T]) into(to reflect.Type, columns constSQL, args []any, single bool) (constSQL, []any, error) {
	if t.db == nil {
		return "", nil, errNoFrom
	}
	if t.err != nil {
		return "", nil, t.err
	}
	if err := softDelete[T](); err != nil {
		return "", nil, err
	}
	m, err := modelIn[T](t.from())
	if err != nil {
		return "", nil, err
	}
	d := t.db.dialect
	var p *pick
	if t.first {
		if p, _, err = t.picks(); err != nil {
			return "", nil, err
		}
		t.first, t.group = false, nil
	}
	grouped := t.grouping()
	var named []string
	if grouped && t.other != nil {
		named = t.other.group
	}
	r, nulls, err := m.readColumns(d, string(columns), args, grouped, named)
	if err != nil {
		return "", nil, fmt.Errorf("%w (in the columns %q)", err, string(columns))
	}
	if p != nil {
		return t.firstInto(to, m, p, r, nulls, args, single)
	}
	if single && (t.limit != 0 || t.offset != 0) {
		return "", nil, errors.New("orm: Get reads the one row there is and takes no Limit or Offset")
	}
	if t.offset > 0 && t.limit == 0 {
		return "", nil, errOffset
	}
	if !grouped && !t.having.Empty() {
		return "", nil, errors.New("orm: Having needs GroupBy; Where is for the rows")
	}
	if err := t.oneValue(m, r); err != nil {
		return "", nil, err
	}
	if err := t.oneInGroup(m, r, t.having); err != nil {
		return "", nil, err
	}
	if err := m.checkJoined(d, t.having); err != nil {
		return "", nil, err
	}
	lock, err := t.lockSQL()
	if err != nil {
		return "", nil, err
	}
	if lock != "" && (grouped || r.totals || r.distinct) {
		return "", nil, errors.New("orm: a total, a group or DISTINCT is no row that ForUpdate or ForShare could lock; lock the rows with All first")
	}
	order, err := t.intoOrder(m, r)
	if err != nil {
		return "", nil, err
	}

	var group, list []string
	for _, ci := range t.group {
		group = append(group, m.cols[ci].quoted.in(d))
		if !slices.Contains(r.plain, ci) {
			list = append(list, m.cols[ci].quoted.in(d))
			if m.cols[ci].left {
				nulls = append(nulls, bareName(m.cols[ci].name))
			}
		}
	}
	if err := checkNulls(to, nulls); err != nil {
		return "", nil, err
	}
	for _, at := range r.grouped {
		group = append(group, strconv.Itoa(len(list)+at))
	}
	if r.text != "" {
		list = append(list, r.text)
	}
	query, where, _, err := tableQuery[T](t.from(), strings.Join(list, ", "), []Filter{t.where})
	if err != nil {
		return "", nil, err
	}
	args = append(slices.Clone(args), where...)
	if grouped {
		query += " GROUP BY " + strings.Join(group, ", ")
	}
	if !t.having.Empty() {
		query += " HAVING ?"
		args = append(args, t.having)
	}
	if len(order.terms) > 0 {
		query += " ORDER BY ?"
		args = append(args, order)
	}
	switch {
	case single:
		query += " LIMIT 2"
	case t.limit > 0:
		if err := checkAfter(order, []Filter{t.where}); err != nil {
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

// firstInto is into for FirstPer.
func (t Table[T]) firstInto(to reflect.Type, m *model, p *pick, r *readList, nulls []string, args []any, single bool) (constSQL, []any, error) {
	if err := checkNulls(to, nulls); err != nil {
		return "", nil, err
	}
	switch {
	case single && (t.limit != 0 || t.offset != 0):
		return "", nil, errors.New("orm: Get reads the one row there is and takes no Limit or Offset")
	case t.offset > 0 && t.limit == 0:
		return "", nil, errOffset
	case t.on != nil && (r.totals || r.distinct || r.window):
		return "", nil, errors.New("orm: a total, DISTINCT or OVER does not go with FirstPer and a join; write the whole query for db.Select")
	case t.on != nil:
		query, args, err := t.ofJoin(p, m, r.text, r.names, args)
		if err != nil {
			return "", nil, err
		}
		if single {
			t.limit = 2
		}
		query, args = t.cut(query, args)
		return query, args, nil
	}
	if r.totals {
		t.order = Order{}
	}
	if err := t.oneValue(m, r); err != nil {
		return "", nil, err
	}
	order, err := t.intoOrder(m, r)
	if err != nil {
		return "", nil, err
	}
	text, where, _, err := t.rows(p, r.text)
	if err != nil {
		return "", nil, err
	}
	args = append(slices.Clone(args), where...)
	if len(order.terms) > 0 {
		text += " ORDER BY ?"
		args = append(args, order)
	}
	if single {
		return constSQL(text + " LIMIT 2"), args, nil
	}
	query, args := t.cut(constSQL(text), args)
	return query, args, nil
}

// oneValue refuses a column that has no one value in a group or a total. MariaDB
// and SQLite would answer with that of any one row.
func (t Table[T]) oneValue(m *model, r *readList) error {
	if !t.grouping() && !r.totals {
		return nil
	}
	if !t.grouping() && (len(t.order.terms) > 0 || t.limit > 0) {
		return errors.New("orm: a total without GroupBy is one row, which takes no OrderBy or Limit; use Get")
	}
	if t.byKey(m) {
		return nil
	}
	for _, ci := range r.cols {
		if !t.oneOfGroup(m, ci) {
			return fmt.Errorf("orm: column %s has many values in a total; add it to GroupBy, or write MAX(%[1]s) or the like, or the whole query for db.Select", m.cols[ci].name)
		}
	}
	if len(r.others) > 0 {
		return fmt.Errorf("orm: %s has no field for %q, which may have many values in a total; add the field and name it in GroupBy, write MAX(%[2]s) or the like, or the whole query for db.Select", m.typ, r.others[0])
	}
	if r.all {
		return errors.New("orm: * has many values in a total; name the columns in GroupBy")
	}
	return nil
}

// byKey reports whether each group is one row, as the primary key is in GroupBy.
func (t Table[T]) byKey(m *model) bool {
	return len(m.pk) > 0 && !slices.ContainsFunc(m.pk, func(ci int) bool { return !slices.Contains(t.group, ci) })
}

// oneOfGroup reports whether the column has one value in each group: it is in
// GroupBy, or the whole key of its table is.
func (t Table[T]) oneOfGroup(m *model, ci int) bool {
	if slices.Contains(t.group, ci) {
		return true
	}
	if m.tables == nil {
		return false
	}
	own := func(k int) bool { return m.cols[k].at == m.cols[ci].at }
	return !slices.ContainsFunc(m.pk, func(k int) bool { return own(k) && !slices.Contains(t.group, k) })
}

// oneInGroup is oneValue for the conditions of Having. SQLite would compare the
// value of any one row of the group.
func (t Table[T]) oneInGroup(m *model, r *readList, having Filter) error {
	if t.byKey(m) {
		return nil
	}
	d := t.db.dialect
	for _, c := range having.conds {
		if c.typed {
			var err error
			if c, err = c.written(d); err != nil {
				return err
			}
		}
		for _, v := range c.args {
			if f, ok := asFragment(v); ok && f.kind == filterFragment {
				if err := t.oneInGroup(m, r, f.filter); err != nil {
					return err
				}
			}
		}
		if p, err := parseCached(d, string(c.text), false); err != nil {
			return err
		} else if p.loose {
			return errors.New("orm: the parentheses of Having do not match")
		}
		l := &listReader{d: d, m: m, r: &readList{}}
		l.scan(l.tokens(string(c.text)), true)
		for _, ci := range l.r.cols {
			if !t.oneOfGroup(m, ci) {
				return fmt.Errorf("orm: Having(%q): column %s has many values in a group; write MAX(%[2]s) or the like, or use Where for a condition on the rows", string(c.text), m.cols[ci].name)
			}
		}
		for _, name := range l.r.others {
			if !slices.ContainsFunc(r.renamed, func(s string) bool { return strings.EqualFold(s, name) }) {
				return fmt.Errorf("orm: Having(%q): %s has no field for %q, which may have many values in a group; write MAX(%[3]s) or the like, or use Where for a condition on the rows", string(c.text), m.typ, name)
			}
		}
	}
	return nil
}

// intoOrder is the order of a Select: by what it reads, or by any column when each
// row stands for itself. With Limit it goes on until no two rows are alike.
func (t Table[T]) intoOrder(m *model, r *readList) (Order, error) {
	order := t.order
	grouped := t.grouping()
	known := make([]string, 0, len(r.names)+len(t.group))
	for _, name := range r.names {
		if name != "" {
			known = append(known, name)
		}
	}
	for _, ci := range t.group {
		known = append(known, m.cols[ci].name)
	}
	if m.tables != nil {
		for _, ci := range t.group {
			known = append(known, bareName(m.cols[ci].name))
		}
		for _, ci := range r.plain {
			known = append(known, m.cols[ci].name)
		}
	}
	for _, o := range order.terms {
		if o.expr == nil {
			continue
		}
		if grouped || r.distinct {
			return Order{}, errors.New("orm: OrderExpr does not go with GroupBy or DISTINCT; read the expression with AS and name it in OrderBy")
		}
		l := &listReader{d: t.db.dialect, m: m, r: &readList{}}
		var twice string
		if l.anyName(l.tokens(string(o.expr.text)), func(name string, bare bool) bool {
			twice = name
			return bare && slices.ContainsFunc(r.renamed, func(s string) bool { return strings.EqualFold(s, name) })
		}) {
			return Order{}, fmt.Errorf("orm: OrderExpr(%q): %s is a column and a name given with AS, and databases differ in which they take; give it another name, or write the table before it", string(o.expr.text), twice)
		}
	}
	if t.other != nil || grouped || r.distinct {
		order.terms = slices.Clone(order.terms)
		for i, o := range order.terms {
			if o.expr != nil {
				continue
			}
			at := slices.IndexFunc(known, func(name string) bool { return strings.EqualFold(name, o.column) })
			ci, own := m.byName[strings.ToLower(o.column)]
			switch {
			case at >= 0:
				order.terms[i].column = known[at]
			case own && !grouped && !r.distinct:
				order.terms[i].column = m.cols[ci].name
			default:
				if !grouped && !r.distinct && !isColumnName(o.column) {
					return Order{}, t.other.order
				}
				return Order{}, fmt.Errorf("orm: cannot sort by %q, which is not read; name it in GroupBy or in the columns, with AS for an expression", o.column)
			}
		}
	}
	if t.limit == 0 {
		return order, nil
	}
	if r.distinct {
		if r.all {
			return Order{}, errors.New("orm: DISTINCT * with Limit; name the columns")
		}
		order.terms = slices.Clone(order.terms)
		for i := range r.names {
			order.terms = append(order.terms, term{at: i + 1})
		}
		return order, nil
	}
	last := m.pk
	if grouped {
		last = t.group
	}
	if !grouped && len(order.terms) == 0 && len(last) == 0 {
		return m.keyOrder()
	}
	terms := slices.Clone(order.terms)
	desc := len(terms) > 0 && terms[len(terms)-1].desc
	for _, at := range r.grouped {
		if name := r.names[at-1]; !slices.ContainsFunc(terms, func(o term) bool { return o.column == name }) {
			terms = append(terms, term{column: name, desc: desc})
		}
	}
	for _, ci := range last {
		name := m.cols[ci].name
		if slices.ContainsFunc(r.renamed, func(s string) bool { return strings.EqualFold(s, name) }) {
			name = m.table + "." + name
		}
		if !slices.ContainsFunc(terms, func(o term) bool { return o.column == name }) {
			terms = append(terms, term{column: name, desc: desc})
		}
	}
	order.terms = terms
	return order, nil
}

// readList is what stands between SELECT and FROM.
type readList struct {
	text string
	// names has an entry for each column that is read: its name, or "" when
	// it has none that is written there.
	names []string
	// renamed are the names given with AS.
	renamed []string
	// plain are the columns of the table that are read as they are.
	plain []int
	// cols are the columns of the table that stand outside a total.
	cols []int
	// others are names there that are no column of T.
	others []string
	// grouped are the places, counted from 1, of the names that GroupBy has.
	grouped  []int
	totals   bool
	distinct bool
	window   bool
	all      bool
}

// readColumns reads text, and gives the names of the columns in it that a LeftJoin or
// RightJoin can leave NULL. named are the names in GroupBy that are no columns.
func (m *model) readColumns(d Dialect, text string, args []any, grouped bool, named []string) (r *readList, nulls []string, err error) {
	r = &readList{text: strings.TrimSpace(text)}
	if r.text == "" && len(named) > 0 {
		return nil, nil, notNamed(m, named[0])
	}
	if r.text == "" {
		if !grouped {
			return nil, nil, errors.New("orm: Select needs the columns to read")
		}
		if len(args) > 0 {
			return nil, nil, fmt.Errorf("orm: %d values given for no columns", len(args))
		}
		return r, nil, nil
	}
	if strings.Contains(text, "--") || strings.Contains(text, "/*") || d.kind == kindMySQL && strings.Contains(text, "#") {
		return nil, nil, errors.New("orm: a comment could hide what comes after it")
	}
	if named, err := namedMode(args); named || err != nil {
		return nil, nil, errors.New("orm: Select takes ? placeholders, not @name")
	}
	p, err := parseCached(d, text, false)
	if err != nil {
		return nil, nil, err
	}
	switch {
	case p.style == styleDollar:
		return nil, nil, errors.New("orm: use ? placeholders")
	case p.loose:
		return nil, nil, errors.New("orm: the parentheses do not match")
	case len(args) != len(p.params):
		return nil, nil, fmt.Errorf("orm: %d values given for %d placeholders", len(args), len(p.params))
	}
	if err := m.checkFilters(d, args); err != nil {
		return nil, nil, err
	}
	if _, err := m.checkText(d, text); err != nil {
		return nil, nil, err
	}
	read := text
	if !singleValues(args) {
		if read, _, err = p.build(d, func(i int, _ string) (any, error) { return args[i], nil }); err != nil {
			return nil, nil, err
		}
	}
	l := &listReader{d: d, m: m, r: r, groups: named}
	if err := l.list(read); err != nil {
		return nil, nil, err
	}
	if len(named) > 0 {
		if err := l.checkNamed(); err != nil {
			return nil, nil, err
		}
	}
	if r.distinct && grouped {
		return nil, nil, errors.New("orm: DISTINCT with GroupBy; the groups are distinct as they are")
	}
	return r, l.nulls, nil
}

type listReader struct {
	d Dialect
	m *model
	r *readList
	// nulls are the names of columns read as they are that can be NULL by a join.
	nulls []string
	// groups are the names in GroupBy that are no columns.
	groups []string
	// sums is the name of one of them that is given to a total or a window.
	sums string
}

func notNamed(m *model, name string) error {
	return fmt.Errorf("orm: GroupBy: %q is not a column of %s, and Select gives no expression that name with AS", name, m.typ)
}

// checkNamed looks for every name that GroupBy has.
func (l *listReader) checkNamed() error {
	if l.sums != "" {
		return fmt.Errorf("orm: GroupBy: %s has a total or OVER in it, which is made of the groups", l.sums)
	}
	if l.r.all {
		return fmt.Errorf("orm: GroupBy: %s is an expression, whose place among the columns * would move; name the columns", l.groups[0])
	}
	for _, name := range l.groups {
		n := 0
		for _, at := range l.r.grouped {
			if strings.EqualFold(l.r.names[at-1], name) {
				n++
			}
		}
		switch {
		case n == 0:
			return notNamed(l.m, name)
		case n > 1:
			return fmt.Errorf("orm: GroupBy: two columns have the name %s", name)
		}
	}
	return nil
}

// listToken is a word, or a value ('v'), a parenthesis with the text in it ('(')
// or a sign.
type listToken struct {
	kind   byte
	quoted bool
	text   string
}

func (t listToken) is(words ...string) bool {
	return t.kind == 'w' && !t.quoted && slices.ContainsFunc(words, func(w string) bool { return strings.EqualFold(w, t.text) })
}

func (l *listReader) tokens(text string) []listToken {
	var out []listToken
	for i := 0; i < len(text); {
		c, from := text[i], i
		switch {
		case strings.IndexByte(asciiSpace, c) >= 0:
			i++
		case c == '(':
			i = l.closing(text, i)
			out = append(out, listToken{kind: '(', text: text[from+1 : i-1]})
		case c == '[' && l.d.kind == kindSQLite:
			i += strings.IndexByte(text[i:], ']') + 1
			out = append(out, listToken{kind: 'w', quoted: true, text: text[from+1 : i-1]})
		case c == '`' && l.d.kind != kindPostgres || c == '"' && l.d.kind != kindMySQL:
			i, _ = skipQuoted(text, i, c, false)
			out = append(out, listToken{kind: 'w', quoted: true, text: strings.ReplaceAll(text[from+1:i-1], string([]byte{c, c}), string(c))})
		case isIdentStart(c):
			for i < len(text) && isIdent(text[i]) {
				i++
			}
			out = append(out, listToken{kind: 'w', text: text[from:i]})
		default:
			if i = l.value(text, i); i > from {
				out = append(out, listToken{kind: 'v'})
				continue
			}
			i++
			out = append(out, listToken{kind: c})
		}
	}
	return out
}

// value is the end of the text, number or placeholder at i, or i when there is none.
func (l *listReader) value(text string, i int) int {
	switch c := text[i]; {
	case c == '\'':
		i, _ = skipString(text, i, l.d.kind)
	case c == '"':
		i, _ = skipQuoted(text, i, '"', true)
	case c == '$' && l.d.kind == kindPostgres && (i == 0 || !isIdent(text[i-1])):
		if end, ok := skipDollarQuote(text, i); ok {
			i = end
		}
	case c == '?':
		i++
	case isDigit(c):
		for i < len(text) && text[i] != '$' && (isIdent(text[i]) || text[i] == '.') {
			i++
		}
	}
	return i
}

// closing is the end of the parenthesis that opens at i. The text has been
// parsed, so there is one.
func (l *listReader) closing(text string, i int) int {
	for depth := 0; i < len(text); {
		switch c := text[i]; {
		case c == '(':
			depth++
			i++
		case c == ')':
			depth--
			i++
			if depth == 0 {
				return i
			}
		case c == '`' && l.d.kind != kindPostgres || c == '"' && l.d.kind != kindMySQL:
			i, _ = skipQuoted(text, i, c, false)
		case c == '[' && l.d.kind == kindSQLite:
			i += strings.IndexByte(text[i:], ']') + 1
		case isIdentStart(c):
			for i < len(text) && isIdent(text[i]) {
				i++
			}
		default:
			i = max(l.value(text, i), i+1)
		}
	}
	return i
}

func (l *listReader) list(text string) error {
	all := l.tokens(text)
	if len(all) > 0 && all[0].is("DISTINCT") {
		if len(all) > 1 && all[1].is("ON") {
			return errors.New("orm: DISTINCT ON depends on the order; write the query for db.Select")
		}
		l.r.distinct = true
		all = all[1:]
	}
	for i, tok := range all {
		if tok.kind == ';' {
			return errors.New("orm: a ; ends the statement")
		}
		if tok.is(afterColumns...) && !(i > 0 && (all[i-1].is("AS") || all[i-1].kind == '.' || all[i-1].is("DISTINCT", "WITHIN"))) {
			return fmt.Errorf("orm: %s does not go in the columns; the other steps have methods, and a whole query is for db.Select", strings.ToUpper(tok.text))
		}
	}
	for {
		n := slices.IndexFunc(all, func(t listToken) bool { return t.kind == ',' })
		item := all
		if n >= 0 {
			item = all[:n]
		}
		if len(item) == 0 {
			return errors.New("orm: a column is missing")
		}
		if last := item[len(item)-1]; last.kind == 'w' && last.text == "" {
			return errors.New("orm: a column with an empty name")
		}
		l.item(item)
		if n < 0 {
			return nil
		}
		all = all[n+1:]
	}
}

// item is one column that is read.
func (l *listReader) item(item []listToken) {
	n, name := len(item), ""
	last := item[n-1]
	source := -1
	switch {
	case last.kind == '*' && (n == 1 || item[n-2].kind == '.'):
		l.r.all = true
	case last.kind == 'w' && n > 2 && item[n-2].is("AS"):
		name = l.named(last)
		l.r.renamed = append(l.r.renamed, name)
		item = item[:n-2]
		source = l.source(item)
	case last.kind == 'w' && !slices.ContainsFunc(item, func(t listToken) bool { return t.kind != 'w' && t.kind != '.' }) &&
		(n == 1 || item[n-2].kind == '.'):
		name = l.named(last)
		if source = l.source(item); source >= 0 {
			l.r.plain = append(l.r.plain, source)
		}
	}
	if source >= 0 && l.m.cols[source].left {
		l.nulls = append(l.nulls, name)
	}
	l.r.names = append(l.r.names, name)
	if name == "" || !slices.ContainsFunc(l.groups, func(s string) bool { return strings.EqualFold(s, name) }) {
		l.scan(item, true)
		return
	}
	// What stands in an expression of GroupBy has one value in each group.
	l.r.grouped = append(l.r.grouped, len(l.r.names))
	cols, others, totals, window := len(l.r.cols), len(l.r.others), l.r.totals, l.r.window
	l.r.totals, l.r.window = false, false
	if l.scan(item, true); l.r.totals || l.r.window {
		l.sums = name
	}
	l.r.cols, l.r.others, l.r.totals, l.r.window = l.r.cols[:cols], l.r.others[:others], totals, window
}

// source is the column that item reads as it is, or -1.
func (l *listReader) source(item []listToken) int {
	n := len(item)
	if n == 0 || item[n-1].kind != 'w' || n > 1 && item[n-2].kind != '.' {
		return -1
	}
	table := ""
	if n > 2 {
		table = item[n-3].text
	}
	if ci, ok := l.m.lookup(table, item[n-1].text); ok {
		return ci
	}
	return -1
}

// named is a name as the database gives it back: Postgres folds one without quotes.
func (l *listReader) named(t listToken) string {
	if l.d.kind == kindPostgres && !t.quoted {
		return strings.ToLower(t.text)
	}
	return t.text
}

// scan looks for totals, and for the columns outside them: the words that stand where
// a value begins. alone is not set in a function that is not known on Postgres, which
// may make one value of many rows, and which refuses a column with many by itself.
// On the others such a column is an error here.
func (l *listReader) scan(all []listToken, alone bool) {
	at := func(i int) listToken {
		if i < 0 || i >= len(all) {
			return listToken{}
		}
		return all[i]
	}
	value := false // the token before ends a value
	for i := 0; i < len(all); i++ {
		tok, prev, next := all[i], at(i-1), at(i+1)
		column := false
		switch {
		case tok.kind == '(':
			l.parenthesis(tok.text, prev, all[i+1:], alone)
			value = true
		case tok.kind != 'w':
			value = tok.kind == 'v'
		case next.kind == '(' || next.kind == '.':
			value = false
		case prev.kind == '.':
			column = true
		case prev.kind == ':' || prev.kind == '@':
			value = true
		case tok.is("AS") || value && tok.is("RETURNING"):
			for i+1 < len(all) && all[i+1].kind != ',' {
				i++
			}
		case tok.is("ORDER", "PARTITION") && next.is("BY"):
			i++
			value = false
		case value && tok.is(endValue...):
		case value && tok.is("COLLATE", "USING", "NULLS"):
			i++
		case value && tok.is("EXCLUDE"):
			return
		case value || next.kind == 'v' && l.beforeText(tok):
			value = false
		case tok.is("CURRENT") && next.is("ROW") || tok.is("UNBOUNDED") && next.is("PRECEDING", "FOLLOWING"):
			i++
			value = true
		case tok.is("TIME") && next.is("ZONE"):
			i++
		case tok.is(beforeValue...) || l.d.kind == kindMySQL && tok.is("INTERVAL", "BINARY") ||
			tok.is("LEADING", "TRAILING", "BOTH") && next.is("FROM") || tok.is("ROWS", "RANGE", "GROUPS") && next.is("BETWEEN", "UNBOUNDED", "CURRENT"):
		case tok.is(ownValues...):
			value = true
		default:
			column = true
		}
		if column {
			value = true
			if alone {
				table := ""
				if prev.kind == '.' {
					table = at(i - 2).text
				}
				l.column(table, tok.text)
			}
		}
	}
}

// beforeText reports whether a word belongs to the text or number after it. On
// Postgres each does, as a type; on the others that can be the name of a column.
func (l *listReader) beforeText(tok listToken) bool {
	return l.d.kind == kindPostgres || tok.is(beforeValue...) || tok.is(beforeText...) || strings.HasPrefix(tok.text, "_")
}

func (l *listReader) column(table, name string) {
	if ci, ok := l.m.lookup(table, name); ok {
		l.r.cols = append(l.r.cols, ci)
	} else if l.d.kind != kindPostgres {
		l.r.others = append(l.r.others, name)
	}
}

func (l *listReader) parenthesis(text string, name listToken, after []listToken, alone bool) {
	inner := l.tokens(text)
	overWindow := window(after)
	l.r.window = l.r.window || overWindow
	switch {
	case len(inner) > 0 && inner[0].is("SELECT", "WITH"):
		if alone {
			for _, table := range l.m.names() {
				l.outer(inner, table)
			}
		}
		return
	case name.is("AGAINST"), name.is("FILTER", "GROUP") && !overWindow:
		return
	case len(inner) > 0 && name.is("EXTRACT", "TIMESTAMPDIFF", "TIMESTAMPADD", "GET_FORMAT"):
		inner = inner[1:]
	case l.d.kind == kindMySQL && name.is("CONVERT"):
		if n := slices.IndexFunc(inner, func(t listToken) bool { return t.kind == ',' }); n >= 0 {
			inner = inner[:n]
		}
	}
	if called := strings.ToUpper(name.text); name.kind == 'w' && slices.Contains(totalNames, called) && !overWindow {
		several := slices.ContainsFunc(inner, func(t listToken) bool { return t.kind == ',' })
		if !(l.d.kind == kindSQLite && several && (called == "MIN" || called == "MAX")) {
			l.r.totals = true
			return
		}
	} else if l.d.kind == kindPostgres && name.kind == 'w' && !name.is("OVER", "FILTER", "GROUP") && !overWindow && (name.quoted || !name.is(plainNames...)) {
		alone = false
	}
	l.scan(inner, alone)
}

// outer looks in a subquery for the columns of the row outside it that are written
// with the name of the table. In one that reads the table by that name they are its
// own.
func (l *listReader) outer(all []listToken, table string) {
	var names []string
	for i := 0; i < len(all); i++ {
		if all[i].kind != 'w' || !strings.EqualFold(all[i].text, table) {
			continue
		}
		var next listToken
		if i+1 < len(all) {
			next = all[i+1]
		}
		switch {
		case next.kind == '.' && i+2 < len(all) && all[i+2].kind == 'w':
			names = append(names, all[i+2].text)
			i += 2
		case next.kind != 'w' || !next.quoted && next.is(afterTable...):
			return
		}
	}
	for _, name := range names {
		l.column(table, name)
	}
	for _, tok := range all {
		if tok.kind == '(' {
			l.outer(l.tokens(tok.text), table)
		}
	}
}

// window reports whether a total is one over a window, which leaves the rows as
// they are.
func window(after []listToken) bool {
	for i, tok := range after {
		switch {
		case tok.is("OVER"):
			return true
		case tok.is("FILTER", "WITHIN", "GROUP", "RESPECT", "IGNORE", "NULLS"):
		case tok.kind == '(' && i > 0:
		default:
			return false
		}
	}
	return false
}
