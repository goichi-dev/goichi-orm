package orm

import (
	"cmp"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

const (
	styleNone = iota
	styleQuestion
	styleDollar
	styleNamed
)

const (
	maxCachedQueries = 4096
	maxCachedLen     = 16 << 10
)

var (
	parsedQueries sync.Map
	parsedCount   atomic.Int64

	// ErrEmptyList is returned when a slice given for a placeholder is empty:
	// "IN ()" is not valid SQL, and "IN (NULL)" would make NOT IN match nothing.
	ErrEmptyList = errors.New("orm: empty list for a placeholder; check the length before querying")

	errLockNoTx = errors.New("orm: a SELECT that locks rows (FOR UPDATE, FOR SHARE) outside a transaction protects nothing, because the locks end with it; run it in Tx, on the DB that Tx gives")

	valuerType = reflect.TypeFor[driver.Valuer]()
)

// Array passes a slice as one value (a Postgres array, for "= ANY(?)")
// instead of expanding it into a list of placeholders.
func Array(v any) any { return array{v} }

type array struct{ v any }

type param struct {
	at   int
	end  int
	name string
	pos  byte
}

type parsed struct {
	query  string
	style  int
	params []param
	maxNum int
	quests []int
	// locks is set for a SELECT that locks the rows it reads.
	locks bool
	// loose is set when a parenthesis is closed that q did not open, or left open.
	loose bool
	// text is the query as sent when every value is a single one, built
	// once: then it does not depend on the values.
	text atomic.Pointer[string]
}

type parseKey struct {
	dialect byte
	named   bool
	query   string
}

// bind turns query and args into what the driver gets: "?" placeholders
// numbered for Postgres, "@name" resolved, slices expanded, "??" made "?".
func bind(d Dialect, query string, args []any) (string, []any, error) {
	return bindIn(d, query, args, true)
}

// bindIn is bind that outside a transaction refuses a SELECT that locks.
func bindIn(d Dialect, query string, args []any, inTx bool) (string, []any, error) {
	named, err := namedMode(args)
	if err != nil {
		return "", nil, err
	}
	if !strings.ContainsAny(query, "?$@") && (d.kind != kindSQLite || !strings.ContainsAny(query, ":#")) {
		if len(args) != 0 {
			return "", nil, fmt.Errorf("orm: %d values given but the query has no placeholders", len(args))
		}
		if !inTx && mayLock(query) {
			if p, err := parseCached(d, query, named); err == nil && p.locks {
				return "", nil, errLockNoTx
			}
		}
		return query, nil, nil
	}
	p, err := parseCached(d, query, named)
	if err != nil {
		return "", nil, err
	}
	if p.locks && !inTx {
		return "", nil, errLockNoTx
	}
	switch p.style {
	case styleNone:
		if len(args) != 0 {
			return "", nil, fmt.Errorf("orm: %d values given but the query has no placeholders", len(args))
		}
		return p.literal(), nil, nil
	case styleDollar:
		if len(args) != p.maxNum {
			return "", nil, fmt.Errorf("orm: %d values given for placeholders up to $%d", len(args), p.maxNum)
		}
		out := unwrapArrays(args)
		for _, v := range out {
			if _, ok := asFragment(v); ok {
				return "", nil, errFragment
			}
		}
		return p.literal(), out, nil
	case styleQuestion:
		if len(args) != len(p.params) {
			return "", nil, fmt.Errorf("orm: %d values given for %d placeholders", len(args), len(p.params))
		}
		if !singleValues(args) {
			return p.build(d, func(i int, _ string) (any, error) { return args[i], nil })
		}
		if t := p.text.Load(); t != nil {
			return *t, unwrapArrays(args), nil
		}
		q, out, err := p.build(d, func(i int, _ string) (any, error) { return args[i], nil })
		if err == nil {
			p.text.Store(&q)
		}
		return q, out, err
	default:
		values, err := namedValues(args)
		if err != nil {
			return "", nil, err
		}
		used := make(map[string]bool, len(values))
		q, out, err := p.build(d, func(_ int, name string) (any, error) {
			v, ok := values[name]
			if !ok {
				return nil, fmt.Errorf("orm: no value for @%s", name)
			}
			used[name] = true
			return v, nil
		})
		if err != nil {
			return "", nil, err
		}
		for name := range values {
			if !used[name] {
				return "", nil, fmt.Errorf("orm: value @%s is not used in the query", name)
			}
		}
		return q, out, nil
	}
}

func namedMode(args []any) (bool, error) {
	if len(args) == 0 {
		return false, nil
	}
	if len(args) == 1 {
		if _, ok := args[0].(map[string]any); ok {
			return true, nil
		}
	}
	n := 0
	for _, a := range args {
		if _, ok := a.(sql.NamedArg); ok {
			n++
		}
	}
	switch {
	case n == 0:
		return false, nil
	case n != len(args):
		return false, errors.New("orm: sql.Named values cannot be mixed with plain values")
	default:
		return true, nil
	}
}

func namedValues(args []any) (map[string]any, error) {
	if m, ok := args[0].(map[string]any); ok && len(args) == 1 {
		return m, nil
	}
	values := make(map[string]any, len(args))
	for _, a := range args {
		na := a.(sql.NamedArg)
		if _, dup := values[na.Name]; dup {
			return nil, fmt.Errorf("orm: @%s given twice", na.Name)
		}
		values[na.Name] = na.Value
	}
	return values, nil
}

func unwrapArrays(args []any) []any {
	out := args
	for i, a := range args {
		if arr, ok := a.(array); ok {
			if &out[0] == &args[0] {
				out = append([]any(nil), args...)
			}
			out[i] = arr.v
		}
	}
	return out
}

func parseCached(d Dialect, query string, named bool) (*parsed, error) {
	key := parseKey{d.kind, named, query}
	if v, ok := parsedQueries.Load(key); ok {
		return v.(*parsed), nil
	}
	p, err := parse(d, query, named)
	if err != nil {
		return nil, err
	}
	if len(query) <= maxCachedLen && parsedCount.Load() < maxCachedQueries {
		if _, loaded := parsedQueries.LoadOrStore(key, p); !loaded {
			parsedCount.Add(1)
		}
	}
	return p, nil
}

func (p *parsed) literal() string {
	if len(p.quests) == 0 {
		return p.query
	}
	var b strings.Builder
	b.Grow(len(p.query))
	last := 0
	for _, at := range p.quests {
		b.WriteString(p.query[last:at])
		b.WriteByte('?')
		last = at + 2
	}
	b.WriteString(p.query[last:])
	return b.String()
}

func (p *parsed) build(d Dialect, value func(i int, name string) (any, error)) (string, []any, error) {
	var b strings.Builder
	b.Grow(len(p.query) + 2*len(p.params))
	out := make([]any, 0, len(p.params))
	if err := p.write(d, &b, &out, value); err != nil {
		return "", nil, err
	}
	return b.String(), out, nil
}

// checkGrouped refuses a GroupBy that is selected but not grouped by. MariaDB
// would answer with the value of any one row. It does not see which SELECT the
// GROUP BY belongs to: one over a grouped subquery needs none.
func (p *parsed) checkGrouped(g Group, value func(i int, name string) (any, error)) error {
	if g.order.err != nil {
		return g.order.err
	}
	for i, prm := range p.params {
		if prm.pos != posGroup {
			continue
		}
		v, err := value(i, prm.name)
		if err != nil {
			return err
		}
		if by, ok := asFragment(v); ok && by.kind == groupFragment && g.grouped(Group{by.order}) {
			return nil
		}
	}
	return errors.New("orm: a GroupBy in a SELECT needs the same one after GROUP BY")
}

func (p *parsed) write(d Dialect, b *strings.Builder, out *[]any, value func(i int, name string) (any, error)) error {
	numbers := map[string]int(nil)
	last, qi := 0, 0
	afterParam := false
	writeLiteral := func(upTo int) {
		if d.kind == kindPostgres && afterParam && last < upTo && isIdent(p.query[last]) {
			b.WriteByte(' ')
		}
		afterParam = false
		for qi < len(p.quests) && p.quests[qi] < upTo {
			at := p.quests[qi]
			b.WriteString(p.query[last:at])
			b.WriteByte('?')
			last = at + 2
			qi++
		}
		b.WriteString(p.query[last:upTo])
	}
	placeholder := func() {
		if d.kind != kindPostgres {
			b.WriteByte('?')
			return
		}
		writeNumber(b, len(*out))
	}
	for i, prm := range p.params {
		writeLiteral(prm.at)
		last = prm.end
		afterParam = true
		v, err := value(i, prm.name)
		if err != nil {
			return err
		}
		if d.kind == kindPostgres && prm.name != "" {
			if n, ok := numbers[prm.name]; ok {
				writeNumber(b, n)
				continue
			}
		}
		f, isFragment := asFragment(v)
		if err := checkPosition(prm.pos, f.kind, isFragment); err != nil {
			return err
		}
		if isFragment {
			if f.kind == groupFragment && prm.pos == posSelect {
				if err := p.checkGrouped(Group{f.order}, value); err != nil {
					return err
				}
			}
			if err := f.writeSQL(d, b, out); err != nil {
				return err
			}
			continue
		}
		items, isList := listItems(v)
		if !isList {
			if arr, ok := v.(array); ok {
				v = arr.v
				if _, ok := asFragment(v); ok {
					return errFragment
				}
			}
			*out = append(*out, v)
			placeholder()
			if d.kind == kindPostgres && prm.name != "" {
				if numbers == nil {
					numbers = make(map[string]int)
				}
				numbers[prm.name] = len(*out)
			}
			continue
		}
		if len(items) == 0 {
			return ErrEmptyList
		}
		if err := checkList(p.query[:prm.at]); err != nil {
			return err
		}
		*out = slices.Grow(*out, len(items))
		b.Grow(len(items) * (len(", $") + len(strconv.Itoa(len(*out)+len(items)))))
		for j, item := range items {
			if j > 0 {
				b.WriteString(", ")
			}
			if _, ok := asFragment(item); ok {
				return errFragment
			}
			*out = append(*out, item)
			placeholder()
		}
	}
	writeLiteral(len(p.query))
	return nil
}

// writeNumber writes $n, with a space before it when it would otherwise
// join the identifier before it (a$1 is a name in Postgres).
func writeNumber(b *strings.Builder, n int) {
	if s := b.String(); s != "" && isIdent(s[len(s)-1]) {
		b.WriteByte(' ')
	}
	b.WriteByte('$')
	b.WriteString(strconv.Itoa(n))
}

// singleValues reports whether every value takes one placeholder: none is a
// list to expand or a Filter, Sort or GroupBy, which write SQL of their own.
func singleValues(args []any) bool {
	for _, v := range args {
		if arr, ok := v.(array); ok {
			v = arr.v
			if _, ok := asFragment(v); ok {
				return false
			}
			continue
		}
		if _, ok := asFragment(v); ok || isList(v) {
			return false
		}
	}
	return true
}

func isList(v any) bool {
	switch v.(type) {
	case nil, []byte, array, driver.Valuer:
		return false
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return false
	}
	return !rv.Type().Implements(valuerType) && rv.Type().Elem().Kind() != reflect.Uint8
}

func listItems(v any) ([]any, bool) {
	if !isList(v) {
		return nil, false
	}
	rv := reflect.ValueOf(v)
	items := make([]any, rv.Len())
	for i := range items {
		items[i] = rv.Index(i).Interface()
	}
	return items, true
}

// checkList refuses a list where one value belongs: "a = ?" would work with a
// list of one and fail with two, and MySQL reads "LIMIT ?" with two as an offset.
func checkList(before string) error {
	before = strings.TrimRight(before, asciiSpace)
	if before == "" {
		return nil
	}
	switch last, _ := lastWord(before); {
	case last == "IN":
		return errors.New("orm: write IN (?) with the parentheses")
	case last == "LIMIT" || last == "OFFSET" || last == "LIKE" || last == "ILIKE" || strings.IndexByte("=<>@&|", before[len(before)-1]) >= 0:
		return errors.New("orm: a list given where one value belongs; use IN (?), or orm.Array for an array column")
	}
	return nil
}

func isIdent(c byte) bool {
	return c == '_' || c == '$' || c >= 0x80 || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || ('0' <= c && c <= '9')
}

func isIdentStart(c byte) bool {
	return c == '_' || c >= 0x80 || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

func parse(d Dialect, q string, named bool) (*parsed, error) {
	p := &parsed{query: q}
	pg, my := d.kind == kindPostgres, d.kind == kindMySQL
	setStyle := func(s int) error {
		if p.style != styleNone && p.style != s {
			return errors.New("orm: a query must use one placeholder style: ?, $1 or @name")
		}
		p.style = s
		return nil
	}
	n, depth := len(q), 0
	for i := 0; i < n; {
		c := q[i]
		switch {
		case c == '(':
			depth++
			i++
		case c == ')':
			depth--
			p.loose = p.loose || depth < 0
			i++
		case c == '\'':
			end, ok := skipString(q, i, d.kind)
			if !ok {
				return nil, errors.New("orm: unterminated string literal")
			}
			i = end
		case c == '"':
			end, ok := skipQuoted(q, i, '"', my)
			if !ok {
				return nil, errors.New("orm: unterminated quoted identifier")
			}
			i = end
		case c == '`' && !pg:
			end, ok := skipQuoted(q, i, '`', false)
			if !ok {
				return nil, errors.New("orm: unterminated quoted identifier")
			}
			i = end
		case c == '-' && i+1 < n && q[i+1] == '-' && (!my || i+2 >= n || q[i+2] <= ' '):
			i = skipLine(q, i, d.kind)
		case c == '#' && my:
			i = skipLine(q, i, d.kind)
		case c == '/' && i+1 < n && q[i+1] == '*':
			if j, ok := execComment(q, i, d.kind); ok {
				i = j
				continue
			}
			end, ok := skipBlock(q, i, pg)
			if !ok {
				return nil, errors.New("orm: unterminated comment")
			}
			i = end
		case c == '$' && pg && (i == 0 || !isIdent(q[i-1])):
			if i+1 < n && isDigit(q[i+1]) {
				j := i + 1
				for j < n && isDigit(q[j]) {
					j++
				}
				num, err := strconv.Atoi(q[i+1 : j])
				if err != nil || num == 0 || num > 65535 {
					return nil, errors.New("orm: $ placeholder out of range")
				}
				if err := setStyle(styleDollar); err != nil {
					return nil, err
				}
				p.maxNum = max(p.maxNum, num)
				i = j
				continue
			}
			if end, ok := skipDollarQuote(q, i); ok {
				i = end
				continue
			} else if end < 0 {
				return nil, errors.New("orm: unterminated dollar-quoted string")
			}
			i++
		case c == '[' && d.kind == kindSQLite:
			end := strings.IndexByte(q[i:], ']')
			if end < 0 {
				return nil, errors.New("orm: unterminated quoted identifier")
			}
			i += end + 1
		case d.kind == kindSQLite && (c == ':' || c == '#' || c == '$' || c == '@' && (!named || i > 0 && (isIdent(q[i-1]) || q[i-1] == '<' || q[i-1] == '>'))):
			if err := sqliteParam(q, i, named); err != nil {
				return nil, err
			}
			i++
		case c == '?':
			if d.kind == kindSQLite {
				if err := cmp.Or(sqliteParam(q, i, named), likeEscapes(d, q[:i], q[i+1:])); err != nil {
					return nil, err
				}
			}
			if i+1 < n && q[i+1] == '?' {
				p.quests = append(p.quests, i)
				i += 2
				continue
			}
			if named {
				return nil, errors.New("orm: ? placeholders cannot be used with named values")
			}
			if err := setStyle(styleQuestion); err != nil {
				return nil, err
			}
			p.params = append(p.params, param{at: i, end: i + 1, pos: position(q[:i], q[i+1:])})
			i++
		case c == '@' && named:
			if i+1 < n && q[i+1] == '@' {
				i += 2
				continue
			}
			if i+1 < n && isIdentStart(q[i+1]) && (i == 0 || (!isIdent(q[i-1]) && q[i-1] != '<' && q[i-1] != '>')) {
				j := i + 1
				for j < n && isIdent(q[j]) && q[j] != '$' {
					j++
				}
				if err := cmp.Or(setStyle(styleNamed), likeEscapes(d, q[:i], q[j:])); err != nil {
					return nil, err
				}
				p.params = append(p.params, param{at: i, end: j, name: q[i+1 : j], pos: position(q[:i], q[j:])})
				i = j
				continue
			}
			i++
		case (c == 'f' || c == 'F' || c == 'l' || c == 'L') && (i == 0 || !isIdent(q[i-1]) && q[i-1] != '.'):
			p.locks = p.locks || isLock(d, q[i:])
			i++
		default:
			i++
		}
	}
	p.loose = p.loose || depth != 0
	p.locks = p.locks && firstWord(d, q) == "SELECT"
	return p, nil
}

// mayLock is a quick look for FOR or LOCK, so that only queries with one are
// parsed for it.
func mayLock(q string) bool {
	for i := 0; i+3 < len(q); i++ {
		if a, o := q[i]|0x20, q[i+1]|0x20; o == 'o' && (a == 'f' && q[i+2]|0x20 == 'r' || a == 'l' && q[i+2]|0x20 == 'c') {
			return true
		}
	}
	return false
}

func isLock(d Dialect, q string) bool {
	want := [][]string{{"FOR", "UPDATE"}, {"FOR", "SHARE"}, {"FOR", "NO", "KEY", "UPDATE"}, {"FOR", "KEY", "SHARE"}, {"LOCK", "IN", "SHARE", "MODE"}}
	return slices.ContainsFunc(want, func(words []string) bool {
		rest := q
		for _, w := range words {
			var word string
			if word, rest = nextWord(d, rest); !strings.EqualFold(word, w) || rest != "" && isIdent(rest[0]) {
				return false
			}
		}
		return true
	})
}

func skipQuoted(q string, i int, quote byte, escapes bool) (int, bool) {
	for j := i + 1; j < len(q); j++ {
		switch q[j] {
		case '\\':
			if escapes {
				j++
			}
		case quote:
			if j+1 < len(q) && q[j+1] == quote {
				j++
				continue
			}
			return j + 1, true
		}
	}
	return len(q), false
}

// skipString skips the string whose quote is at i. Postgres joins strings that
// have a line break between them, and the later parts of an E'..' string still
// have backslash escapes.
func skipString(q string, i int, kind byte) (int, bool) {
	pg := kind == kindPostgres
	escapes := kind == kindMySQL || pg && (i > 0 && (q[i-1] == 'e' || q[i-1] == 'E') && (i < 2 || !isIdent(q[i-2])))
	end, ok := skipQuoted(q, i, '\'', escapes)
	for ok && pg && escapes {
		next := nextPart(q, end)
		if next < 0 {
			break
		}
		end, ok = skipQuoted(q, next, '\'', true)
	}
	return end, ok
}

func nextPart(q string, i int) int {
	line := false
	for i < len(q) {
		switch c := q[i]; {
		case c == '\n' || c == '\r':
			line = true
			i++
		case strings.IndexByte(asciiSpace, c) >= 0:
			i++
		case strings.HasPrefix(q[i:], "--"):
			i = skipLine(q, i, kindPostgres)
			line = true
		case c == '\'' && line:
			return i
		default:
			return -1
		}
	}
	return -1
}

// skipLine skips a comment to the end of its line, which for Postgres can be a
// carriage return alone.
func skipLine(q string, i int, kind byte) int {
	ends := "\n"
	if kind == kindPostgres {
		ends = "\n\r"
	}
	if j := strings.IndexAny(q[i:], ends); j >= 0 {
		return i + j + 1
	}
	return len(q)
}

// execComment skips the opening of a MySQL /*! or MariaDB /*M! comment, with
// its version number, and returns where its text starts: the server runs that
// text, so it is read as SQL, not skipped. ok is false for any other comment.
func execComment(q string, i int, kind byte) (int, bool) {
	if kind != kindMySQL {
		return 0, false
	}
	j := i + 2
	if j < len(q) && q[j] == 'M' {
		j++
	}
	if j >= len(q) || q[j] != '!' || !strings.Contains(q[j:], "*/") {
		return 0, false
	}
	j++
	for k := 0; k < 6 && j < len(q) && isDigit(q[j]); k++ {
		j++
	}
	return j, true
}

func skipBlock(q string, i int, nested bool) (int, bool) {
	depth := 0
	for j := i; j+1 < len(q); {
		switch {
		case q[j] == '/' && q[j+1] == '*':
			if depth > 0 && !nested {
				j += 2
				continue
			}
			depth++
			j += 2
		case q[j] == '*' && q[j+1] == '/':
			depth--
			j += 2
			if depth == 0 {
				return j, true
			}
		default:
			j++
		}
	}
	return len(q), false
}

// skipDollarQuote skips a Postgres $tag$...$tag$ string starting at i. It
// returns ok false and end 0 when q[i:] is not a dollar quote, and end -1 when
// it opens one that never closes.
func skipDollarQuote(q string, i int) (int, bool) {
	j := i + 1
	if j < len(q) && isIdentStart(q[j]) {
		for j < len(q) && isIdent(q[j]) && q[j] != '$' {
			j++
		}
	}
	if j >= len(q) || q[j] != '$' {
		return 0, false
	}
	tag := q[i : j+1]
	if k := strings.Index(q[j+1:], tag); k >= 0 {
		return j + 1 + k + len(tag), true
	}
	return -1, false
}
