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

	orm "github.com/goichi-dev/goichi-orm"
)

type onePair struct {
	ID     int64
	Hosp   string  `orm:"size=10,unique=orm_one_pair_key"`
	Code   *string `orm:"size=10,unique=orm_one_pair_key"`
	N      int64
	Status string `orm:"size=10,omitzero,default='new'"`
	Rev    int64  `orm:"version"`
}

func (onePair) TableName() string { return "orm_upsert_one" }

type twoKeys struct {
	ID     int64
	Hosp   string  `orm:"size=10,unique=orm_two_pair_key"`
	Code   *string `orm:"size=10,unique=orm_two_pair_key"`
	N      int64
	Status string  `orm:"size=10,omitzero,default='new'"`
	Rev    int64   `orm:"version"`
	Ref    *string `orm:"size=10,unique"`
}

func (twoKeys) TableName() string { return "orm_upsert_two" }

func asOne(r twoKeys) onePair { return onePair{r.ID, r.Hosp, r.Code, r.N, r.Status, r.Rev} }

func fromOne(r onePair) twoKeys { return twoKeys{r.ID, r.Hosp, r.Code, r.N, r.Status, r.Rev, nil} }

func same(r twoKeys) twoKeys { return r }

// TestUpsertRandom upserts at random and works out in Go what each unique key
// should do: the row it meets is changed, any other key that is taken undoes all.
func TestUpsertRandom(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_upsert_one", "orm_upsert_two")
		upsertAtRandom(t, db, asOne, fromOne, false)
		if !isMySQL(d) {
			upsertAtRandom(t, db, same, same, true)
			return
		}
		err := orm.Upsert(context.Background(), db, &twoKeys{Hosp: "1"}, orm.OnConflict("hosp", "code").DoNothing())
		if err == nil || !strings.Contains(err.Error(), "any unique key starts the update") {
			t.Errorf("two keys: %v", err)
		}
	})
}

func TestUpsertRandomSQLite(t *testing.T) {
	db, _ := emptySQLite(t, keysOn)
	upsertAtRandom(t, db, asOne, fromOne, false)
	upsertAtRandom(t, db, same, same, true)
}

func upsertAtRandom[T any](t *testing.T, db *orm.DB, to func(twoKeys) T, from func(T) twoKeys, two bool) {
	t.Helper()
	ctx := context.Background()
	if err := orm.AutoMigrate(ctx, db, *new(T)); err != nil {
		t.Fatal(err)
	}
	rounds := 400
	if n, err := strconv.Atoi(os.Getenv("GOICHI_ORM_ROUNDS")); err == nil {
		rounds = n
	}
	var kept []twoKeys
	seen := map[string]int{}
	for n := range rounds {
		if n%100 == 99 {
			if _, err := orm.DeleteWhere[T](ctx, db, "1 = 1"); err != nil {
				t.Fatal(err)
			}
			kept = nil
		}
		byID := two && len(kept) > 0 && rand.IntN(3) == 0
		batch := make([]twoKeys, 1+rand.IntN(4))
		for i := range batch {
			r := twoKeys{Hosp: []string{"1", "ก"}[rand.IntN(2)], N: rand.Int64N(9), Status: []string{"", "old"}[rand.IntN(2)]}
			if rand.IntN(5) > 0 {
				r.Code = new([]string{"a", "A", "a ", "", "é"}[rand.IntN(5)])
			}
			if two && rand.IntN(2) == 0 {
				r.Ref = new([]string{"x", "y", "z", "w", "v"}[rand.IntN(5)])
			}
			if byID {
				r.ID = kept[rand.IntN(len(kept))].ID
			}
			batch[i] = r
		}
		c := orm.OnConflict("code", "hosp")
		if byID {
			c = orm.OnConflict()
		}
		cols := []string{"n", "status"}
		said := "DoUpdateAll"
		switch rand.IntN(3) {
		case 0:
			c, cols, said = c.DoNothing(), nil, "DoNothing"
		case 1:
			if byID {
				cols = append(cols, "hosp", "code")
			}
			if two {
				cols = append(cols, "ref")
			}
			c = c.DoUpdateAll()
		case 2:
			cols = append(cols, "hosp", "code")
			if two {
				cols = append(cols, "ref")
			}
			rand.Shuffle(len(cols), func(i, j int) { cols[i], cols[j] = cols[j], cols[i] })
			cols = cols[:1+rand.IntN(len(cols))]
			c, said = c.DoUpdate(cols...), fmt.Sprint("DoUpdate", cols)
		}
		want, outcome := upsertInGo(kept, batch, byID, cols)
		seen[outcome]++

		rows := make([]T, len(batch))
		for i, r := range batch {
			rows[i] = to(r)
		}
		err := orm.UpsertAll(ctx, db, rows, c)
		got := "ok"
		switch {
		case errors.Is(err, orm.ErrDuplicate):
			got = "duplicate"
		case err != nil && strings.Contains(err.Error(), "have the same"):
			got = "twice"
		case err != nil:
			got = err.Error()
		}
		list, err := orm.List[T](ctx, db, orm.Sort("", "id"), orm.NoLimit)
		if err != nil {
			t.Fatal(err)
		}
		now := make([]twoKeys, len(list))
		for i, r := range list {
			now[i] = from(r)
		}
		if diff := differ(now, want); got != outcome || diff != "" {
			t.Fatalf("round %d, by id %v, %s of %s\non %s\nis %s, want %s; %s", n, byID, said, lines(batch), lines(kept), got, outcome, diff)
		}
		kept = now
	}
	if seen["ok"] == 0 || seen["twice"] == 0 || (two && seen["duplicate"] == 0) {
		t.Errorf("outcomes %v do not cover every case", seen)
	}
}

