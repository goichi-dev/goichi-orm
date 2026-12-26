package orm

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
)

var (
	// ErrReadOnly is a statement refused by a DB made with ReadOnly.
	ErrReadOnly = errors.New("orm: the DB is read-only")

	readStarts  = []string{"SELECT", "WITH", "SHOW", "EXPLAIN", "VALUES", "TABLE", "DESCRIBE", "DESC", "SAVEPOINT", "RELEASE"}
	writeWords  = []string{"INSERT", "UPDATE", "DELETE", "MERGE", "INTO", "ANALYZE", "ANALYSE"}
	errReadMany = fmt.Errorf("%w: more than one statement", ErrReadOnly)

	knownReads     sync.Map
	knownReadCount atomic.Int64
)

// ReadOnly makes a DB that only reads, as a reporting service wants: every
// write of this package, Migrate and AutoMigrate, and any statement that does
// not start with SELECT, WITH, SHOW, EXPLAIN, VALUES, TABLE or DESCRIBE is
// ErrReadOnly before it is sent. So is one that holds INSERT, UPDATE, DELETE,
// MERGE or INTO outside strings and quoted names (a data-modifying WITH,
// SELECT INTO), EXPLAIN ANALYZE, which runs the statement, a SELECT that locks
// rows, more than one statement, and on MySQL and MariaDB a /*! comment, whose
// text they run. Tx begins read-only transactions; the savepoint statements it
// sends pass.
//
// It reads the SQL text, so a function that writes, called from a SELECT, is
// not seen, and it reads strings as the server does by default (backslash
// escapes on MySQL, none on Postgres): give the service a database user that
// can only read as well.
func ReadOnly() Option {
	return func(c *config) { c.readOnly = true }
}

// writable is db without ReadOnly, for an EXPLAIN of an INSERT, which runs nothing.
func (db *DB) writable() *DB {
	if !db.cfg.readOnly {
		return db
	}
	cfg, own := *db.cfg, *db
	cfg.readOnly = false
	own.cfg = &cfg
	return &own
}

func (db *DB) readOnlyErr(q string) error {
	if !db.cfg.readOnly {
		return nil
	}
	key := parseKey{dialect: db.dialect.kind, query: q}
	if _, ok := knownReads.Load(key); ok {
		return nil
	}
	if err := readsOnly(db.dialect, q); err != nil {
		return err
	}
	if len(q) <= maxCachedLen && knownReadCount.Load() < maxCachedQueries {
		if _, loaded := knownReads.LoadOrStore(key, struct{}{}); !loaded {
			knownReadCount.Add(1)
		}
	}
	return nil
}

func readsOnly(d Dialect, q string) error {
	word, rest := nextWord(d, q)
	first := strings.ToUpper(word)
	if first == "ROLLBACK" {
		if next, _ := nextWord(d, rest); strings.EqualFold(next, "TO") {
			first = "SAVEPOINT"
		}
	}
	if !slices.Contains(readStarts, first) {
		return fmt.Errorf("%w: %s", ErrReadOnly, first)
	}
	pg, my := d.kind == kindPostgres, d.kind == kindMySQL
	n := len(q)
	for i := 0; i < n; {
		c := q[i]
		switch {
		case c == '\'':
			end, ok := skipString(q, i, d.kind)
			if !ok {
				return errors.New("orm: unterminated string literal")
			}
			i = end
		case c == '"' || (c == '`' && !pg):
			end, ok := skipQuoted(q, i, c, c == '"' && my)
			if !ok {
				return errors.New("orm: unterminated quoted identifier")
			}
			i = end
		case c == '-' && i+1 < n && q[i+1] == '-' && (!my || i+2 >= n || q[i+2] <= ' '):
			i = skipLine(q, i, d.kind)
		case c == '#' && my:
			i = skipLine(q, i, d.kind)
		case c == '/' && i+1 < n && q[i+1] == '*':
			if my && (strings.HasPrefix(q[i:], "/*!") || strings.HasPrefix(q[i:], "/*M!")) {
				return fmt.Errorf("%w: a /*! comment, which %s runs", ErrReadOnly, d)
			}
			end, ok := skipBlock(q, i, pg)
			if !ok {
				return errors.New("orm: unterminated comment")
			}
			i = end
		case c == '$' && pg && (i == 0 || !isIdent(q[i-1])):
			if end, ok := skipDollarQuote(q, i); ok {
				i = end
				continue
			}
			i++
		case c == '[' && d.kind == kindSQLite:
			end := strings.IndexByte(q[i:], ']')
			if end < 0 {
				return errors.New("orm: unterminated quoted identifier")
			}
			i += end + 1
		case c == ';':
			if strings.Trim(q[i:], asciiSpace+";") != "" {
				return errReadMany
			}
			return nil
		case isIdentStart(c) && (i == 0 || !isIdent(q[i-1]) && q[i-1] != '.'):
			j := i
			for j < n && isIdent(q[j]) && q[j] != '$' {
				j++
			}
			w := strings.ToUpper(q[i:j])
			if slices.Contains(writeWords, w) {
				return fmt.Errorf("%w: %s in the statement", ErrReadOnly, w)
			}
			if (w == "FOR" || w == "LOCK") && isLock(d, q[i:]) {
				return fmt.Errorf("%w: a SELECT that locks rows", ErrReadOnly)
			}
			i = j
		default:
			i++
		}
	}
	return nil
}
