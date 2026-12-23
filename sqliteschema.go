package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"
)

const lockWait = 50 * time.Millisecond

var sqliteTypes = map[reflect.Kind]string{
	reflect.Bool: "INTEGER", reflect.Int8: "INTEGER", reflect.Int16: "INTEGER", reflect.Int32: "INTEGER", reflect.Int: "INTEGER", reflect.Int64: "INTEGER",
	reflect.Uint8: "INTEGER", reflect.Uint16: "INTEGER", reflect.Uint32: "INTEGER", reflect.Uint: "INTEGER", reflect.Uint64: "INTEGER",
	reflect.Float32: "REAL", reflect.Float64: "REAL", reflect.String: "TEXT",
}

// splitTable is the schema and the name of a table; on SQLite the schema is
// main when none is given.
func splitTable(d Dialect, table string) (schema, name string) {
	if i := strings.LastIndexByte(table, '.'); i >= 0 {
		return table[:i], table[i+1:]
	}
	if d.kind == kindSQLite {
		return "main", table
	}
	return "", table
}

// indexOn is the name of an index and its table as CREATE INDEX takes them:
// SQLite wants the schema on the index, the others on the table.
func indexOn(d Dialect, m *model, name string) string {
	if d.kind == kindSQLite && strings.Contains(m.table, ".") {
		schema, table := splitTable(d, m.table)
		return quoteIdent(d, schema+"."+name) + " ON " + quoteIdent(d, table)
	}
	return quoteIdent(d, name) + " ON " + m.quoted.in(d)
}

type sqliteColumn struct {
	Name    string
	Type    string
	NotNull bool `db:"not_null"`
	Default bool `db:"has_default"`
	PK      int  `db:"pk"`
}

func sqliteCatalog(ctx context.Context, db *DB, schema, table string) (cols []dbColumn, pk []string, loose bool, err error) {
	kind, err := Get[string](ctx, db, "SELECT CASE WHEN type = 'table' AND NOT strict THEN 'loose' ELSE type END FROM pragma_table_list WHERE `schema` = ? COLLATE NOCASE AND name = ? COLLATE NOCASE", schema, table)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, false, nil
	}
	if err != nil {
		return nil, nil, false, err
	}
	rows, err := Select[sqliteColumn](ctx, db, "SELECT name, type, `notnull` AS not_null, dflt_value IS NOT NULL OR hidden IN (2, 3) AS has_default, pk FROM pragma_table_xinfo(?, ?) WHERE hidden <> 1 ORDER BY cid", table, schema)
	if err != nil {
		return nil, nil, false, err
	}
	keyIndexes, err := Get[int64](ctx, db, "SELECT COUNT(*) FROM pragma_index_list(?, ?) WHERE origin = 'pk'", table, schema)
	if err != nil {
		return nil, nil, false, err
	}
	keys := 0
	for _, r := range rows {
		if r.PK > 0 {
			keys++
		}
	}
	pk = make([]string, keys)
	for _, r := range rows {
		c := dbColumn{Name: r.Name, Type: r.Type, Nullable: !r.NotNull, Default: r.Default}
		if r.PK > 0 {
			pk[r.PK-1] = r.Name
			if keys == 1 && keyIndexes == 0 && strings.EqualFold(r.Type, "INTEGER") {
				c.Nullable, c.Default = false, true
			}
		}
		cols = append(cols, c)
	}
	return cols, pk, kind == "loose", nil
}

// checkForeignKeysOn reports foreign keys the connection does not check, which
// is how SQLite starts.
func checkForeignKeysOn(ctx context.Context, db *DB, models []*model) error {
	on, err := Get[bool](ctx, db, "SELECT foreign_keys FROM pragma_foreign_keys")
	if err != nil {
		return fmt.Errorf("orm: foreign_keys: %w", err)
	}
	if on {
		return nil
	}
	for _, m := range models {
		schema, table := splitTable(db.dialect, m.table)
		n, err := Get[int64](ctx, db, "SELECT COUNT(*) FROM pragma_foreign_key_list(?, ?)", table, schema)
		if err != nil {
			return fmt.Errorf("orm: %s: %w", m.table, err)
		}
		if n > 0 || len(m.foreign) > 0 {
			return fmt.Errorf("orm: foreign_keys is off on the connection, so SQLite does not check the foreign keys of %s; turn it on in the DSN, for every connection: _pragma=foreign_keys(1) with modernc.org/sqlite, _foreign_keys=1 with mattn/go-sqlite3", m.table)
		}
	}
	return nil
}

