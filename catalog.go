package orm

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	KindTable            TableKind = "table"
	KindView             TableKind = "view"
	KindMaterializedView TableKind = "materialized view"
	// KindForeignTable is a table of another server, on Postgres.
	KindForeignTable TableKind = "foreign table"
	// KindVirtualTable is a table a module of SQLite answers for, such as FTS5.
	KindVirtualTable TableKind = "virtual table"
)

// ErrNoTable is returned by Columns, Indexes and CreateSQL when the database has no
// table or view of that name, or does not show it to this user.
var ErrNoTable = errors.New("orm: no such table or view")

// TableKind tells a table from a view.
type TableKind string

// TableInfo is one table or view of the database.
type TableInfo struct {
	Schema  string    `db:"schema_name" json:"schema"`
	Name    string    `db:"table_name" json:"name"`
	Kind    TableKind `db:"kind" json:"kind"`
	Comment string    `db:"comment" json:"comment"`
	// PartitionOf is the table this one is a partition of, on Postgres.
	PartitionOf string `db:"partition_of" json:"partition_of"`
}

// ColumnInfo is one column of a table or view.
type ColumnInfo struct {
	Name string `db:"name" json:"name"`
	// Type is written as the database writes it, such as "character varying(20)" on
	// Postgres and "varchar(20)" on MySQL.
	Type     string `db:"type" json:"type"`
	Nullable bool   `db:"nullable" json:"nullable"`
	// Default is the expression as the database writes it, nil without one.
	Default *string `db:"default_value" json:"default"`
	// PrimaryKey is the place of the column in the primary key, from 1, and 0
	// when it is no part of it.
	PrimaryKey int `db:"primary_key" json:"primary_key"`
	// Auto is a column the database numbers: an identity or serial, AUTO_INCREMENT,
	// or the INTEGER PRIMARY KEY of SQLite.
	Auto bool `db:"auto" json:"auto"`
	// Generated is a column computed from others.
	Generated bool   `db:"is_generated" json:"generated"`
	Comment   string `db:"comment" json:"comment"`
}

// IndexInfo is one index of a table.
type IndexInfo struct {
	Name    string        `json:"name"`
	Columns []IndexColumn `json:"columns"`
	Unique  bool          `json:"unique"`
	Primary bool          `json:"primary"`
	// Partial is an index with a WHERE, which holds only some of the rows.
	Partial bool `json:"partial"`
	// Invalid is an index Postgres does not use, left by a CREATE INDEX CONCURRENTLY
	// that failed.
	Invalid bool `json:"invalid"`
	// Method is the kind of index, such as "btree", "gin" or "fulltext".
	Method string `json:"method"`
	// SQL is the statement that makes the index. It is empty on MySQL and MariaDB, and
	// for an index SQLite made by itself.
	SQL string `json:"sql"`
}

// IndexColumn is one key part of an index.
type IndexColumn struct {
	// Name is empty when the part is an expression.
	Name string `json:"name"`
	// Expression is such as "lower(email)". SQLite does not give it: see
	// IndexInfo.SQL.
	Expression string `json:"expression"`
	Desc       bool   `json:"desc"`
	// Prefix is how many characters of the column the index holds, on MySQL and
	// MariaDB, and 0 for all of them.
	Prefix int `json:"prefix"`
}

// TableColumn is a column and the table it is in.
type TableColumn struct {
	Table TableInfo `json:"table"`
	Name  string    `json:"name"`
	Type  string    `json:"type"`
}

type tableColumnRow struct {
	TableInfo
	Name string `db:"col"`
	Type string `db:"type"`
}

type catalogIndexPart struct {
	Index   string         `db:"index_name"`
	Unique  bool           `db:"is_unique"`
	Primary bool           `db:"is_primary"`
	Partial bool           `db:"is_partial"`
	Invalid bool           `db:"is_invalid"`
	Method  string         `db:"method"`
	SQL     string         `db:"create_sql"`
	Col     sql.NullString `db:"col"`
	Expr    sql.NullString `db:"expr"`
	Desc    bool           `db:"descending"`
	Prefix  int            `db:"prefix"`
}

