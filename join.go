package orm

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"uuid"
)

var (
	errJoinPages = errors.New("orm: a CursorPage does not go with Join, where rows can share a key; use Page")
	errJoinRight = errors.New("orm: after RightJoin a row of the first table can be missing, so read with Select, or start From the other table with LeftJoin")
)

const (
	joinInner = " JOIN "
	joinLeft  = " LEFT JOIN "
	joinRight = " RIGHT JOIN "
	joinCross = " CROSS JOIN "
)

// joinedTable is a table of a query with As or Join.
type joinedTable struct {
	alias string
	typ   reflect.Type
	from  ident
	// null says that a row of the query can be without one of this table.
	null bool
}

// joinOn is the condition of a join, which is empty for a CrossJoin.
type joinOn struct {
	prev *joinOn
	cond Filter
}

// write writes the joins up to on, one for each of tables, and returns their conditions.
func (on *joinOn) write(d Dialect, b *strings.Builder, tables []joinedTable) []any {
	var args []any
	last := len(tables) - 1
	if on.prev != nil {
		args = on.prev.write(d, b, tables[:last])
	}
	b.WriteString(tables[last].from.in(d))
	if !on.cond.Empty() {
		args = append(args, on.cond)
	}
	return args
}

type joinKey struct {
	prev  *model
	next  *model
	alias string
	kind  string
	// one says that a row has at most one of next.
	one bool
}

// As gives T's table another name in the query, for conditions and columns that
// say which table they mean:
//
//	q := db.From[Patient]().As("p").Where("p.active")
//
// The name is of small letters, digits and _. As goes before Join, OrderBy and
// GroupBy, and a query with it only reads.
func (t Table[T]) As(alias constSQL) Table[T] {
	m, err := t.model()
	switch {
	case err != nil:
		return t.failed(err)
	case m.tables != nil:
		return t.failed(fmt.Errorf("orm: As(%q) goes once, before Join", string(alias)))
	case t.arranged():
		return t.failed(fmt.Errorf("orm: As(%q) goes before OrderBy and GroupBy", string(alias)))
	}
	if err := checkAlias(string(alias)); err != nil {
		return t.failed(err)
	}
	t.named = m.start(string(alias))
	return t
}

// Join reads the rows of T's table together with those of J's that meet on, a
// constant with ? for its values. alias is the name of J's table in the query, and
// with "" the table goes by its own:
//
//	type Row struct{ HN, Name, Ward string }
//
//	rows, err := db.From[Patient]().As("p").
//		Join[Admission]("a", "a.patient_id = p.id AND a.hosp = ?", hosp).
//		Where("p.active").
//		OrderBy("p.name").
//		Select[Row](ctx, "p.hn, p.name, a.ward")
//
// There is a row for every pair that meets on: a patient with two admissions is
// there twice, in All, Count and Page too. To ask only whether there is one use
// EXISTS in a Where. All, First and One read the columns of T; Select reads those of
// every table.
//
// A column that two tables have is written with the name of its table. A name after
// that of a table which has no field in its struct is an error, and so is an on that
// does not compare J's table with one before it, as every row would meet every other.
//
// Join goes before OrderBy and GroupBy. Update, Delete, ForUpdate and a CursorPage do not
// go with it.
func (t Table[T]) Join[J any](alias, on constSQL, args ...any) Table[T] {
	return t.join("Join", joinInner, reflect.TypeFor[J](), string(alias), on, args)
}

// LeftJoin is Join that keeps the rows of T without a partner, with NULL in the
// columns of J. Select reads such a column into a field that can be NULL, a pointer or
// a sql.Null, or as COALESCE(a.ward, '-') AS ward. A condition on J belongs in on: in
// Where it leaves out the rows without a partner.
func (t Table[T]) LeftJoin[J any](alias, on constSQL, args ...any) Table[T] {
	return t.join("LeftJoin", joinLeft, reflect.TypeFor[J](), string(alias), on, args)
}

// RightJoin is Join that keeps the rows of J without a partner, with NULL in the
// columns of the tables before it. As a row of T can be missing then, All, Each,
// First, One and Page are errors: read with Select, or start From J and use LeftJoin,
// which finds the same rows. SQLite has it since 3.39.
func (t Table[T]) RightJoin[J any](alias, on constSQL, args ...any) Table[T] {
	return t.join("RightJoin", joinRight, reflect.TypeFor[J](), string(alias), on, args)
}

