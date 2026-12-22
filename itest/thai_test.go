package itest

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type thaiWord struct {
	ID   int64
	Word string `orm:"unique,size=50"`
}

func (thaiWord) TableName() string { return "orm_thai_words" }

func TestThaiOrder(t *testing.T) {
	want := []string{
		"A", "a", "B", "b", "Z", "กระบี่", "กรุงเทพ", "กะ", "กา", "กาฬสินธุ์", "กำ", "กำแพงเพชร", "กิ", "เก", "แก", "โก", "ไก่", "ไก้", "ขา", "เขา",
		"ชุมพร", "เชียงราย", "เชียงใหม่", "ไทย", "นา", "น้ำ", "แม่ฮ่องสอน", "อุดรธานี", "ฮ",
	}
	thai := want[5:]
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_thai_words")
		if err := orm.AutoMigrate(ctx, db, thaiWord{}); err != nil {
			t.Fatal(err)
		}
		rows := make([]thaiWord, len(want))
		for i, w := range want {
			rows[(i*7)%len(want)] = thaiWord{Word: w}
		}
		if err := orm.InsertAll(ctx, db, rows); err != nil {
			t.Fatal(err)
		}
		words := func(sort string) []string {
			got, err := orm.Select[string](ctx, db, "SELECT word FROM orm_thai_words ORDER BY ?", orm.Sort(sort, "word", "id").Thai("word"))
			if err != nil {
				t.Fatal(err)
			}
			return got
		}
		up := words("word")
		if got := up[5:]; !slices.Equal(got, thai) {
			t.Errorf("Thai order\n got %v\nwant %v", got, thai)
		}
		down := words("-word")
		slices.Reverse(down)
		if !slices.Equal(up, down) {
			t.Errorf("descending is not the reverse\n  up %v\ndown %v", up, down)
		}
		mustExec(t, db, "DROP TABLE orm_thai_words")
	})
}