// sqliteFits is fieldFits for SQLite, whose types say little: every integer
// has 64 bits and times, UUIDs and JSON are text.
func sqliteFits(t reflect.Type, dbType string) string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	ty := strings.ToLower(dbType)
	text := hasAny(ty, "text", "char", "clob") || ty == "any"
	isInt := strings.Contains(ty, "int") || ty == "any"
	switch {
	case t == timeType || isTimeDest(t):
		if !text && !hasAny(ty, "date", "timestamp") {
			return "which time.Time cannot read; keep times in TEXT"
		}
		return ""
	case t == dateType && !text && ty != "date":
		return "which an orm.Date cannot read; keep it in TEXT"
	case t == timeOfDayType && !text && ty != "time":
		return "which an orm.TimeOfDay cannot read; keep it in TEXT"
	case t == uuidType && !text && ty != "uuid":
		return "which a uuid.UUID cannot read; keep it in TEXT"
	case isJSON(t) && !text && ty != "json":
		return "which an orm.JSON cannot read; keep it in TEXT"
	case reflect.PointerTo(t).Implements(scannerType):
		return ""
	}
	switch {
	case t.Kind() == reflect.Bool && !isInt && !strings.Contains(ty, "bool"):
		return "which a bool cannot read"
	case isInteger(t.Kind()) && !isInt:
		return fmt.Sprintf("which %s cannot read", t)
	case (t.Kind() == reflect.Float32 || t.Kind() == reflect.Float64) && !isInt && !hasAny(ty, "real", "floa", "doub", "numeric", "decimal"):
		return fmt.Sprintf("which %s cannot read", t)
	}
	return ""
}

// strictType is the type of a STRICT table for one written for another
// database, or "" when none keeps its values as they are.
func strictType(typ string) string {
	ty := strings.ToLower(typ)
	switch {
	case ty == "any" || hasAny(ty, "[", "interval", "point", "range"):
		if ty == "any" {
			return "ANY"
		}
		return ""
	case hasAny(ty, "char", "text", "clob", "uuid", "json", "date", "time"):
		return "TEXT"
	case strings.Contains(ty, "int"), strings.Contains(ty, "bool"), strings.Contains(ty, "serial"):
		return "INTEGER"
	case hasAny(ty, "blob", "binary", "bytea"):
		return "BLOB"
	case hasAny(ty, "real", "float", "double"):
		return "REAL"
	}
	return ""
}

func (dr *draft) sqliteType(t reflect.Type) string {
	switch {
	case t == timeType, t == dateType, t == timeOfDayType, isUUID(t), isJSON(t):
		return "TEXT"
	case t.Kind() == reflect.Slice && t.Elem().Kind() == reflect.Uint8:
		return "BLOB"
	}
	return sqliteTypes[t.Kind()]
}

// foreignSQL is the constraint of a key inside CREATE TABLE, the only place
// SQLite takes one of several columns, or with inline what follows its column.
func (dr *draft) foreignSQL(m *model, k foreignKey, inline bool) (string, string) {
	schema, _ := splitTable(dr.d, m.table)
	refSchema, refTable := splitTable(dr.d, k.table)
	if strings.Contains(k.table, ".") && !strings.EqualFold(schema, refSchema) {
		return "", fmt.Sprintf("foreign key %s points at %s, and SQLite has no foreign keys between databases", k.name, k.table)
	}
	cols, refs := make([]string, len(k.cols)), make([]string, len(k.cols))
	for i, ci := range k.cols {
		cols[i], refs[i] = m.cols[ci].quoted.in(dr.d), quoteIdent(dr.d, k.refs[i])
	}
	s := " REFERENCES " + quoteIdent(dr.d, refTable) + " (" + strings.Join(refs, ", ") + ")"
	if k.onDelete != "" {
		s += " ON DELETE " + k.onDelete
	}
	name := "CONSTRAINT " + quoteIdent(dr.d, k.name)
	if inline {
		return name + s, ""
	}
	return name + " FOREIGN KEY (" + strings.Join(cols, ", ") + ")" + s, ""
}

// sqliteInline is what a column added to a table brings with it, as SQLite
// cannot add a constraint later.
func (dr *draft) sqliteInline(m *model, ci int, nullable bool) string {
	s := ""
	if m.limited(dr.d, ci) {
		s = " " + dr.checkSQL(m, ci)
	}
	for _, k := range m.foreign {
		if len(k.cols) != 1 || k.cols[0] != ci || !nullable {
			continue
		}
		if ref, todo := dr.foreignSQL(m, k, true); todo == "" {
			s += " " + ref
		}
	}
	return s
}

func (dr *draft) sqliteCannotAdd(m *model, what string) {
	dr.todo(m, "%s; SQLite cannot add a constraint to a table that exists: in a migration make a new table with it, copy the rows, drop the old one and rename the new one", what)
}

