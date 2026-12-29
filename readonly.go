package orm

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
)

// maxKnownRead keeps a statement with a long list, which rarely comes again, from filling memory.
const maxKnownRead = 2 << 10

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
	if len(q) <= maxKnownRead && knownReadCount.Load() < maxCachedQueries {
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
	// end is where a number or a dollar quote ended: what follows is a new word without a space.
	end := -1
	starts := func(i int) bool { return i == 0 || i == end || !isIdent(q[i-1]) }
	for i := 0; i < n; {
		c := q[i]
		switch {
		case c == '\'':
			after, ok := skipString(q, i, d.kind)
			if !ok {
				return errors.New("orm: unterminated string literal")
			}
			i = after
		case c == '"' || (c == '`' && !pg):
			after, ok := skipQuoted(q, i, c, c == '"' && my)
			if !ok {
				return errors.New("orm: unterminated quoted identifier")
			}
			i = after
		case c == '-' && i+1 < n && q[i+1] == '-' && (!my || i+2 >= n || q[i+2] <= ' '):
			i = skipLine(q, i, d.kind)
		case c == '#' && my:
			i = skipLine(q, i, d.kind)
		case c == '/' && i+1 < n && q[i+1] == '*':
			if my && (strings.HasPrefix(q[i:], "/*!") || strings.HasPrefix(q[i:], "/*M!")) {
				return fmt.Errorf("%w: a /*! comment, which %s runs", ErrReadOnly, d)
			}
			after, ok := skipBlock(q, i, pg)
			if !ok {
				return errors.New("orm: unterminated comment")
			}
			i = after
		case c == '$' && pg && starts(i):
			if after, ok := skipDollarQuote(q, i); ok {
				if i == end {
					// Versions of Postgres differ in whether a quote starts here, and what is in it could be another statement.
					return fmt.Errorf("%w: a dollar quote without a space before it", ErrReadOnly)
				}
				i, end = after, after
				continue
			}
			i++
			end = i
		case '0' <= c && c <= '9' && starts(i):
			i = skipNumber(q, i)
			end = i
		case c == '[' && d.kind == kindSQLite:
			size := strings.IndexByte(q[i:], ']')
			if size < 0 {
				return errors.New("orm: unterminated quoted identifier")
			}
			i += size + 1
		case c == ';':
			if strings.Trim(q[i:], asciiSpace+";") != "" {
				return errReadMany
			}
			return nil
		case isIdentStart(c) && starts(i) && (i == 0 || i == end || q[i-1] != '.'):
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

// skipNumber returns where the number at i ends: 12, 1.5, 1. or 1e-5.
func skipNumber(q string, i int) int {
	digits := func(i int) int {
		for i < len(q) && '0' <= q[i] && q[i] <= '9' {
			i++
		}
		return i
	}
	i = digits(i)
	if i < len(q) && q[i] == '.' {
		i = digits(i + 1)
	}
	if i < len(q) && (q[i] == 'e' || q[i] == 'E') {
		j := i + 1
		if j < len(q) && (q[j] == '+' || q[j] == '-') {
			j++
		}
		if k := digits(j); k > j {
			i = k
		}
	}
	return i
}
