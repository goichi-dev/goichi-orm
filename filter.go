package orm

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	posValue = iota
	posCondition
	posOrder
	posComma
	posGroup
	posSelect
	posDistinct
)

const (
	filterFragment = iota
	sortFragment
	groupFragment
)

const (
	maxLookBack = 4096

	likeOp = " LIKE ?"

	// maxPattern is the longest pattern LIKE takes on SQLite.
	maxPattern = 50_000

	// maxFolded keeps a search on D1 within its 100 values.
	maxFolded = 48
)

var (
	// ErrSort is returned when the input given to Sort names a column that is
	// not in its list, or the same one twice. It is the client's mistake: 400.
	ErrSort = errors.New("orm: cannot sort by this")

	// ErrGroup is returned when the input given to GroupBy names a column that
	// is not in its list, or the same one twice. It is the client's mistake: 400.
	ErrGroup = errors.New("orm: cannot group by this")

	conditionWords = []string{"WHERE", "AND", "OR", "NOT", "ON", "HAVING", "WHEN"}
	clauseWords    = []string{"SELECT", "FROM", "WHERE", "SET", "VALUES", "LIMIT", "OFFSET", "RETURNING"}

	// nullWords are what can make a condition true although a part of it is NULL.
	nullWords = []string{"OR", "XOR", "IS", "ISNULL", "NOTNULL", "CASE", "IF", "IIF", "IFNULL", "NVL", "COALESCE", "SELECT", "UNKNOWN"}

	likeEscaper = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)

	noText = &Filter{}

	errNoColumns  = errors.New("orm: a Search needs the columns to look in")
	errUnsearched = fmt.Errorf("%w; a Search for no text finds every row, which is not for a change", ErrNoCondition)

	errFragment = errors.New("orm: a Filter, Sort or GroupBy stands for a ? or @name, not for $1 or an Array")
)

type fragment struct {
	filter Filter
	order  Order
	kind   byte
}

func (f *fragment) writeSQL(d Dialect, b *strings.Builder, out *[]any) error {
	if f.kind != filterFragment {
		return f.order.writeSQL(d, b, out)
	}
	return f.filter.writeSQL(d, b, out)
}

// Filter is a WHERE condition put together at run time, for a search where
// each field may be left out. Pass it as the value of a placeholder:
//
//	var f orm.Filter
//	f.Where("hosp = ?", hosp)
//	if name != "" {
//		f.Where("name LIKE ?", orm.EscapeLike(name)+"%")
//	}
//	orm.Select[Patient](ctx, db, "SELECT * FROM patients WHERE ?", f)
//
// A Filter with nothing added matches every row when reading, and is
// ErrNoCondition in a statement that changes rows.
type Filter struct{ conds []cond }

type cond struct {
	text   constSQL
	args   []any
	column string
	typed  bool
	fold   bool
	after  *afterRow
	// anyOf holds conditions of which a row must meet one. It is noText for a Search
	// that was left out, which writes nothing.
	anyOf *Filter
}

// Where returns a Filter of one condition, written as for Filter.Where.
func Where(condition constSQL, args ...any) Filter {
	var f Filter
	f.Where(condition, args...)
	return f
}

// Where appends a condition; a row must meet all of them. It uses ?
// placeholders as queries do, lists included, and may hold an OR: each
// condition gets its own parentheses. The text must be a constant, so text
// from a request does not compile; values go in args. A nil compared with = and
// the like is an error, as nothing equals NULL. A Filter can be copied
// and each copy added to without changing the others.
func (f *Filter) Where(condition constSQL, args ...any) {
	f.conds = append(slices.Clip(f.conds), cond{text: condition, args: slices.Clone(args)})
}

// WhereIf is Where that is left out when ok is false, for a search form where any
// field may be empty:
//
//	f.WhereIf(name != "", "name = ?", name)
//
// The values are worked out in both cases, as those of Table.WhereIf.
func (f *Filter) WhereIf(ok bool, condition constSQL, args ...any) {
	if ok {
		f.Where(condition, args...)
	}
}

