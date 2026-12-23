package itest

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type keptRow struct {
	Hosp   string `orm:"pk,size=10"`
	Seq    int64  `orm:"pk"`
	N      int64
	Text   *string `orm:"size=50"`
	Status string  `orm:"size=10,omitzero,default='new'"`
	Rev    int64   `orm:"version"`
}

func (keptRow) TableName() string { return "orm_write_any" }

type keptKey struct {
	hosp string
	seq  int64
}

// TestWritesRandom writes at random and keeps the rows that should be there in a
// map: after every step the table holds the same.
func TestWritesRandom(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_write_any")
		writeAtRandom(t, db)
		if isMySQL(d) {
			dropAll(t, db, "orm_write_any")
			writeAtRandom(t, orm.New(sqlDB, d, orm.CacheStatements(100)))
		}
	})
}

func TestWritesRandomSQLite(t *testing.T) {
	db, _ := emptySQLite(t, keysOn)
	writeAtRandom(t, db)
}

func writeAtRandom(t *testing.T, db *orm.DB) {
	t.Helper()
	ctx := context.Background()
	if err := orm.AutoMigrate(ctx, db, keptRow{}); err != nil {
		t.Fatal(err)
	}
	rounds := 600
	if n, err := strconv.Atoi(os.Getenv("GOICHI_ORM_ROUNDS")); err == nil {
		rounds = n
	}
	want := map[keptKey]keptRow{}
	var last []string
	for n := range rounds {
		next := maps.Clone(want)
		undo := rand.IntN(6) == 0
		var said string
		step := func(db *orm.DB) error {
			for range 1 + rand.IntN(3) {
				what, err := writeOnce(ctx, db, next)
				said += what + "; "
				if err != nil {
					return fmt.Errorf("%s: %w", what, err)
				}
			}
			return nil
		}
		err := db.Tx(ctx, func(tx *orm.DB) error {
			if err := step(tx); err != nil {
				return err
			}
			if undo {
				return sql.ErrTxDone
			}
			return nil
		})
		if undo && errors.Is(err, sql.ErrTxDone) {
			next, err, said = want, nil, said+"undone"
		}
		last = append(last[max(0, len(last)-3):], said)
		if err != nil {
			t.Fatalf("round %d: %v\n%q", n, err, last)
		}
		want = next
		got, err := orm.List[keptRow](ctx, db, orm.Sort("hosp,seq", "hosp", "seq"), orm.NoLimit)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != len(want) {
			t.Fatalf("round %d: %d rows, want %d\n%q", n, len(got), len(want), last)
		}
		for _, r := range got {
			if w := want[keptKey{r.Hosp, r.Seq}]; shown(r) != shown(w) {
				t.Fatalf("round %d: %s, want %s\n%q", n, shown(r), shown(w), last)
			}
		}
	}
}

func shown(r keptRow) string {
	text := "NULL"
	if r.Text != nil {
		text = strconv.Quote(*r.Text)
	}
	return fmt.Sprintf("{%s/%d n=%d %s %q v%d}", r.Hosp, r.Seq, r.N, text, r.Status, r.Rev)
}

func randomKept() keptRow {
	r := keptRow{Hosp: []string{"1", "2", "ก"}[rand.IntN(3)], Seq: 1 + rand.Int64N(8), N: rand.Int64N(5), Status: []string{"", "old", "new"}[rand.IntN(3)]}
	if rand.IntN(3) > 0 {
		r.Text = new([]string{"", "x", "ไก่ 😀", "?", "$1", "@a", `\'`}[rand.IntN(7)])
	}
	return r
}

func inserted(r keptRow) keptRow {
	r.Status, r.Rev = cmp.Or(r.Status, "new"), max(r.Rev, 1)
	return r
}

