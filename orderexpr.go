package orm

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// orderExpr is an expression to sort by, with its values.
type orderExpr struct {
	cond
	nulls string
}

// OrderExpr sorts by an expression, for what OrderBy cannot say:
//
//	q.OrderExpr("id = ?", otherID).OrderBy("updated_at DESC, id")
//	q.OrderExpr("COALESCE(updated_at, created_at) DESC")
//	q.OrderExpr("jsonb_array_length(hns) DESC NULLS LAST")
//
// It is one expression, a constant with ? for its values, and after it ASC or DESC
// and, on Postgres and SQLite, NULLS FIRST or NULLS LAST. For several call it again:
// each call sorts the rows that are alike in those before it, as with OrderBy. A
// comparison is false or true, and false comes first. A total is an error, and so is
// OrderExpr with GroupBy or DISTINCT, where OrderBy takes a name given with AS.
func (t Table[T]) OrderExpr(expression constSQL, args ...any) Table[T] {
	if t.db == nil {
		return t.failed(errNoFrom)
	}
	m, err := modelIn[T](t.from())
	if err != nil {
		return t.failed(err)
	}
	text, desc, nulls := orderSuffix(string(expression))
	e := &orderExpr{cond: cond{text: constSQL(text), args: slices.Clone(args)}, nulls: nulls}
	if err := e.check(t.db.dialect, m); err != nil {
		return t.failed(fmt.Errorf("orm: OrderExpr(%q): %w", string(expression), err))
	}
	return t.sorted([]term{{expr: e, desc: desc}})
}

// orderSuffix takes ASC or DESC and NULLS FIRST or LAST from the end of text.
func orderSuffix(text string) (rest string, desc bool, nulls string) {
	cut := func(words ...string) string {
		word, before := lastWord(strings.TrimRight(rest, asciiSpace))
		if !slices.Contains(words, word) || strings.TrimSpace(before) == "" || strings.HasSuffix(before, ".") {
			return ""
		}
		rest = before
		return word
	}
	rest = text
	if last := cut("FIRST", "LAST"); last != "" {
		if cut("NULLS") == "" {
			return text, false, ""
		}
		nulls = " NULLS " + last
	}
	desc = cut("ASC", "DESC") == "DESC"
	return strings.TrimSpace(rest), desc, nulls
}

func (e *orderExpr) check(d Dialect, m *model) error {
	text := string(e.text)
	p, err := parseCached(d, text, false)
	switch {
	case err != nil:
		return err
	case p.loose:
		return errors.New("the parentheses do not match")
	case e.nulls != "" && d.kind == kindMySQL:
		return fmt.Errorf("%s has no%s; sort by OrderExpr(\"... IS NULL\") first", d, e.nulls)
	}
	if _, err := m.checkText(d, text); err != nil {
		return err
	}
	l := &listReader{d: d, m: m, r: &readList{}}
	all := l.tokens(text)
	for _, tok := range all {
		switch tok.kind {
		case ',':
			return errors.New("one expression at a time; call OrderExpr or OrderBy again for the next")
		case ';':
			return errors.New("a ; ends the statement")
		}
	}
	if !l.anyName(all, func(string, bool) bool { return true }) {
		return errors.New("there is no column in it, so every row would be alike")
	}
	if l.scan(all, true); l.r.totals {
		return errors.New("a total makes one row of all; use GroupBy and Select")
	}
	return nil
}

// anyName reports whether a name in all, those in parentheses too, is one for which
// want holds. A name after a . or before a ( or . is asked for with bare unset.
func (l *listReader) anyName(all []listToken, want func(name string, bare bool) bool) bool {
	for i, tok := range all {
		if tok.kind == '(' && l.anyName(l.tokens(tok.text), want) {
			return true
		}
		if tok.kind != 'w' {
			continue
		}
		bare := (i == 0 || all[i-1].kind != '.') && (i+1 == len(all) || all[i+1].kind != '.' && all[i+1].kind != '(')
		if want(tok.text, bare) {
			return true
		}
	}
	return false
}

func (e *orderExpr) writeSQL(d Dialect, b *strings.Builder, out *[]any) error {
	if err := e.cond.writeSQL(d, b, out); err != nil {
		return fmt.Errorf("%w (in OrderExpr %q)", err, string(e.text))
	}
	return nil
}