// Eq keeps the rows whose column is v. Like the methods below it quotes the
// column, which is a constant, and sends v as a value. A nil v is an error, as
// nothing equals NULL: use IsNull. In List and the functions like it, v must also
// be of the kind the field of that column holds.
func (f *Filter) Eq(column constSQL, v any) { f.compare(column, " = ?", v) }

// NotEq keeps the rows whose column is another value than v. A row with NULL
// there is left out, as in SQL.
func (f *Filter) NotEq(column constSQL, v any) { f.compare(column, " <> ?", v) }

// Gt keeps the rows whose column is greater than v.
func (f *Filter) Gt(column constSQL, v any) { f.compare(column, " > ?", v) }

// Gte keeps the rows whose column is v or greater.
func (f *Filter) Gte(column constSQL, v any) { f.compare(column, " >= ?", v) }

// Lt keeps the rows whose column is less than v.
func (f *Filter) Lt(column constSQL, v any) { f.compare(column, " < ?", v) }

// Lte keeps the rows whose column is v or less.
func (f *Filter) Lte(column constSQL, v any) { f.compare(column, " <= ?", v) }

// In keeps the rows whose column is one of values, a slice. An empty one is
// ErrEmptyList, and a nil in it an error.
func (f *Filter) In(column constSQL, values any) { f.compare(column, " IN (?)", values) }

// NotIn keeps the rows whose column is none of values, a slice. A row with NULL
// there is left out, as in SQL.
func (f *Filter) NotIn(column constSQL, values any) { f.compare(column, " NOT IN (?)", values) }

// IsNull keeps the rows whose column is NULL.
func (f *Filter) IsNull(column constSQL) { f.compare(column, " IS NULL") }

// IsNotNull keeps the rows whose column is not NULL.
func (f *Filter) IsNotNull(column constSQL) { f.compare(column, " IS NOT NULL") }

// Contains keeps the rows whose column has text in it; % and _ match only
// themselves (see EscapeLike). Whether a and A are the same is up to the
// column's collation; on Postgres they are not, see ContainsIgnoreCase. An empty text is an
// error, as every row has it: leave the condition out. No index helps this search
// but a trigram one on Postgres.
func (f *Filter) Contains(column constSQL, text string) {
	f.compare(column, likeOp, "%"+EscapeLike(text)+"%")
}

// StartsWith keeps the rows whose column begins with text, as Contains does.
func (f *Filter) StartsWith(column constSQL, text string) {
	f.compare(column, likeOp, EscapeLike(text)+"%")
}

// ContainsIgnoreCase is Contains that takes a and A, or é and É, for the same. A Postgres
// database with the locale C does so for a to z only. A trigram index (index=name:trgm) serves it on Postgres. On MySQL and
// MariaDB no index does.
func (f *Filter) ContainsIgnoreCase(column constSQL, text string) {
	f.compareFold(column, "%"+EscapeLike(text)+"%")
}

// StartsWithIgnoreCase is StartsWith that takes a and A for the same, as ContainsIgnoreCase does.
func (f *Filter) StartsWithIgnoreCase(column constSQL, text string) {
	f.compareFold(column, EscapeLike(text)+"%")
}

// Search keeps the rows that have text in one of columns, for a search box over a list:
//
//	f.Search(input, "name", "hn", "phone")
//
// It looks as ContainsIgnoreCase does, so fever finds Fever and a % or _ matches only itself, after
// taking the spaces around text away. Without a text there is no condition, and the
// list shows every row, but Update and Delete are ErrNoCondition then: they would change
// what nobody searched for. To find words in any order and column, search for each:
//
//	for word := range strings.FieldsSeq(input) {
//		f.Search(word, "first_name", "last_name")
//	}
func (f *Filter) Search(text string, columns ...constSQL) {
	text = strings.TrimSpace(text)
	if text == "" && len(columns) > 0 {
		f.conds = append(slices.Clip(f.conds), cond{anyOf: noText})
		return
	}
	found := &Filter{conds: make([]cond, 0, len(columns))}
	for _, column := range columns {
		found.conds = append(found.conds, cond{column: string(column), typed: true, fold: true, text: likeOp, args: []any{"%" + EscapeLike(text) + "%"}})
	}
	f.conds = append(slices.Clip(f.conds), cond{anyOf: found})
}

