package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

var (
	patterns     checkPatterns
	patternsOnce sync.Once
	listWords    = []string{"check", "in", "any", "array", "or", "and", "is", "null"}
)

type checkPatterns struct {
	stringLiterals, castTypes, isNotNull, checkWords *regexp.Regexp
}

// readPatterns compiles on first use, so that a program without Check, such as a
// Worker, starts without this work and is linked without regexp.
func readPatterns() *checkPatterns {
	patternsOnce.Do(func() {
		patterns = checkPatterns{
			stringLiterals: regexp.MustCompile(`'(?:[^'\\]|\\.|'')*'`),
			castTypes:      regexp.MustCompile(`::[\w ."]+(?:\(\d+\))?(?:\[\])*`),
			isNotNull:      regexp.MustCompile(`(?i)([\pL\pM\pN_$"\x60])\s+is not null\b`),
			checkWords:     regexp.MustCompile("`[^`]*`|\"[^\"]*\"|[\\pL\\pM\\pN_$]+"),
		}
	})
	return &patterns
}

// dbCheck is a CHECK constraint as the database prints it.
type dbCheck struct {
	name string
	def  string
}

// readValues reads the list of oneof= and enum=: values separated by spaces,
// one with a space or a comma in single quotes, a quote in it doubled.
func readValues(opt, v string) ([]string, error) {
	var out []string
	for v = strings.TrimSpace(v); v != ""; v = strings.TrimSpace(v) {
		var val string
		if v[0] != '\'' {
			val, v, _ = strings.Cut(v, " ")
			if strings.Contains(val, "'") {
				return nil, fmt.Errorf("tag option %s: write the value %s in single quotes, a quote in it twice", opt, val)
			}
		} else {
			var b strings.Builder
			closed := false
			for v = v[1:]; v != ""; {
				if v[0] != '\'' {
					b.WriteByte(v[0])
					v = v[1:]
					continue
				}
				if strings.HasPrefix(v, "''") {
					b.WriteByte('\'')
					v = v[2:]
					continue
				}
				closed, v = true, v[1:]
				break
			}
			if !closed || v != "" && v[0] != ' ' {
				return nil, fmt.Errorf("tag option %s: values in quotes are separated by a space", opt)
			}
			val = b.String()
		}
		switch {
		case !utf8.ValidString(val) || strings.ContainsRune(val, '\\') || strings.ContainsFunc(val, unicode.IsControl):
			return nil, fmt.Errorf("tag option %s: the value %q holds a backslash, a control character or text that is not UTF-8", opt, val)
		case val != strings.TrimSpace(val):
			return nil, fmt.Errorf("tag option %s: the value %q starts or ends with a space", opt, val)
		case slices.Contains(out, val):
			return nil, fmt.Errorf("tag option %s gives %q twice", opt, val)
		case opt == "enum" && len(val) > 63:
			return nil, fmt.Errorf("tag option enum: the value %q is longer than the 63 bytes Postgres takes", val)
		}
		out = append(out, val)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("tag option %s needs values, as in %s=waiting done", opt, opt)
	}
	return out, nil
}

// fixedValues checks that a field's type can hold the values of its tag.
func fixedValues(t reflect.Type, tag *fieldTag) error {
	if tag.check != "" && tag.oneOf != nil {
		return errors.New("oneof is a check too; write its values in check= with the rest")
	}
	if tag.oneOf == nil && tag.enum == nil {
		return nil
	}
	if tag.oneOf != nil && tag.enum != nil {
		return errors.New("oneof and enum do the same; use one of them")
	}
	kind := valueType(t).Kind()
	switch {
	case tag.json:
		return errors.New("a json field takes no oneof or enum")
	case kind == reflect.String:
		return nil
	case tag.enum != nil:
		return errors.New("enum is for a string field")
	case !isInteger(kind):
		return errors.New("oneof is for a string or an integer field")
	}
	for _, v := range tag.oneOf {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || strconv.FormatInt(n, 10) != v {
			return fmt.Errorf("oneof: %q is not an integer", v)
		}
	}
	return nil
}

// valueType is what a field holds without its pointer or sql.Null.
func valueType(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if inner, ok := nullTypes[t]; ok {
		return inner
	}
	if t.PkgPath() == "database/sql" && strings.HasPrefix(t.Name(), "Null[") {
		return t.Field(0).Type
	}
	return t
}

func (m *model) isTextCol(ci int) bool {
	return valueType(m.typ.FieldByIndex(m.cols[ci].index).Type).Kind() == reflect.String
}

