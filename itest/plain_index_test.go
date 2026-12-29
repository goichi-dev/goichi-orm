package itest

import (
	"context"
	"errors"
	"strings"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type plainEvent struct {
	ID      int64
	Hosp    string  `orm:"size=10"`
	HID     string  `orm:"size=20"`
	Ward    *string `orm:"size=20"`
	Applied *string `orm:"size=20"`
}

func (plainEvent) TableName() string { return "orm_plain_events" }

func (plainEvent) Indexes() []orm.Index {
	return []orm.Index{
		orm.NewIndex("orm_plain_events_hid_idx", orm.Col("hosp"), orm.SQL("length(hid)").Desc(), orm.Col("hid")),
		orm.NewIndex("orm_plain_events_lower_idx", orm.Lower("hid")),
		orm.UniqueIndex("orm_plain_events_ward_idx", orm.Col("hosp"), orm.SQL("COALESCE(ward, '')")),
	}
}

type partialEvent struct {
	ID      int64
	HID     string  `orm:"size=20"`
	Applied *string `orm:"size=20"`
}

func (partialEvent) TableName() string { return "orm_partial_events" }

func (partialEvent) Indexes() []orm.Index {
	return []orm.Index{orm.NewIndex("orm_partial_events_applied_idx", orm.Col("applied")).Where("applied IS NULL")}
}

type pgEvent struct {
	ID   int64
	HID  string `orm:"size=20"`
	Hns  string `orm:"type=jsonb"`
	Name string `orm:"size=50"`
}

func (pgEvent) TableName() string { return "orm_pg_events" }

func (pgEvent) Indexes() []orm.Index {
	return []orm.Index{
		orm.NewIndex("orm_pg_events_hns_idx", orm.Col("hns").Ops("jsonb_path_ops")).Using("gin"),
		orm.NewIndex("orm_pg_events_hid_idx", orm.Col("hid").Ops("varchar_pattern_ops")).Where("hns ?? 'a'"),
		orm.NewIndex("orm_pg_events_word_idx", orm.SQL("to_tsvector('simple', name)")).Using("gin"),
		orm.NewIndex("orm_pg_events_name_idx", orm.SQL("lower(name)").Ops("pg_catalog.text_pattern_ops").Desc()),
	}
}

func TestPlainIndexes(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		ctx, d := context.Background(), db.Dialect()
		dropAll(t, db, "orm_plain_events", "orm_partial_events", "orm_pg_events")
		todo := func(row any, want string, n int) {
			t.Helper()
			text, err := orm.Draft(ctx, db, row)
			if err != nil || strings.Count(text, want) != n {
				t.Fatalf("want %d of %q in %q %v", n, want, text, err)
			}
		}
		if byAnyKey(d) {
			todo(partialEvent{}, "no partial indexes", 1)
		} else {
			makeTables(t, db, partialEvent{})
			if err := orm.Check(ctx, db, partialEvent{}); err != nil {
				t.Fatal(err)
			}
		}
		if d == orm.MariaDB {
			todo(plainEvent{}, "which MariaDB does not have", 3)
			return
		}
		makeTables(t, db, plainEvent{})
		if err := orm.Check(ctx, db, plainEvent{}); err != nil {
			t.Fatalf("after AutoMigrate: %v", err)
		}
		if plan, err := orm.AutoMigratePlan(ctx, db, plainEvent{}); err != nil || len(plan) != 0 {
			t.Fatalf("plan after %q %v", plan, err)
		}
		if err := orm.Insert(ctx, db, &plainEvent{Hosp: "1", HID: "a"}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Insert(ctx, db, &plainEvent{Hosp: "1", HID: "b"}); !errors.Is(err, orm.ErrDuplicate) {
			t.Fatalf("two rows without a ward: %v", err)
		}

		if d == orm.D1 {
			return
		}
		on := ""
		if byAnyKey(d) {
			on = " ON orm_plain_events"
		}
		wrong := func(row any, table, name string, bodies ...string) {
			t.Helper()
			for _, body := range bodies {
				mustExec(t, db, "DROP INDEX "+name+on)
				if body != "" {
					mustExec(t, db, "CREATE INDEX "+name+" ON "+table+" "+body)
				}
				if err := orm.Check(ctx, db, row); err == nil || !strings.Contains(err.Error(), name) {
					t.Errorf("%s as %q: %v", name, body, err)
				}
				if body != "" {
					mustExec(t, db, "DROP INDEX "+name+on)
				}
				if err := orm.AutoMigrate(ctx, db, row); err != nil {
					t.Fatal(err)
				}
			}
		}
		wrong(plainEvent{}, "orm_plain_events", "orm_plain_events_hid_idx", "", "(hosp, (length(hid)), hid)", "(hosp, hid)", "(hosp, hid, (length(hid)) DESC)")
		if !byAnyKey(d) {
			wrong(partialEvent{}, "orm_partial_events", "orm_partial_events_applied_idx", "", "(applied)", "(hid) WHERE applied IS NULL")
		}
		mustExec(t, db, "DROP INDEX orm_plain_events_ward_idx"+on)
		mustExec(t, db, "CREATE INDEX orm_plain_events_ward_idx ON orm_plain_events (hosp, (COALESCE(ward, '')))")
		if err := orm.Check(ctx, db, plainEvent{}); err == nil || !strings.Contains(err.Error(), "orm_plain_events_ward_idx") {
			t.Errorf("an index that is not unique: %v", err)
		}

		if d != orm.Postgres {
			return
		}
		if err := orm.AutoMigrate(ctx, db, pgEvent{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, pgEvent{}); err != nil {
			t.Fatal(err)
		}
		wrong(pgEvent{}, "orm_pg_events", "orm_pg_events_hns_idx", "USING gin (hns)")
		wrong(pgEvent{}, "orm_pg_events", "orm_pg_events_hid_idx", "(hid) WHERE hns ?? 'a'")
		wrong(pgEvent{}, "orm_pg_events", "orm_pg_events_word_idx", "((to_tsvector('simple', name)))")
		wrong(pgEvent{}, "orm_pg_events", "orm_pg_events_name_idx", "(lower(name) DESC)")
	})
}