func (f *Filter) compareFold(column constSQL, pattern string) {
	f.compare(column, likeOp, pattern)
	f.conds[len(f.conds)-1].fold = true
}

func (f *Filter) compare(column, op constSQL, args ...any) {
	f.conds = append(slices.Clip(f.conds), cond{column: string(column), typed: true, text: op, args: args})
}

// written is the condition of Eq and the like as Where would take it.
func (c cond) written(d Dialect) (cond, error) {
	if strings.TrimSpace(c.column) == "" {
		return c, errors.New("orm: a condition needs its column")
	}
	if c.text == likeOp && strings.Trim(c.args[0].(string), "%") == "" {
		return c, errors.New("orm: a search for no text finds every row; leave the condition out")
	}
	if c.text == likeOp && d.kind == kindSQLite && strings.Contains(c.args[0].(string), "\x00") {
		return c, valueErr(errors.New("orm: a zero byte ends a LIKE pattern on SQLite, so this search would find other rows"))
	}
	if c.text == likeOp && d.kind == kindSQLite && !utf8.ValidString(c.args[0].(string)) {
		return c, valueErr(errors.New("orm: this search is not UTF-8, which SQLite would read as other text and find other rows"))
	}
	if c.text == likeOp && d.kind == kindSQLite && len(c.args[0].(string)) > maxPattern {
		return c, valueErr(fmt.Errorf("orm: a search on SQLite takes at most %d bytes", maxPattern))
	}
	list := strings.HasSuffix(string(c.text), "(?)")
	for _, v := range c.args {
		items, isList := listItems(v)
		if isList != list {
			return c, fmt.Errorf("orm: %s takes %s", strings.TrimSpace(c.column+string(c.text)), map[bool]string{true: "a slice", false: "one value"}[list])
		}
		if !isList {
			items = []any{v}
		}
		if slices.ContainsFunc(items, isNull) {
			return c, errNull
		}
		if strings.ContainsAny(string(c.text), "<>") && c.text != " <> ?" && isNaN(v) {
			return c, valueErr(errors.New("orm: NaN is above every number on Postgres and says nothing elsewhere, so this would find all rows or none"))
		}
	}
	if c.fold {
		return foldLike(d, quoteIdent(d, c.column), c.args[0].(string))
	}
	text := constSQL(quoteIdent(d, c.column)) + c.text
	if c.text == likeOp && d.kind == kindSQLite {
		text += ` ESCAPE '\'`
	}
	return cond{text: text, args: c.args}, nil
}

func isNaN(v any) bool {
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer && !rv.IsNil() {
		rv = rv.Elem()
	}
	return rv.CanFloat() && math.IsNaN(rv.Float())
}

// foldLike is a LIKE that does not tell upper from lower case. The LIKE of SQLite
// folds the letters of ASCII only, so the others in the pattern are made small
// here and in the column. Each costs a REPLACE for every row, so a text with more of
// them than an alphabet has is refused.
func foldLike(d Dialect, column, pattern string) (cond, error) {
	switch d.kind {
	case kindPostgres:
		return cond{text: constSQL(column + " ILIKE ?"), args: []any{pattern}}, nil
	case kindMySQL:
		return cond{text: constSQL("LOWER(" + column + ") LIKE LOWER(?)"), args: []any{pattern}}, nil
	}
	var args []any
	seen := map[rune]bool{}
	small := strings.Map(func(r rune) rune {
		if r < utf8.RuneSelf || r == utf8.RuneError {
			return r
		}
		low := unicode.ToLower(r)
		forms := []rune{r}
		for f := unicode.SimpleFold(low); f != low; f = unicode.SimpleFold(f) {
			forms = append(forms, f)
		}
		for _, up := range forms {
			if up != low && !seen[up] && unicode.ToLower(up) == low {
				seen[up] = true
				if len(seen) > maxFolded {
					continue
				}
				column = "REPLACE(" + column + ", ?, ?)"
				args = append(args, string(up), string(low))
			}
		}
		return low
	}, pattern)
	if len(seen) > maxFolded {
		return cond{}, valueErr(fmt.Errorf("orm: a search on SQLite that ignores case takes at most %d different letters other than a to z", maxFolded))
	}
	return cond{text: constSQL(column + ` LIKE ? ESCAPE '\'`), args: append(args, small)}, nil
}

