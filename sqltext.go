package orm

import (
	"fmt"
	"slices"
	"strings"
)

// mysqlCommits are the statements that commit the transaction they are in on
// MySQL and MariaDB.
var mysqlCommits = []string{
	"CREATE", "ALTER", "DROP", "TRUNCATE", "RENAME", "GRANT", "REVOKE", "LOCK", "UNLOCK", "ANALYZE", "OPTIMIZE",
	"REPAIR", "CHECK", "FLUSH", "INSTALL", "UNINSTALL",
}

// constSQL is the type of every parameter that takes SQL text. Other packages
// cannot name it, so they can only pass a constant, or Unsafe.
type constSQL string

// Unsafe lets text that is not a constant be used as SQL: a query read from a
// file, made by a query builder or put together in a loop. Everywhere SQL text
// is taken, a constant works without it and anything else does not compile,
// so every place where an injection could be is found by searching for
// orm.Unsafe. Text that came from a request must never be in it; pass that as
// a value, or use Filter and Sort.
func Unsafe(query string) constSQL { return constSQL(query) }

// checkStatement refuses what ends or starts a transaction behind Tx's back.
func (db *DB) checkStatement(query string) error {
	if db.dialect.kind == kindSQLite && isTrigger(db.dialect, query) {
		return nil
	}
	if i := strings.IndexByte(query, ';'); i >= 0 && strings.Trim(query[i:], asciiSpace+";") != "" {
		if stmts, err := splitSQL(db.dialect, query); err == nil {
			for _, s := range stmts {
				if err := db.checkOne(s); err != nil {
					return err
				}
			}
			return nil
		}
	}
	return db.checkOne(query)
}

func (db *DB) checkOne(stmt string) error {
	word, rest := nextWord(db.dialect, stmt)
	mysql := db.dialect.kind == kindMySQL
	switch {
	case strings.EqualFold(word, "BEGIN"):
		if next, _ := nextWord(db.dialect, rest); db.dialect.maria && strings.EqualFold(next, "NOT") {
			return nil
		}
	case strings.EqualFold(word, "START"):
		if next, _ := nextWord(db.dialect, rest); !strings.EqualFold(next, "TRANSACTION") {
			return nil
		}
	case strings.EqualFold(word, "COMMIT"), strings.EqualFold(word, "ROLLBACK"):
		next, after := nextWord(db.dialect, rest)
		if strings.EqualFold(next, "WORK") || strings.EqualFold(next, "TRANSACTION") {
			next, _ = nextWord(db.dialect, after)
		}
		if strings.EqualFold(next, "TO") || strings.EqualFold(next, "PREPARED") {
			return nil
		}
	case !mysql && (strings.EqualFold(word, "END") || strings.EqualFold(word, "ABORT")):
	case mysql && db.inTx && slices.ContainsFunc(mysqlCommits, func(w string) bool { return strings.EqualFold(w, word) }):
		next, after := nextWord(db.dialect, rest)
		if strings.EqualFold(next, "OR") {
			_, after = nextWord(db.dialect, after)
			next, _ = nextWord(db.dialect, after)
		}
		if strings.EqualFold(next, "TEMPORARY") || strings.EqualFold(word, "ANALYZE") && !strings.EqualFold(next, "TABLE") {
			return nil
		}
		return fmt.Errorf("orm: %s commits the transaction it is in on %s, so what came before it could not be rolled back; run it outside Tx", strings.ToUpper(word), db.dialect)
	default:
		return nil
	}
	return fmt.Errorf("orm: %s as a statement would reach whichever connection is free, or end a transaction that Tx runs; use Tx", strings.ToUpper(word))
}

// isTrigger reports CREATE TRIGGER, whose body holds semicolons and ends with
// END.
func isTrigger(d Dialect, stmt string) bool {
	word, rest := nextWord(d, stmt)
	if !strings.EqualFold(word, "CREATE") {
		return false
	}
	word, rest = nextWord(d, rest)
	if strings.EqualFold(word, "TEMP") || strings.EqualFold(word, "TEMPORARY") {
		word, _ = nextWord(d, rest)
	}
	return strings.EqualFold(word, "TRIGGER")
}