// IsView reports whether the rows come from a query, materialized or not.
func (t TableInfo) IsView() bool { return t.Kind == KindView || t.Kind == KindMaterializedView }

// Tables returns the tables of the database without its views, by name. Without
// schemas it looks where an unqualified name is looked up: the search_path on
// Postgres, the database of the connection on MySQL and MariaDB, main on SQLite.
// Tables the database keeps for itself are left out.
func (db *DB) Tables(ctx context.Context, schemas ...string) ([]TableInfo, error) {
	all, err := db.catalog(ctx, schemas)
	return slices.DeleteFunc(all, TableInfo.IsView), err
}

// Views returns the views alone, materialized ones too. See Tables.
func (db *DB) Views(ctx context.Context, schemas ...string) ([]TableInfo, error) {
	all, err := db.catalog(ctx, schemas)
	return slices.DeleteFunc(all, func(t TableInfo) bool { return !t.IsView() }), err
}

// TablesAndViews returns both; Kind tells them apart. See Tables.
func (db *DB) TablesAndViews(ctx context.Context, schemas ...string) ([]TableInfo, error) {
	return db.catalog(ctx, schemas)
}

// Columns returns the columns of a table or view, in their order. name may come from
// a variable, and may have a schema in front, as in "reports.visits". A name the
// database does not have is ErrNoTable.
func (db *DB) Columns(ctx context.Context, name string) ([]ColumnInfo, error) {
	t, err := db.tableInfo(ctx, name)
	if err != nil {
		return nil, err
	}
	var cols []ColumnInfo
	switch db.dialect.kind {
	case kindPostgres:
		cols, err = Select[ColumnInfo](ctx, db, `SELECT a.attname AS name, format_type(a.atttypid, a.atttypmod) AS type, NOT a.attnotnull AS nullable,
			CASE WHEN a.attgenerated = '' THEN pg_get_expr(d.adbin, d.adrelid) END AS default_value, COALESCE(k.n, 0) AS primary_key,
			a.attidentity <> '' OR COALESCE(pg_get_expr(d.adbin, d.adrelid) LIKE 'nextval(%', FALSE) AS auto,
			a.attgenerated <> '' AS is_generated, COALESCE(col_description(a.attrelid, a.attnum), '') AS comment
			FROM pg_attribute a LEFT JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
			LEFT JOIN LATERAL (SELECT u.n FROM pg_index i CROSS JOIN LATERAL unnest(i.indkey::int2[]) WITH ORDINALITY AS u(attnum, n)
				WHERE i.indrelid = a.attrelid AND i.indisprimary AND u.attnum = a.attnum AND u.n <= i.indnkeyatts) k ON TRUE
			WHERE a.attrelid = to_regclass(?) AND a.attnum > 0 AND NOT a.attisdropped ORDER BY a.attnum`, t.quoted(db.dialect))
	case kindSQLite:
		cols, err = Select[ColumnInfo](ctx, db, "SELECT x.name AS name, x.type AS type, x.`notnull` = 0 AND NOT (x.pk > 0 AND k.auto) AS nullable, x.dflt_value AS default_value, x.pk AS primary_key, "+
			"x.pk > 0 AND k.auto AS auto, x.hidden IN (2, 3) AS is_generated, '' AS comment FROM pragma_table_xinfo(?, ?) x "+
			"CROSS JOIN (SELECT COUNT(*) = 1 AND MAX(UPPER(type)) = 'INTEGER' AND NOT EXISTS (SELECT 1 FROM pragma_index_list(?, ?) WHERE origin = 'pk') AS auto "+
			"FROM pragma_table_xinfo(?, ?) WHERE pk > 0) k WHERE x.hidden <> 1 ORDER BY x.cid", t.Name, t.Schema, t.Name, t.Schema, t.Name, t.Schema)
	default:
		cols, err = Select[ColumnInfo](ctx, db, `SELECT c.COLUMN_NAME AS name, c.COLUMN_TYPE AS type, c.IS_NULLABLE = 'YES' AS nullable, c.COLUMN_DEFAULT AS default_value,
			COALESCE((SELECT s.SEQ_IN_INDEX FROM information_schema.STATISTICS s WHERE s.TABLE_SCHEMA = c.TABLE_SCHEMA AND s.TABLE_NAME = c.TABLE_NAME
				AND s.INDEX_NAME = 'PRIMARY' AND s.COLUMN_NAME = c.COLUMN_NAME), 0) AS primary_key,
			c.EXTRA LIKE '%auto_increment%' AS auto, COALESCE(c.GENERATION_EXPRESSION, '') <> '' AS is_generated, c.COLUMN_COMMENT AS comment
			FROM information_schema.COLUMNS c WHERE c.TABLE_SCHEMA = ? AND c.TABLE_NAME = ? ORDER BY c.ORDINAL_POSITION`, t.Schema, t.Name)
		if db.dialect.maria {
			for i, c := range cols {
				if c.Default != nil && *c.Default == "NULL" {
					cols[i].Default = nil
				}
			}
		}
	}
	if err != nil {
		return nil, fmt.Errorf("orm: columns of %s: %w", name, err)
	}
	return cols, nil
}

