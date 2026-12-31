package itest

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	orm "github.com/goichi-dev/goichi-orm"
)

type pagedRow struct {
	Hosp string  `orm:"pk,size=10"`
	Seq  int64   `orm:"pk"`
	Name string  `orm:"size=50"`
	Nick *string `orm:"size=50"`
	Num  uint64
	Rank sql.Null[int32] `orm:"rank_no"`
	OK   bool            `orm:"ok"`
	Born *orm.Date
	Tod  orm.TimeOfDay
	At   time.Time
	Seen *time.Time
	Code uuid.UUID
}

func (pagedRow) TableName() string { return "orm_keyset_any" }

// TestKeysetRandom walks lists in random orders and page sizes: the pages put
// together are the list read at once.
func TestKeysetRandom(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		t.Parallel()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_keyset_any")
		fillPaged(t, db)
		walkPages(t, db)
		if isMySQL(d) {
			mustExec(t, db, "ALTER TABLE orm_keyset_any MODIFY name VARCHAR(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL, MODIFY nick VARCHAR(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci")
			walkPages(t, db)
			walkPages(t, orm.New(sqlDB, d, orm.CacheStatements(100)))
		}
	})
}

func TestKeysetRandomSQLite(t *testing.T) {
	t.Parallel()
	db, _ := emptySQLite(t, keysOn)
	fillPaged(t, db)
	walkPages(t, db)
}

func fillPaged(t *testing.T, db *orm.DB) {
	ctx := context.Background()
	if err := orm.AutoMigrate(ctx, db, pagedRow{}); err != nil {
		t.Fatal(err)
	}
	text := []string{"a", "A", "b", "a ", "á", "ก", "ไก่", "ไก้", "", "😀", "é", "10", "9", "1", "a'b", `a\b`}
	when := func() time.Time {
		return time.Date(2026, 12, 22, 17, rand.IntN(2), rand.IntN(2), rand.IntN(3)*1000, time.UTC)
	}
	var rows []pagedRow
	for i := range 70 {
		r := pagedRow{Hosp: []string{"1", "10", "9"}[i%3], Seq: int64(i/3)*2 - 11, Name: text[rand.IntN(len(text))], Num: []uint64{0, 7, 1 << 62}[rand.IntN(3)], OK: rand.IntN(2) == 0, Tod: orm.TimeOfDay{Hour: rand.IntN(3), Minute: rand.IntN(2)}, At: when(), Code: uuid.NewV7()}
		if rand.IntN(3) > 0 {
			r.Nick = new(text[rand.IntN(len(text))])
		}
		if rand.IntN(3) > 0 {
			r.Rank = sql.Null[int32]{V: int32(rand.IntN(5) - 2), Valid: true}
		}
		if rand.IntN(3) > 0 {
			r.Born = new(orm.NewDate(1990, time.May, 1+rand.IntN(3)))
		}
		if rand.IntN(3) > 0 {
			r.Seen = new(when())
		}
		rows = append(rows, r)
	}
	if err := orm.InsertAll(ctx, db, rows); err != nil {
		t.Fatal(err)
	}
}

func walkPages(t *testing.T, db *orm.DB) {
	t.Helper()
	ctx := context.Background()
	rounds := 200
	if n, err := strconv.Atoi(os.Getenv("GOICHI_ORM_ROUNDS")); err == nil {
		rounds = n
	}
	columns := []string{"hosp", "seq", "name", "nick", "num", "rank_no", "ok", "born", "tod", "at", "seen", "code"}
	key := func(p pagedRow) string { return fmt.Sprint(p.Hosp, "/", p.Seq) }
	for range rounds {
		rand.Shuffle(len(columns), func(i, j int) { columns[i], columns[j] = columns[j], columns[i] })
		by := slices.Clone(columns[:1+rand.IntN(3)])
		for i := range by {
			if rand.IntN(2) == 0 {
				by[i] = "-" + by[i]
			}
		}
		sort := orm.Sort(strings.Join(by, ","), "hosp", "seq", "name", "nick", "num", "rank_no", "ok", "born", "tod", "at", "seen", "code")
		said := strings.Join(by, ",")
		if db.Dialect().String() != "sqlite" && rand.IntN(3) == 0 {
			sort, said = sort.Thai("name", "nick"), said+" in Thai order"
		}
		var f orm.Filter
		if rand.IntN(2) == 0 {
			f.Eq("ok", true)
			said += " of ok"
		}
		all, err := orm.List[pagedRow](ctx, db, orm.CursorPage[pagedRow](sort, "").Order(), orm.NoLimit, f)
		if err != nil {
			t.Fatal(said, err)
		}
		size, cursor := 1+rand.IntN(9), ""
		var got []pagedRow
		for {
			p := orm.CursorPage[pagedRow](sort, cursor)
			part, err := orm.List[pagedRow](ctx, db, p.Order(), size, f, p.After())
			if err != nil {
				t.Fatalf("%s, after %d rows: %v", said, len(got), err)
			}
			got = append(got, part...)
			if cursor, err = p.Next(part, size); err != nil {
				t.Fatal(said, err)
			}
			if cursor == "" || len(got) > len(all) {
				break
			}
		}
		same := slices.EqualFunc(got, all, func(a, b pagedRow) bool { return key(a) == key(b) })
		if !same {
			t.Fatalf("by %s, %d a page: %d rows in pages, %d at once", said, size, len(got), len(all))
		}
	}
}
