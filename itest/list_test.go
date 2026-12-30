package itest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"
	"uuid"

	orm "github.com/goichi-dev/goichi-orm"
)

type listPatient struct {
	ID    int64
	Name  string  `orm:"size=50"`
	Hosp  string  `orm:"size=5"`
	Phone *string `orm:"size=20"`
	Born  orm.Date
	OK    bool `orm:"ok"`
}

func (listPatient) TableName() string { return "orm_list" }

func TestList(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_list")
		if err := orm.AutoMigrate(ctx, db, listPatient{}); err != nil {
			t.Fatal(err)
		}
		phone := "081"
		var rows []listPatient
		for i := range 25 {
			p := listPatient{Name: fmt.Sprintf("n%d", i%3), Hosp: "10001", Born: orm.NewDate(1990, time.January, 1+i), OK: i%2 == 0}
			if i >= 20 {
				p.Hosp, p.Phone = "10002", &phone
			}
			rows = append(rows, p)
		}
		rows[3].Name, rows[4].Name = "50%", "ใจดี"
		if err := orm.InsertAll(ctx, db, rows); err != nil {
			t.Fatal(err)
		}
		for what, c := range map[string]struct {
			add  func(f *orm.Filter)
			want int64
		}{
			"all":        {func(*orm.Filter) {}, 25},
			"Eq":         {func(f *orm.Filter) { f.Eq("hosp", "10002") }, 5},
			"Eq bool":    {func(f *orm.Filter) { f.Eq("ok", true) }, 13},
			"NotEq":      {func(f *orm.Filter) { f.NotEq("hosp", "10002") }, 20},
			"In":         {func(f *orm.Filter) { f.In("hosp", []string{"10002", "x"}) }, 5},
			"NotIn":      {func(f *orm.Filter) { f.NotIn("hosp", []string{"10001"}) }, 5},
			"IsNull":     {func(f *orm.Filter) { f.IsNull("phone") }, 20},
			"IsNotNull":  {func(f *orm.Filter) { f.IsNotNull("phone") }, 5},
			"phone":      {func(f *orm.Filter) { f.Eq("phone", &phone) }, 5},
			"Date range": {func(f *orm.Filter) { f.Gte("born", orm.NewDate(1990, 1, 5)); f.Lt("born", orm.NewDate(1990, 1, 8)) }, 3},
			"Gt Lte":     {func(f *orm.Filter) { f.Gt("born", orm.NewDate(1990, 1, 5)); f.Lte("born", orm.NewDate(1990, 1, 8)) }, 3},
			"Contains %": {func(f *orm.Filter) { f.Contains("name", "%") }, 1},
			"Contains":   {func(f *orm.Filter) { f.Contains("name", "จดี") }, 1},
			"StartsWith": {func(f *orm.Filter) { f.StartsWith("name", "50") }, 1},
			"none":       {func(f *orm.Filter) { f.Eq("hosp", "x") }, 0},
		} {
			var f orm.Filter
			c.add(&f)
			n, err := orm.Count[listPatient](ctx, db, f)
			if err != nil || n != c.want {
				t.Errorf("%s: Count %d %v, want %d", what, n, err, c.want)
			}
			if ok, err := orm.Exists[listPatient](ctx, db, f); err != nil || ok != (c.want > 0) {
				t.Errorf("%s: Exists %t %v", what, ok, err)
			}
			if got, err := orm.List[listPatient](ctx, db, orm.Sort("", "id"), orm.NoLimit, f); err != nil || int64(len(got)) != c.want {
				t.Errorf("%s: List %d %v", what, len(got), err)
			}
		}

		all, err := orm.List[listPatient](ctx, db, orm.Sort("name,id", "name", "id"), orm.NoLimit)
		if err != nil {
			t.Fatal(err)
		}
		var paged, scrolled []listPatient
		for page := 1; page <= 4; page++ {
			got, total, err := orm.ListPage[listPatient](ctx, db, orm.Sort("name", "name"), page, 7)
			if err != nil || total != 25 {
				t.Fatalf("page %d: %d %v", page, total, err)
			}
			paged = append(paged, got...)
		}
		for cursor := ""; ; {
			p := orm.CursorPage[listPatient](orm.Sort("name", "name"), cursor)
			got, err := orm.List[listPatient](ctx, db, p.Order(), 7, p.After())
			if err != nil {
				t.Fatal(err)
			}
			scrolled = append(scrolled, got...)
			if cursor, err = p.Next(got, 7); err != nil {
				t.Fatal(err)
			}
			if cursor == "" {
				break
			}
		}
		same := func(a, b listPatient) bool { return a.ID == b.ID }
		if !slices.EqualFunc(all, paged, same) || !slices.EqualFunc(all, scrolled, same) {
			t.Error("the pages are not the list")
		}
		if got, total, err := orm.ListPage[listPatient](ctx, db, orm.Sort("", "id"), 9, 7); err != nil || len(got) != 0 || total != 25 {
			t.Errorf("past the end: %d of %d %v", len(got), total, err)
		}

		some, err := orm.FindAll[listPatient](ctx, db, []int64{all[5].ID, all[2].ID, all[5].ID, 1 << 40})
		if err != nil || len(some) != 2 {
			t.Errorf("FindAll: %v %v", some, err)
		}
		if p, err := orm.One[listPatient](ctx, db, orm.Where("name = ?", "50%")); err != nil || p.Name != "50%" {
			t.Errorf("One: %+v %v", p, err)
		}
		if _, err := orm.One[listPatient](ctx, db, orm.Where("hosp = ?", "10001")); !errors.Is(err, orm.ErrManyRows) {
			t.Errorf("One of many: %v", err)
		}
		if _, err := orm.One[listPatient](ctx, db, orm.Where("hosp = ?", "x")); !errors.Is(err, sql.ErrNoRows) {
			t.Errorf("One of none: %v", err)
		}
		var f orm.Filter
		f.IsNotNull("phone")
		if n, err := orm.UpdateWhere[listPatient](ctx, db, map[string]any{"hosp": "10003"}, "?", f); err != nil || n != 5 {
			t.Errorf("UpdateWhere: %d %v", n, err)
		}
		if n, err := orm.DeleteWhere[listPatient](ctx, db, "?", f); err != nil || n != 5 {
			t.Errorf("DeleteWhere: %d %v", n, err)
		}
	})
}

