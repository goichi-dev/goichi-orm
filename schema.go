package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

const (
	fixNone fixKind = iota
	fixTable
	fixColumn
	fixUnique
	fixIndex
	fixCheck
	fixForeign
	fixEnum
)

var nullableKinds = []reflect.Kind{reflect.Pointer, reflect.Interface, reflect.Slice, reflect.Map}

type dbColumn struct {
	Name      string         `db:"name"`
	Type      string         `db:"type"`
	Nullable  bool           `db:"nullable"`
	Default   bool           `db:"has_default"`
	OnUpdate  bool           `db:"on_update"`
	NullIsNow bool           `db:"null_is_now"`
	Charset   sql.NullString `db:"charset"`
	Collation sql.NullString `db:"collation"`
}

type dbIndexPart struct {
	Index string         `db:"index_name"`
	Col   sql.NullString `db:"col"`
	Expr  sql.NullString `db:"expr"`
}

type dbIndexColumn struct {
	Index  string         `db:"index_name"`
	Method string         `db:"method"`
	Class  string         `db:"class"`
	Whole  bool           `db:"whole"`
	Unique bool           `db:"is_unique"`
	Col    sql.NullString `db:"col"`
	Desc   bool           `db:"descending"`
}

type dbPlainIndex struct {
	name   string
	method string
	cols   []string
	class  []string
	desc   []bool
	whole  bool
	unique bool
	// usable is one of plain columns without a condition.
	usable bool
}

type fixKind int

type problem struct {
	text string
	fix  fixKind
	ref  int
}

type dbIndex struct {
	name  string
	parts []string
	shown []string
}

