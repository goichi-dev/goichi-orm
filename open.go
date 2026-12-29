package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	errNotOpened = errors.New("orm: Close is only for the DB that Open returned; close the *sql.DB given to New yourself, and leave a transaction to Tx")

	// dsnKeys end the value before them in a connection string. A name that is missing
	// here counts as a part of the password, so an error says less, never more.
	dsnKeys = []string{
		"host", "hostaddr", "port", "dbname", "database", "user", "password", "passfile", "service", "servicefile",
		"sslmode", "sslcert", "sslkey", "sslrootcert", "sslpassword", "sslsni", "sslnegotiation", "connect_timeout", "application_name",
		"fallback_application_name", "options", "target_session_attrs", "channel_binding", "search_path", "timezone", "statement_timeout",
		"client_encoding", "datestyle", "default_query_exec_mode", "mode", "cache", "vfs", "immutable", "_pragma", "_txlock", "_time_format", "_loc",
	}
)

// PoolConfig holds the settings of the connection pool. A field left at zero keeps
// what database/sql does without it, and a negative one is an error.
type PoolConfig struct {
	// MaxOpen is the most connections open at a time; without it there is no limit.
	MaxOpen int
	// MaxIdle is how many stay open for the next query; without it 2.
	MaxIdle int
	// MaxIdleTime closes a connection unused for this long; without it never.
	MaxIdleTime time.Duration
	// MaxLifetime closes a connection of this age; without it never.
	MaxLifetime time.Duration
}

// Pool sets the connection pool of a DB made by Open. New panics when it is given,
// as the pool there is yours: set it on the *sql.DB.
func Pool(p PoolConfig) Option {
	return func(c *config) { c.pool = &p }
}

func (p PoolConfig) check() error {
	switch {
	case p.MaxOpen < 0 || p.MaxIdle < 0 || p.MaxIdleTime < 0 || p.MaxLifetime < 0:
		return errors.New("orm: a setting of Pool is negative; leave it at zero for the default")
	case p.MaxOpen > 0 && p.MaxIdle > p.MaxOpen:
		return fmt.Errorf("orm: Pool cannot keep %d connections idle with at most %d open", p.MaxIdle, p.MaxOpen)
	}
	return nil
}

func (p PoolConfig) set(sqlDB *sql.DB) {
	if p.MaxOpen > 0 {
		sqlDB.SetMaxOpenConns(p.MaxOpen)
	}
	if p.MaxIdle > 0 {
		sqlDB.SetMaxIdleConns(p.MaxIdle)
	}
	if p.MaxIdleTime > 0 {
		sqlDB.SetConnMaxIdleTime(p.MaxIdleTime)
	}
	if p.MaxLifetime > 0 {
		sqlDB.SetConnMaxLifetime(p.MaxLifetime)
	}
}

// Open connects to a database and returns a DB over a pool of its own, for Close to
// close. driver is the name the driver registers with database/sql, such as "pgx",
// "postgres", "mysql" or "sqlite", and the program imports that driver itself. Open
// asks the server once, so a wrong address or password is an error here and not at
// the first query; ctx limits only that, and nothing is left open after an error.
//
// The error does not hold the password: when the driver's own text quotes a part of
// it, as some do for a connection string they cannot read, that text is left out.
//
// The *sql.DB is db.Querier().(*sql.DB), for its Stats or for sqlx.
func Open(ctx context.Context, driver, dsn string, d Dialect, opts ...Option) (*DB, error) {
	if d.kind == 0 {
		return nil, errors.New("orm: Open needs orm.Postgres, orm.MySQL, orm.MariaDB, orm.SQLite or orm.D1")
	}
	cfg, err := configOf(d, opts)
	if err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, openErr(d, dsn, err)
	}
	if cfg.pool != nil {
		cfg.pool.set(sqlDB)
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, openErr(d, dsn, err)
	}
	cfg.opened = sqlDB
	return newRoot(sqlDB, d, cfg), nil
}

// Close closes the pool of a DB made by Open, after the queries that are running.
// On any other DB it closes nothing and is an error: the *sql.DB given to New or
// With is yours, and a transaction ends with Tx.
func (db *DB) Close() error {
	if db.cfg.opened == nil || db.q != Querier(db.cfg.opened) {
		return errNotOpened
	}
	return db.cfg.opened.Close()
}

func openErr(d Dialect, dsn string, err error) error {
	if !fromServer(err) && quotesPassword(d, dsn, err.Error()) {
		hint := "check how it is written"
		switch d.kind {
		case kindPostgres:
			hint = "in a URL the password needs percent-encoding, %2F for / and %40 for @, and in the key=value form quotes around a space"
		case kindMySQL:
			hint = "it is written user:password@tcp(host:3306)/database"
		}
		hidden := errors.New("orm: Open cannot use the connection string, and the driver's error is left out because it quotes the password: " + hint)
		for _, known := range []error{context.Canceled, context.DeadlineExceeded} {
			if errors.Is(err, known) {
				return fmt.Errorf("%w: %w", hidden, known)
			}
		}
		return hidden
	}
	return fmt.Errorf("orm: Open: %w", dbErr(err))
}

