package itest

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type anyRow struct {
	ID    int64
	Name  string  `orm:"size=50"`
	Phone *string `orm:"size=50"`
	Age   int32
	Rank  *int64 `orm:"rank_no"`
	Score float64
	OK    bool `orm:"ok"`
	Born  orm.Date
}

func (anyRow) TableName() string { return "orm_from_any" }

type anyQuery struct {
	q     orm.Table[anyRow]
	conds []func(anyRow) bool
	by    []anyOrder
	limit int
	skip  int
	said  string
}

type anyOrder struct {
	column string
	desc   bool
}

var errUndo = errors.New("undo")

func (a anyQuery) meets(r anyRow) bool {
	return !slices.ContainsFunc(a.conds, func(c func(anyRow) bool) bool { return !c(r) })
}

func (a anyQuery) and(q orm.Table[anyRow], said string, c func(anyRow) bool) anyQuery {
	a.q, a.said = q, a.said+"."+said
	if c != nil {
		a.conds = append(slices.Clip(a.conds), c)
	}
	return a
}

// TestFromRandom builds queries at random, each a step after any other one, and
// compares what they answer with the same conditions worked out in Go.
func TestFromRandom(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		t.Parallel()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_from_any")
		checkRandom(t, db)
		if isMySQL(d) {
			dropAll(t, db, "orm_from_any")
			checkRandom(t, orm.New(sqlDB, d, orm.CacheStatements(50)))
		}
	})
}

func TestFromRandomSQLite(t *testing.T) {
	t.Parallel()
	db, _ := emptySQLite(t, keysOn)
	checkRandom(t, db)
}

