package itest

import (
	"context"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type boxRow struct {
	ID   int64   `orm:"pk"`
	Name string  `orm:"size=40"`
	Code *string `orm:"size=40"`
	Hosp string  `orm:"size=5"`
}

func (boxRow) TableName() string { return "orm_box" }

// TestSearch compares Search with the same search in Go.
func TestSearch(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		dropAll(t, db, "orm_box")
		makeTables(t, db, boxRow{})
		r := rand.New(rand.NewPCG(3, 4))
		letters := []string{"a", "A", "b", "%", "_", `\`, "'", "ก", "é", "É", " ", "?"}
		if db.Dialect() == orm.Postgres {
			// With the locale C it folds a to z only.
			if folds, err := orm.Get[bool](ctx, db, "SELECT 'É' ILIKE 'é'"); err != nil {
				t.Fatal(err)
			} else if !folds {
				letters = slices.DeleteFunc(letters, func(s string) bool { return s == "É" })
			}
		}
		text := func(most int) string {
			var b strings.Builder
			for range r.IntN(most + 1) {
				b.WriteString(letters[r.IntN(len(letters))])
			}
			return b.String()
		}
		rows := make([]boxRow, 150)
		for i := range rows {
			rows[i] = boxRow{ID: int64(i + 1), Name: "x" + text(6) + "x", Hosp: []string{"1", "2"}[r.IntN(2)]}
			if r.IntN(3) > 0 {
				code := "x" + text(6) + "x"
				rows[i].Code = &code
			}
		}
		if err := orm.InsertAll(ctx, db, rows); err != nil {
			t.Fatal(err)
		}
		found := 0
		for range 120 {
			input := text(3)
			want := strings.ToLower(strings.TrimSpace(input))
			has := func(s string) bool { return strings.Contains(strings.ToLower(s), want) }
			var ids []int64
			for _, v := range rows {
				if v.Hosp == "1" && (has(v.Name) || v.Code != nil && has(*v.Code)) {
					ids = append(ids, v.ID)
				}
			}
			got, err := db.From[boxRow]().Eq("hosp", "1").Search(input, "name", "code").OrderBy("id").All(ctx)
			if err != nil {
				t.Fatalf("%q: %v", input, err)
			}
			var gotIDs []int64
			for _, v := range got {
				gotIDs = append(gotIDs, v.ID)
			}
			if !slices.Equal(gotIDs, ids) {
				t.Fatalf("%q found %v, want %v", input, gotIDs, ids)
			}
			found += len(ids)
		}
		if found < 100 {
			t.Fatalf("the searches found %d rows, too few to say anything", found)
		}
		joined, err := db.From[boxRow]().As("a").LeftJoin[boxRow]("b", "b.id = a.id AND b.hosp = ?", "1").Search("x", "a.hosp", "b.name").Count(ctx)
		if want := int64(len(slices.DeleteFunc(slices.Clone(rows), func(v boxRow) bool { return v.Hosp != "1" }))); err != nil || joined != want {
			t.Errorf("in a join: %d %v, want %d", joined, err, want)
		}
		if n, err := db.From[boxRow]().Search("", "name").Delete(ctx); err == nil || n != 0 {
			t.Errorf("Delete after an empty search: %d %v", n, err)
		}
	})
}
