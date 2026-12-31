package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	nullTypes = map[reflect.Type]reflect.Type{
		reflect.TypeFor[sql.NullString]():  reflect.TypeFor[string](),
		reflect.TypeFor[sql.NullInt64]():   reflect.TypeFor[int64](),
		reflect.TypeFor[sql.NullInt32]():   reflect.TypeFor[int32](),
		reflect.TypeFor[sql.NullInt16]():   reflect.TypeFor[int16](),
		reflect.TypeFor[sql.NullByte]():    reflect.TypeFor[int16](),
		reflect.TypeFor[sql.NullFloat64](): reflect.TypeFor[float64](),
		reflect.TypeFor[sql.NullBool]():    reflect.TypeFor[bool](),
		reflect.TypeFor[sql.NullTime]():    timeType,
	}
	pgTypes = map[reflect.Kind]string{
		reflect.Bool: "BOOLEAN", reflect.Int16: "SMALLINT", reflect.Int32: "INTEGER", reflect.Int: "BIGINT", reflect.Int64: "BIGINT",
		reflect.Uint16: "NUMERIC(5,0)", reflect.Uint32: "NUMERIC(10,0)", reflect.Uint: "NUMERIC(20,0)", reflect.Uint64: "NUMERIC(20,0)",
		reflect.Float32: "REAL", reflect.Float64: "DOUBLE PRECISION",
	}
	mysqlTypes = map[reflect.Kind]string{
		reflect.Bool: "BOOLEAN", reflect.Int8: "TINYINT", reflect.Int16: "SMALLINT", reflect.Int32: "INT", reflect.Int: "BIGINT", reflect.Int64: "BIGINT",
		reflect.Uint8: "TINYINT UNSIGNED", reflect.Uint16: "SMALLINT UNSIGNED", reflect.Uint32: "INT UNSIGNED", reflect.Uint: "BIGINT UNSIGNED",
		reflect.Uint64: "BIGINT UNSIGNED", reflect.Float32: "FLOAT", reflect.Float64: "DOUBLE",
	}
	// strictCollations are the utf8mb4 collations, best first, that tell apart
	// what a Go string tells apart. Even the accent- and case-sensitive ones
	// take "1" and "๑", or a zero width space and none, for one value. The
	// first is MariaDB's, the second MySQL's; utf8mb4_bin, for a MySQL before
	// 8.0.17, ignores spaces at the end. MariaDB 11.8 lists MySQL's names too.
	strictCollations = []string{"utf8mb4_nopad_bin", "utf8mb4_0900_bin", "utf8mb4_bin"}
	// oneLine keeps a text in its "--" comment, which Postgres also ends at a \r.
	oneLine = strings.NewReplacer("\n", " ", "\r", " ")
)

type draft struct {
	d         Dialect
	stmts     []string
	todos     []string
	notes     []string
	class     string
	taken     map[string]bool
	collation string
	// looseTimes is a server that gives a TIMESTAMP attributes nobody wrote.
	looseTimes bool
	enums      map[string][]string
	last       []string
	// modify gives old columns of MySQL and MariaDB their comments, after all else.
	modify   []string
	added    map[int]bool
	nullable map[int]bool
}

type colSpec struct {
	typ      string
	nullable bool
	def      string
	todo     string
}

// Draft returns SQL for a new migration file that brings the database up to
// the models (struct values or pointers with TableName(), as for Check): a
// CREATE TABLE for each missing table, ADD COLUMN for each missing column and
// CREATE UNIQUE INDEX and CREATE INDEX for each declared unique key and index
// the table lacks. It never
// drops, renames or changes what exists. Every other difference Check would
// report, and every column type it cannot choose, is written as a
// "-- TODO" comment for you to settle by hand. It returns "" when there is
// nothing to write. Review the draft before you save it as a migration.
//
// Column types come from the Go types (*T and sql.Null types are NULL-able,
// everything else NOT NULL), or from the tag options type, size, notnull and
// default, as in `orm:"price,type=numeric(10,2),default=0"`. A column added to an existing table gets a DEFAULT of its zero
// value when it is NOT NULL, so rows already there can take it. A comment is
// written with a new column, and for a column that has none yet. A comment the database
// has already stays, and a "-- NOTE" says where it differs from the tag, or why a column
// keeps none. Notes do not stop AutoMigrate, and Check has none.
func Draft(ctx context.Context, db *DB, models ...any) (string, error) {
	dr, err := buildDraft(ctx, db, models)
	if err != nil {
		return "", err
	}
	return dr.String(), nil
}