// sqliteChecks reads the CHECK constraints from the CREATE TABLE that SQLite
// keeps as it was written.
func sqliteChecks(ddl string) []dbCheck {
	var out []dbCheck
	d := SQLite
	word, name, prev := "", "", ""
	for i := 0; i < len(ddl); {
		start := i
		switch c := ddl[i]; {
		case c == '-' && strings.HasPrefix(ddl[i:], "--"):
			i = skipLine(ddl, i, d.kind)
			continue
		case c == '/' && strings.HasPrefix(ddl[i:], "/*"):
			i, _ = skipBlock(ddl, i, false)
			continue
		case c == '\'' || c == '"' || c == '`':
			i, _ = skipQuoted(ddl, i, c, false)
			word = strings.ReplaceAll(strings.Trim(ddl[start:i], string(c)), string([]byte{c, c}), string(c))
		case c == '[':
			end := strings.IndexByte(ddl[i:], ']')
			if end < 0 {
				return out
			}
			i += end + 1
			word = ddl[start+1 : i-1]
		case isIdent(c):
			for i < len(ddl) && isIdent(ddl[i]) {
				i++
			}
			word = ddl[start:i]
		case c == '(' && strings.EqualFold(prev, "CHECK"):
			end := closing(ddl, i)
			if end < 0 {
				return out
			}
			out = append(out, dbCheck{name: name, def: "CHECK " + ddl[i:end]})
			i, name, prev = end, "", ""
			continue
		case strings.IndexByte(asciiSpace, c) >= 0:
			i++
			continue
		default:
			i++
			prev, name = "", ""
			continue
		}
		if strings.EqualFold(prev, "CONSTRAINT") {
			name = word
		} else if ddl[start] == '\'' || ddl[start] == '"' || ddl[start] == '`' || ddl[start] == '[' {
			word = ""
		} else if !strings.EqualFold(word, "CHECK") {
			name = ""
		}
		prev = word
	}
	return out
}

// closing is where the parenthesis that opens at i has closed, or -1.
func closing(q string, i int) int {
	depth := 0
	for i < len(q) {
		switch c := q[i]; {
		case c == '\'' || c == '"' || c == '`':
			i, _ = skipQuoted(q, i, c, false)
			continue
		case c == '[':
			end := strings.IndexByte(q[i:], ']')
			if end < 0 {
				return -1
			}
			i += end
		case strings.HasPrefix(q[i:], "--"):
			i = skipLine(q, i, kindSQLite)
			continue
		case strings.HasPrefix(q[i:], "/*"):
			i, _ = skipBlock(q, i, false)
			continue
		case c == '(':
			depth++
		case c == ')':
			if depth--; depth == 0 {
				return i + 1
			}
		}
		i++
	}
	return -1
}

// endsTrigger reports whether part, what follows the last semicolon of a
// CREATE TRIGGER, is the END of its body.
func endsTrigger(d Dialect, part string) bool {
	word, rest := nextWord(d, part)
	if !strings.EqualFold(word, "END") {
		return false
	}
	more, after := nextWord(d, rest)
	return more == "" && after == ""
}

// immediate runs fn on db, a connection of SQLite, in a transaction that holds
// the write lock from its start. It waits for the lock as long as ctx lets it.
func (db *DB) immediate(ctx context.Context, fn func(tx *DB) error) error {
	if err := db.whenFree(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}
	tx := newDB(db.q, db.dialect, db.cfg, true)
	done := false
	defer func() {
		if !done {
			_, _ = db.q.ExecContext(context.WithoutCancel(ctx), "ROLLBACK")
		}
	}()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.endedErr(); err != nil {
		return err
	}
	if err := db.whenFree(ctx, "COMMIT"); err != nil {
		return err
	}
	done = true
	return nil
}

// whenFree sends BEGIN IMMEDIATE or COMMIT again while others hold the lock it
// needs; a COMMIT refused for that leaves the transaction as it was.
func (db *DB) whenFree(ctx context.Context, q string) error {
	for {
		_, err := db.send(ctx, q, nil)
		if !errors.Is(err, ErrRetry) {
			return err
		}
		select {
		case <-ctx.Done():
			return errors.Join(ctx.Err(), err)
		case <-time.After(lockWait):
		}
	}
}

func (db *DB) setForeignKeys(ctx context.Context, on bool) error {
	q := constSQL("PRAGMA foreign_keys = OFF")
	if on {
		q = "PRAGMA foreign_keys = ON"
	}
	if _, err := db.send(context.WithoutCancel(ctx), string(q), nil); err != nil {
		return fmt.Errorf("orm: foreign_keys: %w", err)
	}
	return nil
}