// FindColumns returns every column with one of these names, over all tables of the
// database, in one query, for work that follows a value wherever it is stored. Views
// are left out, and so are generated columns and the partitions of a table, which
// change with what they come from. Schemas are as without any in Tables.
func (db *DB) FindColumns(ctx context.Context, names ...string) ([]TableColumn, error) {
	if len(names) == 0 {
		return nil, errors.New("orm: FindColumns needs a column name")
	}
	var (
		rows []tableColumnRow
		err  error
	)
	switch db.dialect.kind {
	case kindPostgres:
		rows, err = Select[tableColumnRow](ctx, db, `SELECT n.nspname AS schema_name, c.relname AS table_name, CASE c.relkind WHEN 'f' THEN 'foreign table' ELSE 'table' END AS kind,
			COALESCE(obj_description(c.oid, 'pg_class'), '') AS comment, '' AS partition_of, a.attname AS col, format_type(a.atttypid, a.atttypmod) AS type
			FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace JOIN pg_attribute a ON a.attrelid = c.oid
			WHERE c.relkind IN ('r', 'p', 'f') AND NOT c.relispartition AND n.nspname = ANY(current_schemas(FALSE)) AND pg_table_is_visible(c.oid)
			AND a.attnum > 0 AND NOT a.attisdropped AND a.attgenerated = '' AND a.attname IN (?) ORDER BY c.relname, a.attnum`, names)
	case kindSQLite:
		rows, err = Select[tableColumnRow](ctx, db, "SELECT l.`schema` AS schema_name, l.name AS table_name, CASE l.type WHEN 'virtual' THEN 'virtual table' ELSE l.type END AS kind, '' AS comment, '' AS partition_of, x.name AS col, x.type AS type "+
			"FROM (SELECT `schema`, name, type FROM pragma_table_list WHERE `schema` = 'main' AND type IN ('table', 'virtual') AND name NOT LIKE 'sqlite\\_%' ESCAPE '\\' AND name NOT LIKE '\\_cf\\_%' ESCAPE '\\') l "+
			"JOIN pragma_table_xinfo(l.name, l.`schema`) x WHERE x.hidden = 0 AND LOWER(x.name) IN (?) ORDER BY l.name, x.cid", lowered(names))
	default:
		rows, err = Select[tableColumnRow](ctx, db, `SELECT t.TABLE_SCHEMA AS schema_name, t.TABLE_NAME AS table_name, 'table' AS kind, t.TABLE_COMMENT AS comment, '' AS partition_of,
			c.COLUMN_NAME AS col, c.COLUMN_TYPE AS type
			FROM information_schema.TABLES t JOIN information_schema.COLUMNS c ON c.TABLE_SCHEMA = t.TABLE_SCHEMA AND c.TABLE_NAME = t.TABLE_NAME
			WHERE t.TABLE_SCHEMA = DATABASE() AND t.TABLE_TYPE NOT LIKE '%VIEW' AND t.TABLE_TYPE <> 'SEQUENCE' AND COALESCE(c.GENERATION_EXPRESSION, '') = '' AND LOWER(c.COLUMN_NAME) IN (?)
			ORDER BY t.TABLE_NAME, c.ORDINAL_POSITION`, lowered(names))
	}
	if err != nil {
		return nil, fmt.Errorf("orm: find columns: %w", err)
	}
	out := make([]TableColumn, len(rows))
	for i, r := range rows {
		out[i] = TableColumn{Table: r.TableInfo, Name: r.Name, Type: r.Type}
	}
	return out, nil
}

