package orm

import (
	"context"
	"database/sql"
	"encoding"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"unicode/utf8"
)

var textMarshalerType = reflect.TypeFor[encoding.TextMarshaler]()

type dbComment struct {
	Name    string `db:"name"`
	Comment string `db:"comment"`
	Can     bool   `db:"can"`
}

// comments gives the columns a table already has the comments of their fields, where the
// database has none. A comment somebody wrote there stays: it may say more than the tag.
// It is a NOTE, never a TODO, as an app must not fail to start over a comment.
func (dr *draft) comments(ctx context.Context, db *DB, m *model) error {
	if dr.d.kind == kindSQLite || !slices.ContainsFunc(m.cols, func(c column) bool { return c.tag.comment != "" }) {
		return nil
	}
	have, err := m.dbComments(ctx, db)
	if err != nil {
		return err
	}
	add := dr.writeComments(m, have)
	if len(add) == 0 {
		return nil
	}
	return dr.modifyComments(ctx, db, m, add)
}

// writeComments adds the statements of Postgres and the notes, and returns the columns
// that take an ALTER TABLE of MySQL.
func (dr *draft) writeComments(m *model, have []dbComment) []int {
	want := map[string]int{}
	for ci, c := range m.cols {
		if c.tag.comment != "" {
			want[dr.foldName(c.name)] = ci
		}
	}
	var add []int
	var differ []string
	for _, h := range have {
		ci, ok := want[dr.foldName(h.Name)]
		if !ok || h.Comment == m.cols[ci].tag.comment {
			continue
		}
		name := m.cols[ci].name
		switch why := dr.badComment(m.cols[ci].tag.comment); {
		case h.Comment != "":
			differ = append(differ, name)
		case why != "":
			dr.note(m, "column %s keeps no comment, as the one of its tag %s", name, why)
		case !h.Can:
			dr.note(m, "column %s has no comment, and this user cannot write it: only the owner of the table can, in a database whose encoding is UTF8", name)
		default:
			add = append(add, ci)
		}
	}
	if len(differ) > 0 {
		dr.note(m, "the database has another comment than the tag for %s; it stays until a migration of yours changes it", strings.Join(differ, ", "))
	}
	if dr.d.kind != kindPostgres {
		return add
	}
	for _, ci := range add {
		dr.comment(m, ci)
	}
	return nil
}

func (dr *draft) note(m *model, format string, args ...any) {
	dr.notes = append(dr.notes, m.table+": "+fmt.Sprintf(format, args...))
}

func (dr *draft) foldName(name string) string {
	if dr.d.kind == kindPostgres {
		return name
	}
	return strings.ToLower(name)
}

func (m *model) dbComments(ctx context.Context, db *DB) ([]dbComment, error) {
	if db.dialect.kind == kindPostgres {
		return Select[dbComment](ctx, db, `SELECT a.attname AS name, COALESCE(col_description(a.attrelid, a.attnum), '') AS comment,
			pg_has_role(c.relowner, 'USAGE') AND getdatabaseencoding() = 'UTF8' AS can
			FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid
			WHERE a.attrelid = to_regclass(?) AND a.attnum > 0 AND NOT a.attisdropped ORDER BY a.attnum`, m.quoted.ansi)
	}
	schema, table := splitTable(db.dialect, m.table)
	return Select[dbComment](ctx, db, `SELECT COLUMN_NAME AS name, COLUMN_COMMENT AS comment, TRUE AS can FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = COALESCE(NULLIF(?, ''), DATABASE()) AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION`, schema, table)
}

// modifyComments writes the ALTER TABLE for MySQL and MariaDB, which take a comment only
// with the whole definition of its column. The definitions are the server's own, word for
// word, and INSTANT has the server refuse whatever would touch a row.
func (dr *draft) modifyComments(ctx context.Context, db *DB, m *model, add []int) error {
	made, err := db.showCreate(ctx, m.quoted.mysql)
	if err != nil {
		return err
	}
	var parts, byHand []string
	for _, ci := range add {
		c := m.cols[ci]
		def := columnLine(made, c.quoted.mysql)
		if def == "" {
			byHand = append(byHand, c.name)
			continue
		}
		parts = append(parts, "MODIFY "+def+" COMMENT "+quoteText(c.tag.comment))
	}
	if len(parts) > 0 {
		dr.modify = append(dr.modify, "ALTER TABLE "+m.quoted.mysql+" "+strings.Join(parts, ", ")+", ALGORITHM=INSTANT")
	}
	if len(byHand) > 0 {
		dr.note(m, "columns without the comment of their tag: %s; write it by hand with ALTER TABLE ... MODIFY and the whole definition", strings.Join(byHand, ", "))
	}
	return nil
}

