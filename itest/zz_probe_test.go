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
		words := []string{"เชียงราย", "ไก่", "ไก้", "ไก่ข", "ไก้ก", "ไกข", "a", "A", "b", "", "é", "e", "éa", "eb", "Ab", "aa", "ab", "AB", "a b", "ab ", "1", "๑", "11", "๑๑", "เก่า", "เก้า", "เกา", "แก", "แก่", "ก็", "กฺ", "บ้าน", "บาน", "บ่าน", "日", "😀", "ก่า", "ก้า", "กำ", "กํา"}
		mustExec(t, db, "CREATE TABLE orm_zz (id INT PRIMARY KEY, name VARCHAR(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL)")
		for i := range 120 {
			mustExec(t, db, "INSERT INTO orm_zz VALUES (?, ?)", i, words[i*7%40])
		}
		exprs := []string{"CONVERT(name USING tis620) COLLATE tis620_thai_ci"}
		if d == orm.MariaDB {
			exprs = nil
			for _, c := range []string{"as_cs", "as_ci", "ai_ci"} {
				e := "CONVERT(name USING utf8mb4) COLLATE utf8mb4_uca1400_nopad_" + c
				exprs = append(exprs, e, "WEIGHT_STRING("+e+")")
			}
		}
		type row struct {
			ID   int64
			Name string
		}
		for _, e := range exprs {
			for _, dir := range []string{"", " DESC"} {
				by := " ORDER BY " + e + dir + ", name" + dir + ", id" + dir
				full, err := orm.Select[row](ctx, db, orm.Unsafe("SELECT id, name FROM orm_zz"+by))
				if err != nil {
					t.Fatal(err)
				}
				bad := 0
				for n := 1; n < 120; n += 3 {
					got, err := orm.Select[row](ctx, db, orm.Unsafe("SELECT id, name FROM orm_zz"+by+" LIMIT ?"), n)
					if err != nil {
						t.Fatal(err)
					}
					for i := range got {
						if got[i] != full[i] {
							if bad++; bad < 3 {
								t.Logf("%s limit %d row %d full %q got %q", e, n, i, full[i].Name, got[i].Name)
							}
							break
						}
					}
				}
				t.Logf("%s%s: %d of 40 limits wrong", e, dir, bad)
			}
			names, err := orm.Select[string](ctx, db, orm.Unsafe("SELECT name FROM orm_zz GROUP BY name ORDER BY "+e+", name"))
			t.Logf("order %q %v", names, err)
		}
	})
}
