package itest

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

func TestCollationFacts(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		want := []string{"กะ", "กา", "กำ", "กิ", "เก", "แก", "โก", "ไก่", "ไก้", "ขา", "เขา"}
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
		exprs := []string{"v COLLATE \"th-x-icu\"", "v COLLATE \"und-x-icu\""}
		if d != orm.Postgres {
			exprs = []string{"CONVERT(v USING tis620) COLLATE tis620_thai_ci", "CONVERT(v USING tis620) COLLATE tis620_thai_ci, v", "v COLLATE utf8mb4_uca1400_as_cs", "v COLLATE utf8mb4_uca1400_nopad_as_cs"}
		}
		mixed := []string{"a", "B", "b", "Z", "กรุงเทพ", "ชุมพร", "เชียงราย", "เชียงใหม่", "ไทย", "ฮ", "日本", "😀", "é", "น้ำ", "นา", "10", "๒", "2"}
		for _, e := range exprs {
			got, err := orm.Select[string](ctx, db, orm.Unsafe("SELECT v FROM orm_facts ORDER BY "+e))
			t.Logf("FACT %s [%s] thai order ok=%v err=%v %v", d, e, slices.Equal(got, want), err, got)
		}
		mustExec(t, db, "DELETE FROM orm_facts")
		for _, v := range mixed {
			mustExec(t, db, "INSERT INTO orm_facts (v) VALUES (?)", v)
		}
		for _, e := range exprs {
			got, err := orm.Select[string](ctx, db, orm.Unsafe("SELECT v FROM orm_facts ORDER BY "+e))
			t.Logf("FACT %s [%s] mixed err=%v %v", d, e, err, got)
		}
		mustExec(t, db, "DROP TABLE orm_facts")
	})
}
