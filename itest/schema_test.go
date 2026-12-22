package itest

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type chkGood struct {
	ID        int64
	Hospcode  string `db:"hospcode,unique=chk_visit"`
	VN        string `db:"vn,unique=chk_visit"`
	Email     string
	Note      *string
	Score     int32
	CreatedAt time.Time
}

func (chkGood) TableName() string { return "orm_chk_good" }

type chkGoodLower struct{ chkGood }

func (chkGoodLower) Indexes() []orm.Index {
	return []orm.Index{orm.UniqueIndex("orm_chk_good_email_idx", orm.Lower("email"))}
}

type chkBad struct {
	ID      int64
	Code    string `db:"code,unique"`
	Amount  int
	Memo    string
	Missing string
	Small   int16
}

func (chkBad) TableName() string { return "orm_chk_bad" }

type chkWrongPK struct {
	Code        string `db:"code,pk"`
	ID          int64  `db:"id"`
	Amount      string
	Memo        *string
	RequiredCol int
	Small       int32
	ExtraUnique *string
}

func (chkWrongPK) TableName() string { return "orm_chk_bad" }

type chkMissing struct{ ID int64 }

func (chkMissing) TableName() string { return "orm_chk_missing" }

type chkTicket struct {
	ID     int64
	Code   string
	Active bool
}

func (chkTicket) TableName() string { return "orm_chk_tickets" }

type chkTicketOK struct{ chkTicket }

func (chkTicketOK) Indexes() []orm.Index {
	return []orm.Index{orm.UniqueIndex("t", orm.Col("code")).Where("active")}
}

type chkTicketBad struct{ chkTicket }

func (chkTicketBad) Indexes() []orm.Index {
	return []orm.Index{orm.UniqueIndex("t", orm.Col("code")).Where("NOT active")}
}

func problems(err error) []string {
	if err == nil {
		return nil
	}
	var out []string
	for _, e := range err.(interface{ Unwrap() []error }).Unwrap() {
		out = append(out, e.Error())
	}
	return out
}