// ChangeValue writes to in place of from in every row of c's table that has from in
// that column, and returns how many rows changed. c comes from FindColumns. It is one
// UPDATE: updated_at, a version and an audit user are not touched. On MySQL and MariaDB
// the collation of the column decides what equals from. Give it the DB of a Tx, so a failure in one table, such as a unique key both values are in, undoes the
// others too.
func (db *DB) ChangeValue(ctx context.Context, c TableColumn, from, to any) (int64, error) {
	if c.Table.Schema == "" || c.Table.Name == "" || c.Name == "" {
		return 0, errors.New("orm: ChangeValue needs a column from FindColumns")
	}
	if held, err := driver.DefaultParameterConverter.ConvertValue(from); err == nil {
		switch held.(type) {
		case nil:
			return 0, fmt.Errorf("orm: ChangeValue of %s.%s from NULL, which equals nothing", c.Table.Name, c.Name)
		case string, []byte, time.Time:
		default:
			if db.dialect.kind == kindMySQL && hasAny(strings.ToLower(c.Type), "char", "text") {
				return 0, fmt.Errorf("orm: ChangeValue of %s.%s, which is %s, from a number: %s would take '0123' for 123; give a string", c.Table.Name, c.Name, c.Type, db.dialect)
			}
		}
	}
	col := quoteName(db.dialect, c.Name)
	res, err := db.Exec(ctx, constSQL("UPDATE "+c.Table.quoted(db.dialect)+" SET "+col+" = ? WHERE "+col+" = ?"), to, from)
	if err != nil {
		return 0, fmt.Errorf("orm: %s.%s: %w", c.Table.Name, c.Name, err)
	}
	return res.RowsAffected()
}

// Indexes returns the indexes of a table by name, the one of the primary key
// first. SQLite has none for an INTEGER PRIMARY KEY, which is the table itself.
// name is as for Columns.
func (db *DB) Indexes(ctx context.Context, name string) ([]IndexInfo, error) {
	t, err := db.tableInfo(ctx, name)
	if err != nil {
		return nil, err
	}
	var parts []catalogIndexPart
	switch db.dialect.kind {
	case kindPostgres:
		parts, err = Select[catalogIndexPart](ctx, db, `SELECT c.relname AS index_name, i.indisunique AS is_unique, i.indisprimary AS is_primary, i.indpred IS NOT NULL AS is_partial,
			NOT i.indisvalid AS is_invalid, am.amname AS method, pg_get_indexdef(i.indexrelid) AS create_sql, a.attname AS col,
			CASE WHEN a.attname IS NULL THEN pg_get_indexdef(i.indexrelid, k.n::int, TRUE) END AS expr, (i.indoption[k.n - 1] & 1) = 1 AS descending, 0 AS prefix
			FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid JOIN pg_am am ON am.oid = c.relam
			CROSS JOIN LATERAL unnest(i.indkey::int2[]) WITH ORDINALITY AS k(attnum, n)
			LEFT JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = k.attnum
			WHERE i.indrelid = to_regclass(?) AND k.n <= i.indnkeyatts ORDER BY i.indisprimary DESC, c.relname, k.n`, t.quoted(db.dialect))
	case kindSQLite:
		parts, err = Select[catalogIndexPart](ctx, db, constSQL("SELECT l.name AS index_name, l.`unique` AS is_unique, l.origin = 'pk' AS is_primary, l.partial AS is_partial, 0 AS is_invalid, 'btree' AS method, "+
			"COALESCE((SELECT m.sql FROM "+quoteIdent(db.dialect, t.Schema)+".sqlite_schema m WHERE m.type = 'index' AND m.name = l.name), '') AS create_sql, "+
			"x.name AS col, NULL AS expr, x.`desc` AS descending, 0 AS prefix "+
			"FROM pragma_index_list(?, ?) l JOIN pragma_index_xinfo(l.name, ?) x WHERE x.`key` ORDER BY l.origin <> 'pk', l.name, x.seqno"), t.Name, t.Schema, t.Schema)
	default:
		expr := "EXPRESSION"
		if db.dialect.maria {
			expr = "NULL"
		}
		parts, err = Select[catalogIndexPart](ctx, db, constSQL(`SELECT INDEX_NAME AS index_name, NON_UNIQUE = 0 AS is_unique, INDEX_NAME = 'PRIMARY' AS is_primary, FALSE AS is_partial, FALSE AS is_invalid,
			LOWER(INDEX_TYPE) AS method, '' AS create_sql, COLUMN_NAME AS col, `+expr+` AS expr, COALESCE(COLLATION = 'D', FALSE) AS descending, COALESCE(SUB_PART, 0) AS prefix
			FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY INDEX_NAME <> 'PRIMARY', INDEX_NAME, SEQ_IN_INDEX`), t.Schema, t.Name)
	}
	if err != nil {
		return nil, fmt.Errorf("orm: indexes of %s: %w", name, err)
	}
	out := []IndexInfo{}
	for _, p := range parts {
		if n := len(out); n == 0 || out[n-1].Name != p.Index {
			out = append(out, IndexInfo{Name: p.Index, Unique: p.Unique, Primary: p.Primary, Partial: p.Partial, Invalid: p.Invalid, Method: p.Method, SQL: p.SQL})
		}
		ix := &out[len(out)-1]
		ix.Columns = append(ix.Columns, IndexColumn{Name: p.Col.String, Expression: p.Expr.String, Desc: p.Desc, Prefix: p.Prefix})
	}
	return out, nil
}

