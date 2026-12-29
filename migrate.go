package orm

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/fnv"
	"io/fs"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	defaultMigrationsTable = "goichi_orm_migrations"
	maxVersionDigits       = 18
	maxMigrationName       = 255
	asciiSpace             = " \t\n\r\f\v"
	secondConnWait         = 30 * time.Second
)

var (
	txControl = []string{"BEGIN", "START", "COMMIT", "ROLLBACK", "ABORT"}

	errPooled = errors.New("orm: a migration with -- orm:no-transaction cannot be locked here: the connection goes through a pooler in transaction mode; give Migrate a *sql.DB that may open two connections or more, or connect to the database itself")
)

// Migration is one versioned SQL file, read by ReadMigrations.
type Migration struct {
	// Version is the number the file name starts with; files run in its order.
	Version int64
	// Name is the rest of the file name, without the extension.
	Name string
	// File is the file name as found.
	File string
	// SQL is the file's text.
	SQL string
	// NoTransaction is set by a leading "-- orm:no-transaction" comment.
	NoTransaction bool

	checksum string
}

// MigrationState is one migration as MigrationStatus sees it.
type MigrationState struct {
	Version int64
	Name    string
	// Applied is true when the database has a row for the version.
	Applied bool
	// AppliedAt is when it was applied, in UTC.
	AppliedAt time.Time
	// Dirty marks a migration that started without a transaction and did not
	// finish. Migrate refuses to run until the row is fixed by hand.
	Dirty bool
	// Changed marks an applied migration whose file is no longer the same.
	Changed bool
	// Missing marks an applied migration that has no file any more.
	Missing bool
}

// MigrateOption changes Migrate and MigrationStatus.
type MigrateOption func(*migrateConfig)

type migrateConfig struct {
	table      string
	outOfOrder bool
}

type appliedRow struct {
	Version  int64  `db:"version"`
	Name     string `db:"name"`
	Checksum string `db:"checksum"`
	Dirty    bool   `db:"dirty"`
	At       string `db:"applied_at"`
}

type conner interface {
	Conn(ctx context.Context) (*sql.Conn, error)
}

// MigrationsTable names the table that records applied migrations, in
// lowercase letters, digits and underscores, with an optional schema:
// "app_migrations" or "ops.migrations". The default is goichi_orm_migrations.
func MigrationsTable(name string) MigrateOption {
	return func(c *migrateConfig) { c.table = name }
}

// AllowOutOfOrder lets Migrate apply a migration whose version is lower than
// one already applied, as happens when branches are merged. Without it that
// is an error.
func AllowOutOfOrder() MigrateOption {
	return func(c *migrateConfig) { c.outOfOrder = true }
}