func (m *model) checkName(ci int) string {
	if n := m.cols[ci].tag.chkName; n != "" {
		return n
	}
	return m.table[strings.LastIndexByte(m.table, '.')+1:] + "_" + m.cols[ci].name + "_check"
}

// storedName is the name the database keeps: Postgres cuts one at 63 bytes.
func storedName(d Dialect, name string) string {
	if d.kind != kindPostgres || len(name) <= 63 {
		return name
	}
	n := 63
	for !utf8.RuneStart(name[n]) {
		n--
	}
	return name[:n]
}

// enumName is the Postgres type of a column tagged enum: the one in type=, or
// <table>_<column>_enum in the schema of the table.
func (m *model) enumName(ci int) string {
	if t := m.cols[ci].tag.typ; t != "" {
		return t
	}
	return m.table + "_" + m.cols[ci].name + "_enum"
}

func (m *model) valueList(ci int, values []string) string {
	out := make([]string, len(values))
	for i, v := range values {
		if out[i] = v; m.isTextCol(ci) {
			out[i] = quoteText(v)
		}
	}
	return strings.Join(out, ", ")
}

// checkFixed compares the values of oneof and enum with what the database
// allows in the columns it has.
func (m *model) checkFixed(ctx context.Context, db *DB, cols []dbColumn, problems []problem, missing map[int]bool, same func(a, b string) bool) ([]problem, error) {
	oneOf, enum := false, false
	for ci, c := range m.cols {
		oneOf = oneOf || m.limited(db.dialect, ci)
		enum = enum || c.tag.enum != nil && !missing[ci]
	}
	var checks []dbCheck
	var err error
	if oneOf {
		if checks, err = m.dbChecks(ctx, db); err != nil {
			return nil, err
		}
	}
	labels := map[string][]string{}
	if enum && db.dialect.kind == kindPostgres {
		type label struct{ Col, Label string }
		rows, err := Select[label](ctx, db, `SELECT a.attname AS col, e.enumlabel AS label FROM pg_attribute a
			JOIN pg_enum e ON e.enumtypid = a.atttypid
			WHERE a.attrelid = to_regclass(?) AND a.attnum > 0 AND NOT a.attisdropped ORDER BY a.attnum, e.enumsortorder`, m.quoted.ansi)
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			labels[r.Col] = append(labels[r.Col], r.Label)
		}
	}
	equal := func(a, b string) bool { return a == b }
	for ci, c := range m.cols {
		switch {
		case c.tag.enum != nil && !missing[ci] && db.dialect.kind != kindSQLite:
			dc := cols[slices.IndexFunc(cols, func(dc dbColumn) bool { return same(dc.Name, c.name) })]
			have := labels[dc.Name]
			if db.dialect.kind == kindMySQL && strings.HasPrefix(strings.ToLower(dc.Type), "enum(") {
				have = literals(dc.Type, true)
			}
			if have == nil {
				problems = append(problems, problem{text: fmt.Sprintf("column %s is %s, not an enum of (%s)", c.name, dc.Type, m.valueList(ci, c.tag.enum))})
			} else if db.dialect.kind == kindPostgres && len(c.tag.enum) > len(have) && holdsAll(c.tag.enum, have) {
				problems = append(problems, problem{text: fmt.Sprintf("the enum of column %s has only the values (%s), the struct says (%s)", c.name, m.valueList(ci, have), m.valueList(ci, c.tag.enum)), fix: fixEnum, ref: ci})
			} else if !sameSet(c.tag.enum, have, equal) {
				problems = append(problems, problem{text: fmt.Sprintf("the enum of column %s has the values (%s), the struct says (%s)", c.name, m.valueList(ci, have), m.valueList(ci, c.tag.enum))})
			}
		case c.tag.check != "":
			i := slices.IndexFunc(checks, func(ck dbCheck) bool {
				return same(ck.name, storedName(db.dialect, m.checkName(ci))) || same(ck.name, storedName(db.dialect, "chk_"+m.table[strings.LastIndexByte(m.table, '.')+1:]+"_"+c.name))
			})
			if i >= 0 && strings.Contains(readPatterns().stringLiterals.ReplaceAllString(checks[i].def, ""), "NOT ENFORCED") {
				problems = append(problems, problem{text: fmt.Sprintf("constraint %s is NOT ENFORCED, so any value passes", checks[i].name)})
			} else if i < 0 {
				problems = append(problems, problem{text: fmt.Sprintf("constraint %s, CHECK (%s), is missing", m.checkName(ci), c.tag.check), fix: fixCheck, ref: ci})
			}
		case m.allowed(db.dialect, ci) != nil:
			values := m.allowed(db.dialect, ci)
			text := m.isTextCol(ci)
			own, found := -1, false
			for i, ck := range checks {
				if same(ck.name, storedName(db.dialect, m.checkName(ci))) {
					own = i
				}
				if !missing[ci] && limitsTo(ck.def, c.name, text, same) && sameSet(values, literals(ck.def, text), equal) {
					found = true
				}
			}
			switch {
			case found:
			case own >= 0:
				problems = append(problems, problem{text: fmt.Sprintf("constraint %s is %s, the struct says column %s is one of (%s)", checks[own].name, checks[own].def, c.name, m.valueList(ci, values))})
			default:
				problems = append(problems, problem{text: fmt.Sprintf("no CHECK keeps column %s to (%s)", c.name, m.valueList(ci, values)), fix: fixCheck, ref: ci})
			}
		}
	}
	return problems, nil
}