// runComments runs the ALTER TABLEs of modifyComments. An app starts without its comments
// all the same, so what the server refuses is left for the next run; OnQuery sees it. While
// one waits for its turn every query of the table waits behind it, so that is kept short,
// and a table in use ends the round.
func (db *DB) runComments(ctx context.Context, stmts []string) error {
	if len(stmts) == 0 {
		return nil
	}
	wait, err := Get[int64](ctx, db, "SELECT @@SESSION.lock_wait_timeout")
	if err != nil {
		return err
	}
	if _, err := db.run(ctx, "SET SESSION lock_wait_timeout = 2", nil); err != nil {
		return err
	}
	for _, s := range stmts {
		if _, err := db.run(ctx, s, nil); errors.Is(err, ErrRetry) || ctx.Err() != nil {
			break
		}
	}
	_, err = db.run(ctx, fmt.Sprintf("SET SESSION lock_wait_timeout = %d", wait), nil)
	return err
}

// ColumnComments returns a function that knows the comment= of the columns of models
// (struct values or pointers with TableName(), as for Check), for the DescribeFields of
// goichi's DocsConfig, so that an API reference says the same as the database:
//
//	DescribeFields: []func(reflect.Type, reflect.StructField) string{
//		orm.ColumnComments(Unit{}, Asset{}),
//	}
//
// A field that has comment= in its own tag has that text, in any struct. Another field,
// such as one of a request, has the text of the column with the name in its json, query,
// param, header or form tag, when every model with such a column says the same about it:
// where one says something else or nothing, the answer is "". It is "" too for a list, a
// map or a struct, unless the column has the same type, and where only one of the two is
// a bool. A model Check could not read panics.
func ColumnComments(models ...any) func(owner reflect.Type, field reflect.StructField) string {
	type said struct {
		text string
		typ  reflect.Type
	}
	columns := map[string]said{}
	for _, v := range models {
		t := reflect.TypeOf(v)
		for t != nil && t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		if t == nil {
			panic("orm: ColumnComments of a nil model")
		}
		m, err := modelOf(t)
		if err != nil {
			panic(err.Error())
		}
		for _, c := range m.cols {
			f := t.FieldByIndex(c.index)
			names := []string{c.name}
			if name, _, _ := strings.Cut(f.Tag.Get("json"), ","); name != "" && name != "-" {
				names = append(names, name)
			}
			for _, name := range names {
				have, ok := columns[name]
				if ok && have.text != c.tag.comment {
					columns[name] = said{}
				} else if !ok {
					columns[name] = said{c.tag.comment, f.Type}
				}
			}
		}
	}
	return func(_ reflect.Type, field reflect.StructField) string {
		if tag, err := readTag(field); err == nil && !tag.skip && tag.comment != "" {
			return tag.comment
		}
		text := ""
		for _, key := range [...]string{"json", "query", "param", "header", "form"} {
			name, _, _ := strings.Cut(field.Tag.Get(key), ",")
			if name == "" || name == "-" {
				continue
			}
			c := columns[name]
			if c.text == "" || !sameThing(field.Type, c.typ) || text != "" && text != c.text {
				return ""
			}
			text = c.text
		}
		return text
	}
}

// sameThing reports whether a field can mean what a column of the same name does: a list
// of units is not the code of one, and a number of withdrawals not the leave to withdraw.
func sameThing(field, column reflect.Type) bool {
	for field.Kind() == reflect.Pointer {
		field = field.Elem()
	}
	for column.Kind() == reflect.Pointer {
		column = column.Elem()
	}
	if field == column || field.Kind() == reflect.Interface {
		return true
	}
	return singleValue(field) && singleValue(column) && (field.Kind() == reflect.Bool) == (column.Kind() == reflect.Bool || column == reflect.TypeFor[sql.NullBool]())
}

// singleValue reports whether JSON writes t as a single value, such as a text or a time.
func singleValue(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map, reflect.Struct:
		return t.Implements(textMarshalerType) || t.PkgPath() == "database/sql"
	}
	return true
}

// columnLine is the definition of a column in the text of SHOW CREATE TABLE, or "" when
// something in it may not stand before a COMMENT. A backslash in a default means another
// value in the sql_mode NO_BACKSLASH_ESCAPES, and SHOW CREATE TABLE writes it the same.
func columnLine(text, quoted string) string {
	for line := range strings.SplitSeq(text, "\n") {
		def, ok := strings.CutPrefix(strings.TrimSpace(line), quoted+" ")
		if !ok {
			continue
		}
		upper := strings.ToUpper(def)
		if strings.Count(def, "'")%2 != 0 || strings.Contains(def, "/*") || strings.Contains(def, "--") ||
			strings.ContainsAny(def, ";#\r\\") || !utf8.ValidString(def) || strings.Contains(upper, "CHECK") || strings.Contains(upper, "GENERATED") || strings.Contains(upper, " COMMENT ") {
			return ""
		}
		return quoted + " " + strings.TrimSuffix(def, ",")
	}
	return ""
}