// ReadMigrations reads the migration files at the top of fsys: names of the
// form 0001_create_users.sql, a version of up to 18 digits, an underscore and
// a name. A .up.sql ending is read as .sql and .down.sql files are skipped,
// so a folder made for golang-migrate can be used. Other files and folders
// are skipped; a .sql file with another kind of name, or two files with the
// same version, is an error. Pass fs.Sub(embedded, "migrations") for files
// embedded from a folder.
func ReadMigrations(fsys fs.FS) ([]Migration, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("orm: read migrations: %w", err)
	}
	var (
		ms   []Migration
		dirs []string
		errs []error
	)
	for _, e := range entries {
		file := e.Name()
		if e.IsDir() {
			dirs = append(dirs, file)
			continue
		}
		if !strings.HasSuffix(file, ".sql") || strings.HasSuffix(file, ".down.sql") {
			continue
		}
		m, err := migrationFromName(file)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		data, err := fs.ReadFile(fsys, file)
		if err != nil {
			errs = append(errs, fmt.Errorf("orm: read migration %s: %w", file, err))
			continue
		}
		text := strings.TrimPrefix(string(data), "\uFEFF")
		if !utf8.ValidString(text) {
			errs = append(errs, fmt.Errorf("orm: migration %s is not UTF-8", file))
			continue
		}
		m.SQL = text
		sum := sha256.Sum256([]byte(strings.ReplaceAll(text, "\r\n", "\n")))
		m.checksum = hex.EncodeToString(sum[:])
		if m.NoTransaction, err = migrationDirectives(text); err != nil {
			errs = append(errs, fmt.Errorf("orm: migration %s: %w", file, err))
			continue
		}
		ms = append(ms, m)
	}
	slices.SortFunc(ms, func(a, b Migration) int {
		if a.Version != b.Version {
			return compareInt(a.Version, b.Version)
		}
		return strings.Compare(a.File, b.File)
	})
	for i := 1; i < len(ms); i++ {
		if ms[i].Version == ms[i-1].Version {
			errs = append(errs, fmt.Errorf("orm: migrations %s and %s have the same version %d", ms[i-1].File, ms[i].File, ms[i].Version))
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	if len(ms) == 0 {
		if len(dirs) > 0 {
			return nil, fmt.Errorf("orm: no migration files found, only folders (%s); pass fs.Sub(fsys, %q)", strings.Join(dirs, ", "), dirs[0])
		}
		return nil, errors.New("orm: no migration files found")
	}
	return ms, nil
}

func compareInt(a, b int64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func migrationFromName(file string) (Migration, error) {
	base := strings.TrimSuffix(strings.TrimSuffix(file, ".sql"), ".up")
	i := 0
	for i < len(base) && isDigit(base[i]) {
		i++
	}
	bad := func(why string) (Migration, error) {
		return Migration{}, fmt.Errorf("orm: migration file %s: %s; name files like 0001_create_users.sql", file, why)
	}
	switch {
	case i == 0:
		return bad("no version number at the start")
	case i > maxVersionDigits:
		return bad(fmt.Sprintf("version longer than %d digits", maxVersionDigits))
	case i == len(base) || base[i] != '_':
		return bad("no underscore after the version")
	case i+1 == len(base):
		return bad("no name after the version")
	case len(base)-i-1 > maxMigrationName:
		return bad(fmt.Sprintf("name longer than %d bytes", maxMigrationName))
	case !utf8.ValidString(base):
		return bad("name is not UTF-8")
	}
	v, err := strconv.ParseInt(base[:i], 10, 64)
	if err != nil || v == 0 {
		return bad("version must be 1 or more")
	}
	return Migration{Version: v, Name: base[i+1:], File: file}, nil
}

func migrationDirectives(text string) (noTx bool, err error) {
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		rest, ok := strings.CutPrefix(line, "--")
		if !ok {
			break
		}
		d, ok := strings.CutPrefix(strings.TrimSpace(rest), "orm:")
		if !ok {
			continue
		}
		switch strings.TrimSpace(d) {
		case "no-transaction":
			noTx = true
		default:
			return false, fmt.Errorf("unknown directive %q (known: orm:no-transaction)", line)
		}
	}
	return noTx, nil
}

// Migrate applies the migrations in fsys (see ReadMigrations) that the
// database has not applied yet, in version order, and returns the ones it
// applied. db must run on a database (a *sql.DB or *sql.Conn), not inside a
// transaction. Instances that start together take turns: a database lock
// (an advisory lock on Postgres, GET_LOCK on MySQL and MariaDB, BEGIN IMMEDIATE on SQLite) is held while
// a file runs, so each migration runs once.
//
// Nothing runs unless every check passes first: an applied migration whose
// file changed (by checksum; line endings do not count) or is gone, one left
// dirty, a pending migration older than an applied one (see
// AllowOutOfOrder), and every pending file must split into statements.
//
// On Postgres and SQLite each file runs in one transaction with its record, so a
// failure leaves nothing behind. A file that starts with the comment
// "-- orm:no-transaction" (for CREATE INDEX CONCURRENTLY and the like) runs
// statement by statement outside one. MySQL and MariaDB commit most DDL as
// they go, so there every file runs that way. Such a file is recorded as
// dirty before its first statement and marked done after its last; when one
// fails it stays dirty, the error says which statement, and Migrate refuses
// to run again until the row is fixed by hand: finish the work and set dirty
// to false, or undo it and delete the row.
//
// SQLite has foreign_keys off while a file runs in a transaction, so that a table
// can be made anew: with it on, DROP TABLE deletes the rows that point at the
// table by ON DELETE CASCADE. The keys are checked before the commit, and a file
// that leaves more rows pointing at nothing than it found is an error.
//
// All files of one call run on one connection, and on a *sql.DB that connection is
// closed afterwards. A SET in a file lasts for the files after it on MySQL, MariaDB and
// SQLite. On Postgres it lasts to the end of its file: with PgBouncer in transaction
// mode it would otherwise stay on a connection of the server that others use.
//
// The lock on Postgres is held by a transaction, so it works behind PgBouncer in
// transaction mode too. For a file with "-- orm:no-transaction" that is a second
// connection. A *sql.Conn has none, and neither has a pool of one, so there
// the lock belongs to the session, and such a file is an error where a pooler in
// transaction mode is seen to change the session.
func Migrate(ctx context.Context, db *DB, fsys fs.FS, opts ...MigrateOption) ([]Migration, error) {
	if db.dialect.d1 {
		return nil, errD1Migrate("Migrate")
	}
	if db.cfg.readOnly {
		return nil, fmt.Errorf("%w: Migrate", ErrReadOnly)
	}
	cfg, err := migrateOptions(opts)
	if err != nil {
		return nil, err
	}
	files, err := ReadMigrations(fsys)
	if err != nil {
		return nil, err
	}
	var done []Migration
	err = db.locked(ctx, "Migrate", cfg.table, func(cdb *DB) (bool, error) {
		if db.dialect.kind == kindSQLite {
			var err error
			done, err = cdb.migrateSQLite(ctx, cfg, files)
			return len(done) > 0 || err != nil, err
		}
		if db.dialect.kind == kindPostgres {
			var err error
			done, err = cdb.migratePostgres(ctx, db, cfg, files)
			return len(done) > 0 || err != nil, err
		}
		if err := cdb.createMigrationsTable(ctx, cfg.table); err != nil {
			return false, err
		}
		rows, err := Select[appliedRow](ctx, cdb, constSQL(cdb.appliedQuery(cfg.table)))
		if err != nil {
			return false, err
		}
		pending, err := pendingMigrations(db.dialect, files, rows, cfg)
		if err != nil {
			return false, err
		}
		for _, p := range pending {
			if err := cdb.applyMigration(ctx, cfg.table, p); err != nil {
				return true, err
			}
			done = append(done, p.Migration)
		}
		return len(pending) > 0, nil
	})
	return done, err
}

// migratePostgres takes the lock anew for each file. The records are read again
// under it, since another instance may have been there in between. db is the one
// connection the files run on, and pool what it came from.
func (db *DB) migratePostgres(ctx context.Context, pool *DB, cfg migrateConfig, files []Migration) ([]Migration, error) {
	if err := db.turn(ctx, cfg.table, func(tx *DB) error { return tx.createMigrationsTable(ctx, cfg.table) }); err != nil {
		return nil, err
	}
	next := func(q *DB) (*pendingMigration, error) {
		rows, err := Select[appliedRow](ctx, q, constSQL(q.appliedQuery(cfg.table)))
		if err != nil {
			return nil, err
		}
		pending, err := pendingMigrations(q.dialect, files, rows, cfg)
		if err != nil || len(pending) == 0 {
			return nil, err
		}
		return &pending[0], nil
	}
	var done []Migration
	for {
		var p *pendingMigration
		err := db.turn(ctx, cfg.table, func(tx *DB) error {
			var err error
			if p, err = next(tx); err != nil || p == nil || p.NoTransaction {
				return err
			}
			return tx.applyInTx(ctx, cfg.table, *p)
		})
		if err != nil || p == nil {
			return done, err
		}
		if p.NoTransaction {
			err = db.alone(ctx, pool, cfg.table, func() error {
				var err error
				if p, err = next(db); err != nil || p == nil {
					return err
				}
				if !p.NoTransaction {
					p = nil
					return nil
				}
				return db.keepSettings(ctx, func() error { return db.applyMigration(ctx, cfg.table, *p) })
			})
			if err != nil {
				return done, err
			}
			if p == nil {
				continue
			}
		}
		done = append(done, p.Migration)
	}
}

// turn runs fn in a transaction that holds the migration lock named after table.
// The lock is of the transaction and not of the session: PgBouncer in transaction
// mode gives the next statement another session, which cannot unlock what this one
// locked. It is asked for again and again, not waited for, since a statement that
// waits holds a snapshot, and CREATE INDEX CONCURRENTLY of the instance that has
// the lock waits for every snapshot. READ COMMITTED makes fn see what the instance
// before it left.
func (db *DB) turn(ctx context.Context, table string, fn func(tx *DB) error) error {
	return retryLock(ctx, func() (bool, error) {
		got := false
		err := db.TxOptions(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted}, func(tx *DB) error {
			var err error
			if got, err = Get[bool](ctx, tx, "SELECT pg_try_advisory_xact_lock(?)", lockKey(table)); err != nil {
				return fmt.Errorf("orm: migration lock: %w", err)
			}
			if !got {
				return nil
			}
			return fn(tx)
		})
		return got, err
	})
}

