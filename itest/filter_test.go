package itest

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type filterPerson struct {
	ID        int64
	Name      string
	Hosp      string
	Email     *string
	CreatedAt time.Time
}

func (filterPerson) TableName() string { return "orm_filter_people" }

func TestFilterAndSort(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		createPeople(t, db, "orm_filter_people")
		at := time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC)
		mail := "x@example.com"
		people := []filterPerson{
			{1, "Anan", "10001", nil, at},
			{2, "Boon", "10001", &mail, at.Add(time.Hour)},
			{3, "Anan", "10002", nil, at.Add(2 * time.Hour)},
			{4, "Chai", "10001", nil, at.Add(3 * time.Hour)},
		}
		if err := orm.InsertAll(ctx, db, people); err != nil {
			t.Fatal(err)
		}
		ids := func(f orm.Filter, sort string) ([]int64, error) {
			return orm.Select[int64](ctx, db, "SELECT id FROM orm_filter_people WHERE ? ORDER BY ? LIMIT ?",
				f, orm.Sort(sort, "id", "name", "created_at"), 10)
		}
		filter := func(add func(f *orm.Filter)) orm.Filter {
			var f orm.Filter
			add(&f)
			return f
		}
		for _, tt := range []struct {
			name string
			f    orm.Filter
			sort string
			want []int64
		}{
			{"nothing", orm.Filter{}, "", []int64{1, 2, 3, 4}},
			{"nothing, descending", orm.Filter{}, "-created_at", []int64{4, 3, 2, 1}},
			{"two columns", orm.Filter{}, "name,-id", []int64{3, 1, 2, 4}},
			{"asc and desc", orm.Filter{}, "name asc,id DESC", []int64{3, 1, 2, 4}},
			{"one", filter(func(f *orm.Filter) { f.Where("hosp = ?", "10001") }), "-id", []int64{4, 2, 1}},
			{"or stays inside", filter(func(f *orm.Filter) {
				f.Where("name = ? OR email = ?", "Anan", mail)
				f.Where("hosp = ?", "10001")
			}), "id", []int64{1, 2}},
			{"list and null", filter(func(f *orm.Filter) {
				f.Where("id IN (?)", []int64{2, 3, 4})
				f.Where("email IS NULL")
			}), "id", []int64{3, 4}},
			{"text is a value", filter(func(f *orm.Filter) { f.Where("name = ?", `x' OR 1=1 -- \`) }), "id", []int64{}},
		} {
			got, err := ids(tt.f, tt.sort)
			if err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("%s: %v %v, want %v", tt.name, got, err, tt.want)
			}
		}
		if _, err := ids(orm.Filter{}, "email"); !errors.Is(err, orm.ErrSort) {
			t.Errorf("unlisted column: %v", err)
		}

		if _, err := orm.DeleteWhere[filterPerson](ctx, db, "?", orm.Filter{}); !errors.Is(err, orm.ErrNoCondition) {
			t.Errorf("delete with an empty filter: %v", err)
		}
		if n := count(t, db, "orm_filter_people"); n != 4 {
			t.Fatalf("%d rows left", n)
		}
		f := filter(func(f *orm.Filter) { f.Where("hosp = ?", "10001") })
		if n, err := orm.UpdateWhere[filterPerson](ctx, db, map[string]any{"name": "Dao"}, "id > ? AND ?", 1, f); err != nil || n != 2 {
			t.Errorf("update: %d %v", n, err)
		}
		if n, err := orm.DeleteWhere[filterPerson](ctx, db, "?", f); err != nil || n != 3 {
			t.Errorf("delete: %d %v", n, err)
		}
	})
}

func TestEscapeLike(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		createPeople(t, db, "orm_like_people")
		names := []string{`Anan`, `50% off`, `a_b`, `C:\temp`, `100`}
		for i, name := range names {
			mustExec(t, db, "INSERT INTO orm_like_people (id, name, hosp, created_at) VALUES (?, ?, ?, ?)", i+1, name, "10001", time.Now())
		}
		for _, tt := range []struct {
			text string
			want []int64
		}{
			{"%", []int64{2}}, {"_", []int64{3}}, {`\`, []int64{4}}, {"0% ", []int64{2}}, {"nan", []int64{1}}, {`\%`, []int64{}}, {"", []int64{1, 2, 3, 4, 5}},
		} {
			got, err := orm.Select[int64](ctx, db, "SELECT id FROM orm_like_people WHERE name LIKE ? ORDER BY id", "%"+orm.EscapeLike(tt.text)+"%")
			if err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("%q: %v %v, want %v", tt.text, got, err, tt.want)
			}
		}
	})
}