// allowed is the values a CHECK keeps a column to: those of oneof, and on
// SQLite, which has no ENUM, those of enum.
func (m *model) allowed(d Dialect, ci int) []string {
	if tag := m.cols[ci].tag; d.kind == kindSQLite && tag.enum != nil {
		return tag.enum
	}
	return m.cols[ci].tag.oneOf
}

func (m *model) limited(d Dialect, ci int) bool {
	return m.cols[ci].tag.check != "" || m.allowed(d, ci) != nil
}

func (m *model) dbChecks(ctx context.Context, db *DB) ([]dbCheck, error) {
	if db.dialect.kind == kindSQLite {
		schema, table := splitTable(db.dialect, m.table)
		ddl, err := Get[string](ctx, db, constSQL("SELECT sql FROM "+quoteIdent(db.dialect, schema)+".sqlite_schema WHERE type IN ('table', 'view') AND name = ? COLLATE NOCASE"), table)
		if err != nil {
			return nil, err
		}
		return sqliteChecks(ddl), nil
	}
	if db.dialect.kind == kindPostgres {
		type row struct{ Name, Def string }
		rows, err := Select[row](ctx, db, `SELECT conname AS name, pg_get_constraintdef(oid) AS def FROM pg_constraint
			WHERE conrelid = to_regclass(?) AND contype = 'c' ORDER BY conname`, m.quoted.ansi)
		out := make([]dbCheck, len(rows))
		for i, r := range rows {
			out[i] = dbCheck{r.Name, r.Def}
		}
		return out, err
	}
	rows, err := db.Rows(ctx, constSQL("SHOW CREATE TABLE "+m.quoted.in(db.dialect)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []dbCheck
	for rows.Next() {
		var name, ddl sql.NullString
		if err := rows.Scan(&name, &ddl); err != nil {
			return nil, err
		}
		for line := range strings.Lines(ddl.String) {
			line = strings.TrimSpace(line)
			i := strings.Index(line, "CHECK (")
			if i < 0 {
				continue
			}
			ck := dbCheck{def: strings.TrimSuffix(line[i:], ",")}
			if rest, ok := strings.CutPrefix(line[:i], "CONSTRAINT "); ok {
				ck.name = strings.Trim(strings.TrimSpace(rest), "`\"")
			}
			out = append(out, ck)
		}
	}
	return out, rows.Err()
}

// limitsTo reports whether def does nothing but compare the column with values,
// as IN does. NOT IN, <, another column or a function is not such a list, and
// neither is a constraint the database does not enforce.
func limitsTo(def, col string, text bool, same func(a, b string) bool) bool {
	def = strings.TrimSuffix(strings.TrimSuffix(def, " NOT VALID"), " NO INHERIT")
	def = readPatterns().castTypes.ReplaceAllString(readPatterns().stringLiterals.ReplaceAllString(def, "''"), "")
	def = readPatterns().isNotNull.ReplaceAllString(def, "$1")
	found := false
	for _, w := range readPatterns().checkWords.FindAllString(def, -1) {
		switch name := strings.Trim(w, "`\""); {
		case same(name, col):
			found = true
		case w != name:
			return false
		case strings.HasPrefix(w, "_"), !text && strings.Trim(w, "0123456789") == "":
		case !slices.Contains(listWords, strings.ToLower(w)):
			return false
		}
	}
	return found && strings.Trim(readPatterns().checkWords.ReplaceAllString(def, ""), "()[]=,-' ") == ""
}

// literals returns the strings in an SQL expression, or its integers when text
// is false. Postgres prints a negative one as '-1'::integer, MySQL as -(1).
func literals(def string, text bool) []string {
	var out []string
	minus := ""
	for i := 0; i < len(def); {
		switch c := def[i]; {
		case c == '\'':
			var b strings.Builder
			for i++; i < len(def); i++ {
				if def[i] == '\\' && i+1 < len(def) {
					i++
				} else if def[i] == '\'' {
					if i+1 >= len(def) || def[i+1] != '\'' {
						break
					}
					i++
				}
				b.WriteByte(def[i])
			}
			i++
			out = append(out, b.String())
			minus = ""
		case c == '`' || c == '"':
			if j := strings.IndexByte(def[i+1:], c); j >= 0 {
				i += j + 1
			}
			i++
			minus = ""
		case c == '-':
			minus = "-"
			i++
		case c == '(' || c == ' ':
			i++
		case c == '_' || c >= '0' && c <= '9' || c|0x20 >= 'a' && c|0x20 <= 'z' || c >= 0x80:
			j := i
			for j < len(def) && (def[j] == '_' || def[j] >= '0' && def[j] <= '9' || def[j]|0x20 >= 'a' && def[j]|0x20 <= 'z' || def[j] >= 0x80) {
				j++
			}
			if word := def[i:j]; !text && strings.Trim(word, "0123456789") == "" {
				out = append(out, minus+word)
			}
			i, minus = j, ""
		default:
			i++
			minus = ""
		}
	}
	return out
}

// enumLabels asks Postgres which of the types the models name exist.
func (m *model) enumLabels(ctx context.Context, db *DB, have map[string][]string) error {
	if db.dialect.kind != kindPostgres {
		return nil
	}
	for ci, c := range m.cols {
		if c.tag.enum == nil {
			continue
		}
		name := quoteIdent(db.dialect, m.enumName(ci))
		if _, ok := have[name]; ok {
			continue
		}
		labels, err := Select[string](ctx, db, "SELECT enumlabel FROM pg_enum WHERE enumtypid = to_regtype(?) ORDER BY enumsortorder", name)
		if err != nil {
			return err
		}
		if len(labels) > 0 {
			have[name] = labels
		}
	}
	return nil
}

// enumType is the CREATE TYPE a column tagged enum still needs on Postgres.
func (dr *draft) enumType(m *model, ci int) (stmts []string, todo string) {
	c := m.cols[ci]
	if c.tag.enum == nil || dr.d.kind != kindPostgres {
		return nil, ""
	}
	name := quoteIdent(dr.d, m.enumName(ci))
	have, ok := dr.enums[name]
	if !ok {
		if dr.enums == nil {
			dr.enums = map[string][]string{}
		}
		dr.enums[name] = c.tag.enum
		return []string{"CREATE TYPE " + name + " AS ENUM (" + m.valueList(ci, c.tag.enum) + ")"}, ""
	}
	if !holdsAll(c.tag.enum, have) {
		return nil, fmt.Sprintf("column %s: type %s has the values (%s), the struct says (%s)", c.name, name, m.valueList(ci, have), m.valueList(ci, c.tag.enum))
	}
	for i, v := range c.tag.enum {
		if slices.Contains(have, v) {
			continue
		}
		at := " BEFORE " + quoteText(have[0])
		if i > 0 {
			at = " AFTER " + quoteText(c.tag.enum[i-1])
		}
		stmts = append(stmts, "ALTER TYPE "+name+" ADD VALUE "+quoteText(v)+at)
	}
	dr.enums[name] = c.tag.enum
	return stmts, ""
}

func holdsAll(list, values []string) bool {
	return !slices.ContainsFunc(values, func(v string) bool { return !slices.Contains(list, v) })
}

func (dr *draft) checkSQL(m *model, ci int) string {
	c := m.cols[ci]
	if c.tag.check != "" {
		return "CONSTRAINT " + quoteIdent(dr.d, m.checkName(ci)) + " CHECK (" + c.tag.check + ")"
	}
	return "CONSTRAINT " + quoteIdent(dr.d, m.checkName(ci)) + " CHECK (" + c.quoted.in(dr.d) + " IN (" + m.valueList(ci, m.allowed(dr.d, ci)) + "))"
}

func (dr *draft) addCheck(m *model, ci int) {
	if dr.d.kind == kindSQLite {
		if !dr.added[ci] {
			dr.sqliteCannotAdd(m, "no "+dr.checkSQL(m, ci))
		}
		return
	}
	dr.stmts = append(dr.stmts, "ALTER TABLE "+m.quoted.in(dr.d)+" ADD "+dr.checkSQL(m, ci))
}