// quotesPassword reports whether text holds a part of the password in dsn. A
// connection string that a driver cannot read has no certain password, so every
// place where one can be is looked at, as far as it can reach.
func quotesPassword(d Dialect, dsn, text string) bool {
	for _, s := range secretsOf(d, dsn) {
		value := dsn[s.start:s.end]
		if first := firstPart(value); first != "" && strings.Contains(text, dsn[s.name:s.start]+first) {
			return true
		}
		outside := dsn[:s.start] + "\x00" + dsn[s.end:]
		parts := strings.FieldsFunc(value, cutsSecret)
		plain, err := url.PathUnescape(value)
		if err == nil && plain != value {
			parts = append(parts, strings.FieldsFunc(plain, cutsSecret)...)
		}
		for _, part := range parts {
			if len(part) >= 3 && strings.Contains(text, part) && !strings.Contains(outside, part) {
				return true
			}
		}
		if hasPiece(text, value, outside) || hasPiece(text, plain, outside) {
			return true
		}
	}
	return false
}

// hasPiece finds four characters of value in text that nothing else in the connection string
// explains, for a password with so many signs in it that no part is a word.
func hasPiece(text, value, outside string) bool {
	const n = 4
	for i := 0; i+n <= len(value); i++ {
		if piece := value[i : i+n]; strings.Contains(text, piece) && !strings.Contains(outside, piece) {
			return true
		}
	}
	return false
}

// secret is a place in a connection string: name to start is what comes before the
// password, such as "user:" or "password=".
type secret struct{ name, start, end int }

func secretsOf(d Dialect, dsn string) []secret {
	var found []secret
	lite := d.kind == kindSQLite
	base := 0
	if i := strings.Index(dsn, "://"); i >= 0 {
		base = i + 3
	}
	if !lite {
		if s, ok := userSecret(dsn, base, d.kind == kindPostgres && base == 0); ok {
			found = append(found, s)
		}
	}
	sep := byte('&')
	if d.kind == kindPostgres && base == 0 {
		sep = ' '
	}
	for i := 0; i < len(dsn); i++ {
		if dsn[i] != '=' && (dsn[i] != '(' || !lite) {
			continue
		}
		stop := len(strings.TrimRight(dsn[:i], " \t\r\n"))
		name := stop
		for name > 0 && isIdentStart(dsn[name-1]) {
			name--
		}
		if !secretName(dsn[name:stop]) {
			continue
		}
		start := i + 1
		for start < len(dsn) && (dsn[start] == ' ' || dsn[start] == '\'') {
			start++
		}
		found = append(found, secret{name, start, valueEnd(dsn, start, sep)})
	}
	return found
}

// userSecret is the password of user:password@host, or what may be one when the @
// is missing.
func userSecret(dsn string, base int, words bool) (secret, bool) {
	colon := strings.IndexByte(dsn[base:], ':')
	if colon < 0 {
		return secret{}, false
	}
	start := base + colon + 1
	before, rest := dsn[base:start], dsn[start:]
	if words && strings.Contains(before, "=") {
		return secret{}, false
	}
	if at := strings.LastIndexByte(rest, '@'); at >= 0 {
		return secret{base, start, start + at}, true
	}
	if strings.ContainsAny(before, "@([") {
		return secret{}, false
	}
	end := strings.IndexAny(rest, "/?")
	if end < 0 {
		end = len(rest)
	}
	port, _, _ := strings.Cut(rest[:end], ",")
	if strings.Trim(port, "0123456789") == "" {
		return secret{}, false
	}
	return secret{base, start, start + end}, true
}

func secretName(name string) bool {
	name = strings.ToLower(name)
	if strings.HasSuffix(name, "file") {
		return false
	}
	for _, word := range []string{"pass", "pwd", "secret", "token"} {
		if strings.Contains(name, word) {
			return true
		}
	}
	return name == "key" || name == "_key" || name == "hexkey"
}

// valueEnd is where the value at start ends: at the next sep that one of dsnKeys
// and = follow, so that a password with a bare sep in it is seen whole.
func valueEnd(dsn string, start int, sep byte) int {
	for i := start; i < len(dsn); i++ {
		if dsn[i] != sep {
			continue
		}
		next := strings.TrimLeft(dsn[i+1:], " ")
		n := 0
		for n < len(next) && isIdentStart(next[n]) {
			n++
		}
		if slices.Contains(dsnKeys, strings.ToLower(next[:n])) && strings.HasPrefix(strings.TrimLeft(next[n:], " "), "=") {
			return i
		}
	}
	return len(dsn)
}

func firstPart(value string) string {
	if i := strings.IndexFunc(value, cutsSecret); i >= 0 {
		return value[:i]
	}
	return value
}

// cutsSecret reports whether a driver may cut or escape a password at r.
func cutsSecret(r rune) bool {
	return r == utf8.RuneError || !unicode.IsPrint(r) || strings.ContainsRune(" /?#@:%&=+\"'`()[]{}<>|^\\,;", r)
}