func isNull(v any) bool {
	rv := reflect.ValueOf(v)
	if !rv.IsValid() || slices.Contains(nullableKinds, rv.Kind()) && rv.IsNil() {
		return true
	}
	if val, ok := v.(driver.Valuer); ok {
		held, err := val.Value()
		return err == nil && held == nil
	}
	return false
}

// EscapeLike makes text from a request match only itself in a LIKE: without it a
// search for "%" finds every row, and "_" any character. Add the wildcards you
// mean around it:
//
//	f.Where("name LIKE ?", "%"+orm.EscapeLike(name)+"%")
//
// It escapes with a backslash, the default on Postgres, MySQL and MariaDB; MySQL in
// NO_BACKSLASH_ESCAPES mode and SQLite need LIKE ? ESCAPE '\', without which
// a query with LIKE ? is an error on SQLite. There a zero byte in text ends the
// pattern, which then finds more: refuse such text, as Contains does.
func EscapeLike(text string) string { return likeEscaper.Replace(text) }

// Empty reports whether nothing was added.
func (f Filter) Empty() bool {
	for i := range f.conds {
		if f.conds[i].anyOf != noText {
			return false
		}
	}
	return true
}

func (f Filter) writeSQL(d Dialect, b *strings.Builder, out *[]any) error {
	if f.Empty() {
		b.WriteString("(1 = 1)")
		return nil
	}
	return f.writeAll(d, b, out, " AND ")
}

func (f Filter) writeAll(d Dialect, b *strings.Builder, out *[]any, between string) error {
	b.WriteByte('(')
	first := true
	for _, c := range f.conds {
		if c.anyOf == noText {
			continue
		}
		if !first {
			b.WriteString(between)
		}
		first = false
		if c.anyOf != nil {
			if c.anyOf.Empty() {
				return errNoColumns
			}
			if err := c.anyOf.writeAll(d, b, out, " OR "); err != nil {
				return err
			}
			continue
		}
		if c.after != nil {
			if err := c.after.writeSQL(d, b, out); err != nil {
				return err
			}
			continue
		}
		if c.typed {
			var err error
			if c, err = c.written(d); err != nil {
				return fmt.Errorf("%w (in Filter condition on %q)", err, c.column)
			}
		}
		if err := c.writeSQL(d, b, out); err != nil {
			return fmt.Errorf("%w (in Filter condition %q)", err, string(c.text))
		}
	}
	b.WriteByte(')')
	return nil
}

func (c cond) writeSQL(d Dialect, b *strings.Builder, out *[]any) error {
	text := string(c.text)
	if strings.TrimSpace(text) == "" {
		return errors.New("orm: empty condition")
	}
	if strings.Contains(text, "--") || strings.Contains(text, "/*") || (d.kind == kindMySQL && strings.Contains(text, "#")) {
		return errors.New("orm: a comment could hide the conditions after it")
	}
	if named, err := namedMode(c.args); named || err != nil {
		return errors.New("orm: a condition of a Filter takes ? placeholders, not @name")
	}
	p, err := parseCached(d, text, false)
	if err != nil {
		return err
	}
	if p.style == styleDollar {
		return errors.New("orm: use ? placeholders")
	}
	if p.loose {
		return errors.New("orm: the parentheses do not match, so the conditions around it would not hold")
	}
	for _, v := range c.args {
		if _, ok := asFragment(v); ok {
			return errors.New("orm: a Filter, Sort or GroupBy cannot go inside a Filter; write an OR in one condition")
		}
	}
	if len(c.args) != len(p.params) {
		return fmt.Errorf("orm: %d values given for %d placeholders", len(c.args), len(p.params))
	}
	for i, v := range c.args {
		if isNil(v) && comparesOnly(text, p.params[i].at) {
			return errNull
		}
	}
	b.WriteByte('(')
	if err := p.write(d, b, out, func(i int, _ string) (any, error) { return c.args[i], nil }); err != nil {
		return err
	}
	b.WriteByte(')')
	return nil
}

