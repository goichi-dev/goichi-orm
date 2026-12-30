package orm

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

var (
	errReferences = errors.New("tag option references is table.column, or name:table.column for the columns of one key, as in references=patients.id")

	onDeletes = map[string]string{"cascade": "CASCADE", "setnull": "SET NULL", "restrict": "RESTRICT"}
)

type refTag struct {
	name, table, col string
}

type foreignKey struct {
	name     string
	table    string
	cols     []int
	refs     []string
	onDelete string
}

func readReference(v string) (refTag, error) {
	name, target, named := strings.Cut(v, ":")
	if !named {
		name, target = "", v
	}
	i := strings.LastIndexByte(target, '.')
	if i <= 0 || i == len(target)-1 || named && name == "" || strings.ContainsAny(v, " \t'\"`();") || strings.Contains(target, ":") {
		return refTag{}, errReferences
	}
	return refTag{name, target[:i], target[i+1:]}, nil
}

// addForeign collects the foreign keys after every column is known.
func (m *model) addForeign() error {
	for ci, c := range m.cols {
		if c.tag.onDelete != "" && len(c.tag.refs) == 0 {
			return fmt.Errorf("orm: %s: ondelete on column %s has no references= beside it", m.typ, c.name)
		}
		for _, r := range c.tag.refs {
			if r.name != "" {
				if i := slices.IndexFunc(m.foreign, func(k foreignKey) bool { return strings.EqualFold(k.name, r.name) }); i >= 0 {
					k := &m.foreign[i]
					if k.table != r.table || slices.Contains(k.refs, r.col) || k.onDelete != "" && c.tag.onDelete != "" && k.onDelete != c.tag.onDelete {
						return fmt.Errorf("orm: %s: the columns of foreign key %s must name different columns of one table and one ondelete", m.typ, r.name)
					}
					k.cols, k.refs = append(k.cols, ci), append(k.refs, r.col)
					if k.onDelete == "" {
						k.onDelete = c.tag.onDelete
					}
					continue
				}
			}
			m.foreign = append(m.foreign, foreignKey{name: r.name, table: r.table, cols: []int{ci}, refs: []string{r.col}, onDelete: c.tag.onDelete})
		}
	}
	for i := range m.foreign {
		k := &m.foreign[i]
		for _, ci := range k.cols {
			if c := m.cols[ci]; k.onDelete == "SET NULL" && (c.pk || c.tag.notNull || !c.tag.nullZero && !canHoldNull(m.typ.FieldByIndex(c.index).Type)) {
				return fmt.Errorf("orm: %s: column %s cannot be NULL, so ondelete=setnull cannot empty it", m.typ, c.name)
			}
		}
		if k.name == "" {
			k.name = m.table[strings.LastIndexByte(m.table, '.')+1:] + "_" + m.cols[k.cols[0]].name + "_fkey"
		}
	}
	return nil
}

func (m *model) describeForeign(k foreignKey) string {
	cols := make([]string, len(k.cols))
	for i, ci := range k.cols {
		cols[i] = m.cols[ci].name
	}
	return fmt.Sprintf("(%s) to %s (%s)", strings.Join(cols, ", "), k.table, strings.Join(k.refs, ", "))
}

type dbForeignPart struct {
	Name     string
	Same     bool
	Col      string
	Ref      string
	OnDelete string
}

