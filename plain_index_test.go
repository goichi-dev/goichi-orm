package orm

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

type eventRow struct {
	ID      int64
	Hosp    string `orm:"size=10"`
	HID     string `orm:"size=20"`
	Hns     string `orm:"type=jsonb"`
	Ward    *string
	Applied *string
}

func (eventRow) TableName() string { return "public.events" }

func (eventRow) Indexes() []Index {
	return []Index{
		NewIndex("events_applied_idx", Col("applied")).Where("applied IS NULL"),
		NewIndex("events_hns_idx", Col("hns").Ops("jsonb_path_ops")).Using("gin"),
		NewIndex("events_hid_idx", Col("hosp"), SQL("length(hid)").Desc(), Col("hid")),
		NewIndex("events_lower_idx", Lower("hid")),
		UniqueIndex("events_ward_idx", Col("hosp"), SQL("COALESCE(ward, '')")).Where("hns ?? 'a'"),
		UniqueIndex("events_like_idx", Col("hid").Ops("varchar_pattern_ops")),
	}
}

func TestDraftPlainIndexes(t *testing.T) {
	m, err := modelOf(reflect.TypeFor[eventRow]())
	if err != nil {
		t.Fatal(err)
	}
	draft := func(d Dialect) (string, string) {
		dr := &draft{d: d}
		for i, u := range m.uniques {
			if !u.pk {
				dr.createUnique(m, i)
			}
		}
		for i := range m.indexes {
			dr.createIndex(m, i)
		}
		return strings.Join(dr.stmts, "\n"), strings.Join(dr.todos, "\n")
	}
	got, todos := draft(Postgres)
	want := `CREATE UNIQUE INDEX "events_like_idx" ON "public"."events" ("hid" varchar_pattern_ops)
CREATE INDEX "events_applied_idx" ON "public"."events" ("applied") WHERE applied IS NULL
CREATE INDEX "events_hns_idx" ON "public"."events" USING gin ("hns" jsonb_path_ops)
CREATE INDEX "events_hid_idx" ON "public"."events" ("hosp", (length(hid)) DESC, "hid")
CREATE INDEX "events_lower_idx" ON "public"."events" (lower("hid"))
CREATE UNIQUE INDEX "events_ward_idx" ON "public"."events" ("hosp", (COALESCE(ward, ''))) WHERE hns ? 'a'`
	if got != want || todos != "" {
		t.Errorf("got\n%s\n%s", got, todos)
	}
	got, todos = draft(MySQL)
	want = "CREATE INDEX `events_hid_idx` ON `public`.`events` (`hosp`, (length(hid)) DESC, `hid`)\nCREATE INDEX `events_lower_idx` ON `public`.`events` ((LOWER(`hid`)))"
	if got != want {
		t.Errorf("got\n%s", got)
	}
	for _, s := range []string{"events_applied_idx (applied) WHERE applied IS NULL has a condition", "events_hns_idx is of type gin", "events_ward_idx (hosp, (COALESCE(ward, ''))) WHERE hns ?? 'a' has a condition", "events_like_idx (hid varchar_pattern_ops) has an operator class"} {
		if !strings.Contains(todos, s) {
			t.Errorf("no TODO %q in\n%s", s, todos)
		}
	}
	if got, todos = draft(MariaDB); got != "" || strings.Count(todos, "which MariaDB does not have; add a generated column") != 2 {
		t.Errorf("MariaDB\n%s\n%s", got, todos)
	}
	if got, _ = draft(SQLite); !strings.Contains(got, "(`hosp`, (length(hid)) DESC, `hid`)") || !strings.Contains(got, "WHERE applied IS NULL") || strings.Contains(got, "_ops") {
		t.Errorf("SQLite\n%s", got)
	}
}