// CrossJoin puts every row of J with every row there is, for a table of all
// combinations, such as each ward on each day. A thousand rows with a thousand
// others are a million.
func (t Table[T]) CrossJoin[J any](alias constSQL) Table[T] {
	return t.join("CrossJoin", joinCross, reflect.TypeFor[J](), string(alias), "", nil)
}

// WhereIf is Where when ok is true, and leaves the query as it is when not, for a
// search whose fields may be empty:
//
//	q := db.From[Patient]().Eq("hosp", hosp).
//		WhereIf(name != "", "name = ?", name).
//		WhereIf(req.Ward != nil, "ward = ?", req.Ward)
//
// The values are made in both cases, so give a pointer as it is: *req.Ward stops the
// program when it is nil. When every condition was left out, One, Update and Delete
// are ErrNoCondition, and the others read the whole table.
func (t Table[T]) WhereIf(ok bool, condition constSQL, args ...any) Table[T] {
	if ok {
		t.where.Where(condition, args...)
	}
	return t
}

func (t Table[T]) join(what, kind string, typ reflect.Type, alias string, on constSQL, args []any) Table[T] {
	if t.db == nil {
		return t.failed(errNoFrom)
	}
	fail := func(err error) Table[T] { return t.failed(fmt.Errorf("orm: %s(%q): %w", what, alias, err)) }
	m, err := t.model()
	if err != nil {
		return t.failed(err)
	}
	next, err := modelOf(typ)
	if err != nil {
		return t.failed(err)
	}
	if err := next.softDelete(); err != nil {
		return t.failed(err)
	}
	if t.arranged() {
		return fail(errors.New("it goes before OrderBy, GroupBy and FirstPer"))
	}
	given := alias
	if alias == "" {
		alias = bareName(next.table)
	} else if err := checkAlias(alias); err != nil {
		return t.failed(err)
	}
	if m.tables == nil {
		m = m.start("")
	}
	if m.tableNamed(alias) >= 0 {
		return fail(fmt.Errorf("the query has a table %s already; give this one another name", alias))
	}
	before := m
	m = before.with(next, given, kind, false)
	if kind == joinCross {
		t.named, t.on = m, &joinOn{prev: t.on}
		return t
	}
	used, tokens, err := m.readText(t.db.dialect, string(on))
	if err != nil {
		return fail(err)
	}
	if last := len(m.tables) - 1; !slices.Contains(used, last) || !slices.ContainsFunc(used, func(i int) bool { return i < last }) {
		return fail(fmt.Errorf("the condition %q must compare a column of %s with one of another table, each with the name of its table, or every row meets every other", string(on), alias))
	}
	if kind != joinRight && m.settles(t.db.dialect, tokens, args) {
		m = before.with(next, given, kind, true)
	}
	t.named = m
	t.on = &joinOn{prev: t.on, cond: Where(on, args...)}
	return t
}

func checkAlias(alias string) error {
	for i := range len(alias) {
		if c := alias[i]; c != '_' && (c < 'a' || c > 'z') && (i == 0 || !isDigit(c)) {
			return fmt.Errorf("orm: %q is no name for a table in a query; use small letters, digits and _", alias)
		}
	}
	if alias == "" {
		return errors.New("orm: a table in a query needs a name")
	}
	return nil
}

// arranged reports whether there is an order or a group already.
func (t Table[T]) arranged() bool {
	return len(t.order.terms) > 0 || t.first || t.grouping()
}

// model is T's model, with the table or the joins the query has.
func (t Table[T]) model() (*model, error) {
	if t.named != nil {
		return t.named, nil
	}
	return modelOf(reflect.TypeFor[T]())
}

// joined refuses As and Join for what does not only read.
func (t Table[T]) joined(what string) error {
	if t.named != nil && t.named.tables != nil {
		return fmt.Errorf("orm: %s does not go with As or Join", what)
	}
	return nil
}

// readable refuses to read rows of T that can be missing.
func (t Table[T]) readable() error {
	if t.on != nil && t.named.tables[0].null {
		return errJoinRight
	}
	return nil
}