// alone runs fn, which uses db outside a transaction, while a transaction on another
// connection of pool holds the lock. Without another connection the session of db
// holds it.
func (db *DB) alone(ctx context.Context, pool *DB, table string, fn func() error) error {
	if q, ok := pool.q.(conner); ok {
		limit := 0
		if s, ok := q.(interface{ Stats() sql.DBStats }); ok {
			limit = s.Stats().MaxOpenConnections
		}
		if limit != 1 {
			waiting, stop := context.WithTimeout(ctx, secondConnWait)
			conn, err := q.Conn(waiting)
			stop()
			if err != nil {
				return fmt.Errorf("orm: migration lock: a file with -- orm:no-transaction needs a second connection of the pool, which has at most %d: %w", limit, err)
			}
			defer conn.Close()
			holder := &DB{q: conn, dialect: db.dialect, cfg: db.cfg}
			return holder.turn(ctx, table, func(tx *DB) error {
				if _, err := tx.Exec(ctx, "SET LOCAL idle_in_transaction_session_timeout = 0"); err != nil {
					return fmt.Errorf("orm: migration lock: %w", err)
				}
				return fn()
			})
		}
	}
	if err := db.oneSession(ctx); err != nil {
		return err
	}
	err := retryLock(ctx, func() (bool, error) {
		got, err := Get[bool](ctx, db, "SELECT pg_try_advisory_lock(?)", lockKey(table))
		if err != nil {
			err = fmt.Errorf("orm: migration lock: %w", err)
		}
		return got, err
	})
	if err != nil {
		return err
	}
	defer func() {
		if ok, err := Get[bool](context.WithoutCancel(ctx), db, "SELECT pg_advisory_unlock(?)", lockKey(table)); err != nil || !ok {
			_ = db.q.(*sql.Conn).Raw(func(any) error { return driver.ErrBadConn })
		}
	}()
	if err := db.oneSession(ctx); err != nil {
		return err
	}
	return fn()
}

