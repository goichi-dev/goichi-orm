package orm

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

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
// with the whole definition of its column. The definitions are the server's own; what they
// leave out would be lost, so AutoMigrate does not run it.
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
		dr.note(m, "columns without the comment of their tag; read the definitions, then run ALTER TABLE %s %s;", m.quoted.mysql, strings.Join(parts, ", "))
	}
	if len(byHand) > 0 {
		dr.note(m, "columns without the comment of their tag: %s; write it by hand with ALTER TABLE ... MODIFY and the whole definition", strings.Join(byHand, ", "))
	}
	return nil
}

// columnLine is the definition of a column in the text of SHOW CREATE TABLE, or "" when
// something in it may not stand before a COMMENT.
func columnLine(text, quoted string) string {
	for line := range strings.SplitSeq(text, "\n") {
		def, ok := strings.CutPrefix(strings.TrimSpace(line), quoted+" ")
		if !ok {
			continue
		}
		upper := strings.ToUpper(def)
		if strings.Count(def, "'")%2 != 0 || strings.Contains(def, "/*") || strings.Contains(def, "--") ||
			strings.ContainsAny(def, ";#\r") || strings.Contains(upper, "CHECK") || strings.Contains(upper, "GENERATED") || strings.Contains(upper, " COMMENT ") {
			return ""
		}
		return quoted + " " + strings.TrimSuffix(def, ",")
	}
	return ""
}
