package orm

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestMySQLExecComments(t *testing.T) {
	ctx := context.Background()
	for _, d := range []Dialect{MySQL, MariaDB} {
		q := &captured{}
		tx := New(q, d).With(q)
		for _, s := range []string{"/*!COMMIT*/", "/*!50000 COMMIT */", "/*M!100000 ROLLBACK */", "/*!40101 BEGIN */", "/*!80000 CREATE TABLE x (id INT) */", "/*!*/COMMIT", "/*!50000*/COMMIT", "/*M!*/ ROLLBACK", "/*!*//*!*/BEGIN"} {
			if _, err := tx.Exec(ctx, Unsafe(s)); err == nil || q.query != "" {
				t.Errorf("%s: %q in a transaction sent: %v", d, s, err)
			}
		}
		db := New(&beginCapture{}, d)
		for _, s := range []string{"SELECT * FROM visit /*!FOR UPDATE*/", "SELECT * FROM visit /*!50000 LOCK IN SHARE MODE */", "SELECT * FROM visit /*!*/FOR UPDATE"} {
			if _, err := db.Rows(ctx, Unsafe(s)); !errors.Is(err, errLockNoTx) {
				t.Errorf("%s: %q outside a transaction: %v", d, s, err)
			}
		}
		for _, s := range []string{"SELECT /*+ MAX_EXECUTION_TIME(1000) */ id FROM visit", "SELECT id FROM visit /* COMMIT; FOR UPDATE */", "SELECT '/*!COMMIT*/'"} {
			q := &captured{}
			if _, err := New(q, d).Rows(ctx, Unsafe(s)); q.query == "" {
				t.Errorf("%s: %q refused: %v", d, s, err)
			}
		}
		q = &captured{}
		_, _ = New(q, d).Rows(ctx, "SELECT id /*!50000 + ? */ FROM visit WHERE id = ?", 1, 2)
		if len(q.args) != 2 {
			t.Errorf("%s: a ? the server runs was not counted: %s %v", d, q.query, q.args)
		}
	}
	for _, s := range []string{"/*!*/DELETE FROM visit", "/*!*/ INSERT INTO visit VALUES (1)"} {
		if _, err := New(&captured{}, MySQL, ReadOnly()).Exec(ctx, Unsafe(s)); !errors.Is(err, ErrReadOnly) || !strings.Contains(err.Error(), strings.Fields(strings.TrimPrefix(s, "/*!*/"))[0]) {
			t.Errorf("%q on a read-only DB: %v", s, err)
		}
	}
	q := &captured{}
	_, _ = New(q, Postgres).Rows(ctx, "SELECT id /*! ? */ FROM visit WHERE id = ?", 2)
	if len(q.args) != 1 || !strings.Contains(q.query, "/*! ? */") {
		t.Errorf("Postgres reads /*! as a comment: %s %v", q.query, q.args)
	}
}