func writeOnce(ctx context.Context, db *orm.DB, rows map[keptKey]keptRow) (string, error) {
	r := randomKept()
	k := keptKey{r.Hosp, r.Seq}
	old, there := rows[k]
	switch rand.IntN(7) {
	case 0:
		said := "Insert " + shown(r)
		err := db.Tx(ctx, func(tx *orm.DB) error { return orm.Insert(ctx, tx, &r) })
		if there {
			if err == nil {
				return said, errors.New("a second row with the key")
			}
			return said + " refused", nil
		}
		rows[k] = inserted(r)
		return said, err
	case 1:
		list, clash := []keptRow{}, false
		seen := map[keptKey]bool{}
		for range 1 + rand.IntN(5) {
			r := randomKept()
			k := keptKey{r.Hosp, r.Seq}
			_, had := rows[k]
			clash = clash || had || seen[k]
			seen[k] = true
			list = append(list, r)
		}
		said := fmt.Sprintf("InsertAll of %d, clash %t", len(list), clash)
		err := db.Tx(ctx, func(tx *orm.DB) error { return orm.InsertAll(ctx, tx, list) })
		if clash {
			if err == nil {
				return said, errors.New("a second row with a key")
			}
			return said, nil
		}
		for _, r := range list {
			rows[keptKey{r.Hosp, r.Seq}] = inserted(r)
		}
		return said, err
	case 2:
		var list []keptRow
		for range 1 + rand.IntN(6) {
			r := randomKept()
			if !slices.ContainsFunc(list, func(o keptRow) bool { return o.Hosp == r.Hosp && o.Seq == r.Seq }) {
				list = append(list, r)
			}
		}
		c, how := orm.OnConflict("seq", "hosp"), rand.IntN(3)
		c = []*orm.Conflict{c.DoNothing(), c.DoUpdateAll(), c.DoUpdate("n", "text")}[how]
		said := fmt.Sprintf("UpsertAll %d of", how)
		for _, r := range list {
			said += " " + shown(r)
			k := keptKey{r.Hosp, r.Seq}
			had, there := rows[k]
			switch {
			case !there:
				rows[k] = inserted(r)
			case how == 1:
				had.N, had.Text, had.Status, had.Rev = r.N, r.Text, cmp.Or(r.Status, "new"), had.Rev+1
				rows[k] = had
			case how == 2:
				had.N, had.Text, had.Rev = r.N, r.Text, had.Rev+1
				rows[k] = had
			}
		}
		return said, orm.UpsertAll(ctx, db, list, c)
	case 3:
		r.Rev = old.Rev
		if there && rand.IntN(4) == 0 {
			r.Rev++
		}
		stale := !there || r.Rev != old.Rev
		columns, all := []string{"n", "status"}, rand.IntN(2) == 0
		if all {
			columns = []string{orm.All}
		}
		said := fmt.Sprintf("Update %v of %s, stale %t", columns, shown(r), stale)
		n, err := orm.Update(ctx, db, &r, columns...)
		if stale {
			if !errors.Is(err, orm.ErrStale) {
				return said, fmt.Errorf("not stale: %w", err)
			}
			return said, nil
		}
		if err == nil && (n != 1 || r.Rev != old.Rev+1) {
			err = fmt.Errorf("%d changed, version %d after %d", n, r.Rev, old.Rev)
		}
		old.N, old.Status, old.Rev = r.N, r.Status, old.Rev+1
		if all {
			old.Text = r.Text
		}
		rows[k] = old
		return said, err
	case 4:
		add := rand.Int64N(4)
		said := fmt.Sprintf("UpdateWhere n+%d of %s, n >= %d", add, r.Hosp, r.N)
		n, err := orm.UpdateWhere[keptRow](ctx, db, map[string]any{"n": orm.Expr("n + ?", add), "text": r.Text}, "hosp = ? AND n >= ?", r.Hosp, r.N)
		left := n
		for k, o := range rows {
			if o.Hosp == r.Hosp && o.N >= r.N {
				o.N, o.Text, o.Rev = o.N+add, r.Text, o.Rev+1
				rows[k] = o
				left--
			}
		}
		if err == nil && left != 0 {
			err = fmt.Errorf("%d changed, %d too many", n, left)
		}
		return said, err
	case 5:
		r.Rev = max(old.Rev, 1)
		said := "Delete " + shown(r)
		_, err := orm.Delete(ctx, db, &r)
		if !there {
			if !errors.Is(err, orm.ErrStale) {
				return said, fmt.Errorf("not stale: %w", err)
			}
			return said, nil
		}
		delete(rows, k)
		return said, err
	}
	in := []int64{r.Seq, r.N + 1}
	said := fmt.Sprintf("DeleteWhere %s %v", r.Hosp, in)
	n, err := orm.DeleteWhere[keptRow](ctx, db, "hosp = ? AND seq IN (?)", r.Hosp, in)
	for _, s := range slices.Compact(in) {
		if _, ok := rows[keptKey{r.Hosp, s}]; ok {
			delete(rows, keptKey{r.Hosp, s})
			n--
		}
	}
	if err == nil && n != 0 {
		err = fmt.Errorf("%d removed too many", n)
	}
	return said, err
}