func (t Table[T]) lockSQL() (string, error) {
	if t.lock != (rowLock{}) && t.on != nil {
		return "", errors.New("orm: ForUpdate and ForShare do not go with Join; lock the rows of one table with a query of its own")
	}
	return t.lock.sql(t.db.dialect)
}

// start is m as the first table of a query, under the name alias or its own.
func (m *model) start(alias string) *model {
	key := joinKey{prev: m, alias: alias}
	if s, ok := models.Load(key); ok {
		return s.(*model)
	}
	s := &model{typ: m.typ, softCol: m.softCol, byName: map[string]int{}, quoted: m.quoted}
	if alias == "" {
		alias = bareName(m.table)
	} else {
		s.quoted = m.quoted.as(alias)
	}
	s.table = alias
	s.add(m, joinedTable{alias: alias, typ: m.typ})
	s.ties = s.pk
	columns := func(d Dialect) string {
		names := make([]string, len(s.cols))
		for i, c := range s.cols {
			names[i] = c.quoted.in(d)
		}
		return "SELECT " + strings.Join(names, ", ") + " FROM " + s.quoted.in(d)
	}
	s.sel = ident{ansi: columns(Postgres), mysql: columns(MySQL)}
	actual, _ := models.LoadOrStore(key, s)
	return actual.(*model)
}

// with is m and one more table.
func (m *model) with(next *model, alias, kind string, one bool) *model {
	key := joinKey{prev: m, next: next, alias: alias, kind: kind, one: one}
	if j, ok := models.Load(key); ok {
		return j.(*model)
	}
	j := *m
	j.cols, j.pk, j.tables = slices.Clone(m.cols), slices.Clone(m.pk), slices.Clone(m.tables)
	j.byName = make(map[string]int, len(m.byName)+2*len(next.cols))
	if kind == joinRight {
		for i := range j.cols {
			j.cols[i].left = true
		}
		for i := range j.tables {
			j.tables[i].null = true
		}
	}
	for i, c := range j.cols {
		j.byName[strings.ToLower(c.name)] = i
	}
	from, on := next.quoted, " ON ?"
	if alias == "" {
		alias = bareName(next.table)
	} else {
		from = from.as(alias)
	}
	if kind == joinCross {
		on = ""
	}
	j.add(next, joinedTable{alias: alias, typ: next.typ, null: kind == joinLeft, from: ident{ansi: kind + from.ansi + on, mysql: kind + from.mysql + on}})
	j.ties = m.ties
	if !one {
		j.ties = slices.Concat(m.ties, j.pk[len(m.pk):])
	}
	actual, _ := models.LoadOrStore(key, &j)
	return actual.(*model)
}

// add puts the columns of next after those there are, each under the name
// alias.column and, when no other table has it, under its own.
func (m *model) add(next *model, table joinedTable) {
	first := len(m.cols)
	for _, c := range next.cols {
		name := table.alias + "." + c.name
		m.byName[strings.ToLower(name)] = len(m.cols)
		m.cols = append(m.cols, column{name: name, index: c.index, of: next.typ, at: len(m.tables), left: table.null, quoted: newIdent(name)})
	}
	for _, ci := range next.pk {
		m.pk = append(m.pk, first+ci)
	}
	m.tables = append(m.tables, table)
	m.twice = map[string]bool{}
	bare := map[string]int{}
	for i, c := range m.cols {
		name := strings.ToLower(bareName(c.name))
		if _, ok := bare[name]; ok {
			m.twice[name] = true
		}
		bare[name] = i
	}
	for name, i := range bare {
		if !m.twice[name] {
			m.byName[name] = i
		}
	}
}

func (i ident) as(alias string) ident {
	return ident{ansi: i.ansi + " AS " + quoteIdent(Postgres, alias), mysql: i.mysql + " AS " + quoteIdent(MySQL, alias)}
}

// names are the names that the tables of a query go by in it.
func (m *model) names() []string {
	if m.tables == nil {
		return []string{bareName(m.table)}
	}
	names := make([]string, len(m.tables))
	for i, t := range m.tables {
		names[i] = t.alias
	}
	return names
}

func bareName(name string) string { return name[strings.LastIndexByte(name, '.')+1:] }