func randomText(r *rand.Rand) string {
	letters := []string{"a", "b", "%", "_", `\`, "'", "ก", "ข", "?", "@a", "$1", "1", `"`}
	var b strings.Builder
	for range 1 + r.IntN(4) {
		b.WriteString(letters[r.IntN(len(letters))])
	}
	return b.String()
}

func checkRandom(t *testing.T, db *orm.DB) {
	ctx := context.Background()
	seed := uint64(time.Now().UnixNano())
	rounds := 500
	if n, err := strconv.Atoi(os.Getenv("GOICHI_ORM_ROUNDS")); err == nil {
		rounds = n
	}
	r := rand.New(rand.NewPCG(seed, 1))
	if err := orm.AutoMigrate(ctx, db, anyRow{}); err != nil {
		t.Fatal(err)
	}
	var rows []anyRow
	for i := range 60 {
		v := anyRow{ID: int64(i + 1), Name: randomText(r), Age: int32(r.IntN(9) - 4), Score: float64(r.IntN(9)-4) / 2, OK: r.IntN(2) == 0, Born: orm.NewDate(2000, time.January, 1+r.IntN(5))}
		if r.IntN(3) > 0 {
			v.Phone = new(randomText(r))
		}
		if r.IntN(3) > 0 {
			v.Rank = new(int64(r.IntN(5)))
		}
		rows = append(rows, v)
	}
	if err := db.InsertAll(ctx, rows); err != nil {
		t.Fatal(err)
	}
	pool := []anyQuery{{q: db.From[anyRow]()}}
	for n := range rounds {
		if len(pool) > 30 {
			pool = append(pool[:1], pool[20:]...)
		}
		a := pool[r.IntN(len(pool))]
		if len(a.conds) < 5 {
			a = randomStep(r, a)
			pool = append(pool, a)
		}
		if err := askAll(ctx, db, r, rows, a); err != nil {
			t.Fatalf("round %d, seed %d: From%s: %v", n, seed, a.said, err)
		}
	}
	if _, err := db.Exec(ctx, "DROP TABLE orm_from_any"); err != nil {
		t.Error(err)
	}
}

func randomStep(r *rand.Rand, a anyQuery) anyQuery {
	text, num, half := randomText(r), int32(r.IntN(9)-4), float64(r.IntN(9)-4)/2
	day := orm.NewDate(2000, time.January, 1+r.IntN(5))
	switch r.IntN(20) {
	case 0:
		return a.and(a.q.Eq("age", num), fmt.Sprintf("Eq(age,%d)", num), func(v anyRow) bool { return v.Age == num })
	case 1:
		return a.and(a.q.NotEq("rank_no", num), fmt.Sprintf("NotEq(rank_no,%d)", num), func(v anyRow) bool { return v.Rank != nil && *v.Rank != int64(num) })
	case 2:
		return a.and(a.q.Gt("score", half), fmt.Sprintf("Gt(score,%g)", half), func(v anyRow) bool { return v.Score > half })
	case 3:
		return a.and(a.q.Gte("score", num), fmt.Sprintf("Gte(score,%d)", num), func(v anyRow) bool { return v.Score >= float64(num) })
	case 4:
		return a.and(a.q.Lt("born", day), "Lt(born,"+day.String()+")", func(v anyRow) bool { return v.Born.Compare(day) < 0 })
	case 5:
		return a.and(a.q.Lte("born", day), "Lte(born,"+day.String()+")", func(v anyRow) bool { return v.Born.Compare(day) <= 0 })
	case 6:
		in := []int64{int64(num), 1, 3}
		return a.and(a.q.In("rank_no", in), fmt.Sprintf("In(rank_no,%v)", in), func(v anyRow) bool { return v.Rank != nil && slices.Contains(in, *v.Rank) })
	case 7:
		in := []int64{int64(num), 2}
		return a.and(a.q.NotIn("rank_no", in), fmt.Sprintf("NotIn(rank_no,%v)", in), func(v anyRow) bool { return v.Rank != nil && !slices.Contains(in, *v.Rank) })
	case 8:
		return a.and(a.q.IsNull("phone"), "Null(phone)", func(v anyRow) bool { return v.Phone == nil })
	case 9:
		return a.and(a.q.IsNotNull("rank_no"), "IsNotNull(rank_no)", func(v anyRow) bool { return v.Rank != nil })
	case 10:
		return a.and(a.q.Contains("name", text), fmt.Sprintf("Contains(name,%q)", text), func(v anyRow) bool { return strings.Contains(v.Name, text) })
	case 11:
		return a.and(a.q.StartsWith("phone", text), fmt.Sprintf("StartsWith(phone,%q)", text), func(v anyRow) bool { return v.Phone != nil && strings.HasPrefix(*v.Phone, text) })
	case 12:
		return a.and(a.q.Eq("name", text), fmt.Sprintf("Eq(name,%q)", text), func(v anyRow) bool { return v.Name == text })
	case 13:
		return a.and(a.q.Where("age > ? OR name = ?", num, text), fmt.Sprintf("Where(age>%d OR name=%q)", num, text), func(v anyRow) bool { return v.Age > num || v.Name == text })
	case 14:
		f := orm.Where("score < ?", half)
		f.Eq("ok", true)
		return a.and(a.q.Filter(f, orm.Filter{}), fmt.Sprintf("Filter(score<%g,ok)", half), func(v anyRow) bool { return v.Score < half && v.OK })
	case 15:
		a.limit = 1 + r.IntN(20)
		return a.and(a.q.Limit(a.limit), fmt.Sprintf("Limit(%d)", a.limit), nil)
	case 16:
		if a.limit == 0 {
			return a
		}
		a.skip = r.IntN(8)
		return a.and(a.q.Offset(a.skip), fmt.Sprintf("Offset(%d)", a.skip), nil)
	case 17:
		return a.sorted(a.q.OrderBy("score DESC, Rank_No"), "OrderBy(score DESC,Rank_No)", anyOrder{"score", true}, anyOrder{"rank_no", false})
	case 18:
		return a.sorted(a.q.OrderBy("-rank_no"), "OrderBy(-rank_no)", anyOrder{"rank_no", true})
	}
	return a.sorted(a.q.Sort(orm.Sort("age,-born", "born", "age")), "Sort(age,-born)", anyOrder{"age", false}, anyOrder{"born", true})
}

func (a anyQuery) sorted(q orm.Table[anyRow], said string, by ...anyOrder) anyQuery {
	a = a.and(q, said, nil)
	a.by = slices.Clip(a.by)
	for _, b := range by {
		if !slices.ContainsFunc(a.by, func(o anyOrder) bool { return o.column == b.column }) {
			a.by = append(a.by, b)
		}
	}
	return a
}

func (a anyQuery) compare(x, y anyRow, nullsFirst bool) int {
	for _, b := range a.by {
		c := 0
		switch b.column {
		case "score":
			c = cmp.Compare(x.Score, y.Score)
		case "age":
			c = cmp.Compare(x.Age, y.Age)
		case "born":
			c = x.Born.Compare(y.Born)
		case "rank_no":
			switch {
			case x.Rank != nil && y.Rank != nil:
				c = cmp.Compare(*x.Rank, *y.Rank)
			case x.Rank != nil:
				c = 1
			case y.Rank != nil:
				c = -1
			}
			if !nullsFirst && (x.Rank == nil) != (y.Rank == nil) {
				c = -c
			}
		}
		if b.desc {
			c = -c
		}
		if c != 0 {
			return c
		}
	}
	return 0
}

func askAll(ctx context.Context, db *orm.DB, r *rand.Rand, rows []anyRow, a anyQuery) error {
	var want []anyRow
	for _, v := range rows {
		if a.meets(v) {
			want = append(want, v)
		}
	}
	nullsFirst := !isPostgres(db.Dialect())
	full := a
	full.by = slices.Clone(a.by)
	slices.SortStableFunc(want, func(x, y anyRow) int { return full.compare(x, y, nullsFirst) })
	got, err := a.q.All(ctx)
	if err != nil {
		return err
	}
	cut := want
	if a.limit > 0 {
		cut = want[min(a.skip, len(want)):min(a.skip+a.limit, len(want))]
	}
	if len(got) != len(cut) {
		return fmt.Errorf("All gives %d rows, want %d", len(got), len(cut))
	}
	seen := map[int64]bool{}
	for i, v := range got {
		if !a.meets(v) || seen[v.ID] || !sameRow(v, rows[v.ID-1]) {
			return fmt.Errorf("All gives row %+v", v)
		}
		seen[v.ID] = true
		if full.compare(v, cut[i], nullsFirst) != 0 || a.limit > 0 && len(a.by) == 0 && v.ID != cut[i].ID {
			return fmt.Errorf("All gives id %d at %d, want one like id %d", v.ID, i, cut[i].ID)
		}
	}
	first, err := a.q.First(ctx)
	if a.skip >= len(want) {
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("First of nothing: %v", err)
		}
	} else if err != nil || full.compare(first, want[a.skip], nullsFirst) != 0 {
		return fmt.Errorf("First gives id %d, want one like id %d: %w", first.ID, want[a.skip].ID, err)
	}
	if a.limit > 0 {
		if _, err := a.q.Delete(ctx); err == nil {
			return errors.New("Delete with a Limit")
		}
		return nil
	}
	if err := a.askInto(ctx, r, want); err != nil {
		return fmt.Errorf("Into: %w", err)
	}
	if n, err := a.q.Count(ctx); err != nil || n != int64(len(want)) {
		return fmt.Errorf("Count gives %d, want %d: %w", n, len(want), err)
	}
	if ok, err := a.q.Exists(ctx); err != nil || ok != (len(want) > 0) {
		return fmt.Errorf("Exists gives %t of %d: %w", ok, len(want), err)
	}
	size := 1 + r.IntN(25)
	seen = map[int64]bool{}
	for page := 1; ; page++ {
		part, total, err := a.q.Page(ctx, page, size)
		if err != nil || total != int64(len(want)) {
			return fmt.Errorf("Page gives a total of %d, want %d: %w", total, len(want), err)
		}
		for _, v := range part {
			if seen[v.ID] || !a.meets(v) {
				return fmt.Errorf("Page %d of %d gives id %d", page, size, v.ID)
			}
			seen[v.ID] = true
		}
		if len(part) < size {
			break
		}
	}
	if len(seen) != len(want) {
		return fmt.Errorf("the pages of %d hold %d rows, want %d", size, len(seen), len(want))
	}
	if len(a.conds) == 0 {
		if _, err := a.q.Delete(ctx); !errors.Is(err, orm.ErrNoCondition) {
			return fmt.Errorf("Delete of everything: %w", err)
		}
		return nil
	}
	one, err := a.q.One(ctx)
	switch {
	case len(want) == 0 && !errors.Is(err, sql.ErrNoRows), len(want) > 1 && !errors.Is(err, orm.ErrManyRows), len(want) == 1 && (err != nil || one.ID != want[0].ID):
		return fmt.Errorf("One of %d gives id %d: %w", len(want), one.ID, err)
	}
	return a.change(ctx, db, rows, int64(len(want)))
}