// Check compares each model, a struct value or pointer with TableName(),
// with the table in the database and returns every difference found, joined
// into one error, or nil. Run it at startup or in CI. It reads the catalog
// only, except on Postgres and SQLite, where each declared unique key other than the
// primary key is checked with EXPLAIN INSERT ... ON CONFLICT, the same index
// inference an Upsert gets; EXPLAIN without ANALYZE runs nothing but needs
// the INSERT privilege on Postgres.
//
// It reports a missing table or column, a column type a field cannot hold,
// a NULL-able column read into a field that cannot be NULL, a NOT NULL one of a field
// tagged nullzero, a NOT NULL
// column without a default that the struct does not write, a primary key
// that differs, a database-numbered key without a default, a declared unique
// key the table does not have, a declared index no index of the table covers
// (the same columns in the same order, direction and method, under any name), and on
// MySQL and MariaDB a unique key of the
// table the struct does not declare, since there any unique key starts an
// upsert's update, an sql_mode that is not strict, and a column that takes the
// current time by itself, with ON UPDATE or for a nil. On SQLite it reports a
// table that is not STRICT, and foreign keys the connection does not check.
func Check(ctx context.Context, db *DB, models ...any) error {
	var errs []error
	if db.dialect.kind == kindMySQL && len(models) > 0 {
		mode, err := Get[string](ctx, db, "SELECT @@SESSION.sql_mode")
		if err != nil {
			return fmt.Errorf("orm: sql_mode: %w", err)
		}
		if !strings.Contains(mode, "STRICT_TRANS_TABLES") && !strings.Contains(mode, "STRICT_ALL_TABLES") {
			errs = append(errs, fmt.Errorf("orm: sql_mode of the connection is not strict, so %s cuts text that is too long and changes numbers that do not fit instead of refusing them; add STRICT_TRANS_TABLES to it, on the server or as sql_mode in the DSN", db.dialect))
		}
	}
	var known []*model
	for _, v := range models {
		t := reflect.TypeOf(v)
		for t != nil && t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		if t == nil {
			errs = append(errs, errors.New("orm: Check of a nil model"))
			continue
		}
		m, err := modelOf(t)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		known = append(known, m)
		problems, err := m.check(ctx, db)
		if err != nil {
			errs = append(errs, fmt.Errorf("orm: %s: %w", m.table, err))
			continue
		}
		for _, p := range problems {
			errs = append(errs, fmt.Errorf("orm: %s (%s): %s", m.table, m.typ, p.text))
		}
	}
	if db.dialect.kind == kindSQLite && len(known) > 0 {
		if err := checkForeignKeysOn(ctx, db, known); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (m *model) check(ctx context.Context, db *DB) ([]problem, error) {
	schema, table := splitTable(db.dialect, m.table)
	var (
		cols    []dbColumn
		pk      []string
		indexes []dbIndex
		loose   bool
		err     error
	)
	switch db.dialect.kind {
	case kindPostgres:
		cols, pk, err = pgCatalog(ctx, db, m.quoted.ansi)
	case kindSQLite:
		cols, pk, loose, err = sqliteCatalog(ctx, db, schema, table)
	default:
		cols, pk, indexes, err = mysqlCatalog(ctx, db, schema, table)
	}
	if err != nil {
		return nil, err
	}
	if cols == nil {
		return []problem{{text: "table does not exist", fix: fixTable}}, nil
	}
	same := func(a, b string) bool {
		if db.dialect.kind == kindPostgres {
			return a == b
		}
		return strings.EqualFold(a, b)
	}
	var problems []problem
	add := func(format string, args ...any) {
		problems = append(problems, problem{text: fmt.Sprintf(format, args...)})
	}
	if loose {
		add("the table is not STRICT, so a column takes a value of any type, such as a text in an INTEGER; make a new table with STRICT and copy the rows")
	}
	fits := fieldFits
	if db.dialect.kind == kindSQLite {
		fits = sqliteFits
	}
	missing := map[int]bool{}
	used := make([]bool, len(cols))
	for ci, c := range m.cols {
		j := slices.IndexFunc(cols, func(dc dbColumn) bool { return same(dc.Name, c.name) })
		if j < 0 {
			problems = append(problems, problem{text: fmt.Sprintf("column %s does not exist", c.name), fix: fixColumn, ref: ci})
			missing[ci] = true
			continue
		}
		used[j] = true
		dc := cols[j]
		f := m.typ.FieldByIndex(c.index)
		if c.tag.json {
			if !hasAny(strings.ToLower(dc.Type), "json", "char", "text") {
				add("column %s is %s, which a field tagged json cannot read", c.name, dc.Type)
			}
		} else if p := fits(f.Type, dc.Type); p != "" {
			add("column %s is %s, %s", c.name, dc.Type, p)
		}
		if c.tag.writesNull() && !c.readOnly && !dc.Nullable {
			add("column %s is NOT NULL, but field %s is tagged nullzero, which writes NULL for a zero value; let the column be NULL, or take the tag away", c.name, f.Name)
		}
		if dc.Nullable && !c.tag.nullZero && !canHoldNull(f.Type) {
			add("column %s can be NULL, which field %s (%s) cannot read; use *%s or sql.Null[%s], or tag it nullable or nullzero to read NULL as the zero value", c.name, f.Name, f.Type, f.Type, f.Type)
		}
		if dc.OnUpdate && ci != m.updated && !c.readOnly && !strings.Contains(strings.ToUpper(c.tag.def), "ON UPDATE") {
			add("column %s takes the current time at every UPDATE of its row (ON UPDATE CURRENT_TIMESTAMP, which an older server gives the first TIMESTAMP of a table by itself); make it DATETIME(6), or tag field %s readonly if that is meant", c.name, f.Name)
		}
		if dc.NullIsNow && !c.readOnly && canHoldNull(f.Type) {
			add("column %s is a TIMESTAMP NOT NULL, in which this server stores the current time for the nil of field %s (%s); let the column be NULL", c.name, f.Name, f.Type)
		}
		if dc.Charset.Valid && dc.Charset.String != "utf8mb4" && isText(f.Type) {
			add("column %s is %s, which cannot hold every character a string can (utf8mb3 has no emoji, latin1 no Thai); convert it to utf8mb4", c.name, dc.Charset.String)
		}
		if ci == m.autoPK && !dc.Default && db.dialect.kind == kindSQLite {
			add("column %s is not an INTEGER PRIMARY KEY, the only column SQLite numbers, so a zero %s cannot be inserted", c.name, f.Name)
		} else if ci == m.autoPK && !dc.Default {
			add("column %s has no default, but a zero %s is inserted as DEFAULT; give it an identity, serial or AUTO_INCREMENT, or make the field a non-integer type", c.name, f.Name)
		}
	}
	for j, dc := range cols {
		if !used[j] && !dc.Nullable && !dc.Default {
			add("column %s is NOT NULL without a default and %s has no field for it, so every Insert fails", dc.Name, m.typ)
		}
	}
	var want []string
	for _, ci := range m.pk {
		want = append(want, m.cols[ci].name)
	}
	if !sameSet(want, pk, same) {
		have := "none"
		if len(pk) > 0 {
			have = "(" + strings.Join(pk, ", ") + ")"
		}
		add("primary key is %s, the struct says (%s)", have, strings.Join(want, ", "))
	}
	if db.dialect.kind != kindMySQL {
		problems, err = m.checkUpserts(ctx, db, problems, missing)
	} else {
		problems = m.checkMySQLUniques(db.dialect, indexes, problems)
		if err == nil {
			problems, err = m.checkCollations(ctx, db, cols, problems, same)
		}
	}
	if err == nil {
		problems, err = m.checkFixed(ctx, db, cols, problems, missing, same)
	}
	if err == nil && len(m.foreign) > 0 {
		problems, err = m.checkForeign(ctx, db, schema, table, problems, same)
	}
	if err != nil || len(m.indexes) == 0 {
		return problems, err
	}
	return m.checkIndexes(ctx, db, schema, table, problems, missing, same)
}

func (m *model) checkIndexes(ctx context.Context, db *DB, schema, table string, problems []problem, missing map[int]bool, same func(a, b string) bool) ([]problem, error) {
	var (
		rows []dbIndexColumn
		err  error
	)
	switch db.dialect.kind {
	case kindSQLite:
		rows, err = Select[dbIndexColumn](ctx, db, "SELECT l.name AS index_name, 'btree' AS method, '' AS class, NOT l.partial AS whole, l.`unique` AS is_unique, x.name AS col, x.`desc` AS descending FROM pragma_index_list(?, ?) l JOIN pragma_index_xinfo(l.name, ?) x WHERE x.`key` ORDER BY l.name, x.seqno", table, schema, schema)
	case kindPostgres:
		rows, err = Select[dbIndexColumn](ctx, db, `SELECT c.relname AS index_name, am.amname AS method, o.opcname AS class, i.indpred IS NULL AS whole, i.indisunique AS is_unique, a.attname AS col,
			(i.indoption[k.n - 1] & 1) = 1 AS descending
			FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid JOIN pg_am am ON am.oid = c.relam
			CROSS JOIN LATERAL unnest(i.indkey::int2[]) WITH ORDINALITY AS k(attnum, n)
			JOIN pg_opclass o ON o.oid = i.indclass[k.n - 1]
			LEFT JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = k.attnum
			WHERE i.indrelid = to_regclass(?) AND i.indisvalid AND k.n <= i.indnkeyatts ORDER BY c.relname, k.n`, m.quoted.ansi)
	default:
		rows, err = Select[dbIndexColumn](ctx, db, `SELECT INDEX_NAME AS index_name, LOWER(INDEX_TYPE) AS method, '' AS class, TRUE AS whole, NON_UNIQUE = 0 AS is_unique, COLUMN_NAME AS col,
			COALESCE(COLLATION = 'D', FALSE) AS descending
			FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = COALESCE(NULLIF(?, ''), DATABASE()) AND TABLE_NAME = ?
			ORDER BY INDEX_NAME, SEQ_IN_INDEX`, schema, table)
	}
	if err != nil {
		return nil, err
	}
	class, err := m.trigramClass(ctx, db)
	if err != nil {
		return nil, err
	}
	var have []dbPlainIndex
	for _, r := range rows {
		if r.Method == "gin" && r.Class == trigramClass {
			r.Method = trigram
		}
		if n := len(have); n == 0 || have[n-1].name != r.Index {
			have = append(have, dbPlainIndex{name: r.Index, method: r.Method, usable: r.Whole, whole: r.Whole, unique: r.Unique})
		}
		ix := &have[len(have)-1]
		ix.usable = ix.usable && r.Method == ix.method
		ix.cols = append(ix.cols, r.Col.String)
		ix.desc = append(ix.desc, r.Desc)
		ix.class = append(ix.class, r.Class)
		ix.usable = ix.usable && r.Col.Valid
	}
	for xi, ix := range m.indexes {
		method, ok := methodIn(db.dialect, ix.methods, class)
		if !ok && ix.optional() {
			continue
		}
		if !ok {
			if !slices.ContainsFunc(have, func(h dbPlainIndex) bool { return same(h.name, ix.name) }) {
				problems = append(problems, problem{text: fmt.Sprintf("index %s is missing; %s has no %s index, so this package does not write it, so create it by hand", ix.name, db.dialect, strings.Join(ix.methods, " or "))})
			}
			continue
		}
		if slices.ContainsFunc(ix.parts, func(p keyPart) bool { return missing[p.col] }) {
			problems = append(problems, problem{text: fmt.Sprintf("no index on %s", m.describe(ix)), fix: fixIndex, ref: xi})
			continue
		}
		want := make([]string, len(ix.parts))
		desc := make([]bool, len(ix.parts))
		for i, p := range ix.parts {
			if desc[i] = p.desc; p.col >= 0 && p.fn == "" {
				want[i] = m.cols[p.col].name
			}
		}
		switch method {
		case "":
			method = "btree"
		case "ngram":
			method = "fulltext"
		}
		if ix.where != "" && db.dialect.kind == kindMySQL {
			problems = append(problems, problem{text: fmt.Sprintf("%s has a condition, and %s has no partial indexes", m.describe(ix), db.dialect)})
			continue
		}
		classes := func(h dbPlainIndex) bool {
			for i, p := range ix.parts {
				if p.ops != "" && (i >= len(h.class) || h.class[i] != p.ops[strings.LastIndexByte(p.ops, '.')+1:]) {
					return false
				}
			}
			return true
		}
		if ix.text() {
			if !slices.ContainsFunc(have, func(h dbPlainIndex) bool {
				return same(h.name, ix.name) && h.method == method && h.unique == ix.unique && h.whole == (ix.where == "") && slices.EqualFunc(want, h.cols, same) && slices.Equal(desc, h.desc) && classes(h)
			}) {
				problems = append(problems, problem{text: fmt.Sprintf("no index named %s that is like %s", ix.name, m.describe(ix)), fix: fixIndex, ref: xi})
			}
			continue
		}
		if !slices.ContainsFunc(have, func(h dbPlainIndex) bool {
			return classes(h) && h.usable && (h.method == method || (len(ix.methods) == 0 && h.method == "hash" && db.dialect.kind == kindMySQL)) && slices.EqualFunc(want, h.cols, same) && slices.Equal(desc, h.desc)
		}) {
			problems = append(problems, problem{text: fmt.Sprintf("no index on %s", m.describe(ix)), fix: fixIndex, ref: xi})
		}
	}
	return problems, nil
}

func pgCatalog(ctx context.Context, db *DB, table string) ([]dbColumn, []string, error) {
	oid, err := Get[sql.NullString](ctx, db, "SELECT to_regclass(?)::oid::text", table)
	if err != nil {
		return nil, nil, err
	}
	if !oid.Valid {
		return nil, nil, nil
	}
	cols, err := Select[dbColumn](ctx, db, `SELECT a.attname AS name, format_type(a.atttypid, a.atttypmod) AS type,
		NOT a.attnotnull AS nullable, (a.atthasdef OR a.attidentity <> '' OR a.attgenerated <> '') AS has_default,
		NULL AS charset, NULL AS collation
		FROM pg_attribute a WHERE a.attrelid = ?::oid AND a.attnum > 0 AND NOT a.attisdropped ORDER BY a.attnum`, oid.String)
	if err != nil {
		return nil, nil, err
	}
	pk, err := Select[string](ctx, db, `SELECT a.attname FROM pg_index i
		JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
		WHERE i.indrelid = ?::oid AND i.indisprimary ORDER BY a.attnum`, oid.String)
	return cols, pk, err
}

func mysqlCatalog(ctx context.Context, db *DB, schema, table string) ([]dbColumn, []string, []dbIndex, error) {
	// MariaDB stores the current time for a NULL in any TIMESTAMP NOT NULL, MySQL with
	// explicit_defaults_for_timestamp OFF.
	nullIsNow := "TRUE"
	if !db.dialect.maria {
		nullIsNow = "@@explicit_defaults_for_timestamp = 0"
	}
	cols, err := Select[dbColumn](ctx, db, constSQL(`SELECT COLUMN_NAME AS name, COLUMN_TYPE AS type, IS_NULLABLE = 'YES' AS nullable,
		(COLUMN_DEFAULT IS NOT NULL OR EXTRA LIKE '%auto_increment%' OR EXTRA LIKE '%GENERATED%') AS has_default,
		EXTRA LIKE '%on update%' AS on_update,
		(DATA_TYPE = 'timestamp' AND IS_NULLABLE = 'NO' AND `+nullIsNow+`) AS null_is_now,
		CHARACTER_SET_NAME AS charset, COLLATION_NAME AS collation
		FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = COALESCE(NULLIF(?, ''), DATABASE()) AND TABLE_NAME = ?
		ORDER BY ORDINAL_POSITION`), schema, table)
	if err != nil || len(cols) == 0 {
		return nil, nil, nil, err
	}
	expr := "EXPRESSION"
	if db.dialect.maria {
		expr = "NULL"
	}
	parts, err := Select[dbIndexPart](ctx, db, constSQL(`SELECT INDEX_NAME AS index_name, COLUMN_NAME AS col, `+expr+` AS expr
		FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = COALESCE(NULLIF(?, ''), DATABASE()) AND TABLE_NAME = ?
		AND NON_UNIQUE = 0 ORDER BY INDEX_NAME, SEQ_IN_INDEX`), schema, table)
	if err != nil {
		return nil, nil, nil, err
	}
	var pk []string
	var indexes []dbIndex
	for _, p := range parts {
		part, shown := strings.ToLower(p.Col.String), p.Col.String
		if !p.Col.Valid {
			part, shown = normalizeExpr(p.Expr.String), p.Expr.String
		}
		if p.Index == "PRIMARY" {
			pk = append(pk, p.Col.String)
			continue
		}
		if n := len(indexes); n == 0 || indexes[n-1].name != p.Index {
			indexes = append(indexes, dbIndex{name: p.Index})
		}
		ix := &indexes[len(indexes)-1]
		ix.parts = append(ix.parts, part)
		ix.shown = append(ix.shown, shown)
	}
	return cols, pk, indexes, nil
}

func normalizeExpr(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '`', '"', '(', ')', ' ':
			return -1
		}
		return r
	}, strings.ToLower(s))
}

