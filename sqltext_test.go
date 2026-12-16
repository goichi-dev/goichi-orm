package orm

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

func TestStatementsThatEndATransaction(t *testing.T) {
	const (
		never = iota
		inTx
		always
	)
	for _, tt := range []struct {
		d    Dialect
		q    constSQL
		when int
	}{
		{MySQL, "BEGIN", always},
		{Postgres, " begin;", always},
		{Postgres, "BEGIN ISOLATION LEVEL SERIALIZABLE", always},
		{MariaDB, "BEGIN NOT ATOMIC SELECT 1; END", never},
		{MySQL, "START TRANSACTION", always},
		{MySQL, "START REPLICA", never},
		{MySQL, "/* a */ -- b\n commit", always},
		{Postgres, "COMMIT PREPARED 'x'", never},
		{MySQL, "ROLLBACK", always},
		{MySQL, "ROLLBACK WORK", always},
		{MySQL, "ROLLBACK TO SAVEPOINT a", never},
		{Postgres, "ROLLBACK TRANSACTION TO SAVEPOINT a", never},
		{Postgres, "END", always},
		{Postgres, "ABORT", always},
		{Postgres, "UPDATE a SET b = 1; COMMIT", always},
		{Postgres, "UPDATE a SET b = 'x; COMMIT'", never},
		{Postgres, "INSERT INTO begin VALUES (1)", never},
		{Postgres, "CREATE TABLE a (b INT)", never},
		{Postgres, "TRUNCATE a", never},
		{MySQL, "CREATE TABLE a (b INT)", inTx},
		{MariaDB, "create or replace table a (b INT)", inTx},
		{MySQL, "CREATE TEMPORARY TABLE a (b INT)", never},
		{MariaDB, "CREATE OR REPLACE TEMPORARY TABLE a (b INT)", never},
		{MySQL, "DROP TEMPORARY TABLE a", never},
		{MySQL, "DROP TABLE a", inTx},
		{MySQL, "# note\nTRUNCATE a", inTx},
		{MySQL, "LOCK TABLES a WRITE", inTx},
		{MariaDB, "ANALYZE SELECT 1", never},
		{MySQL, "ANALYZE TABLE a", inTx},
		{MySQL, "INSERT INTO a VALUES (1); DROP TABLE a", inTx},
		{MySQL, "SET @a = 1", never},
		{MySQL, "DELETE FROM a", never},
		{MySQL, "", never},
	} {
		for _, tx := range []bool{false, true} {
			q := &failing{}
			db := New(q, tt.d)
			db.inTx = tx
			_, err := db.Exec(context.Background(), tt.q)
			if want := tt.when == always || tt.when == inTx && tx; (err != nil) != want || (len(q.sent) == 0) != want {
				t.Errorf("%s in transaction %v: %q: %v, sent %q", tt.d, tx, tt.q, err, q.sent)
			}
		}
	}
}

func TestLocksNeedATransaction(t *testing.T) {
	for _, tt := range []struct {
		d     Dialect
		q     string
		args  []any
		locks bool
	}{
		{Postgres, "SELECT * FROM a WHERE b = ? FOR UPDATE", []any{1}, true},
		{Postgres, "SELECT * FROM a FOR UPDATE SKIP LOCKED", nil, true},
		{Postgres, "select * from a\n for\tno key -- x\n update", nil, true},
		{Postgres, "SELECT * FROM a WHERE b = $1 FOR KEY SHARE OF a", []any{1}, true},
		{MySQL, "SELECT * FROM a WHERE b = @b FOR SHARE", []any{sql.Named("b", 1)}, true},
		{MariaDB, "SELECT * FROM a LOCK IN SHARE MODE", nil, true},
		{MySQL, "SELECT * FROM (SELECT * FROM a FOR UPDATE) x", nil, true},
		{Postgres, "UPDATE a SET b = 1 WHERE id = (SELECT id FROM a WHERE b = ? LIMIT 1 FOR UPDATE SKIP LOCKED) RETURNING id", []any{1}, false},
		{Postgres, "WITH x AS (SELECT id FROM a FOR UPDATE) DELETE FROM a USING x WHERE a.id = x.id", nil, false},
		{Postgres, "SELECT substring(a FOR 3) FROM a WHERE b = ?", []any{1}, false},
		{Postgres, "SELECT 'for update', b FROM a", nil, false},
		{MySQL, "SELECT `for update` FROM a WHERE b = ?", []any{1}, false},
		{Postgres, "SELECT * FROM a -- for update", nil, false},
		{Postgres, "SELECT * FROM a ORDER BY for_update", nil, false},
		{Postgres, "SELECT x.for update FROM a x", nil, false},
		{Postgres, "SELECT * FROM a FOR updated", nil, false},
		{Postgres, "SELECT * FROM a FOR update_1", nil, false},
	} {
		for _, inTx := range []bool{false, true} {
			_, _, err := bindIn(tt.d, tt.q, tt.args, inTx)
			if errors.Is(err, errLockNoTx) != (tt.locks && !inTx) || err != nil && !errors.Is(err, errLockNoTx) {
				t.Errorf("%s in transaction %v: %q: %v", tt.d, inTx, tt.q, err)
			}
		}
	}
}

func BenchmarkCheckStatement(b *testing.B) {
	db := New(&failing{}, MySQL)
	b.ReportAllocs()
	for b.Loop() {
		_ = db.checkStatement("UPDATE patients SET name = ?, hosp = ? WHERE id = ?")
	}
}