// AutoMigrate creates the missing tables, columns, unique keys and indexes of the
// models by running what Draft would write, and only when the draft has no
// TODO: then it returns an error listing them and runs nothing, so it never
// drops, renames or changes a column type, NULL-ability or primary key. It
// holds the lock Migrate uses with the default table, so instances that start
// together take turns. On Postgres and SQLite every statement runs in one transaction;
// on MySQL and MariaDB DDL commits as it goes, and a run that fails midway is
// completed by the next one, since each run drafts from what the database
// has. db must be a database (a *sql.DB or *sql.Conn), not a transaction.
// The comments of columns that were there before come last on MySQL and MariaDB, and one
// the server refuses is no error: the next run tries again.
//
// Prefer migration files (Migrate, with Draft to write them) for databases
// that matter; AutoMigrate suits development and tests. AutoMigratePlan
// shows what it would run.
func AutoMigrate(ctx context.Context, db *DB, models ...any) error {
	if db.cfg.readOnly {
		return fmt.Errorf("%w: AutoMigrate", ErrReadOnly)
	}
	return db.locked(ctx, "AutoMigrate", defaultMigrationsTable, func(cdb *DB) (bool, error) {
		if db.dialect.kind == kindSQLite {
			return false, cdb.immediate(ctx, func(tx *DB) error { return tx.autoMigrate(ctx, models) })
		}
		if db.dialect.kind == kindPostgres {
			return false, cdb.turn(ctx, defaultMigrationsTable, func(tx *DB) error { return tx.autoMigrate(ctx, models) })
		}
		return false, cdb.autoMigrate(ctx, models)
	})
}

func (db *DB) autoMigrate(ctx context.Context, models []any) error {
	dr, err := buildDraft(ctx, db, models)
	if err != nil {
		return err
	}
	if err := dr.unsettled(); err != nil {
		return err
	}
	for _, s := range dr.stmts {
		if _, err := db.run(ctx, s, nil); err != nil {
			return fmt.Errorf("orm: AutoMigrate: %w", err)
		}
	}
	return db.runComments(ctx, dr.modify)
}

// AutoMigratePlan returns the statements AutoMigrate would run now, or the
// error it would return, without running anything or taking the lock.
func AutoMigratePlan(ctx context.Context, db *DB, models ...any) ([]string, error) {
	dr, err := buildDraft(ctx, db, models)
	if err != nil {
		return nil, err
	}
	if err := dr.unsettled(); err != nil {
		return nil, err
	}
	return append(dr.stmts, dr.modify...), nil
}

func (dr *draft) unsettled() error {
	if len(dr.todos) == 0 {
		return nil
	}
	errs := []error{errors.New("orm: AutoMigrate only creates and adds; settle these by hand or in a migration file, then run it again")}
	for _, t := range dr.todos {
		errs = append(errs, errors.New("orm: "+t))
	}
	return errors.Join(errs...)
}