// asWritten is the name of a column for an order. In a query with As or Join one
// without its table stays so, as Select may give another value that name.
func (m *model) asWritten(ci int, name string) string {
	if m.tables != nil && !strings.Contains(name, ".") {
		return bareName(m.cols[ci].name)
	}
	return m.cols[ci].name
}

func (m *model) tableNamed(name string) int {
	return slices.IndexFunc(m.tables, func(t joinedTable) bool { return strings.EqualFold(t.alias, name) })
}

// lookup is the column name, written after table when that is not empty.
func (m *model) lookup(table, name string) (int, bool) {
	if m.tables != nil && table != "" {
		name = table + "." + name
	}
	ci, ok := m.byName[strings.ToLower(name)]
	return ci, ok
}

// field is the type of a column's field.
func (m *model) field(ci int) reflect.Type {
	typ := m.typ
	if of := m.cols[ci].of; of != nil {
		typ = of
	}
	return typ.FieldByIndex(m.cols[ci].index).Type
}

// knows refuses a column that no table or more than one of a joined query has.
func (m *model) knows(name string) error {
	if m.tables == nil {
		return nil
	}
	if m.twice[strings.ToLower(name)] {
		return fmt.Errorf("orm: more than one table of the query has a column %s; write the name of its table before it, as in %q", name, m.tables[0].alias+"."+name)
	}
	if n := strings.LastIndexByte(name, '.'); n > 0 {
		if at := m.tableNamed(name[:n]); at < 0 {
			return fmt.Errorf("orm: the query has no table %s", name[:n])
		} else if _, ok := m.byName[strings.ToLower(name)]; !ok {
			return fmt.Errorf("orm: %s has no field for column %s", m.tables[at].typ, name)
		}
	}
	return nil
}

// checkText is knows for the columns in text that are written after the name
// of a table of the query. used are the tables it names. A subquery has names of
// its own and is left to the database.
func (m *model) checkText(d Dialect, text string) (used []int, err error) {
	if m.tables == nil {
		return nil, nil
	}
	used, _, err = m.readText(d, text)
	return used, err
}

// readText is checkText that also gives what text is made of.
func (m *model) readText(d Dialect, text string) (used []int, tokens []listToken, err error) {
	if p, err := parseCached(d, text, false); err != nil {
		return nil, nil, err
	} else if p.loose {
		return nil, nil, errors.New("orm: the parentheses do not match")
	}
	l := &listReader{d: d, m: m}
	tokens = l.tokens(text)
	used, err = l.tablesIn(tokens, nil, true)
	return used, tokens, err
}

// rowKey are the columns that tell the rows apart, for an order.
func (m *model) rowKey() []int {
	if m.tables == nil {
		return m.pk
	}
	return m.ties
}

// settles reports whether on, the condition of the last table, finds at most one row of it for
// each row before: every column of its primary key equals a column of a table before it or, on
// Postgres, one value. Its key
// then says nothing more in an order, where every column costs the database time. What is not
// plainly so is false, which costs that time only.
func (m *model) settles(d Dialect, on []listToken, args []any) bool {
	last := len(m.tables) - 1
	values := d.kind == kindPostgres && !slices.ContainsFunc(args, func(arg any) bool { return !oneValue(arg) })
	var key [8]int
	found := key[:0]
	for len(on) > 0 {
		end := slices.IndexFunc(on, func(tok listToken) bool { return tok.is("AND") })
		if end < 0 {
			end = len(on)
		}
		part := on[:end]
		on = on[min(end+1, len(on)):]
		// OR, BETWEEN and CASE give an AND beside them another meaning, as || does on MySQL.
		for i, tok := range part {
			named := i > 0 && part[i-1].kind == '.' || i+1 < len(part) && part[i+1].kind == '.'
			if tok.kind == 'w' && !named && !tok.is("IS", "NOT", "NULL", "TRUE", "FALSE", "IN", "LIKE") || strings.IndexByte("w(v.=<>!+-*/", tok.kind) < 0 {
				return false
			}
		}
		if len(part) == 5 && values {
			name, is, value := part[:3], part[3], part[4]
			if part[0].kind == 'v' {
				name, is, value = part[2:], part[1], part[0]
			}
			if a, ok := m.columnAt(name); ok && is.kind == '=' && value.kind == 'v' && m.cols[a].at == last && slices.Contains(m.pk, a) && !slices.Contains(found, a) {
				found = append(found, a)
			}
			continue
		}
		if len(part) != 7 || part[3].kind != '=' {
			continue
		}
		a, okA := m.columnAt(part[:3])
		b, okB := m.columnAt(part[4:])
		if !okA || !okB {
			continue
		}
		if m.cols[b].at == last {
			a, b = b, a
		}
		if m.cols[a].at == last && m.cols[b].at < last && slices.Contains(m.pk, a) && !slices.Contains(found, a) && m.sameValues(d, a, b) {
			found = append(found, a)
		}
	}
	need := 0
	for _, ci := range m.pk {
		if m.cols[ci].at == last {
			need++
		}
	}
	return len(found) == need
}

