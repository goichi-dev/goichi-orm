package itest

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type readVitals struct {
	Pulse int      `json:"pulse"`
	Tags  []string `json:"tags"`
}

type readVisit struct {
	Hosp   string `orm:"pk,size=5"`
	Seq    int64  `orm:"pk"`
	Name   string
	Vitals orm.JSON[readVitals]
	Extra  *orm.JSON[map[string]any]
}

func (readVisit) TableName() string { return "orm_read_visits" }

func TestFindGetEach(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_read_visits")
		if err := orm.AutoMigrate(ctx, db, readVisit{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, readVisit{}); err != nil {
			t.Error(err)
		}
		extra := orm.NewJSON(map[string]any{"quote": `a'b"c\d`, "thai": "ไทย"})
		rows := make([]readVisit, 500)
		for i := range rows {
			rows[i] = readVisit{Hosp: "10001", Seq: int64(i + 1), Name: "n", Vitals: orm.NewJSON(readVitals{Pulse: i, Tags: []string{"<a>", "?"}})}
		}
		rows[6].Extra = &extra
		if err := orm.InsertAll(ctx, db, rows); err != nil {
			t.Fatal(err)
		}

		got, err := orm.Find[readVisit](ctx, db, "10001", 7)
		if err != nil || got.Seq != 7 || got.Vitals.V.Pulse != 6 || got.Vitals.V.Tags[0] != "<a>" || got.Extra == nil || got.Extra.V["quote"] != `a'b"c\d` || got.Extra.V["thai"] != "ไทย" {
			t.Errorf("%+v %v", got, err)
		}
		if got, err := orm.Find[readVisit](ctx, db, "10001", 8); err != nil || got.Extra != nil {
			t.Error(got, err)
		}
		if _, err := orm.Find[readVisit](ctx, db, "10002", 7); !errors.Is(err, sql.ErrNoRows) {
			t.Error(err)
		}

		if got, err := orm.Get[readVisit](ctx, db, "SELECT * FROM orm_read_visits WHERE hosp = ?", "10001"); !errors.Is(err, orm.ErrManyRows) || got.Hosp != "" {
			t.Error(got, err)
		}
		if n, err := orm.Get[int64](ctx, db, "SELECT seq FROM orm_read_visits ORDER BY seq DESC LIMIT 1"); err != nil || n != 500 {
			t.Error(n, err)
		}

		sqlDB.SetMaxOpenConns(1)
		sum, turns := int64(0), 0
		for v, err := range orm.Each[readVisit](ctx, db, "SELECT * FROM orm_read_visits WHERE seq > ? ORDER BY seq", 100) {
			if err != nil {
				t.Fatal(err)
			}
			sum += v.Seq
			turns++
		}
		if turns != 400 || sum != 120200 {
			t.Error(turns, sum)
		}
		for v, err := range orm.Each[readVisit](ctx, db, "SELECT * FROM orm_read_visits ORDER BY seq") {
			if err != nil || v.Seq == 3 {
				break
			}
		}
		func() {
			defer func() { _ = recover() }()
			for range orm.Each[readVisit](ctx, db, "SELECT * FROM orm_read_visits") {
				panic("stop")
			}
		}()
		if sqlDB.Stats().InUse != 0 {
			t.Error("a loop kept its connection")
		}
		stop, cancel := context.WithCancel(ctx)
		defer cancel()
		turns = 0
		var last error
		for _, err := range orm.Each[readVisit](stop, db, "SELECT a.* FROM orm_read_visits a CROSS JOIN orm_read_visits b") {
			turns++
			last = err
			cancel()
		}
		if !errors.Is(last, context.Canceled) || turns >= 250000 {
			t.Errorf("cancelled after %d rows: %v", turns, last)
		}

		mustExec(t, db, "UPDATE orm_read_visits SET vitals = '{\"pulse\":\"secret\"}' WHERE seq = 9")
		if _, err := orm.Find[readVisit](ctx, db, "10001", 9); err == nil || strings.Contains(err.Error(), "secret") {
			t.Error(err)
		}
	})
}