// checkUpserts asks for the plan of an INSERT with ON CONFLICT, which runs
// nothing and needs the same unique index an Upsert does.
func (m *model) checkUpserts(ctx context.Context, db *DB, problems []problem, missing map[int]bool) ([]problem, error) {
	for ui, u := range m.uniques {
		if u.pk {
			continue
		}
		if slices.ContainsFunc(u.parts, func(p keyPart) bool { return missing[p.col] }) {
			problems = append(problems, problem{text: fmt.Sprintf("no unique index matches %s", m.describe(u)), fix: fixUnique, ref: ui})
			continue
		}
		var b strings.Builder
		b.WriteString("EXPLAIN INSERT INTO ")
		b.WriteString(m.quoted.in(db.dialect))
		b.WriteString(" (")
		b.WriteString(m.cols[u.parts[0].col].quoted.in(db.dialect))
		b.WriteString(") VALUES (NULL)")
		b.WriteString(m.conflictSQL(db.dialect, &u, nil))
		explain := func(tx *DB) error {
			rows, err := tx.Rows(ctx, constSQL(b.String()))
			if err != nil {
				return err
			}
			return rows.Close()
		}
		var err error
		if asking := db.writable(); db.dialect.d1 {
			err = explain(asking)
		} else {
			err = asking.Tx(ctx, explain)
		}
		if err == nil {
			continue
		}
		if !strings.Contains(err.Error(), "42P10") && !strings.Contains(err.Error(), "no unique or exclusion constraint") && !strings.Contains(err.Error(), "does not match any PRIMARY KEY or UNIQUE constraint") {
			return nil, fmt.Errorf("checking unique key %s: %w", u.name, err)
		}
		have, lerr := m.uniqueIndexes(ctx, db)
		if lerr != nil {
			return nil, lerr
		}
		list := "none"
		if len(have) > 0 {
			list = strings.Join(have, "; ")
		}
		problems = append(problems, problem{text: fmt.Sprintf("no unique index matches %s, so an Upsert on it fails; unique indexes: %s", m.describe(u), list), fix: fixUnique, ref: ui})
	}
	return problems, nil
}

