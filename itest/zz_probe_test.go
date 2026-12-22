package itest

import (
	"context"
	"database/sql"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

func TestZZProbe(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		if d != orm.MariaDB {
			t.Skip()
		}
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_zz")
		words := []string{"เชียงราย", "ไก่", "ไก้", "a", "A", "b", "", "é", "e", "a b", "1", "๑"}
		type row struct {
			ID   int64
			Name string
		}
		for _, coll := range []string{"utf8mb4_bin", "utf8mb4_nopad_bin"} {
			mustExec(t, db, "DROP TABLE IF EXISTS orm_zz")
			mustExec(t, db, "CREATE TABLE orm_zz (id INT PRIMARY KEY, name VARCHAR(50) CHARACTER SET utf8mb4 COLLATE "+coll+" NOT NULL)")
			for i := range 36 {
				mustExec(t, db, "INSERT INTO orm_zz VALUES (?, ?)", i, words[i*7%12])
			}
			in := func(x string) string { return "CONVERT(" + x + " USING utf8mb4) COLLATE utf8mb4_uca1400_nopad_as_cs" }
			w := func(x string) string { return "WEIGHT_STRING(" + in(x) + ")" }
			by := " ORDER BY " + in("name") + ", name, id"
			order, err := orm.Select[row](ctx, db, orm.Unsafe("SELECT id, name FROM orm_zz"+by))
			if err != nil {
				t.Fatal(err)
			}
			for vi, f := range []struct {
				sql string
				n   int
			}{
				{in("name") + " >= " + in("?") + " AND (" + in("name") + " > " + in("?") + " OR (" + in("name") + " = " + in("?") + " AND (name > ? OR (name = ? AND id > ?))))", 5},
				{in("name") + " > " + in("?") + " OR (" + in("name") + " = " + in("?") + " AND (name > ? OR (name = ? AND id > ?)))", 4},
				{w("name") + " >= " + w("?") + " AND (" + w("name") + " > " + w("?") + " OR (" + w("name") + " = " + w("?") + " AND (name > ? OR (name = ? AND id > ?))))", 5},
				{w("name") + " > " + w("?") + " OR (" + w("name") + " = " + w("?") + " AND (name > ? OR (name = ? AND id > ?)))", 4},
				{in("name") + " > " + in("?") + " OR (" + in("name") + " = " + in("?") + " AND name > ?) OR (" + in("name") + " = " + in("?") + " AND name = ? AND id > ?)", 5},
				{in("name") + " > " + in("?") + " OR (" + in("name") + " = " + in("?") + " AND (name > ? OR (BINARY name = ? AND id > ?)))", 4},
				{in("name") + " > " + in("?") + " OR (" + in("name") + " <=> " + in("?") + " AND (name > ? OR (name <=> ? AND id > ?)))", 4},
			} {
				for _, limit := range []string{"", " LIMIT 7"} {
					bad := 0
					for i, r := range order {
						args := []any{}
						for range f.n {
							args = append(args, r.Name)
						}
						args = append(args, r.ID)
						got, err := orm.Select[row](ctx, db, orm.Unsafe("SELECT id, name FROM orm_zz WHERE "+f.sql+by+limit), args...)
						if err != nil {
							t.Fatal(err)
						}
						want := order[i+1:]
						if limit != "" {
							want = want[:min(7, len(want))]
						}
						same := len(got) == len(want)
						for j := 0; same && j < len(got); j++ {
							same = got[j] == want[j]
						}
						if !same {
							if bad++; bad < 3 {
								t.Logf("%s form %d%s after %v want %v got %v", coll, vi, limit, r, want, got)
							}
						}
					}
					t.Logf("%s form %d%s: %d of %d wrong", coll, vi, limit, bad, len(order))
				}
			}
		}
	})
}