func TestUpsertAndExpressionIndex(t *testing.T) {
	ctx := context.Background()
	q := &captured{}
	row := eventRow{Hosp: "1", HID: "2", Hns: "{}"}
	if err := Upsert(ctx, New(q, Postgres), &row, OnConflictIndex("events_ward_idx").DoNothing()); err == nil || !strings.Contains(err.Error(), "cannot tell whether two rows are alike") || q.query != "" {
		t.Error(err, q.query)
	}
	if err := Upsert(ctx, New(q, Postgres), &row, OnConflictIndex("events_hid_idx").DoNothing()); err == nil || !strings.Contains(err.Error(), "declares no unique index") || q.query != "" {
		t.Error(err, q.query)
	}
	if _ = Upsert(ctx, New(q, Postgres), &row, OnConflict("hid").DoNothing()); !strings.Contains(q.query, `ON CONFLICT ("hid") DO NOTHING`) {
		t.Error(q.query)
	}
	*q = captured{}
	if err := Upsert(ctx, New(q, MySQL), &row, OnConflict("hid").DoNothing()); err == nil || !strings.Contains(err.Error(), "events_ward_idx") || q.query != "" {
		t.Error(err, q.query)
	}
}

type badIndex struct {
	ID   int64
	Code string
	Name string
}

func (badIndex) TableName() string { return "bad_index" }

var badIndexes []Index

func (badIndex) Indexes() []Index { return badIndexes }

func TestIndexMistakes(t *testing.T) {
	for want, ix := range map[string]Index{
		"needs a name":               NewIndex("", Col("code")),
		"needs a name and columns":   NewIndex("x"),
		"no column":                  NewIndex("x", Col("cod")),
		"without an expression":      NewIndex("x", SQL(" ")),
		"is not an index type":       NewIndex("x", Col("code")).Using("gni"),
		"or is given twice":          NewIndex("x", Col("code")).Using("gin", "gin"),
		"a unique index is a btree":  UniqueIndex("x", Col("code")).Using("gin"),
		"not the name of an operato": NewIndex("x", Col("code").Ops("a) WHERE (1=1")),
		"an operator class of its":   NewIndex("x", Col("code").Ops("gin_trgm_ops")).Using("trgm"),
		"only a btree index has an":  NewIndex("x", Col("code").Desc()).Using("gin"),
	} {
		badIndexes = []Index{ix}
		if m := buildModel(reflect.TypeFor[badIndex]()); m.err == nil || !strings.Contains(m.err.Error(), want) {
			t.Errorf("want %q, got %v", want, m.err)
		}
	}
	badIndexes = []Index{NewIndex("x", Col("code")), UniqueIndex("X", SQL("code || name"))}
	if m := buildModel(reflect.TypeFor[badIndex]()); m.err == nil || !strings.Contains(m.err.Error(), "declared twice") {
		t.Error(m.err)
	}
	for text, want := range map[string]string{
		"code, name":     "a , outside parentheses",
		"code; DROP":     "a ; outside parentheses",
		"code) , (name":  "parentheses do not match",
		"code -- x":      "a comment",
		"code || ?":      "takes no placeholder",
		"code || $1":     "takes no placeholder",
		"code || 'x":     "unterminated",
		"f(code, name)":  "",
		"code || ', ;'":  "",
		"code ->> 'a??'": "",
	} {
		for _, part := range []bool{true, false} {
			ix := NewIndex("x", SQL(Unsafe(text)))
			if !part {
				ix = NewIndex("x", Col("code")).Where(Unsafe(text))
			}
			badIndexes = []Index{ix}
			m := buildModel(reflect.TypeFor[badIndex]())
			if m.err != nil {
				t.Fatal(m.err)
			}
			dr := &draft{d: Postgres}
			dr.createIndex(m, 0)
			if todo := strings.Join(dr.todos, ""); (want == "") != (todo == "") || !strings.Contains(todo, want) || (want == "") == (len(dr.stmts) == 0) {
				t.Errorf("%q: %v %q", text, dr.stmts, todo)
			}
		}
	}
	badIndexes = nil
}