func TestCheck(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		id, text, ts, table := "BIGSERIAL PRIMARY KEY", "TEXT", "TIMESTAMP(6)", ""
		if isMySQL(d) {
			id, text, table = "BIGINT AUTO_INCREMENT PRIMARY KEY", "VARCHAR(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin", " CHARACTER SET utf8mb4 COLLATE utf8mb4_bin"
		}
		tables := []string{"orm_chk_good", "orm_chk_bad", "orm_chk_tickets"}
		for _, table := range tables {
			mustExec(t, db, "DROP TABLE IF EXISTS "+table)
		}
		t.Cleanup(func() {
			for _, table := range tables {
				_, _ = db.Exec(context.Background(), orm.Unsafe("DROP TABLE IF EXISTS "+table))
			}
		})
		mustExec(t, db, fmt.Sprintf("CREATE TABLE orm_chk_good (id %s, hospcode VARCHAR(5) NOT NULL, vn VARCHAR(20) NOT NULL, email %s NOT NULL, note %s NULL, score INT NOT NULL, created_at %s NOT NULL)%s", id, text, text, ts, table))
		mustExec(t, db, "CREATE UNIQUE INDEX chk_visit ON orm_chk_good (vn, hospcode)")
		mustExec(t, db, fmt.Sprintf("CREATE TABLE orm_chk_bad (id BIGINT NOT NULL PRIMARY KEY, code %s NOT NULL, amount %s NOT NULL, memo %s NULL, required_col INT NOT NULL, small INT NOT NULL, extra_unique VARCHAR(10) NULL UNIQUE)%s", text, text, text, table))

		if err := orm.Check(ctx, db, chkGood{}, &chkGood{}); err != nil {
			t.Fatalf("a struct that matches its table:\n%v", err)
		}

		if d != orm.MariaDB {
			index := "CREATE UNIQUE INDEX orm_chk_good_email_idx ON orm_chk_good ((lower(email)))"
			mustExec(t, db, index)
			if err := orm.Check(ctx, db, chkGoodLower{}); err != nil {
				t.Fatalf("a LOWER(email) index:\n%v", err)
			}
		}
		if isMySQL(d) {
			got := problems(orm.Check(ctx, db, chkGood{}))
			want := "is not declared in the struct"
			if d == orm.MariaDB {
				want = ""
			}
			if want != "" && (len(got) != 1 || !strings.Contains(got[0], "orm_chk_good_email_idx (lower(`email`)) "+want)) {
				t.Fatalf("an undeclared unique index on %s: %q", d, got)
			}
		}

		got := problems(orm.Check(ctx, db, chkBad{}))
		want := []string{
			"column id has no default",
			"no unique index matches orm_chk_bad_code_idx (code)",
			"column amount is ",
			"column memo can be NULL, which field Memo (string) cannot read",
			"column missing does not exist",
			"column small is ",
			"column required_col is NOT NULL without a default",
		}
		if isMySQL(d) {
			want = append(want, "unique index extra_unique (extra_unique) is not declared")
		}
		for _, w := range want {
			if !containsOne(got, w) {
				t.Errorf("missing problem %q", w)
			}
		}
		if len(got) != len(want) {
			t.Errorf("%d problems, want %d:\n%s", len(got), len(want), strings.Join(got, "\n"))
		}
		for _, w := range []string{"which int cannot read", "wider than int16"} {
			if !containsOne(got, w) {
				t.Errorf("missing %q in\n%s", w, strings.Join(got, "\n"))
			}
		}

		got = problems(orm.Check(ctx, db, chkWrongPK{}))
		wantPK := "primary key is (id), the struct says (code)"
		if len(got) != 1+map[bool]int{true: 1}[isMySQL(d)] || !containsOne(got, wantPK) {
			t.Errorf("wrong primary key: %q", got)
		}

		var matching any = chkGoodLower{}
		if d == orm.MariaDB {
			matching = chkGood{}
		}
		err := orm.Check(ctx, db, chkMissing{}, matching)
		if got := problems(err); len(got) != 1 || !strings.Contains(got[0], "orm_chk_missing (itest.chkMissing): table does not exist") {
			t.Errorf("missing table: %q", got)
		}
		if err := orm.Check(ctx, db, nil); err == nil {
			t.Error("Check accepted a nil model")
		}

		if d == orm.Postgres {
			mustExec(t, db, "CREATE TABLE orm_chk_tickets (id BIGSERIAL PRIMARY KEY, code TEXT NOT NULL, active BOOLEAN NOT NULL)")
			mustExec(t, db, "CREATE UNIQUE INDEX orm_chk_tickets_code_idx ON orm_chk_tickets (code) WHERE active")
			if err := orm.Check(ctx, db, chkTicketOK{}); err != nil {
				t.Fatalf("a partial index that matches: %v", err)
			}
			got := problems(orm.Check(ctx, db, chkTicketBad{}))
			if len(got) != 1 || !strings.Contains(got[0], "CREATE UNIQUE INDEX orm_chk_tickets_code_idx ON public.orm_chk_tickets USING btree (code) WHERE active") {
				t.Errorf("a partial index with another condition: %q", got)
			}
			if err := db.Tx(ctx, func(tx *orm.DB) error {
				if got := problems(orm.Check(ctx, tx, chkTicketBad{})); len(got) != 1 {
					return fmt.Errorf("inside a transaction: %q", got)
				}
				_, err := tx.Exec(ctx, "SELECT 1")
				return err
			}); err != nil {
				t.Errorf("the transaction after Check: %v", err)
			}
		}
	})
}

func containsOne(list []string, sub string) bool {
	n := 0
	for _, s := range list {
		if strings.Contains(s, sub) {
			n++
		}
	}
	return n == 1
}
