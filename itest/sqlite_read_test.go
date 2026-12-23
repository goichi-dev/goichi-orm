package itest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
	"uuid"

	orm "github.com/goichi-dev/goichi-orm"
)

type liteCard struct {
	ID    uuid.UUID
	Owner string
	Born  orm.Date
	Open  *orm.TimeOfDay
	Data  orm.JSON[[]int]
	Blob  []byte
	At    sql.Null[time.Time]
	N     uint64
}

func (liteCard) TableName() string { return "lite_cards" }

func TestSQLiteReadsWithoutSQL(t *testing.T) {
	ctx := context.Background()
	db, _ := openSQLite(t)
	mustExec(t, db, "CREATE TABLE lite_cards (id TEXT PRIMARY KEY, owner TEXT NOT NULL, born TEXT NOT NULL, open TEXT, data TEXT NOT NULL, blob BLOB, at TEXT, n INTEGER NOT NULL) STRICT, WITHOUT ROWID")
	open := orm.NewTimeOfDay(8, 30, 0)
	at := time.Now().Truncate(time.Microsecond)
	var cards []liteCard
	for i := range 9 {
		cards = append(cards, liteCard{Owner: fmt.Sprintf("o%d", i%3), Born: orm.NewDate(1990, 1, i+1), Data: orm.NewJSON([]int{i}), Blob: []byte{0, byte(i)}, N: uint64(i)})
	}
	cards[4].Open, cards[4].At = &open, sql.Null[time.Time]{V: at, Valid: true}
	if err := orm.InsertAll(ctx, db, cards); err != nil {
		t.Fatal(err)
	}
	c, err := orm.Find[liteCard](ctx, db, cards[4].ID)
	if err != nil || c.ID != cards[4].ID || c.Born != cards[4].Born || *c.Open != open || c.Data.V[0] != 4 || c.Blob[1] != 4 || !c.At.V.Equal(at) {
		t.Fatalf("Find %+v %v", c, err)
	}
	if _, err := orm.Find[liteCard](ctx, db, uuid.New()); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	some, err := orm.FindAll[liteCard](ctx, db, []uuid.UUID{cards[1].ID, cards[2].ID})
	if err != nil || len(some) != 2 {
		t.Fatalf("FindAll %d %v", len(some), err)
	}
	o := orm.Sort("-born", "born")
	rows, total, err := orm.ListPage[liteCard](ctx, db, o, 2, 2, orm.Where("owner = ?", "o1"))
	if err != nil || total != 3 || len(rows) != 1 || rows[0].N != 1 {
		t.Fatalf("ListPage %d %d %v", len(rows), total, err)
	}
	var f orm.Filter
	f.Gte("born", orm.NewDate(1990, 1, 3))
	f.Lte("at", at)
	one, err := orm.One[liteCard](ctx, db, f)
	if err != nil || one.N != 4 {
		t.Fatalf("One %+v %v", one, err)
	}
	if n, err := orm.Count[liteCard](ctx, db, orm.Where("n = ?", 1)); err != nil || n != 1 {
		t.Fatalf("Count %d %v", n, err)
	}
	if ok, err := orm.Exists[liteCard](ctx, db, orm.Where("n = ?", 100)); err != nil || ok {
		t.Fatalf("Exists %v %v", ok, err)
	}
	g := orm.GroupBy("owner", "owner")
	report, err := orm.Select[map[string]any](ctx, db, "SELECT ?, SUM(n) AS total FROM lite_cards GROUP BY ? ORDER BY owner", g, g)
	if err != nil || len(report) != 3 || report[2]["owner"] != "o2" || report[2]["total"] != int64(15) {
		t.Fatalf("GroupBy %v %v", report, err)
	}
	m, err := orm.Get[map[string]any](ctx, db, "SELECT owner, blob, at, NULL AS empty FROM lite_cards WHERE n = 4")
	if _, isBlob := m["blob"].([]byte); err != nil || !isBlob || m["empty"] != nil || m["at"] != at.UTC().Format("2006-01-02 15:04:05.000000") {
		t.Fatalf("map %#v %v", m, err)
	}
	var unknown orm.Filter
	unknown.Eq("no_such_column", "no_such_column")
	if n, err := orm.Get[int64](ctx, db, "SELECT COUNT(*) FROM lite_cards WHERE ?", unknown); err == nil || !strings.Contains(err.Error(), "no_such_column") {
		t.Fatalf("a column that does not exist was read as text: %d %v", n, err)
	}
	if n, err := orm.DeleteWhere[liteCard](ctx, db, "born < ?", orm.NewDate(1990, 1, 3)); err != nil || n != 2 {
		t.Fatalf("DeleteWhere %d %v", n, err)
	}
	if n, err := orm.Delete(ctx, db, &cards[8]); err != nil || n != 1 {
		t.Fatalf("Delete %d %v", n, err)
	}
}