func (m *model) uniqueIndexes(ctx context.Context, db *DB) ([]string, error) {
	if db.dialect.kind == kindSQLite {
		schema, table := splitTable(db.dialect, m.table)
		return Select[string](ctx, db, constSQL("SELECT COALESCE(s.sql, l.name) FROM pragma_index_list(?, ?) l LEFT JOIN "+quoteIdent(db.dialect, schema)+".sqlite_schema s ON s.type = 'index' AND s.name = l.name WHERE l.`unique` AND l.origin <> 'pk' ORDER BY 1"), table, schema)
	}
	return Select[string](ctx, db, `SELECT pg_get_indexdef(i.indexrelid) FROM pg_index i
		WHERE i.indrelid = to_regclass(?) AND i.indisunique AND NOT i.indisprimary ORDER BY 1`, m.quoted.ansi)
}

func (m *model) checkMySQLUniques(d Dialect, indexes []dbIndex, problems []problem) []problem {
	matched := make([]bool, len(indexes))
	for ui, u := range m.uniques {
		if u.pk {
			continue
		}
		if u.where != "" {
			problems = append(problems, problem{text: fmt.Sprintf("%s has a condition, and %s has no partial indexes", m.describe(u), d)})
			continue
		}
		want := make([]string, len(u.parts))
		for i, p := range u.parts {
			want[i] = strings.ToLower(m.cols[p.col].name)
			if p.fn != "" {
				want[i] = p.fn + want[i]
			}
		}
		found := false
		for i, ix := range indexes {
			if sameSet(want, ix.parts, func(a, b string) bool { return a == b }) {
				matched[i], found = true, true
			}
		}
		if !found {
			problems = append(problems, problem{text: fmt.Sprintf("no unique index matches %s", m.describe(u)), fix: fixUnique, ref: ui})
		}
	}
	for i, ix := range indexes {
		if !matched[i] && !slices.ContainsFunc(m.indexes, func(u uniqueKey) bool { return u.unique && strings.EqualFold(u.name, ix.name) }) {
			problems = append(problems, problem{text: fmt.Sprintf("unique index %s (%s) is not declared in the struct; on %s any unique key starts an upsert's update, so declare it", ix.name, strings.Join(ix.shown, ", "), d)})
		}
	}
	return problems
}

