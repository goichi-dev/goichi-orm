package itest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"testing"
	"uuid"

	orm "github.com/goichi-dev/goichi-orm"
)

type relVisit struct {
	ID      int64
	Code    string    `orm:"size=20"`
	Patient uuid.UUID `orm:"size=36"`
}

func (relVisit) TableName() string { return "orm_rel_visits" }

type relOrder struct {
	ID      int64
	VisitID int64
	Code    string `orm:"size=20"`
	Status  string `orm:"size=10"`
}

func (relOrder) TableName() string { return "orm_rel_orders" }

type relPatient struct {
	ID   uuid.UUID `orm:"pk"`
	Name string    `orm:"size=50"`
}

func (relPatient) TableName() string { return "orm_rel_patients" }

func TestRelated(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		queries := 0
		repeats := 0
		db := orm.New(sqlDB, d, orm.OnQuery(func(orm.Query) { queries++ }), orm.OnRepeat(2, func(orm.Repeat) { repeats++ }))
		ctx := orm.WatchRepeats(context.Background())
		dropAll(t, db, "orm_rel_orders", "orm_rel_visits", "orm_rel_patients")
		if err := orm.AutoMigrate(ctx, db, relVisit{}, relOrder{}, relPatient{}); err != nil {
			t.Fatal(err)
		}
		if isMySQL(d) {
			mustExec(t, db, "ALTER TABLE orm_rel_orders MODIFY code VARCHAR(20) NOT NULL COLLATE utf8mb4_general_ci")
		}
		people := []relPatient{{uuid.NewV7(), "a"}, {uuid.NewV7(), "b"}}
		visits := []relVisit{{ID: 1, Code: "V1", Patient: people[0].ID}, {ID: 2, Code: "V2", Patient: people[1].ID}, {ID: 3, Code: "v3", Patient: people[0].ID}}
		orders := []relOrder{{ID: 1, VisitID: 2, Code: "V2", Status: "paid"}, {ID: 2, VisitID: 1, Code: "V1", Status: "paid"}, {ID: 3, VisitID: 2, Code: "V2", Status: "paid"},
			{ID: 4, VisitID: 2, Code: "V2", Status: "open"}, {ID: 5, VisitID: 9, Code: "V3", Status: "paid"}}
		if err := errors.Join(orm.InsertAll(ctx, db, people), orm.InsertAll(ctx, db, visits), orm.InsertAll(ctx, db, orders)); err != nil {
			t.Fatal(err)
		}
		visitID := func(v relVisit) int64 { return v.ID }
		orderVisit := func(o relOrder) int64 { return o.VisitID }

		queries = 0
		got, err := orm.Related(ctx, db, append(visits, visits...), visitID, orderVisit,
			"SELECT * FROM orm_rel_orders WHERE status = ? AND visit_id IN (?) ORDER BY id DESC", "paid")
		if err != nil || queries != 1 || len(got) != 2 {
			t.Fatal(got, queries, err)
		}
		ids := func(rows []relOrder) (out []int64) {
			for _, o := range rows {
				out = append(out, o.ID)
			}
			return out
		}
		if !slices.Equal(ids(got[1]), []int64{2}) || !slices.Equal(ids(got[2]), []int64{3, 1}) || got[3] != nil {
			t.Error(got)
		}
		names, err := orm.RelatedOne(ctx, db, visits, func(v relVisit) uuid.UUID { return v.Patient }, func(p relPatient) uuid.UUID { return p.ID },
			"SELECT * FROM orm_rel_patients WHERE id IN (?)")
		if err != nil || len(names) != 2 || names[visits[2].Patient].Name != "a" {
			t.Error(names, err)
		}
		if _, err := orm.RelatedOne(ctx, db, visits, visitID, orderVisit, "SELECT * FROM orm_rel_orders WHERE visit_id IN (?)"); err == nil {
			t.Error("two rows for one key passed")
		}

		queries = 0
		if got, err := orm.Related(ctx, db, []relVisit{}, visitID, orderVisit, "SELECT * FROM orm_rel_orders WHERE visit_id IN (?)"); err != nil || got == nil || len(got) != 0 || queries != 0 {
			t.Error(got, queries, err)
		}

		code := func(v relVisit) string { return v.Code }
		byCode, err := orm.Related(ctx, db, visits, code, func(o relOrder) string { return o.Code }, "SELECT * FROM orm_rel_orders WHERE code IN (?)")
		if d == orm.Postgres {
			if err != nil || len(byCode) != 2 || len(byCode["V2"]) != 3 {
				t.Error(byCode, err)
			}
		} else if err == nil {
			t.Error("v3 matched V3 and nothing was said")
		}
		if _, err := orm.Related(ctx, db, visits, visitID, orderVisit, "SELECT * FROM orm_rel_orders WHERE visit_id IN (?) AND status = ?", "paid"); err == nil {
			t.Error("the list went to a placeholder for one value")
		}

		many := make([]relVisit, 25000)
		for i := range many {
			many[i].ID = int64(i + 1)
		}
		queries, repeats = 0, 0
		got, err = orm.Related(orm.WatchRepeats(ctx), db, many, visitID, orderVisit, "SELECT * FROM orm_rel_orders WHERE visit_id IN (?)")
		if err != nil || queries != 3 || repeats != 0 || fmt.Sprint(len(got), len(got[2]), len(got[9])) != "3 3 1" {
			t.Error(len(got), queries, repeats, err)
		}
	})
}