// change runs Update and Delete, each in a transaction that is undone.
func (a anyQuery) change(ctx context.Context, db *orm.DB, rows []anyRow, want int64) error {
	for _, what := range []string{"Update", "Delete"} {
		err := db.Tx(ctx, func(tx *orm.DB) error {
			q := a.q.WithDB(tx)
			var n int64
			var err error
			if what == "Update" {
				n, err = q.Update(ctx, map[string]any{"age": 1000})
			} else {
				n, err = q.Delete(ctx)
			}
			if err != nil || n != want {
				return fmt.Errorf("%s changes %d, want %d: %w", what, n, want, err)
			}
			left, err := tx.From[anyRow]().NotEq("age", 1000).All(ctx)
			if err != nil {
				return err
			}
			if len(left) != len(rows)-int(want) || slices.ContainsFunc(left, a.meets) {
				return fmt.Errorf("%s leaves %d of %d rows, with %d to change", what, len(left), len(rows), want)
			}
			return errUndo
		})
		if !errors.Is(err, errUndo) {
			return err
		}
	}
	return nil
}

func sameRow(x, y anyRow) bool {
	same := func(a, b *string) bool { return a == b || a != nil && b != nil && *a == *b }
	rank := x.Rank == y.Rank || x.Rank != nil && y.Rank != nil && *x.Rank == *y.Rank
	return x.ID == y.ID && x.Name == y.Name && same(x.Phone, y.Phone) && x.Age == y.Age && rank && x.Score == y.Score && x.OK == y.OK && x.Born == y.Born
}