// isNil is isNull without asking a driver.Valuer, whose answer may allocate.
func isNil(v any) bool {
	rv := reflect.ValueOf(v)
	if !rv.IsValid() || slices.Contains(nullableKinds, rv.Kind()) && rv.IsNil() {
		return true
	}
	return rv.Kind() == reflect.Struct && valueType(rv.Type()) != rv.Type() && !rv.FieldByName("Valid").Bool()
}

// comparesOnly reports whether a NULL for the placeholder at the byte at leaves
// the condition no row to find: it comes after a comparison, and nothing in the
// condition, such as (? IS NULL OR name = ?), can hold in spite of that.
func comparesOnly(text string, at int) bool {
	before := strings.TrimRight(text[:at], asciiSpace)
	left := strings.TrimRight(before, "<>=!")
	switch before[len(left):] {
	case "=", "==", "<>", "!=", "<", "<=", ">", ">=":
		if left != "" && strings.IndexByte("-@#~&|?*^%+/:", left[len(left)-1]) >= 0 {
			return false
		}
	case "":
		if word, _ := lastWord(before); word != "LIKE" && word != "ILIKE" {
			return false
		}
	default:
		return false
	}
	and, not := false, false // NOT (a AND NULL) holds when a does not
	for word := range strings.FieldsFuncSeq(text, func(r rune) bool { return r > 127 || !isIdent(byte(r)) }) {
		word = strings.ToUpper(word)
		if slices.Contains(nullWords, word) {
			return false
		}
		and, not = and || word == "AND", not || word == "NOT"
	}
	return !(and && not) && !strings.Contains(text, "||") && !strings.Contains(text, "<=>")
}

// Order is the result of Sort.
type Order struct {
	terms   []term
	allowed []constSQL
	err     error
}

type term struct {
	column string
	desc   bool
	thai   bool
	// pages is set in the order of a CursorPage.
	pages bool
	// at sorts by the column read at this place, counted from 1, and not by name.
	at   int
	expr *orderExpr
}

// Sort turns a sort order from a request into the value of the placeholder
// after ORDER BY: "name" or "name asc", "created_at desc" or "-created_at"
// (descending too), or several with a comma. asc and desc are read in any case,
// but not together with -. Only the listed columns are allowed, written as
// here; anything else is ErrSort. An empty input sorts by the first column; for
// another default use cmp.Or(input, "-created_at").
//
//	orm.Select[Patient](ctx, db, "SELECT * FROM patients ORDER BY ?",
//		orm.Sort(input, "name", "created_at"))
func Sort(input string, columns ...constSQL) Order {
	if len(columns) == 0 {
		return Order{err: errors.New("orm: Sort needs the columns that may be sorted by")}
	}
	if strings.TrimSpace(input) == "" {
		return Order{terms: []term{{column: string(columns[0])}}, allowed: columns}
	}
	o := Order{allowed: columns}
	for name := range strings.SplitSeq(input, ",") {
		name, desc := sortTerm(strings.TrimSpace(name), columns)
		i := slices.Index(columns, constSQL(name))
		if i < 0 || slices.ContainsFunc(o.terms, func(t term) bool { return t.column == name }) {
			return Order{err: fmt.Errorf("%w; use each of these at most once: %s", ErrSort, joinColumns(columns))}
		}
		o.terms = append(o.terms, term{column: string(columns[i]), desc: desc})
	}
	return o
}

// sortTerm splits one part of Sort's input into the column and its direction.
// Input with both a - and a word keeps the word, so it names no column.
func sortTerm(s string, columns []constSQL) (name string, desc bool) {
	if name, ok := strings.CutPrefix(s, "-"); ok {
		return name, true
	}
	if i := strings.LastIndexAny(s, " \t"); i > 0 && !slices.Contains(columns, constSQL(s)) {
		switch strings.ToLower(s[i+1:]) {
		case "asc":
			return strings.TrimSpace(s[:i]), false
		case "desc":
			return strings.TrimSpace(s[:i]), true
		}
	}
	return s, false
}