func (m *model) checkForeign(ctx context.Context, db *DB, schema, table string, problems []problem, same func(a, b string) bool) ([]problem, error) {
	for ki, k := range m.foreign {
		var parts []dbForeignPart
		var err error
		switch db.dialect.kind {
		case kindSQLite:
			_, refTable := splitTable(db.dialect, k.table)
			parts, err = Select[dbForeignPart](ctx, db, "SELECT CAST(f.id AS TEXT) AS name, f.`table` = ? COLLATE NOCASE AS same, f.`from` AS col, COALESCE(f.`to`, (SELECT p.name FROM pragma_table_info(f.`table`, ?) p WHERE p.pk = f.seq + 1), '') AS ref, f.on_delete FROM pragma_foreign_key_list(?, ?) f ORDER BY f.id, f.seq", refTable, schema, table, schema)
		case kindPostgres:
			parts, err = Select[dbForeignPart](ctx, db, `SELECT c.conname AS name, COALESCE(c.confrelid = to_regclass(?), FALSE) AS same, a.attname AS col, r.attname AS ref,
				CASE c.confdeltype WHEN 'c' THEN 'CASCADE' WHEN 'n' THEN 'SET NULL' WHEN 'd' THEN 'SET DEFAULT' WHEN 'r' THEN 'RESTRICT' ELSE 'NO ACTION' END AS on_delete
				FROM pg_constraint c CROSS JOIN LATERAL unnest(c.conkey, c.confkey) WITH ORDINALITY AS u(col, ref, n)
				JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = u.col
				JOIN pg_attribute r ON r.attrelid = c.confrelid AND r.attnum = u.ref
				WHERE c.conrelid = to_regclass(?) AND c.contype = 'f' ORDER BY c.conname, u.n`, quoteIdent(db.dialect, k.table), m.quoted.ansi)
		default:
			refSchema, refTable := schema, k.table
			if i := strings.LastIndexByte(refTable, '.'); i >= 0 {
				refSchema, refTable = refTable[:i], refTable[i+1:]
			}
			parts, err = Select[dbForeignPart](ctx, db, `SELECT k.CONSTRAINT_NAME AS name,
				k.REFERENCED_TABLE_SCHEMA = COALESCE(NULLIF(?, ''), DATABASE()) AND LOWER(k.REFERENCED_TABLE_NAME) = LOWER(?) AS same,
				k.COLUMN_NAME AS col, k.REFERENCED_COLUMN_NAME AS ref, r.DELETE_RULE AS on_delete
				FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r
				ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME AND r.TABLE_NAME = k.TABLE_NAME
				WHERE k.TABLE_SCHEMA = COALESCE(NULLIF(?, ''), DATABASE()) AND k.TABLE_NAME = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL
				ORDER BY k.CONSTRAINT_NAME, k.ORDINAL_POSITION`, refSchema, refTable, schema, table)
		}
		if err != nil {
			return nil, err
		}
		found, other := false, ""
		for len(parts) > 0 {
			n := 1
			for n < len(parts) && parts[n].Name == parts[0].Name {
				n++
			}
			fk := parts[:n]
			parts = parts[n:]
			if !fk[0].Same || n != len(k.cols) {
				continue
			}
			match := true
			for i, ci := range k.cols {
				match = match && slices.ContainsFunc(fk, func(p dbForeignPart) bool { return same(p.Col, m.cols[ci].name) && same(p.Ref, k.refs[i]) })
			}
			if !match {
				continue
			}
			rule := fk[0].OnDelete
			none := rule == "NO ACTION" || rule == "RESTRICT"
			if rule == k.onDelete || none && (k.onDelete == "" || k.onDelete == "RESTRICT" && db.dialect.kind == kindMySQL) {
				found = true
				break
			}
			other = fmt.Sprintf("foreign key %s of %s has ON DELETE %s, the struct says %s", fk[0].Name, m.describeForeign(k), rule, orNoAction(k.onDelete))
		}
		switch {
		case found:
		case other != "":
			problems = append(problems, problem{text: other})
		default:
			problems = append(problems, problem{text: "no foreign key from " + m.describeForeign(k), fix: fixForeign, ref: ki})
		}
	}
	return problems, nil
}

func orNoAction(rule string) string {
	if rule == "" {
		return "NO ACTION"
	}
	return rule
}

func (dr *draft) addForeign(m *model, ki int) {
	k := m.foreign[ki]
	if dr.d.kind == kindSQLite {
		if len(k.cols) != 1 || !dr.added[k.cols[0]] || !dr.nullable[k.cols[0]] {
			dr.sqliteCannotAdd(m, "no foreign key from "+m.describeForeign(k))
		}
		return
	}
	cols, refs := make([]string, len(k.cols)), make([]string, len(k.cols))
	for i, ci := range k.cols {
		cols[i], refs[i] = m.cols[ci].quoted.in(dr.d), quoteIdent(dr.d, k.refs[i])
	}
	s := "ALTER TABLE " + m.quoted.in(dr.d) + " ADD CONSTRAINT " + quoteIdent(dr.d, k.name) + " FOREIGN KEY (" + strings.Join(cols, ", ") +
		") REFERENCES " + quoteIdent(dr.d, k.table) + " (" + strings.Join(refs, ", ") + ")"
	if k.onDelete != "" {
		s += " ON DELETE " + k.onDelete
	}
	dr.last = append(dr.last, s)
}