func buildDraft(ctx context.Context, db *DB, models []any) (*draft, error) {
	dr := &draft{d: db.dialect, enums: map[string][]string{}}
	var errs []error
	seen := map[string]reflect.Type{}
	for _, v := range models {
		t := reflect.TypeOf(v)
		for t != nil && t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		if t == nil {
			errs = append(errs, errors.New("orm: draft of a nil model"))
			continue
		}
		m, err := modelOf(t)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if other, ok := seen[strings.ToLower(m.table)]; ok {
			errs = append(errs, fmt.Errorf("orm: %s and %s both use table %s; draft one of them", other, m.typ, m.table))
			continue
		}
		seen[strings.ToLower(m.table)] = m.typ
		problems, err := m.check(ctx, db)
		if err != nil {
			errs = append(errs, fmt.Errorf("orm: %s: %w", m.table, err))
			continue
		}
		if dr.taken, err = m.takenIndexNames(ctx, db, problems); err != nil {
			errs = append(errs, fmt.Errorf("orm: %s: %w", m.table, err))
			continue
		}
		if err = m.enumLabels(ctx, db, dr.enums); err != nil {
			errs = append(errs, fmt.Errorf("orm: %s: %w", m.table, err))
			continue
		}
		if dr.d.kind == kindMySQL && dr.collation == "" && slices.ContainsFunc(problems, func(p problem) bool { return p.fix == fixTable }) {
			if dr.collation, err = strictCollation(ctx, db); err != nil {
				errs = append(errs, fmt.Errorf("orm: %s: %w", m.table, err))
				continue
			}
		}
		if dr.class, err = m.trigramClass(ctx, db); err != nil {
			errs = append(errs, fmt.Errorf("orm: %s: %w", m.table, err))
			continue
		}
		if dr.d.kind == kindMySQL && !dr.looseTimes && slices.ContainsFunc(m.cols, func(c column) bool { _, ok := timestampDigits(c.tag.typ); return ok }) {
			if dr.looseTimes, err = Get[bool](ctx, db, "SELECT @@explicit_defaults_for_timestamp = 0"); err != nil {
				errs = append(errs, fmt.Errorf("orm: %s: %w", m.table, err))
				continue
			}
		}
		dr.model(m, problems)
		if !slices.ContainsFunc(problems, func(p problem) bool { return p.fix == fixTable }) {
			if err := dr.comments(ctx, db, m); err != nil {
				errs = append(errs, fmt.Errorf("orm: %s: %w", m.table, err))
			}
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	dr.stmts = append(dr.stmts, dr.last...)
	return dr, nil
}

func (dr *draft) String() string {
	stmts := append(slices.Clip(dr.stmts), dr.modify...)
	if len(stmts) == 0 && len(dr.todos) == 0 && len(dr.notes) == 0 {
		return ""
	}
	var b strings.Builder
	for _, s := range stmts {
		b.WriteString(s)
		b.WriteString(";\n")
	}
	for _, n := range dr.notes {
		b.WriteString("\n-- NOTE ")
		b.WriteString(oneLine.Replace(n))
		b.WriteByte('\n')
	}
	if len(dr.todos) > 0 {
		if len(stmts) > 0 {
			b.WriteByte('\n')
		}
		for _, t := range dr.todos {
			b.WriteString("-- TODO ")
			b.WriteString(oneLine.Replace(t))
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func (dr *draft) todo(m *model, format string, args ...any) {
	dr.todos = append(dr.todos, m.table+": "+fmt.Sprintf(format, args...))
}

func (dr *draft) model(m *model, problems []problem) {
	dr.added, dr.nullable = map[int]bool{}, map[int]bool{}
	for _, p := range problems {
		switch p.fix {
		case fixTable:
			dr.createTable(m)
			return
		case fixColumn:
			dr.addColumn(m, p.ref)
		case fixUnique:
			dr.createUnique(m, p.ref)
		case fixIndex:
			dr.createIndex(m, p.ref)
		case fixCheck:
			dr.addCheck(m, p.ref)
		case fixEnum:
			add, todo := dr.enumType(m, p.ref)
			if todo != "" {
				dr.todo(m, "%s", todo)
			}
			dr.stmts = append(dr.stmts, add...)
		case fixForeign:
			dr.addForeign(m, p.ref)
		default:
			dr.todo(m, "%s", p.text)
		}
	}
}

func (dr *draft) createTable(m *model) {
	var b strings.Builder
	b.WriteString("CREATE TABLE ")
	b.WriteString(m.quoted.in(dr.d))
	b.WriteString(" (\n")
	ok := true
	var types, checks []string
	for ci := range m.cols {
		spec := dr.column(m, ci)
		if spec.todo == "" {
			var create []string
			create, spec.todo = dr.enumType(m, ci)
			types = append(types, create...)
		}
		if m.limited(dr.d, ci) {
			checks = append(checks, "  "+dr.checkSQL(m, ci)+",\n")
		}
		if spec.todo != "" {
			dr.todo(m, "%s", spec.todo)
			ok = false
			continue
		}
		b.WriteString("  ")
		b.WriteString(dr.columnSQL(m, ci, spec))
		b.WriteString(",\n")
	}
	if dr.d.kind == kindSQLite {
		for _, k := range m.foreign {
			s, todo := dr.foreignSQL(m, k, false)
			if todo != "" {
				dr.todo(m, "%s", todo)
				ok = false
				continue
			}
			checks = append(checks, "  "+s+",\n")
		}
	}
	b.WriteString(strings.Join(checks, ""))
	pk := make([]string, len(m.pk))
	for i, ci := range m.pk {
		pk[i] = m.cols[ci].quoted.in(dr.d)
	}
	b.WriteString("  PRIMARY KEY (")
	b.WriteString(strings.Join(pk, ", "))
	if dr.d.kind == kindSQLite {
		if m.autoPK >= 0 {
			b.WriteString(" AUTOINCREMENT")
		}
		b.WriteString(")\n) STRICT")
	} else {
		b.WriteString(")\n)")
	}
	if dr.d.kind == kindMySQL {
		b.WriteString(" CHARACTER SET utf8mb4")
		if dr.collation != "" {
			b.WriteString(" COLLATE " + dr.collation)
		}
	}
	if !ok {
		return
	}
	dr.stmts = append(append(dr.stmts, types...), b.String())
	for ci := range m.cols {
		dr.comment(m, ci)
	}
	for ui, u := range m.uniques {
		if u.pk {
			continue
		}
		dr.createUnique(m, ui)
	}
	for xi := range m.indexes {
		dr.createIndex(m, xi)
	}
	if dr.d.kind == kindSQLite {
		return
	}
	for ki := range m.foreign {
		dr.addForeign(m, ki)
	}
}

// strictCollation is the first of strictCollations the server has.
func strictCollation(ctx context.Context, db *DB) (string, error) {
	have, err := Select[string](ctx, db, "SELECT COLLATION_NAME FROM information_schema.COLLATIONS WHERE COLLATION_NAME IN (?)", strictCollations)
	if err != nil {
		return "", err
	}
	for _, c := range strictCollations {
		if slices.Contains(have, c) {
			return c, nil
		}
	}
	return "", errors.New("the server has no utf8mb4 collation that compares text exactly")
}

// keyTooLong says why MySQL would refuse a btree key over parts: a TEXT,
// BLOB or JSON column, which it indexes only by a prefix length, or a key
// past InnoDB's 3072 bytes, counting 4 bytes a character as utf8mb4 does.
func (dr *draft) keyTooLong(m *model, parts []keyPart) string {
	if dr.d.kind != kindMySQL {
		return ""
	}
	total := 0
	for _, p := range parts {
		if p.col < 0 {
			continue
		}
		c := m.cols[p.col]
		ty := strings.ToUpper(dr.column(m, p.col).typ)
		base, args, _ := strings.Cut(ty, "(")
		base = strings.TrimSpace(base)
		n, _ := strconv.Atoi(strings.TrimRight(strings.SplitN(args, ",", 2)[0], ") "))
		switch {
		case strings.HasSuffix(base, "TEXT") || strings.HasSuffix(base, "BLOB") || base == "JSON":
			return fmt.Sprintf("covers column %s, a %s, which %s indexes only by a prefix length; give the field a size (size=255) or write the index by hand with %s(100)", c.name, base, dr.d, c.name)
		case base == "VARCHAR" || base == "CHAR":
			total += 4 * n
		case base == "VARBINARY" || base == "BINARY":
			total += n
		default:
			total += 16
		}
	}
	if total > 3072 {
		return fmt.Sprintf("takes up to %d bytes in utf8mb4 (4 a character), past InnoDB's 3072; give its text columns smaller sizes or index fewer of them", total)
	}
	return ""
}

func (dr *draft) addColumn(m *model, ci int) {
	spec := dr.column(m, ci)
	var create []string
	if spec.todo == "" {
		create, spec.todo = dr.enumType(m, ci)
	}
	if spec.todo != "" {
		dr.todo(m, "%s", spec.todo)
		return
	}
	dr.stmts = append(dr.stmts, create...)
	if !spec.nullable && spec.def == "" {
		if ci == m.version {
			spec.def = "1"
		} else if !isUUID(m.typ.FieldByIndex(m.cols[ci].index).Type) {
			spec.def = dr.zeroDefault(m, ci, spec.typ)
		}
		if spec.def == "" {
			dr.todo(m, "column %s is NOT NULL and has no zero default; on a table with rows add it NULL-able, fill it, then "+map[bool]string{false: "set NOT NULL", true: "make the table anew with NOT NULL, which SQLite cannot set later"}[dr.d.kind == kindSQLite], m.cols[ci].name)
		}
	}
	s := "ALTER TABLE " + m.quoted.in(dr.d) + " ADD COLUMN " + dr.columnSQL(m, ci, spec)
	if dr.d.kind == kindSQLite {
		dr.added[ci], dr.nullable[ci] = true, spec.nullable
		s += dr.sqliteInline(m, ci, spec.nullable)
	}
	dr.stmts = append(dr.stmts, s)
	dr.comment(m, ci)
}

func (dr *draft) createUnique(m *model, ui int) {
	u := m.uniques[ui]
	if dr.taken[u.name] {
		dr.todo(m, "index %s already exists but is not %s; drop or rename it by hand, then draft again", u.name, m.describe(u))
		return
	}
	if u.where != "" && dr.d.kind == kindMySQL {
		dr.todo(m, "%s has a condition, and %s has no partial indexes", m.describe(u), dr.d)
		return
	}
	if why := dr.keyTooLong(m, u.parts); why != "" {
		dr.todo(m, "unique key %s %s", u.name, why)
		return
	}
	parts, why := dr.keyParts(m, u)
	if why != "" {
		dr.todo(m, "%s", why)
		return
	}
	s := "CREATE UNIQUE INDEX " + indexOn(dr.d, m, u.name) + " (" + strings.Join(parts, ", ") + ")"
	if u.where != "" {
		where, err := indexWhere(dr.d, u.where)
		if err != nil {
			dr.todo(m, "index %s: %v", u.name, err)
			return
		}
		s += " WHERE " + where
	}
	dr.stmts = append(dr.stmts, s)
}

// keyParts are the parts of an index as CREATE INDEX takes them, or why the database
// does not have them.
func (dr *draft) keyParts(m *model, u uniqueKey) (parts []string, why string) {
	for _, p := range u.parts {
		var part string
		if p.col >= 0 {
			part = m.cols[p.col].quoted.in(dr.d)
		}
		switch {
		case p.ops != "" && dr.d.kind != kindPostgres:
			return nil, fmt.Sprintf("%s has an operator class, which only Postgres has; for %s write its index in a migration", m.describe(u), dr.d)
		case p.col >= 0 && p.fn == "":
		case dr.d.maria:
			return nil, m.describe(u) + " needs an index on an expression, which MariaDB does not have; add a generated column and index it"
		case p.col < 0:
			text, err := indexText(dr.d, m, p.sql)
			if err != nil {
				return nil, fmt.Sprintf("index %s: SQL(%q): %v", u.name, p.sql, err)
			}
			part = "(" + text + ")"
		case dr.d.kind == kindMySQL:
			part = "(" + strings.ToUpper(p.fn) + "(" + part + "))"
		default:
			part = p.fn + "(" + part + ")"
		}
		if p.ops != "" {
			part += " " + p.ops
		}
		if p.desc {
			part += " DESC"
		}
		parts = append(parts, part)
	}
	return parts, ""
}

// indexText is an expression or condition of an index as the database reads it. What
// would reach past it is an error.
func indexText(d Dialect, m *model, text string) (string, error) {
	if strings.Contains(text, "--") || strings.Contains(text, "/*") || d.kind == kindMySQL && strings.Contains(text, "#") {
		return "", errors.New("a comment could hide what comes after it")
	}
	out, err := indexWhere(d, text)
	if err != nil {
		return "", err
	}
	if p, err := parseCached(d, text, false); err != nil {
		return "", err
	} else if p.loose {
		return "", errors.New("the parentheses do not match")
	}
	for _, tok := range (&listReader{d: d, m: m}).tokens(text) {
		if tok.kind == ',' || tok.kind == ';' {
			return "", fmt.Errorf("a %c outside parentheses; each SQL is one expression", tok.kind)
		}
	}
	return out, nil
}

func (dr *draft) createIndex(m *model, xi int) {
	ix := m.indexes[xi]
	method, ok := methodIn(dr.d, ix.methods, dr.class)
	if !ok && ix.optional() {
		if dr.d.kind == kindPostgres {
			dr.notes = append(dr.notes, fmt.Sprintf("%s: index %s is left out, as this database has no pg_trgm; searches work without it, only slower. After CREATE EXTENSION pg_trgm draft again", m.table, ix.name))
		}
		return
	}
	if !ok {
		hint := fmt.Sprintf("list a type it has after it, as in index=%s:%s:btree, or write it by hand", ix.name, strings.Join(ix.methods, ":"))
		switch {
		case dr.d.kind == kindMySQL && slices.Contains(ix.methods, "hash"):
			hint = "InnoDB makes a hash index a btree (a MEMORY or NDB table has hash; write it by hand); " + hint
		case dr.d.maria && slices.Contains(ix.methods, "ngram"):
			hint = "MariaDB has no ngram parser, so its fulltext index cannot split Thai and other text without spaces; list fulltext after ngram for words between spaces, or search with LIKE"
		case dr.d.kind == kindPostgres && (slices.Contains(ix.methods, "fulltext") || slices.Contains(ix.methods, "ngram")):
			hint = "Postgres searches text with a gin index on to_tsvector(...), written by hand, and spatial data with gist"
		}
		if dr.d.kind == kindSQLite && slices.ContainsFunc(ix.methods, func(s string) bool { return s == "fulltext" || s == "ngram" || s == "gin" }) {
			hint = "SQLite searches text with an FTS5 virtual table, written by hand"
		}
		dr.todo(m, "index %s is of type %s, which %s does not have; %s", ix.name, strings.Join(ix.methods, " or "), dr.d, hint)
		return
	}
	if dr.taken[ix.name] {
		dr.todo(m, "index %s already exists but is not %s; drop or rename it by hand, then draft again", ix.name, m.describe(ix))
		return
	}
	if method == "" || method == "btree" {
		if why := dr.keyTooLong(m, ix.parts); why != "" {
			dr.todo(m, "index %s %s", ix.name, why)
			return
		}
	}
	if ix.where != "" && dr.d.kind == kindMySQL {
		dr.todo(m, "%s has a condition, and %s has no partial indexes", m.describe(ix), dr.d)
		return
	}
	parts, why := dr.keyParts(m, ix)
	if why != "" {
		dr.todo(m, "%s", why)
		return
	}
	if method == trigram {
		for i := range parts {
			parts[i] += " " + dr.class
		}
	}
	s := "CREATE INDEX "
	switch {
	case ix.unique:
		s = "CREATE UNIQUE INDEX "
	case dr.d.kind == kindMySQL && method == "ngram":
		s = "CREATE FULLTEXT INDEX "
	case dr.d.kind == kindMySQL && (method == "fulltext" || method == "spatial"):
		s = "CREATE " + strings.ToUpper(method) + " INDEX "
	}
	s += indexOn(dr.d, m, ix.name)
	switch {
	case method == trigram:
		s += " USING gin"
	case dr.d.kind == kindPostgres && method != "":
		s += " USING " + method
	}
	s += " (" + strings.Join(parts, ", ") + ")"
	if method == "ngram" {
		s += " WITH PARSER ngram"
	}
	if ix.where != "" {
		where, err := indexText(dr.d, m, ix.where)
		if err != nil {
			dr.todo(m, "index %s: Where(%q): %v", ix.name, ix.where, err)
			return
		}
		s += " WHERE " + where
	}
	if method == trigram {
		s = whereTrigrams(s)
	}
	dr.stmts = append(dr.stmts, s)
}

// takenIndexNames reports which unique keys the draft would create under a
// name the database already uses: on Postgres and SQLite for any relation of the
// schema, on MySQL and MariaDB for an index of the table.
func (m *model) takenIndexNames(ctx context.Context, db *DB, problems []problem) (map[string]bool, error) {
	need := false
	for _, p := range problems {
		need = need || p.fix == fixUnique || p.fix == fixIndex || (p.fix == fixTable && db.dialect.kind != kindMySQL)
	}
	if !need {
		return nil, nil
	}
	schema, table := splitTable(db.dialect, m.table)
	taken := map[string]bool{}
	for _, u := range slices.Concat(m.uniques, m.indexes) {
		if u.pk {
			continue
		}
		var (
			found bool
			err   error
		)
		switch db.dialect.kind {
		case kindSQLite:
			found, err = Get[bool](ctx, db, constSQL("SELECT COUNT(*) > 0 FROM "+quoteIdent(db.dialect, schema)+".sqlite_schema WHERE name = ? COLLATE NOCASE"), u.name)
		case kindPostgres:
			name := u.name
			if schema != "" {
				name = schema + "." + name
			}
			found, err = Get[bool](ctx, db, "SELECT to_regclass(?) IS NOT NULL", quoteIdent(db.dialect, name))
		default:
			found, err = Get[bool](ctx, db, `SELECT COUNT(*) > 0 FROM information_schema.STATISTICS
				WHERE TABLE_SCHEMA = COALESCE(NULLIF(?, ''), DATABASE()) AND TABLE_NAME = ? AND INDEX_NAME = ?`, schema, table, u.name)
		}
		if err != nil {
			return nil, err
		}
		taken[u.name] = found
	}
	return taken, nil
}

func (dr *draft) columnSQL(m *model, ci int, spec colSpec) string {
	s := dr.columnType(m, ci, spec)
	if c := m.cols[ci].tag.comment; c != "" && dr.d.kind == kindMySQL {
		s += " COMMENT " + quoteText(c)
	}
	return s
}

// comment writes the comment of a new column on Postgres, where it is a
// statement of its own.
func (dr *draft) comment(m *model, ci int) {
	c := m.cols[ci]
	if c.tag.comment == "" || dr.d.kind != kindPostgres {
		return
	}
	dr.stmts = append(dr.stmts, "COMMENT ON COLUMN "+m.quoted.in(dr.d)+"."+c.quoted.in(dr.d)+" IS "+quoteText(c.tag.comment))
}

// quoteText writes a comment badComment passed as an SQL string.
func quoteText(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// badComment says why s cannot be a column comment. A backslash is an escape
// or not depending on the sql_mode of whoever runs the draft.
func (dr *draft) badComment(s string) string {
	switch {
	case !utf8.ValidString(s):
		return "is not UTF-8"
	case strings.ContainsRune(s, '\\') || strings.ContainsFunc(s, unicode.IsControl):
		return "holds a backslash or a control character"
	case dr.d.kind == kindMySQL && strings.ContainsFunc(s, func(r rune) bool { return r > 0xFFFF }):
		return "holds an emoji or another character outside of utf8mb3, which " + dr.d.String() + " would keep as ?"
	case dr.d.kind == kindMySQL && utf8.RuneCountInString(s) > 1024:
		return "is longer than the 1024 characters " + dr.d.String() + " takes"
	}
	return ""
}

func (dr *draft) columnType(m *model, ci int, spec colSpec) string {
	s := m.cols[ci].quoted.in(dr.d) + " " + spec.typ
	switch {
	case ci == m.autoPK && dr.d.kind == kindSQLite:
		return s + " NOT NULL"
	case ci == m.autoPK && dr.d.kind == kindPostgres:
		return s + " GENERATED BY DEFAULT AS IDENTITY"
	case ci == m.autoPK:
		return s + " NOT NULL AUTO_INCREMENT"
	}
	digits, timestamp := timestampDigits(spec.typ)
	timestamp = timestamp && dr.d.kind == kindMySQL
	if !spec.nullable {
		s += " NOT NULL"
	} else if timestamp {
		s += " NULL"
	}
	if spec.def != "" {
		s += " DEFAULT " + spec.def
	} else if timestamp && dr.looseTimes && !spec.nullable {
		s += " DEFAULT CURRENT_TIMESTAMP" + digits
	}
	return s
}

// timestampDigits is the (6) of TIMESTAMP(6), and not ok for another type or one with
// more behind it. With explicit_defaults_for_timestamp OFF, as in MariaDB before 10.10,
// a TIMESTAMP that does not say NULL is NOT NULL, stores the current time for a NULL,
// and the first one of a table without a DEFAULT also at every UPDATE of the row.
func timestampDigits(typ string) (string, bool) {
	digits, ok := strings.CutPrefix(strings.ToUpper(strings.TrimSpace(typ)), "TIMESTAMP")
	digits = strings.TrimSpace(digits)
	return digits, ok && (digits == "" || digits[0] == '(' && strings.IndexByte(digits, ')') == len(digits)-1)
}

// column chooses the SQL type of a model's column; todo explains why it
// could not.
func (dr *draft) column(m *model, ci int) colSpec {
	c := m.cols[ci]
	f := m.typ.FieldByIndex(c.index)
	var spec colSpec
	spec.typ, spec.def = c.tag.typ, c.tag.def
	size := 0
	if c.tag.size != "" {
		size, _ = strconv.Atoi(c.tag.size)
	}
	for _, s := range []string{spec.typ, spec.def} {
		if strings.ContainsAny(s, ";") || strings.Contains(s, "--") || strings.Contains(s, "/*") {
			spec.todo = fmt.Sprintf("column %s: type or default %q holds ; or a comment", c.name, s)
			return spec
		}
	}
	if why := dr.badComment(c.tag.comment); why != "" {
		spec.todo = fmt.Sprintf("column %s: its comment %s", c.name, why)
		return spec
	}
	t := f.Type
	if t.Kind() == reflect.Pointer {
		spec.nullable, t = true, t.Elem()
	}
	if inner, ok := nullTypes[t]; ok {
		spec.nullable, t = true, inner
	} else if t.PkgPath() == "database/sql" && strings.HasPrefix(t.Name(), "Null[") {
		spec.nullable, t = true, t.Field(0).Type
	}
	if c.tag.nullZero {
		spec.nullable = true
	}
	if c.tag.notNull || c.pk {
		spec.nullable = false
	}
	if c.omitZero && spec.def == "" && ci != m.autoPK {
		spec.todo = fmt.Sprintf("column %s is tagged omitzero but has no default=...; add its DEFAULT by hand", c.name)
		return spec
	}
	if dr.d.kind == kindSQLite && (spec.typ != "" || c.tag.enum != nil) {
		typ := spec.typ
		if spec.typ = strictType(typ); c.tag.enum != nil {
			spec.typ = "TEXT"
		}
		if spec.typ == "" {
			spec.todo = fmt.Sprintf("column %s: a STRICT table of SQLite has no type that keeps %s as it is; it has INTEGER, REAL, TEXT, BLOB and ANY", c.name, typ)
			return spec
		}
		if ci == m.autoPK && spec.typ != "INTEGER" {
			spec.todo = fmt.Sprintf("column %s: SQLite numbers only an INTEGER PRIMARY KEY, not %s", c.name, typ)
			return spec
		}
	} else if c.tag.enum != nil {
		if spec.typ = "ENUM(" + m.valueList(ci, c.tag.enum) + ")"; dr.d.kind == kindPostgres {
			spec.typ = quoteIdent(dr.d, m.enumName(ci))
		}
	}
	if spec.typ == "" && c.tag.json {
		spec.typ = "JSON"
		switch dr.d.kind {
		case kindPostgres:
			spec.typ = "JSONB"
		case kindSQLite:
			spec.typ = "TEXT"
		}
	}
	if spec.typ == "" {
		spec.typ = dr.goType(t, size, ci == m.autoPK)
		if spec.typ == "" {
			spec.todo = fmt.Sprintf("column %s: no SQL type for %s; tag the field orm:\"type=...\"", c.name, f.Type)
		}
	}
	return spec
}

func (dr *draft) goType(t reflect.Type, size int, auto bool) string {
	if dr.d.kind == kindSQLite {
		return dr.sqliteType(t)
	}
	pg := dr.d.kind == kindPostgres
	if t == timeType {
		if pg {
			return "TIMESTAMPTZ"
		}
		return "DATETIME(6)"
	}
	if t == dateType {
		return "DATE"
	}
	if t == timeOfDayType {
		return "TIME(6)"
	}
	if isUUID(t) {
		if pg {
			return "UUID"
		}
		return "CHAR(36)"
	}
	if isJSON(t) {
		if pg {
			return "JSONB"
		}
		return "JSON"
	}
	k := t.Kind()
	if pg && auto {
		switch k {
		case reflect.Int16:
			return "SMALLINT"
		case reflect.Int32:
			return "INTEGER"
		case reflect.Int, reflect.Int64, reflect.Uint, reflect.Uint64:
			return "BIGINT"
		}
		return ""
	}
	switch k {
	case reflect.String:
		switch {
		case size > 0 && (pg || size <= 16383):
			return "VARCHAR(" + strconv.Itoa(size) + ")"
		case pg:
			return "TEXT"
		case size > 0:
			return "LONGTEXT"
		}
		return "VARCHAR(255)"
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			if pg {
				return "BYTEA"
			}
			return "LONGBLOB"
		}
		return ""
	}
	if pg {
		return pgTypes[k]
	}
	return mysqlTypes[k]
}

func (dr *draft) zeroDefault(m *model, ci int, typ string) string {
	tag := m.cols[ci].tag
	if tag.enum != nil {
		if slices.Contains(tag.enum, "") {
			return "''"
		}
		return ""
	}
	if dr.d.kind == kindSQLite {
		if tag.typ != "" {
			typ = tag.typ
		} else if typ == "TEXT" && !m.isTextCol(ci) {
			return ""
		}
	}
	if tag.oneOf != nil {
		zero := "0"
		if m.isTextCol(ci) {
			zero = ""
		}
		if !slices.Contains(tag.oneOf, zero) {
			return ""
		}
	}
	ty := strings.ToUpper(typ)
	switch {
	case strings.Contains(ty, "BOOL"):
		return "FALSE"
	case hasAny(ty, "INT", "NUMERIC", "DECIMAL", "REAL", "FLOAT", "DOUBLE"):
		return "0"
	case strings.Contains(ty, "CHAR"), strings.Contains(ty, "TEXT") && dr.d.kind != kindMySQL:
		return "''"
	}
	return ""
}