// Thai sorts the named columns, which must be text and among those given to
// Sort, in the order of a Thai dictionary (SQLite has none: an error): a vowel written
// before its consonant sorts after it, so เชียงราย comes between ชุมพร and
// ไทย and not after ฮ. Without it the order is the column's collation, which on
// MySQL never does this and on Postgres depends on how the database was made.
//
//	orm.Select[Province](ctx, db, "SELECT * FROM provinces ORDER BY ?",
//		orm.Sort(input, "name", "code").Thai("name"))
//
// The database cannot use a plain index on the column for this order.
func (o Order) Thai(columns ...constSQL) Order {
	if o.err != nil {
		return o
	}
	if len(columns) == 0 {
		return Order{err: errors.New("orm: Thai needs the columns to sort in Thai order")}
	}
	for _, c := range columns {
		if !slices.Contains(o.allowed, c) {
			return Order{err: fmt.Errorf("orm: Thai(%q) is not one of the columns given to Sort: %s", string(c), joinColumns(o.allowed))}
		}
	}
	o.terms = slices.Clone(o.terms)
	for i := range o.terms {
		o.terms[i].thai = o.terms[i].thai || slices.Contains(columns, constSQL(o.terms[i].column))
	}
	return o
}

// writeThai writes the Thai order of col. MySQL has no utf8mb4 collation that
// sorts Thai, so the text is converted to tis620 for the comparison. On MySQL
// and MariaDB values can compare equal there without being the same, so the
// column itself follows and the order of the rows is always the same.
func writeThai(d Dialect, b *strings.Builder, col, dir string) {
	expr, _, _ := thaiCompare(d, col)
	b.WriteString(expr + dir)
	if d.kind == kindMySQL {
		b.WriteString(", " + col + dir)
	}
}

// thaiCompare is col in Thai order, and what goes around a value compared with it.
func thaiCompare(d Dialect, col string) (expr, open, end string) {
	switch {
	case d.kind == kindPostgres:
		return col + ` COLLATE "und-x-icu"`, "", ""
	case d.maria:
		return "CONVERT(" + col + " USING utf8mb4) COLLATE utf8mb4_uca1400_nopad_ai_ci", "CONVERT(", " USING utf8mb4) COLLATE utf8mb4_uca1400_nopad_ai_ci"
	}
	return "CONVERT(" + col + " USING tis620) COLLATE tis620_thai_ci", "CONVERT(CAST(", " AS CHAR CHARACTER SET utf8mb4) USING tis620) COLLATE tis620_thai_ci"
}

func (o Order) writeSQL(d Dialect, b *strings.Builder, out *[]any) error {
	if o.err != nil {
		return o.err
	}
	if len(o.terms) == 0 {
		return errors.New("orm: an Order comes from orm.Sort, and a Group from orm.GroupBy")
	}
	for i, t := range o.terms {
		if i > 0 {
			b.WriteString(", ")
		}
		dir := ""
		if t.desc {
			dir = " DESC"
		}
		if t.expr != nil {
			if err := t.expr.writeSQL(d, b, out); err != nil {
				return err
			}
			b.WriteString(dir + t.expr.nulls)
			continue
		}
		if t.at > 0 {
			b.WriteString(strconv.Itoa(t.at))
			b.WriteString(dir)
			continue
		}
		if t.thai && d.kind == kindSQLite {
			return errSQLiteThai
		}
		if t.thai {
			writeThai(d, b, quoteIdent(d, t.column), dir)
			continue
		}
		b.WriteString(quoteIdent(d, t.column))
		b.WriteString(dir)
	}
	return nil
}

// Group is the result of GroupBy.
type Group struct{ order Order }

