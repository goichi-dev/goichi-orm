package itest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
	"uuid"

	orm "github.com/goichi-dev/goichi-orm"
)

type pagePatient struct {
	Hosp  string  `orm:"pk,size=5"`
	Seq   int64   `orm:"pk"`
	Name  string  `orm:"size=50"`
	Nick  *string `orm:"size=50"`
	Level sql.Null[int32]
	Born  *orm.Date
	Seen  time.Time
	Ward  uuid.UUID
	OK    bool
}

func (pagePatient) TableName() string { return "orm_pages" }

func TestKeyset(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_pages")
		if err := orm.AutoMigrate(ctx, db, pagePatient{}); err != nil {
			t.Fatal(err)
		}
		rng := rand.New(rand.NewPCG(1, 2))
		names := []string{"เชียงราย", "ชุมพร", "ไทย", "ฮอด", "ไก่", "ไก้", "a", "A", "b", "", "é", "e", "a b", "1", "๑"}
		wards := []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}
		var rows []pagePatient
		for i := range 120 {
			p := pagePatient{Hosp: fmt.Sprintf("1000%d", rng.IntN(3)), Seq: int64(i + 1), Name: names[rng.IntN(len(names))], Ward: wards[rng.IntN(3)], OK: rng.IntN(2) == 0,
				Seen: time.Date(2026, 12, 1+rng.IntN(3), 0, 0, 0, rng.IntN(3)*1000, time.UTC)}
			if n := rng.IntN(len(names) + 4); n < len(names) {
				p.Nick = &names[n]
			}
			if rng.IntN(3) > 0 {
				p.Level = sql.Null[int32]{V: int32(rng.IntN(5) - 2), Valid: true}
			}
			if rng.IntN(3) > 0 {
				b := orm.NewDate(1990, 1, 1+rng.IntN(4))
				p.Born = &b
			}
			rows = append(rows, p)
		}
		if err := orm.InsertAll(ctx, db, rows); err != nil {
			t.Fatal(err)
		}
		id := func(p pagePatient) string { return fmt.Sprintf("%s/%d", p.Hosp, p.Seq) }
		for _, sort := range []string{"name", "-name", "nick", "-nick", "level", "-level", "born,-seen", "-born,seen", "seen", "ward,-ok", "-nick,level,-born", "level,-nick", "hosp", "-seq", "ok,name"} {
			for _, thai := range []bool{false, true} {
				o := orm.Sort(sort, "name", "nick", "level", "born", "seen", "ward", "ok", "hosp", "seq")
				if thai {
					o = o.Thai("name", "nick")
				}
				all, err := orm.Select[pagePatient](ctx, db, "SELECT * FROM orm_pages ORDER BY ?", orm.CursorPage[pagePatient](o, "").Order())
				if err != nil {
					t.Fatal(err)
				}
				var want, got []string
				for _, p := range all {
					want = append(want, id(p))
				}
				for cursor, n := "", 0; ; n++ {
					p := orm.CursorPage[pagePatient](o, cursor)
					page, err := orm.Select[pagePatient](ctx, db, "SELECT * FROM orm_pages WHERE ? ORDER BY ? LIMIT ?", p.After(), p.Order(), 7)
					if err != nil {
						t.Fatalf("%s: %v", sort, err)
					}
					for _, r := range page {
						got = append(got, id(r))
					}
					if cursor, err = p.Next(page, 7); err != nil {
						t.Fatal(err)
					}
					if cursor == "" || n > 40 {
						break
					}
				}
				if len(want) != 120 || !slices.Equal(got, want) {
					t.Errorf("%s thai=%t: %d rows read in pages, not the %d of one read in their order", sort, thai, len(got), len(want))
				}
			}
		}
		if _, err := orm.Select[pagePatient](ctx, db, "SELECT * FROM orm_pages WHERE ?", orm.CursorPage[pagePatient](orm.Sort("", "name"), "junk").After()); !errors.Is(err, orm.ErrCursor) {
			t.Errorf("got %v", err)
		}
	})
}