// CreateSQL returns the statement that makes a table or view, as the database gives
// it: SHOW CREATE TABLE on MySQL and MariaDB, sqlite_schema on SQLite, where the
// indexes of the table are not in it. Postgres keeps that statement for views only;
// for a table the error is errors.ErrUnsupported, and pg_dump writes one. name is as
// for Columns.
func (db *DB) CreateSQL(ctx context.Context, name string) (string, error) {
	t, err := db.tableInfo(ctx, name)
	if err != nil {
		return "", err
	}
	var text string
	switch db.dialect.kind {
	case kindPostgres:
		if !t.IsView() {
			return "", fmt.Errorf("orm: Postgres has no CREATE statement for the table %s; use pg_dump --schema-only --table: %w", name, errors.ErrUnsupported)
		}
		text, err = Get[string](ctx, db, "SELECT pg_get_viewdef(to_regclass(?))", t.quoted(db.dialect))
		text = "CREATE " + strings.ToUpper(string(t.Kind)) + " " + t.quoted(db.dialect) + " AS\n" + text
	case kindSQLite:
		text, err = Get[string](ctx, db, constSQL("SELECT sql FROM "+quoteIdent(db.dialect, t.Schema)+".sqlite_schema WHERE type IN ('table', 'view') AND name = ?"), t.Name)
	default:
		text, err = db.showCreate(ctx, t.quoted(db.dialect))
	}
	if err != nil {
		return "", fmt.Errorf("orm: CREATE statement of %s: %w", name, err)
	}
	return text, nil
}

func (db *DB) showCreate(ctx context.Context, quoted string) (string, error) {
	rows, err := db.Rows(ctx, constSQL("SHOW CREATE TABLE "+quoted))
	if err != nil {
		return "", err
	}
	defer rows.Close()
	names, err := rows.Columns()
	if err != nil {
		return "", err
	}
	values := make([]sql.NullString, max(len(names), 2))
	into := make([]any, len(names))
	for i := range into {
		into[i] = &values[i]
	}
	if rows.Next() {
		if err := rows.Scan(into...); err != nil {
			return "", err
		}
	}
	return values[1].String, rows.Err()
}

func (t TableInfo) quoted(d Dialect) string {
	return quoteName(d, t.Schema) + "." + quoteName(d, t.Name)
}