// GroupBy turns the columns a client picks for a report into the value of two
// placeholders, the one in the SELECT and the one after GROUP BY: "hosp", or
// several with a comma. Only the listed columns are allowed, written as here;
// anything else is ErrGroup. An empty input groups by the first column.
//
//	by := orm.GroupBy(input, "hosp", "ward", "doctor")
//	orm.Select[Total](ctx, db,
//		"SELECT ?, COUNT(*) AS visits FROM visits GROUP BY ? ORDER BY ?",
//		by, by, by.Sort(sort, "visits"))
//
// Total has a field for every column in the list; those not picked keep their
// zero value, so make them pointers where that could be taken for a value.
func GroupBy(input string, columns ...constSQL) Group {
	if len(columns) == 0 {
		return Group{Order{err: errors.New("orm: GroupBy needs the columns that may be grouped by")}}
	}
	if strings.TrimSpace(input) == "" {
		input = string(columns[0])
	}
	o := Order{allowed: columns}
	for name := range strings.SplitSeq(input, ",") {
		i := slices.Index(columns, constSQL(strings.TrimSpace(name)))
		if i < 0 || slices.ContainsFunc(o.terms, func(t term) bool { return t.column == string(columns[i]) }) {
			return Group{Order{err: fmt.Errorf("%w; use each of these at most once: %s", ErrGroup, joinColumns(columns))}}
		}
		o.terms = append(o.terms, term{column: string(columns[i])})
	}
	return Group{o}
}

// Sort is the function Sort for the rows of the groups: it allows the columns
// that were picked and the totals named here. An empty input sorts by the first
// picked column.
func (g Group) Sort(input string, totals ...constSQL) Order {
	if g.order.err != nil || len(g.order.terms) == 0 {
		return g.order
	}
	columns := make([]constSQL, 0, len(g.order.terms)+len(totals))
	for _, t := range g.order.terms {
		columns = append(columns, constSQL(t.column))
	}
	o := Sort(input, append(columns, totals...)...)
	o.allowed = slices.Concat(g.order.allowed, totals)
	return o
}

// grouped reports whether every column of g is among those of by.
func (g Group) grouped(by Group) bool {
	return !slices.ContainsFunc(g.order.terms, func(t term) bool {
		return !slices.ContainsFunc(by.order.terms, func(u term) bool { return u.column == t.column })
	})
}

func joinColumns(columns []constSQL) string {
	names := make([]string, len(columns))
	for i, c := range columns {
		names[i] = string(c)
	}
	return strings.Join(names, ", ")
}

// position says what the text before a placeholder makes of it, so a Filter
// or Sort in the wrong place, or a plain value after ORDER BY, is an error
// and not a query that quietly does something else.
func position(before, after string) byte {
	before = strings.TrimRight(before, asciiSpace)
	pos := byte(posValue)
	last, rest := lastWord(before)
	switch {
	case strings.HasSuffix(before, ","):
		pos = clauseOf(before[:len(before)-1])
	case last == "BY":
		pos = sortClause(rest)
	case last == "SELECT":
		pos = posSelect
	case last == "DISTINCT":
		pos = posDistinct
	case strings.HasSuffix(before, "("):
		if word, _ := lastWord(strings.TrimRight(before[:len(before)-1], asciiSpace)); word == "ROLLUP" {
			pos = posGroup
		}
	case slices.Contains(conditionWords, last):
		pos = posCondition
	}
	if pos == posOrder || pos == posGroup {
		after = strings.TrimLeft(after, asciiSpace)
		if after != "" && strings.IndexByte("<>=+-*/|&~!%^@#", after[0]) >= 0 && !strings.HasPrefix(after, "--") && !strings.HasPrefix(after, "/*") {
			return posValue
		}
	}
	if pos == posSelect || pos == posDistinct {
		after = strings.TrimLeft(after, asciiSpace)
		if !strings.HasPrefix(after, ",") && !(len(after) > 4 && strings.EqualFold(after[:4], "FROM") && !isIdent(after[4])) {
			return posValue
		}
	}
	return pos
}

func sortClause(before string) byte {
	switch prev, _ := lastWord(strings.TrimRight(before, asciiSpace)); prev {
	case "ORDER":
		return posOrder
	case "GROUP":
		return posGroup
	}
	return posValue
}