// oneValue reports whether arg is plainly one value, not a list or a condition for its ?.
func oneValue(arg any) bool {
	switch arg.(type) {
	case string, *string, int, *int, int32, *int32, int64, *int64, uuid.UUID, *uuid.UUID:
		return true
	}
	return false
}

// columnAt is the column that three tokens name, as in p.id.
func (m *model) columnAt(name []listToken) (int, bool) {
	if name[0].kind != 'w' || name[1].kind != '.' || name[2].kind != 'w' {
		return 0, false
	}
	return m.lookup(name[0].text, name[2].text)
}

// sameValues reports whether = finds at most one a, a column that is unique, for a value of b.
// Two types, and on databases other than Postgres two collations, can make it find '1' and '01',
// or two spellings of a name.
func (m *model) sameValues(d Dialect, a, b int) bool {
	bare := func(ci int) reflect.Type {
		typ := m.field(ci)
		if typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		return typ
	}
	typ := bare(a)
	return typ == bare(b) && (d.kind == kindPostgres || isInteger(typ.Kind()))
}

func (l *listReader) tablesIn(all []listToken, used []int, check bool) ([]int, error) {
	var err error
	for i, tok := range all {
		if tok.kind == '(' {
			inner := l.tokens(tok.text)
			sub := len(inner) > 0 && inner[0].is("SELECT", "WITH")
			if used, err = l.tablesIn(inner, used, check && !sub); err != nil {
				return nil, err
			}
			continue
		}
		if tok.kind != 'w' || i+2 >= len(all) || all[i+1].kind != '.' || i > 0 && all[i-1].kind == '.' {
			continue
		}
		at := l.m.tableNamed(tok.text)
		if at < 0 || i+3 < len(all) && (all[i+3].kind == '(' || all[i+3].kind == '.') {
			continue
		}
		used = append(used, at)
		if name := all[i+2]; check && name.kind == 'w' {
			if err := l.m.knows(l.m.tables[at].alias + "." + name.text); err != nil {
				return nil, err
			}
		}
	}
	return used, nil
}

// checkJoined is checkText for the conditions of f.
func (m *model) checkJoined(d Dialect, f Filter) error {
	if m.tables == nil {
		return nil
	}
	for _, c := range f.conds {
		switch {
		case c.anyOf != nil:
			// checkFilter goes through its conditions.
		case c.after != nil:
			if len(m.tables) > 1 {
				return errJoinPages
			}
		case c.typed:
			if err := m.knows(c.column); err != nil {
				return err
			}
		default:
			if _, err := m.checkText(d, string(c.text)); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkNulls refuses to read a column of a LeftJoin or RightJoin into what cannot be NULL. The
// query would work until the first row without a partner.
func checkNulls(to reflect.Type, names []string) error {
	if len(names) == 0 {
		return nil
	}
	plan := planFor(to)
	if plan.err != nil || plan.isMap {
		return nil
	}
	for _, name := range names {
		field := to
		if !plan.scalar {
			ref, ok := plan.fields[strings.ToLower(name)]
			if !ok || ref.ambiguous || ref.json || ref.nullZero {
				continue
			}
			field = plan.typ.FieldByIndex(ref.index).Type
		}
		if !canHoldNull(field) {
			return fmt.Errorf("orm: column %s of a table that LeftJoin or RightJoin can leave out is NULL in a row without a partner, which %s cannot hold; make it a pointer, tag its field orm:\"nullable\" or orm:\"nullzero\", or write COALESCE(%[1]s, ...) AS %[1]s", name, field)
		}
	}
	return nil
}