// broken counts the rows that point at nothing, by table and by the table they
// point at.
func (db *DB) broken(ctx context.Context) (map[[2]string]int64, error) {
	type row struct {
		Child, Parent string
		N             int64
	}
	rows, err := Select[row](ctx, db, "SELECT `table` AS child, parent, COUNT(*) AS n FROM pragma_foreign_key_check GROUP BY 1, 2")
	if err != nil {
		return nil, fmt.Errorf("foreign_key_check: %w", err)
	}
	out := make(map[[2]string]int64, len(rows))
	for _, r := range rows {
		out[[2]string{r.Child, r.Parent}] = r.N
	}
	return out, nil
}

// migrateSQLite applies one file after another, each in a transaction with its
// record. foreign_keys is off meanwhile: with it on, the DROP TABLE of a table
// made anew would delete the rows that point at it, by ON DELETE CASCADE, and
// SQLite ignores turning it off inside a transaction. The keys are checked
// before each commit instead.
func (db *DB) migrateSQLite(ctx context.Context, cfg migrateConfig, files []Migration) (done []Migration, err error) {
	on, err := Get[bool](ctx, db, "PRAGMA foreign_keys")
	if err != nil {
		return nil, fmt.Errorf("orm: foreign_keys: %w", err)
	}
	if on {
		defer func() { err = errors.Join(err, db.setForeignKeys(ctx, true)) }()
	}
	for {
		if on {
			if err := db.setForeignKeys(ctx, false); err != nil {
				return done, err
			}
		}
		var next *pendingMigration
		err := db.immediate(ctx, func(tx *DB) error {
			if err := tx.createMigrationsTable(ctx, cfg.table); err != nil {
				return err
			}
			rows, err := Select[appliedRow](ctx, tx, constSQL(tx.appliedQuery(cfg.table)))
			if err != nil {
				return err
			}
			pending, err := pendingMigrations(db.dialect, files, rows, cfg)
			if err != nil || len(pending) == 0 {
				return err
			}
			next = &pending[0]
			if next.NoTransaction {
				return nil
			}
			if err := tx.runSQLiteFile(ctx, cfg.table, *next, on); err != nil {
				return fmt.Errorf("orm: migration %s failed, nothing of it was applied: %w", next.File, err)
			}
			return nil
		})
		if err != nil || next == nil {
			return done, err
		}
		if next.NoTransaction {
			if on {
				if err := db.setForeignKeys(ctx, true); err != nil {
					return done, err
				}
			}
			if err := db.applyMigration(ctx, cfg.table, *next); err != nil {
				return done, err
			}
		}
		done = append(done, next.Migration)
	}
}

func (db *DB) runSQLiteFile(ctx context.Context, table string, m pendingMigration, keys bool) error {
	start := time.Now()
	var before map[[2]string]int64
	var err error
	if keys {
		if before, err = db.broken(ctx); err != nil {
			return err
		}
	}
	for i, s := range m.stmts {
		if _, err := db.run(ctx, s, nil); err != nil {
			return fmt.Errorf("statement %d of %d: %w", i+1, len(m.stmts), err)
		}
	}
	if keys {
		after, err := db.broken(ctx)
		if err != nil {
			return err
		}
		var list []string
		for k, n := range after {
			if n > before[k] {
				list = append(list, fmt.Sprintf("%d of %s to %s", n-before[k], k[0], k[1]))
			}
		}
		if len(list) > 0 {
			slices.Sort(list)
			return fmt.Errorf("%w: it leaves rows that point at nothing: %s (ON DELETE rules do not run inside a migration; delete those rows in it)", ErrForeignKey, strings.Join(list, ", "))
		}
	}
	_, err = db.Exec(ctx, constSQL("INSERT INTO "+quoteIdent(db.dialect, table)+" (version, name, checksum, dirty, applied_at, duration_ms) VALUES (?, ?, ?, FALSE, "+db.nowUTC()+", ?)"),
		m.Version, m.Name, m.checksum, time.Since(start).Milliseconds())
	return err
}

// inMemory reports a database that is gone when its connection closes. A PRAGMA
// statement, unlike SELECT FROM pragma_..., does not wait for the lock.
func (db *DB) inMemory(ctx context.Context) bool {
	type database struct {
		Seq  int
		Name string
		File sql.NullString
	}
	list, err := Select[database](context.WithoutCancel(ctx), db, "PRAGMA database_list")
	return err != nil || slices.ContainsFunc(list, func(d database) bool { return d.Name == "main" && d.File.String == "" })
}