// clauseOf says whether the list that list ends in belongs to ORDER BY or
// GROUP BY, or is what a SELECT returns. It looks back over maxLookBack bytes at most; posComma is a list of
// anything else.
func clauseOf(list string) byte {
	depth := 0
	for i := len(list); i > max(0, len(list)-maxLookBack); {
		switch c := list[i-1]; {
		case c == '\'' || c == '"' || c == '`':
			i = strings.LastIndexByte(list[:i-1], c)
		case c == ')':
			depth++
			i--
		case c == '(' && depth == 0:
			return posComma
		case c == '(':
			depth--
			i--
		case isIdent(c):
			word, rest := lastWord(list[:i])
			i = len(rest)
			if depth > 0 {
				continue
			}
			if word == "BY" {
				if pos := sortClause(rest); pos != posValue {
					return pos
				}
			}
			if word == "DISTINCT" {
				return posDistinct
			}
			if word == "SELECT" {
				return posSelect
			}
			if slices.Contains(clauseWords, word) {
				return posComma
			}
		default:
			i--
		}
	}
	return posComma
}

func lastWord(s string) (word, rest string) {
	i := len(s)
	for i > 0 && isIdent(s[i-1]) {
		i--
	}
	return strings.ToUpper(s[i:]), s[:i]
}

func checkPosition(pos, kind byte, isFragment bool) error {
	switch {
	case !isFragment && pos == posOrder:
		return errors.New("orm: ORDER BY ? with a plain value does not sort; use orm.Sort")
	case !isFragment && pos == posGroup:
		return errors.New("orm: GROUP BY ? with a plain value does not group; use orm.GroupBy")
	case !isFragment:
		return nil
	case kind == filterFragment && pos != posCondition:
		return errors.New("orm: a Filter goes after WHERE, AND, OR, NOT, ON, HAVING or WHEN")
	case kind == sortFragment && pos != posOrder && pos != posComma:
		return errors.New("orm: a Sort goes after ORDER BY, or after a comma in it")
	case kind == groupFragment && pos != posSelect && pos != posDistinct && pos != posGroup && pos != posOrder:
		return errors.New("orm: a GroupBy goes in the list of a SELECT, after GROUP BY or after ORDER BY")
	}
	return nil
}

func asFragment(v any) (fragment, bool) {
	switch f := v.(type) {
	case Filter:
		return fragment{filter: f}, true
	case *Filter:
		if f == nil {
			return fragment{}, true
		}
		return fragment{filter: *f}, true
	case Order:
		return fragment{order: f, kind: sortFragment}, true
	case *Order:
		if f == nil {
			return fragment{kind: sortFragment}, true
		}
		return fragment{order: *f, kind: sortFragment}, true
	case Group:
		return fragment{order: f.order, kind: groupFragment}, true
	case *Group:
		if f == nil {
			return fragment{kind: groupFragment}, true
		}
		return fragment{order: f.order, kind: groupFragment}, true
	}
	return fragment{}, false
}

func checkFilters(query string, args []any, exec bool) error {
	for v := range argValues(args) {
		if err := conditionOf(v); err != nil && (exec || changesRows(query)) {
			return err
		}
	}
	return nil
}

func conditionOf(v any) error {
	switch f := v.(type) {
	case Filter:
		return f.narrows()
	case *Filter:
		if f == nil {
			return ErrNoCondition
		}
		return f.narrows()
	}
	return nil
}

// narrows is an error for a Filter that must not choose the rows to change.
func (f Filter) narrows() error {
	for i := range f.conds {
		if f.conds[i].anyOf == noText {
			return errUnsearched
		}
	}
	if len(f.conds) == 0 {
		return ErrNoCondition
	}
	return nil
}

func changesRows(query string) bool {
	for word := range strings.FieldsFuncSeq(query, func(r rune) bool { return r > 127 || !isIdent(byte(r)) }) {
		switch strings.ToLower(word) {
		case "delete", "update", "insert", "merge":
			return true
		}
	}
	return false
}
