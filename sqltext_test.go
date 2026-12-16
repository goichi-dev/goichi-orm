package orm

import (
	"context"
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

func BenchmarkCheckStatement(b *testing.B) {
	db := New(&failing{}, MySQL)
	b.ReportAllocs()
	for b.Loop() {
		_ = db.checkStatement("UPDATE patients SET name = ?, hosp = ? WHERE id = ?")
	}
}