func quoteName(d Dialect, name string) string {
	q := "`"
	if d.kind == kindPostgres {
		q = `"`
	}
	return q + strings.ReplaceAll(name, q, q+q) + q
}

// tableInfo looks a name up as a statement does.
func (db *DB) tableInfo(ctx context.Context, name string) (TableInfo, error) {
	var schemas []string
	table := name
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		schemas, table = []string{name[:i]}, name[i+1:]
	}
	if table == "" {
		return TableInfo{}, fmt.Errorf("%w: %q", ErrNoTable, name)
	}
	all, err := db.catalogNamed(ctx, schemas, table)
	if err != nil {
		return TableInfo{}, err
	}
	if len(all) == 0 {
		return TableInfo{}, fmt.Errorf("%w: %q", ErrNoTable, name)
	}
	return all[0], nil
}

func (db *DB) catalog(ctx context.Context, schemas []string) ([]TableInfo, error) {
	return db.catalogNamed(ctx, schemas, "")
}

// catalogNamed reads every table and view, or those called name, the one an
// unqualified name means first.
func (db *DB) catalogNamed(ctx context.Context, schemas []string, name string) ([]TableInfo, error) {
	var (
		all []TableInfo
		err error
	)
	anySchema := len(schemas) == 0
	if anySchema {
		schemas = []string{"main"}
	}
	switch db.dialect.kind {
	case kindPostgres:
		all, err = Select[TableInfo](ctx, db, `SELECT n.nspname AS schema_name, c.relname AS table_name,
			CASE c.relkind WHEN 'v' THEN 'view' WHEN 'm' THEN 'materialized view' WHEN 'f' THEN 'foreign table' ELSE 'table' END AS kind,
			COALESCE(obj_description(c.oid, 'pg_class'), '') AS comment,
			CASE WHEN c.relispartition THEN COALESCE((SELECT p.relname FROM pg_inherits h JOIN pg_class p ON p.oid = h.inhparent WHERE h.inhrelid = c.oid), '') ELSE '' END AS partition_of
			FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE c.relkind IN ('r', 'p', 'v', 'm', 'f') AND (? = '' OR c.relname = ?)
			AND CASE WHEN ? THEN n.nspname = ANY(current_schemas(FALSE)) AND pg_table_is_visible(c.oid) ELSE n.nspname IN (?) END
			ORDER BY c.relname, n.nspname`, name, name, anySchema, schemas)
	case kindSQLite:
		all, err = Select[TableInfo](ctx, db, "SELECT `schema` AS schema_name, name AS table_name, CASE type WHEN 'virtual' THEN 'virtual table' ELSE type END AS kind, '' AS comment, '' AS partition_of "+
			"FROM pragma_table_list WHERE type IN ('table', 'view', 'virtual') AND name NOT LIKE 'sqlite\\_%' ESCAPE '\\' AND name NOT LIKE '\\_cf\\_%' ESCAPE '\\' "+
			"AND (? = '' OR name = ? COLLATE NOCASE) AND LOWER(`schema`) IN (?) ORDER BY name, `schema`", name, name, lowered(schemas))
	default:
		all, err = Select[TableInfo](ctx, db, `SELECT TABLE_SCHEMA AS schema_name, TABLE_NAME AS table_name, CASE WHEN TABLE_TYPE LIKE '%VIEW' THEN 'view' ELSE 'table' END AS kind,
			CASE WHEN TABLE_TYPE LIKE '%VIEW' THEN '' ELSE TABLE_COMMENT END AS comment, '' AS partition_of
			FROM information_schema.TABLES WHERE TABLE_TYPE <> 'SEQUENCE' AND (? = '' OR TABLE_NAME = ?)
			AND CASE WHEN ? THEN TABLE_SCHEMA = DATABASE() ELSE TABLE_SCHEMA IN (?) END ORDER BY TABLE_NAME, TABLE_SCHEMA`, name, name, anySchema, schemas)
	}
	if err != nil {
		return nil, fmt.Errorf("orm: tables of the database: %w", err)
	}
	return all, nil
}

func lowered(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = strings.ToLower(n)
	}
	return out
}