// oneSession is an error when statements of db's one connection run in different
// sessions of the server. A pooler with nothing else to do gives the same one each
// time, and then the lock holds as well.
func (db *DB) oneSession(ctx context.Context) error {
	first := 0
	for i := range 8 {
		pid, err := Get[int](ctx, db, "SELECT pg_backend_pid()")
		if err != nil {
			return fmt.Errorf("orm: migration lock: %w", err)
		}
		if i == 0 {
			first = pid
		}
		if pid != first {
			return errPooled
		}
	}
	return nil
}

type setting struct {
	Name  string `db:"name"`
	Value string `db:"value"`
}

// settings reads what a SET can change on Postgres. pg_settings leaves out the
// first two, and the transaction's own cannot be set back and end with it.
func (db *DB) settings(ctx context.Context) ([]setting, error) {
	list, err := Select[setting](ctx, db, `SELECT 'session_authorization' AS name, current_setting('session_authorization') AS value
		UNION ALL SELECT 'role', current_setting('role')
		UNION ALL SELECT name, setting FROM pg_settings WHERE context IN ('user', 'superuser') AND setting IS NOT NULL AND name NOT LIKE 'transaction%'`)
	if err != nil {
		err = fmt.Errorf("orm: read the settings of the connection: %w", err)
	}
	return list, err
}

// keepSettings runs fn, a migration, and then gives every setting it changed the
// value from before. After an error in a transaction the rollback does that.
func (db *DB) keepSettings(ctx context.Context, fn func() error) error {
	before, err := db.settings(ctx)
	if err != nil {
		return err
	}
	failed := fn()
	if failed != nil && db.inTx {
		return failed
	}
	ctx = context.WithoutCancel(ctx)
	restore := func() error {
		for _, s := range before[:2] {
			if _, err := db.Exec(ctx, "SELECT set_config(?, ?, false)", s.Name, s.Value); err != nil {
				return err
			}
		}
		after, err := db.settings(ctx)
		if err != nil {
			return err
		}
		now := make(map[string]string, len(after))
		for _, s := range after {
			now[s.Name] = s.Value
		}
		for _, s := range before[2:] {
			if v, ok := now[s.Name]; ok && v != s.Value {
				if _, err := db.Exec(ctx, "SELECT set_config(?, ?, false)", s.Name, s.Value); err != nil {
					return fmt.Errorf("orm: set %s back: %w", s.Name, err)
				}
			}
		}
		return nil
	}
	return errors.Join(failed, restore())
}

func retryLock(ctx context.Context, try func() (bool, error)) error {
	for wait := 20 * time.Millisecond; ; wait = min(2*wait, 500*time.Millisecond) {
		if got, err := try(); got || err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("orm: migration lock: another instance holds it: %w", ctx.Err())
		case <-time.After(wait/2 + rand.N(wait)):
		}
	}
}

func lockKey(table string) int64 {
	h := fnv.New64a()
	h.Write([]byte("goichi-orm migrations " + table))
	return int64(h.Sum64())
}

