package itest

import (
	"context"
	"database/sql"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

func TestCollationFacts(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		pairs := []struct{ what, a, b string }{
			{"trailing space", "ก", "ก "},
			{"zero width space", "กข", "ก\u200bข"},
			{"composed/decomposed", "\u00e9", "e\u0301"},
			{"sara am/nikhahit+aa", "\u0e33", "\u0e4d\u0e32"},
			{"control char", "ab", "a\u0001b"},
			{"thai digit", "1", "\u0e51"},
			{"full width", "A", "\uff21"},
			{"tab", "a", "a\t"},
		}
		if d == orm.Postgres {
			for _, p := range pairs {
				eq, err := orm.Get[bool](ctx, db, "SELECT CAST(? AS text) = CAST(? AS text)", p.a, p.b)
				t.Logf("postgres: %s equal=%v %v", p.what, eq, err)
			}
			return
		}
		for _, coll := range []string{"utf8mb4_0900_as_cs", "utf8mb4_0900_bin", "utf8mb4_uca1400_as_cs", "utf8mb4_uca1400_nopad_as_cs", "utf8mb4_bin", "utf8mb4_nopad_bin"} {
			if _, err := db.Exec(ctx, orm.Unsafe("CREATE TABLE orm_facts (v VARCHAR(50) NOT NULL, UNIQUE KEY orm_facts_v_idx (v)) CHARACTER SET utf8mb4 COLLATE "+coll)); err != nil {
				t.Logf("%s: not on this server", coll)
				continue
			}
			for _, p := range pairs {
				if _, err := db.Exec(ctx, "DELETE FROM orm_facts"); err != nil {
					t.Fatal(err)
				}
				_, e1 := db.Exec(ctx, "INSERT INTO orm_facts (v) VALUES (?)", p.a)
				_, e2 := db.Exec(ctx, "INSERT INTO orm_facts (v) VALUES (?)", p.b)
				t.Logf("%s: %s collide=%v (%v)", coll, p.what, e2 != nil, e1)
			}
			if _, err := db.Exec(ctx, "DELETE FROM orm_facts"); err != nil {
				t.Fatal(err)
			}
			for _, v := range []string{"เก", "ข", "กา", "b", "A", "a", "B"} {
				if _, err := db.Exec(ctx, "INSERT INTO orm_facts (v) VALUES (?)", v); err != nil {
					t.Fatal(err)
				}
			}
			got, err := orm.Select[string](ctx, db, "SELECT v FROM orm_facts ORDER BY v")
			t.Logf("%s: order %v %v", coll, got, err)
			mustExec(t, db, "DROP TABLE orm_facts")
		}
	})
}
