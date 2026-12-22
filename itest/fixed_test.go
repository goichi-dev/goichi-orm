package itest

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type fixedV1 struct {
	ID     int64  `orm:"pk"`
	Status string `orm:"size=20,oneof=waiting 'it''s, ok' เสร็จ"`
	Level  int    `orm:"oneof=-1 0 1"`
	Kind   string `orm:"enum=opd 'i p, d' ไทย"`
}

func (fixedV1) TableName() string { return "orm_fixed" }

type fixedV2 struct {
	ID     int64   `orm:"pk"`
	Status string  `orm:"size=20,oneof=waiting 'it''s, ok' เสร็จ"`
	Level  int     `orm:"oneof=-1 0 1"`
	Kind   string  `orm:"enum=opd 'i p, d' ไทย"`
	Extra  *string `orm:"size=20,oneof=a b"`
	Prio   *string `orm:"enum=low high"`
}

func (fixedV2) TableName() string { return "orm_fixed" }

type fixedDrift struct {
	ID     int64  `orm:"pk"`
	Status string `orm:"size=20,oneof=waiting"`
	Level  int    `orm:"oneof=-1 0 1 2"`
	Kind   string `orm:"enum=opd"`
	Extra  *string
	Prio   *string
}

func (fixedDrift) TableName() string { return "orm_fixed" }

type growV1 struct {
	ID   int64  `orm:"pk"`
	Kind string `orm:"enum=b d"`
	Days int    `orm:"check=days >= 0"`
}

func (growV1) TableName() string { return "orm_grow" }

type growV2 struct {
	ID   int64  `orm:"pk"`
	Kind string `orm:"enum=a b c d e"`
	Days int    `orm:"check=days >= 0"`
	More int    `gorm:"default:1;check:orm_grow_more_ck,more <> 5"`
}

func (growV2) TableName() string { return "orm_grow" }

func TestEnumGrowsAndChecks(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		clean := func() {
			_, _ = db.Exec(ctx, "DROP TABLE IF EXISTS orm_grow")
			if isPostgres(d) {
				_, _ = db.Exec(ctx, "DROP TYPE IF EXISTS orm_grow_kind_enum")
			}
		}
		clean()
		defer clean()
		if err := orm.AutoMigrate(ctx, db, growV1{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Insert(ctx, db, &growV1{Kind: "b", Days: -1}); err == nil {
			t.Error("days = -1 was written")
		}
		if !isPostgres(d) {
			if err := orm.AutoMigrate(ctx, db, growV2{}); err == nil {
				t.Error("an ENUM column was changed")
			}
			mustExec(t, db, "ALTER TABLE orm_grow MODIFY kind ENUM('a','b','c','d','e') NOT NULL")
		}
		if err := orm.AutoMigrate(ctx, db, growV2{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, growV2{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.InsertAll(ctx, db, []growV2{{Kind: "e"}, {Kind: "a"}, {Kind: "c"}, {Kind: "b"}, {Kind: "d"}}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Insert(ctx, db, &growV2{Kind: "a", More: 5}); err == nil {
			t.Error("more = 5 was written")
		}
		got, err := orm.Select[string](ctx, db, "SELECT kind FROM orm_grow ORDER BY kind")
		if err != nil || strings.Join(got, "") != "abcde" {
			t.Errorf("got %q %v", got, err)
		}
	})
}

func TestFixedValues(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		clean := func() {
			_, _ = db.Exec(ctx, "DROP TABLE IF EXISTS orm_fixed")
			if isPostgres(d) {
				_, _ = db.Exec(ctx, "DROP TYPE IF EXISTS orm_fixed_kind_enum, orm_fixed_prio_enum")
			}
		}
		clean()
		defer clean()
		if err := orm.AutoMigrate(ctx, db, fixedV1{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, fixedV1{}); err != nil {
			t.Fatal(err)
		}
		rows := []fixedV1{{Status: "waiting", Level: -1, Kind: "opd"}, {Status: "it's, ok", Level: 0, Kind: "i p, d"}, {Status: "เสร็จ", Level: 1, Kind: "ไทย"}}
		if err := orm.InsertAll(ctx, db, rows); err != nil {
			t.Fatal(err)
		}
		got, err := orm.Select[fixedV1](ctx, db, "SELECT * FROM orm_fixed WHERE kind IN (?) AND status = ? ORDER BY id", []string{"opd", "ไทย"}, "เสร็จ")
		if err != nil || len(got) != 1 || got[0].Kind != "ไทย" {
			t.Fatalf("got %+v %v", got, err)
		}
		for _, bad := range []fixedV1{{Status: "x", Kind: "opd"}, {Status: "waiting", Level: 5, Kind: "opd"}, {Status: "waiting", Kind: "x"}} {
			if err := orm.Insert(ctx, db, &bad); err == nil {
				t.Errorf("%+v was written", bad)
			}
		}
		if err := orm.AutoMigrate(ctx, db, fixedV2{}); err != nil {
			t.Fatal(err)
		}
		if plan, err := orm.AutoMigratePlan(ctx, db, fixedV2{}); err != nil || len(plan) != 0 {
			t.Fatalf("plan %q %v", plan, err)
		}
		if err := orm.Check(ctx, db, fixedV2{}); err != nil {
			t.Fatal(err)
		}
		no, high := "z", "high"
		if err := orm.Insert(ctx, db, &fixedV2{Status: "waiting", Kind: "opd", Extra: &no}); err == nil {
			t.Error("extra = z was written")
		}
		if err := orm.Insert(ctx, db, &fixedV2{Status: "waiting", Kind: "opd", Prio: &high}); err != nil {
			t.Error(err)
		}
		err = orm.Check(ctx, db, fixedDrift{})
		if err == nil {
			t.Fatal("Check found nothing")
		}
		for _, want := range []string{"constraint orm_fixed_status_check", "constraint orm_fixed_level_check", "the enum of column kind"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("no %q in %v", want, err)
			}
		}
		if err := orm.AutoMigrate(ctx, db, fixedDrift{}); err == nil {
			t.Error("AutoMigrate passed over lists that differ")
		}
	})
}