// checkCollations reports a key over a text column whose collation takes
// values a string tells apart for one: "ไก่" and "ไก้", or "e" and "é". The
// servers' default collations ignore accents and Thai tone marks, so two rows
// that differ only there collide on a unique key, and a read by key finds the
// wrong one. Each collation is asked, not judged by its name.
func (m *model) checkCollations(ctx context.Context, db *DB, cols []dbColumn, problems []problem, same func(a, b string) bool) ([]problem, error) {
	type use struct{ key, col string }
	byCollation := map[string][]use{}
	var order []string
	for _, u := range m.uniques {
		for _, p := range u.parts {
			c := m.cols[p.col]
			if !isText(m.typ.FieldByIndex(c.index).Type) {
				continue
			}
			j := slices.IndexFunc(cols, func(dc dbColumn) bool { return same(dc.Name, c.name) })
			if j < 0 || !cols[j].Collation.Valid {
				continue
			}
			coll := cols[j].Collation.String
			if _, ok := byCollation[coll]; !ok {
				order = append(order, coll)
			}
			key := "unique key " + u.name
			if u.pk {
				key = "the primary key"
			}
			byCollation[coll] = append(byCollation[coll], use{key, c.name})
		}
	}
	type equal struct {
		Tone   bool `db:"tone"`
		Accent bool `db:"accent"`
	}
	for _, coll := range order {
		if !strings.HasPrefix(coll, "utf8mb4") || !isIdentifier(coll) {
			continue
		}
		eq, err := Get[equal](ctx, db, constSQL("SELECT _utf8mb4'ไก่' COLLATE "+coll+" = _utf8mb4'ไก้' AS tone, _utf8mb4'e' COLLATE "+coll+" = _utf8mb4'é' AS accent"))
		if err != nil {
			return nil, fmt.Errorf("asking collation %s: %w", coll, err)
		}
		if !eq.Tone && !eq.Accent {
			continue
		}
		pair := `"e" and "é"`
		if eq.Tone {
			pair = `"ไก่" and "ไก้"`
		}
		for _, u := range byCollation[coll] {
			problems = append(problems, problem{text: fmt.Sprintf("%s compares column %s with collation %s, under which %s are one value, so rows that differ only in accents or tone marks collide; give the column a collation that compares exactly, %s", u.key, u.col, coll, pair, strings.Join(strictCollations[:2], " or "))})
		}
	}
	return problems, nil
}

