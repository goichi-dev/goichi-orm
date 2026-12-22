package itest

import (
	"context"
	"database/sql"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

func TestZZProbe(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		if isPostgres(d) {
			t.Skip()
		}
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_zz")
		mustExec(t, db, "CREATE TABLE orm_zz (name VARCHAR(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin PRIMARY KEY)")
		words := []string{"เชียงราย", "ชุมพร", "ไทย", "ฮอด", "ไก่", "ไก้", "a", "A", "b", "", "é", "e", "a b", "1", "๑", "日", "😀", "กา", "ก", "ก่", "ก้"}
		for _, w := range words {
			mustExec(t, db, "INSERT INTO orm_zz VALUES (?)", w)
		}
		c := "CONVERT(%s USING tis620) COLLATE tis620_thai_ci"
		if d == orm.MariaDB {
			c = "CONVERT(%s USING utf8mb4) COLLATE utf8mb4_uca1400_nopad_as_cs"
		}
		in := func(x string) string { return replaceS(c, x) }
		order, err := orm.Select[string](ctx, db, orm.Unsafe("SELECT name FROM orm_zz ORDER BY "+in("name")+", name"))
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("order %q", order)
		for vi, form := range [][2]string{
			{in("name"), in("?")},
			{in("name"), in("CAST(? AS CHAR CHARACTER SET utf8mb4)")},
			{"WEIGHT_STRING(" + in("name") + ")", "WEIGHT_STRING(" + in("CAST(? AS CHAR CHARACTER SET utf8mb4)") + ")"},
			{"WEIGHT_STRING(" + in("name") + ")", "WEIGHT_STRING(" + in("?") + ")"},
		} {
			bad := 0
			for i, w := range order {
				q := "SELECT name FROM orm_zz WHERE " + form[0] + " > " + form[1] + " OR (" + form[0] + " = " + form[1] + " AND name > ?) ORDER BY " + in("name") + ", name"
				got, err := orm.Select[string](ctx, db, orm.Unsafe(q), w, w, w)
				if err != nil {
					t.Logf("form %d %q: %v", vi, w, err)
					bad++
					continue
				}
				if want := order[i+1:]; !eqS(got, want) {
					bad++
					t.Logf("form %d after %q got %q", vi, w, got)
				}
			}
			t.Logf("form %d: %d of %d wrong", vi, bad, len(order))
		}
	})
}

func replaceS(f, x string) string {
	i := 0
	for f[i] != '%' {
		i++
	}
	return f[:i] + x + f[i+2:]
}

func eqS(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