// locked runs fn on one connection of db while holding the migration lock
// named after table; on Postgres fn takes it itself, with turn. When fn reports that it ran SQL of the user's, the
// connection is closed and not given back to the pool: a SET in a migration,
// such as FOREIGN_KEY_CHECKS=0 of a dump, must not reach the app's queries.
func (db *DB) locked(ctx context.Context, what, table string, fn func(cdb *DB) (spent bool, err error)) error {
	if db.dialect.d1 {
		return errD1Migrate(what)
	}
	if db.inTx {
		return fmt.Errorf("orm: %s needs a database, not a transaction", what)
	}
	var (
		conn  *sql.Conn
		owned bool
		err   error
	)
	switch q := db.q.(type) {
	case *sql.Conn:
		conn = q
	case conner:
		if conn, err = q.Conn(ctx); err != nil {
			return err
		}
		owned = true
		defer conn.Close()
	default:
		return fmt.Errorf("orm: %s needs a *sql.DB or *sql.Conn, not %T", what, db.q)
	}
	cdb := &DB{q: conn, dialect: db.dialect, cfg: db.cfg}
	if db.dialect.kind == kindSQLite {
		spent, err := fn(cdb)
		if owned && spent && !cdb.inMemory(ctx) {
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		}
		return err
	}
	if db.dialect.kind == kindPostgres {
		spent := true
		defer func() {
			if owned && spent {
				_ = conn.Raw(func(any) error { return driver.ErrBadConn })
			}
		}()
		spent, err = fn(cdb)
		return err
	}
	unlock, err := cdb.migrationLock(ctx, table)
	if err != nil {
		if owned {
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		}
		return err
	}
	spent := true
	defer func() {
		if !unlock() || (owned && spent) {
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		}
	}()
	spent, err = fn(cdb)
	return err
}