type listDay struct {
	ID  uuid.UUID
	Day orm.Date
	At  orm.TimeOfDay
}

func (listDay) TableName() string { return "orm_list_days" }

func TestListByUUIDAndDate(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_list_days")
		if err := orm.AutoMigrate(ctx, db, listDay{}); err != nil {
			t.Fatal(err)
		}
		rows := make([]listDay, 4)
		for i := range rows {
			rows[i] = listDay{Day: orm.NewDate(2026, time.December, 20+i), At: orm.NewTimeOfDay(8+i, 30, 0)}
		}
		if err := orm.InsertAll(ctx, db, rows); err != nil {
			t.Fatal(err)
		}
		all, err := orm.List[listDay](ctx, db, orm.Sort("", "day"), orm.NoLimit)
		if err != nil || len(all) != 4 {
			t.Fatalf("%v %v", all, err)
		}
		if got, err := orm.FindAll[listDay](ctx, db, []uuid.UUID{all[1].ID, all[3].ID}); err != nil || len(got) != 2 {
			t.Errorf("FindAll: %v %v", got, err)
		}
		if got, err := orm.FindAll[listDay](ctx, db, []string{all[0].ID.String()}); err == nil {
			t.Errorf("FindAll by text: %v", got)
		}
		var f orm.Filter
		f.Eq("id", all[2].ID)
		f.Eq("day", "2026-12-22")
		f.Lte("at", "10:30:00")
		if n, err := orm.DeleteWhere[listDay](ctx, db, "@f", map[string]any{"f": f}); err != nil || n != 1 {
			t.Errorf("DeleteWhere: %d %v", n, err)
		}
	})
}