func isText(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t.Kind() == reflect.String || t == reflect.TypeFor[sql.NullString]()
}

func isIdentifier(s string) bool {
	return s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_") == ""
}

func sameSet(a, b []string, eq func(a, b string) bool) bool {
	if len(a) != len(b) {
		return false
	}
	for _, x := range a {
		if !slices.ContainsFunc(b, func(y string) bool { return eq(x, y) }) {
			return false
		}
	}
	return true
}

func canHoldNull(t reflect.Type) bool {
	if t == dateType || t == timeOfDayType || t == uuidType || isJSON(t) {
		return false
	}
	return slices.Contains(nullableKinds, t.Kind()) || reflect.PointerTo(t).Implements(scannerType)
}

func fieldFits(t reflect.Type, dbType string) string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == timeType {
		if ty := strings.ToLower(dbType); !strings.HasPrefix(ty, "date") && !strings.HasPrefix(ty, "timestamp") {
			return "which time.Time cannot read"
		}
		return ""
	}
	ty := strings.ToLower(dbType)
	switch {
	case t == dateType && ty != "date":
		return "which an orm.Date cannot read"
	case t == timeOfDayType && (!strings.HasPrefix(ty, "time") || strings.HasPrefix(ty, "timestamp") || strings.Contains(ty, "with time zone")):
		return "which an orm.TimeOfDay cannot read"
	case t == uuidType && ty != "uuid" && !hasAny(ty, "char", "text"):
		return "which a uuid.UUID cannot read"
	case isJSON(t) && !hasAny(ty, "json", "char", "text"):
		return "which an orm.JSON cannot read"
	case reflect.PointerTo(t).Implements(scannerType):
		return ""
	}
	isInt := hasAny(ty, "int", "serial") && !hasAny(ty, "interval", "point")
	isNum := isInt || hasAny(ty, "numeric", "decimal", "real", "double", "float")
	switch t.Kind() {
	case reflect.Bool:
		if !hasAny(ty, "bool", "tinyint(1)", "bit(1)") {
			return "which a bool cannot read"
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if !isInt && !(isNum && hasAny(ty, ",0)")) {
			return fmt.Sprintf("which %s cannot read", t)
		}
		if w := intBits(ty); w > t.Bits() {
			return fmt.Sprintf("wider than %s; large values fail to read", t)
		}
	case reflect.Float32, reflect.Float64:
		if !isNum {
			return fmt.Sprintf("which %s cannot read", t)
		}
	}
	return ""
}

func intBits(ty string) int {
	switch {
	case strings.HasPrefix(ty, "bigint"), strings.HasPrefix(ty, "bigserial"), ty == "int8":
		return 64
	case strings.HasPrefix(ty, "smallint"), strings.HasPrefix(ty, "smallserial"):
		return 16
	case strings.HasPrefix(ty, "tinyint"):
		return 8
	case strings.HasPrefix(ty, "mediumint"):
		return 24
	case strings.HasPrefix(ty, "int"), strings.HasPrefix(ty, "integer"), strings.HasPrefix(ty, "serial"):
		return 32
	}
	return 0
}

func hasAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
