package itest

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

func TestCollationFacts(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		want := []string{"กะ", "กา", "กำ", "กิ", "เก", "แก", "โก", "ไก่", "ไก้", "ขา", "เขา"}
		pairs := [][2]string{{"1", "๑"}, {"กข", "ก\u200bข"}, {"é", "e\u0301"}, {"ก", "ก "}, {"a", "A"}, {"ไก่", "ไก้"}, {"e", "é"}}
		names := []string{"digit", "zwsp", "nfd", "space", "case", "tone", "accent"}
		ver, _ := orm.Get[string](ctx, db, "SELECT VERSION()")
		t.Logf("FACT %s version %s", d, ver)
		mustExec(t, db, "DROP TABLE IF EXISTS orm_facts")
		mustExec(t, db, "CREATE TABLE orm_facts (v VARCHAR(50) NOT NULL)")
		if d != orm.Postgres {
			mustExec(t, db, "ALTER TABLE orm_facts CONVERT TO CHARACTER SET utf8mb4")
		}
		for i := range want {
			mustExec(t, db, "INSERT INTO orm_facts (v) VALUES (?)", want[len(want)-1-i])
		}
		q := "SELECT COLLATION_NAME FROM information_schema.COLLATIONS WHERE COLLATION_NAME LIKE 'utf8mb4%' OR COLLATION_NAME LIKE 'uca1400%' ORDER BY 1"
		if d == orm.Postgres {
			q = `SELECT collname::text FROM pg_collation WHERE collname IN ('C', 'POSIX', 'und-x-icu', 'th-x-icu', 'th-TH-x-icu', 'en-x-icu', 'unicode', 'en_US.utf8', 'default') ORDER BY 1`
		}
		colls, err := orm.Select[string](ctx, db, orm.Unsafe(q))
		if err != nil {
			t.Fatal(err)
		}
		var good, bad []string
		for _, c := range colls {
			ref, lit := c, "_utf8mb4"
			if strings.HasPrefix(c, "uca1400") {
				ref = "utf8mb4_" + c
			}
			if d == orm.Postgres {
				ref, lit = `"`+c+`"`, ""
			}
			got, err := orm.Select[string](ctx, db, orm.Unsafe("SELECT v FROM orm_facts ORDER BY v COLLATE "+ref))
			if err != nil {
				t.Logf("FACT %s %s error", d, c)
				continue
			}
			if !slices.Equal(got, want) {
				bad = append(bad, c)
				if c == "C" || c == "default" || strings.Contains(c, "0900_a") || strings.HasSuffix(c, "_bin") {
					t.Logf("FACT %s WRONG %s %v", d, c, got)
				}
				continue
			}
			var same []string
			for i, p := range pairs {
				eq, err := orm.Get[bool](ctx, db, orm.Unsafe("SELECT "+lit+"'"+p[0]+"' COLLATE "+ref+" = "+lit+"'"+p[1]+"'"))
				if err != nil {
					t.Logf("FACT %s %s %v", d, c, err)
				}
				if eq {
					same = append(same, names[i])
				}
			}
			good = append(good, c+"[one value: "+strings.Join(same, " ")+"]")
		}
		t.Logf("FACT %s THAI ORDER OK %d: %s", d, len(good), strings.Join(good, "; "))
		t.Logf("FACT %s THAI ORDER WRONG %d: %s", d, len(bad), strings.Join(bad, " "))
		mustExec(t, db, "DROP TABLE orm_facts")
	})
}