// MigrationStatus lists every migration in fsys and every one the database
// has recorded, in version order, without changing anything and without the
// lock. A database without the migrations table has applied none.
func MigrationStatus(ctx context.Context, db *DB, fsys fs.FS, opts ...MigrateOption) ([]MigrationState, error) {
	if db.dialect.d1 {
		return nil, errD1Migrate("Migrate")
	}
	cfg, err := migrateOptions(opts)
	if err != nil {
		return nil, err
	}
	files, err := ReadMigrations(fsys)
	if err != nil {
		return nil, err
	}
	var rows []appliedRow
	exists, err := db.tableExists(ctx, cfg.table)
	if err != nil {
		return nil, err
	}
	if exists {
		if rows, err = Select[appliedRow](ctx, db, constSQL(db.appliedQuery(cfg.table))); err != nil {
			return nil, err
		}
	}
	byVersion := make(map[int64]appliedRow, len(rows))
	for _, r := range rows {
		byVersion[r.Version] = r
	}
	var out []MigrationState
	for _, f := range files {
		s := MigrationState{Version: f.Version, Name: f.Name}
		if r, ok := byVersion[f.Version]; ok {
			delete(byVersion, f.Version)
			s.Applied, s.Dirty, s.Changed = true, r.Dirty, r.Checksum != f.checksum
			if s.AppliedAt, err = parseAppliedAt(r.At); err != nil {
				return nil, err
			}
		}
		out = append(out, s)
	}
	for _, r := range byVersion {
		s := MigrationState{Version: r.Version, Name: r.Name, Applied: true, Dirty: r.Dirty, Missing: true}
		if s.AppliedAt, err = parseAppliedAt(r.At); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	slices.SortFunc(out, func(a, b MigrationState) int { return compareInt(a.Version, b.Version) })
	return out, nil
}

func parseAppliedAt(s string) (time.Time, error) {
	t, err := time.Parse("2006-01-02T15:04:05.999999", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("orm: applied_at %q: %w", s, err)
	}
	return t, nil
}

func migrateOptions(opts []MigrateOption) (migrateConfig, error) {
	cfg := migrateConfig{table: defaultMigrationsTable}
	for _, o := range opts {
		o(&cfg)
	}
	parts := strings.Split(cfg.table, ".")
	if len(parts) > 2 {
		return cfg, fmt.Errorf("orm: migrations table %q: at most a schema and a name", cfg.table)
	}
	for _, p := range parts {
		ok := p != "" && len(p) <= 63 && !isDigit(p[0])
		for i := 0; ok && i < len(p); i++ {
			c := p[i]
			ok = c == '_' || isDigit(c) || ('a' <= c && c <= 'z')
		}
		if !ok {
			return cfg, fmt.Errorf("orm: migrations table %q: use lowercase letters, digits and underscores", cfg.table)
		}
	}
	return cfg, nil
}

type pendingMigration struct {
	Migration
	stmts []string
}

func pendingMigrations(d Dialect, files []Migration, rows []appliedRow, cfg migrateConfig) ([]pendingMigration, error) {
	var errs []error
	byVersion := make(map[int64]Migration, len(files))
	for _, f := range files {
		byVersion[f.Version] = f
	}
	applied := make(map[int64]bool, len(rows))
	var latest int64
	for _, r := range rows {
		applied[r.Version] = true
		latest = max(latest, r.Version)
		f, ok := byVersion[r.Version]
		switch {
		case r.Dirty:
			errs = append(errs, fmt.Errorf("orm: migration %d (%s) did not finish and is marked dirty in %s; finish or undo it by hand, then set dirty to false or delete the row", r.Version, r.Name, cfg.table))
		case !ok:
			errs = append(errs, fmt.Errorf("orm: migration %d (%s) was applied but its file is gone", r.Version, r.Name))
		case f.checksum != r.Checksum:
			errs = append(errs, fmt.Errorf("orm: migration %s was changed after it was applied; add a new migration instead", f.File))
		}
	}
	var pending []pendingMigration
	for _, f := range files {
		if applied[f.Version] {
			continue
		}
		if f.Version < latest && !cfg.outOfOrder {
			errs = append(errs, fmt.Errorf("orm: migration %s is older than applied migration %d; renumber it or use orm.AllowOutOfOrder", f.File, latest))
		}
		stmts, err := splitSQL(d, f.SQL)
		if err != nil {
			errs = append(errs, fmt.Errorf("orm: migration %s: %w", f.File, err))
			continue
		}
		if len(stmts) == 0 {
			errs = append(errs, fmt.Errorf("orm: migration %s has no SQL", f.File))
			continue
		}
		if d.kind != kindMySQL && !f.NoTransaction {
			for _, s := range stmts {
				if w := firstWord(d, s); slices.Contains(txControl, w) || d.kind == kindSQLite && w == "END" {
					errs = append(errs, fmt.Errorf("orm: migration %s runs %s; each file already runs in a transaction (or start it with -- orm:no-transaction)", f.File, w))
					break
				}
			}
		}
		pending = append(pending, pendingMigration{Migration: f, stmts: stmts})
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return pending, nil
}

// applyInTx runs m and records it in the transaction db on Postgres.
func (db *DB) applyInTx(ctx context.Context, table string, m pendingMigration) error {
	start := time.Now()
	err := db.keepSettings(ctx, func() error {
		_, err := db.run(ctx, m.SQL, nil)
		return err
	})
	if err == nil {
		_, err = db.Exec(ctx, constSQL("INSERT INTO "+quoteIdent(db.dialect, table)+" (version, name, checksum, dirty, applied_at, duration_ms) VALUES (?, ?, ?, FALSE, now(), ?)"),
			m.Version, m.Name, m.checksum, time.Since(start).Milliseconds())
	}
	if err != nil {
		hint := ""
		if strings.Contains(err.Error(), "inside a transaction block") {
			hint = " (start the file with -- orm:no-transaction)"
		}
		return fmt.Errorf("orm: migration %s failed, nothing of it was applied%s: %w", m.File, hint, err)
	}
	return nil
}

func (db *DB) applyMigration(ctx context.Context, table string, m pendingMigration) error {
	t := quoteIdent(db.dialect, table)
	start := time.Now()
	ms := func() int64 { return time.Since(start).Milliseconds() }
	if _, err := db.Exec(ctx, constSQL("INSERT INTO "+t+" (version, name, checksum, dirty, applied_at, duration_ms) VALUES (?, ?, ?, TRUE, "+db.nowUTC()+", 0)"),
		m.Version, m.Name, m.checksum); err != nil {
		return fmt.Errorf("orm: migration %s: record it: %w", m.File, err)
	}
	for i, s := range m.stmts {
		if _, err := db.run(ctx, s, nil); err != nil {
			return fmt.Errorf("orm: migration %s: statement %d of %d failed; the migration is marked dirty in %s, statements before it were applied: %w",
				m.File, i+1, len(m.stmts), table, err)
		}
	}
	if _, err := db.Exec(context.WithoutCancel(ctx), constSQL("UPDATE "+t+" SET dirty = FALSE, applied_at = "+db.nowUTC()+", duration_ms = ? WHERE version = ?"), ms(), m.Version); err != nil {
		return fmt.Errorf("orm: migration %s ran but is still marked dirty in %s: %w", m.File, table, err)
	}
	return nil
}

func (db *DB) nowUTC() string {
	switch db.dialect.kind {
	case kindPostgres:
		return "now()"
	case kindSQLite:
		return "strftime('%Y-%m-%d %H:%M:%f000', 'now')"
	}
	return "UTC_TIMESTAMP(6)"
}

func (db *DB) appliedQuery(table string) string {
	at := "to_char(applied_at AT TIME ZONE 'UTC', 'YYYY-MM-DD\"T\"HH24:MI:SS.US')"
	switch db.dialect.kind {
	case kindMySQL:
		at = "DATE_FORMAT(applied_at, '%Y-%m-%dT%H:%i:%s.%f')"
	case kindSQLite:
		at = "REPLACE(applied_at, ' ', 'T')"
	}
	return "SELECT version, name, checksum, dirty, " + at + " AS applied_at FROM " + quoteIdent(db.dialect, table) + " ORDER BY version"
}

func (db *DB) createMigrationsTable(ctx context.Context, table string) error {
	ddl := "CREATE TABLE IF NOT EXISTS " + quoteIdent(db.dialect, table) +
		" (version BIGINT PRIMARY KEY, name TEXT NOT NULL, checksum TEXT NOT NULL, dirty BOOLEAN NOT NULL, applied_at TIMESTAMPTZ NOT NULL, duration_ms BIGINT NOT NULL)"
	switch db.dialect.kind {
	case kindSQLite:
		ddl = "CREATE TABLE IF NOT EXISTS " + quoteIdent(db.dialect, table) +
			" (version INTEGER PRIMARY KEY, name TEXT NOT NULL, checksum TEXT NOT NULL, dirty INTEGER NOT NULL, applied_at TEXT NOT NULL, duration_ms INTEGER NOT NULL) STRICT"
	case kindMySQL:
		ddl = "CREATE TABLE IF NOT EXISTS " + quoteIdent(db.dialect, table) +
			" (version BIGINT NOT NULL PRIMARY KEY, name VARCHAR(255) NOT NULL, checksum CHAR(64) NOT NULL, dirty BOOLEAN NOT NULL, applied_at DATETIME(6) NOT NULL, duration_ms BIGINT NOT NULL) CHARACTER SET utf8mb4"
	}
	if _, err := db.run(ctx, ddl, nil); err != nil {
		return fmt.Errorf("orm: create %s: %w", table, err)
	}
	return nil
}

func (db *DB) tableExists(ctx context.Context, table string) (bool, error) {
	if db.dialect.kind == kindPostgres {
		return Get[bool](ctx, db, "SELECT to_regclass(?) IS NOT NULL", table)
	}
	schema, name := splitTable(db.dialect, table)
	if db.dialect.kind == kindSQLite {
		return Get[bool](ctx, db, constSQL("SELECT COUNT(*) > 0 FROM "+quoteIdent(db.dialect, schema)+".sqlite_schema WHERE type = 'table' AND name = ?"), name)
	}
	n, err := Get[int64](ctx, db, "SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA = COALESCE(NULLIF(?, ''), DATABASE()) AND TABLE_NAME = ?", schema, name)
	return n > 0, err
}

// migrationLock takes the lock on db's connection and returns the function
// that releases it, which reports false when the lock may still be held, so
// the connection must not go back to the pool. It is for MySQL and MariaDB.
func (db *DB) migrationLock(ctx context.Context, table string) (func() bool, error) {
	h := fnv.New64a()
	schema := ""
	if i := strings.IndexByte(table, '.'); i >= 0 {
		schema = table[:i]
	} else {
		cur, err := Get[sql.NullString](ctx, db, "SELECT DATABASE()")
		if err != nil {
			return nil, fmt.Errorf("orm: migration lock: %w", err)
		}
		if cur.String == "" {
			return nil, errors.New("orm: migration lock: no database selected; name one in the DSN or in MigrationsTable")
		}
		schema = cur.String
	}
	h.Write([]byte(schema + "." + table))
	name := fmt.Sprintf("goichi_orm_%016x", h.Sum64())
	for {
		got, err := Get[sql.NullInt64](ctx, db, "SELECT GET_LOCK(?, 2)", name)
		if err != nil {
			return nil, fmt.Errorf("orm: migration lock: %w", err)
		}
		if got.Valid && got.Int64 == 1 {
			break
		}
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("orm: migration lock: %w", err)
		}
	}
	return func() bool {
		ok, err := Get[sql.NullInt64](context.WithoutCancel(ctx), db, "SELECT RELEASE_LOCK(?)", name)
		return err == nil && ok.Valid && ok.Int64 == 1
	}, nil
}

// splitSQL splits a migration file into statements at semicolons outside
// strings, quoted names, comments and Postgres dollar quotes. On MySQL a
// DELIMITER line, as the mysql client reads it, changes the terminator for
// stored programs, and on SQLite a CREATE TRIGGER goes on to its END. Statements holding only comments are dropped.
func splitSQL(d Dialect, s string) ([]string, error) {
	pg, my := d.kind == kindPostgres, d.kind == kindMySQL
	var out []string
	delim := ";"
	start, content := 0, false
	inner := 0
	flush := func(end int) {
		if content {
			out = append(out, strings.Trim(s[start:end], asciiSpace))
		}
		content = false
	}
	n := len(s)
	for i := 0; i < n; {
		c := s[i]
		if my && !content && hasWordPrefix(s[i:], "DELIMITER") {
			end := skipLine(s, i, d.kind)
			nd := strings.TrimSpace(s[i+len("DELIMITER") : end])
			if nd == "" || strings.ContainsAny(nd, " \t'\"`") {
				return nil, fmt.Errorf("DELIMITER needs one terminator without spaces or quotes, got %q", nd)
			}
			delim, i, start = nd, end, end
			continue
		}
		if strings.HasPrefix(s[i:], delim) {
			if d.kind == kindSQLite && content && isTrigger(d, s[start:i]) && !endsTrigger(d, s[max(start, inner):i]) {
				i++
				inner = i
				continue
			}
			flush(i)
			i += len(delim)
			start = i
			continue
		}
		switch {
		case c == '\'':
			end, ok := skipString(s, i, d.kind)
			if !ok {
				return nil, errors.New("unterminated string literal")
			}
			i, content = end, true
		case c == '"' || (c == '`' && !pg):
			end, ok := skipQuoted(s, i, c, c == '"' && my)
			if !ok {
				return nil, errors.New("unterminated quoted identifier")
			}
			i, content = end, true
		case c == '-' && i+1 < n && s[i+1] == '-' && (!my || i+2 >= n || s[i+2] <= ' '):
			i = skipLine(s, i, d.kind)
		case c == '#' && my:
			i = skipLine(s, i, d.kind)
		case c == '/' && i+1 < n && s[i+1] == '*':
			if my && i+2 < n && (s[i+2] == '!' || (s[i+2] == 'M' && i+3 < n && s[i+3] == '!')) {
				content = true
			}
			end, ok := skipBlock(s, i, pg)
			if !ok {
				return nil, errors.New("unterminated comment")
			}
			i = end
		case c == '[' && d.kind == kindSQLite:
			end := strings.IndexByte(s[i:], ']')
			if end < 0 {
				return nil, errors.New("unterminated quoted identifier")
			}
			i, content = i+end+1, true
		case c == '$' && pg && (i == 0 || !isIdent(s[i-1])):
			end, ok := skipDollarQuote(s, i)
			if ok {
				i, content = end, true
				continue
			}
			if end < 0 {
				return nil, errors.New("unterminated dollar-quoted string")
			}
			i, content = i+1, true
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v':
			i++
		default:
			i, content = i+1, true
		}
	}
	flush(n)
	return out, nil
}

func hasWordPrefix(s, word string) bool {
	return len(s) > len(word) && strings.EqualFold(s[:len(word)], word) && (s[len(word)] == ' ' || s[len(word)] == '\t')
}

// firstWord returns the first keyword of a statement in upper case, after any
// leading comments.
func firstWord(d Dialect, s string) string {
	word, _ := nextWord(d, s)
	return strings.ToUpper(word)
}

// nextWord returns the word s starts with, after spaces and comments, and what
// follows it.
func nextWord(d Dialect, s string) (word, rest string) {
	pg, my := d.kind == kindPostgres, d.kind == kindMySQL
	i := 0
	for i < len(s) {
		switch c := s[i]; {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v':
			i++
		case c == '-' && i+1 < len(s) && s[i+1] == '-':
			i = skipLine(s, i, d.kind)
		case c == '#' && my:
			i = skipLine(s, i, d.kind)
		case c == '/' && i+1 < len(s) && s[i+1] == '*':
			if j, ok := execComment(s, i, d.kind); ok {
				i = j
				continue
			}
			i, _ = skipBlock(s, i, pg)
		case c == '*' && my && i+1 < len(s) && s[i+1] == '/':
			i += 2
		default:
			j := i
			for j < len(s) && (('a' <= s[j] && s[j] <= 'z') || ('A' <= s[j] && s[j] <= 'Z')) {
				j++
			}
			return s[i:j], s[j:]
		}
	}
	return "", ""
}