func upsertInGo(kept, batch []twoKeys, byID bool, cols []string) ([]twoKeys, string) {
	pair := func(a, b twoKeys) bool {
		return a.Hosp == b.Hosp && a.Code != nil && b.Code != nil && *a.Code == *b.Code
	}
	meets := pair
	if byID {
		meets = func(a, b twoKeys) bool { return a.ID == b.ID }
	}
	for i, r := range batch {
		if slices.ContainsFunc(batch[:i], func(o twoKeys) bool { return meets(o, r) }) {
			return kept, "twice"
		}
	}
	rows := slices.Clone(kept)
	for _, r := range batch {
		r.Status = cmp.Or(r.Status, "new")
		at := slices.IndexFunc(rows, func(o twoKeys) bool { return meets(o, r) })
		if at < 0 {
			r.Rev, at = 1, len(rows)
			rows = append(rows, r)
		} else if len(cols) > 0 {
			o := &rows[at]
			o.Rev++
			for _, c := range cols {
				switch c {
				case "hosp":
					o.Hosp = r.Hosp
				case "code":
					o.Code = r.Code
				case "n":
					o.N = r.N
				case "status":
					o.Status = r.Status
				case "ref":
					o.Ref = r.Ref
				}
			}
		}
		for i, o := range rows {
			if i != at && (pair(o, rows[at]) || (o.Ref != nil && rows[at].Ref != nil && *o.Ref == *rows[at].Ref)) {
				return kept, "duplicate"
			}
		}
	}
	return rows, "ok"
}

// differ compares rows by id, and those new in want, which have none, by the rest.
func differ(got, want []twoKeys) string {
	key := func(r twoKeys, id int64) string {
		r.ID = id
		return line(r)
	}
	known := map[int64]bool{}
	for _, r := range want {
		known[r.ID] = r.ID != 0
	}
	var a, b []string
	for _, r := range got {
		id := r.ID
		if !known[id] {
			id = 0
		}
		a = append(a, key(r, id))
	}
	for _, r := range want {
		b = append(b, key(r, r.ID))
	}
	slices.Sort(a)
	slices.Sort(b)
	if slices.Equal(a, b) {
		return ""
	}
	return fmt.Sprintf("rows\n%s\nwant\n%s", strings.Join(a, "\n"), strings.Join(b, "\n"))
}

func line(r twoKeys) string {
	text := func(s *string) string {
		if s == nil {
			return "NULL"
		}
		return strconv.Quote(*s)
	}
	return fmt.Sprintf("{#%d %s/%s n=%d %q v%d ref=%s}", r.ID, r.Hosp, text(r.Code), r.N, r.Status, r.Rev, text(r.Ref))
}

func lines(rows []twoKeys) string {
	var b strings.Builder
	for _, r := range rows {
		b.WriteString("\n  " + line(r))
	}
	return b.String()
}
