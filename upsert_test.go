package orm

import (
	"context"
	"database/sql"
	"reflect"
	"strings"
	"testing"
	"time"
)

type opd struct {
	ID        int64
	Hospcode  string `db:"hospcode,unique=opd_visit"`
	VN        string `db:"vn,unique=opd_visit"`
	Email     string
	Note      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (opd) TableName() string { return "public.opd" }

func (opd) Indexes() []Index {
	return []Index{
		UniqueIndex("opd_email_idx", Lower("email")),
		UniqueIndex("opd_note_idx", Col("note")).Where("note <> ''"),
	}
}

type drug struct {
	Hospcode string `db:"hospcode,pk"`
	Code     string `db:"code,pk"`
	Name     string `orm:"unique"`
	Price    int
}

func (drug) TableName() string { return "drug" }

func rowsOf[T any](v ...T) []reflect.Value {
	out := make([]reflect.Value, len(v))
	for i := range v {
		out[i] = reflect.ValueOf(&v[i]).Elem()
	}
	return out
}

func TestUniques(t *testing.T) {
	m, err := modelOf(reflect.TypeFor[opd]())
	if err != nil {
		t.Fatal(err)
	}
	got := m.uniqueList()
	want := "primary key (id); opd_visit (hospcode, vn); opd_email_idx (LOWER(email)); opd_note_idx (note) WHERE note <> ''"
	if got != want {
		t.Fatalf("uniques\n got %s\nwant %s", got, want)
	}
}

func TestConflictTarget(t *testing.T) {
	m, _ := modelOf(reflect.TypeFor[opd]())
	newRow := rowsOf(opd{Hospcode: "1", VN: "a"})
	ok := map[string]*Conflict{
		"opd_visit":     OnConflict("vn", "hospcode").DoUpdate("note"),
		"opd_email_idx": OnConflictIndex("opd_email_idx").DoNothing(),
		"opd_note_idx":  OnConflictIndex("OPD_NOTE_IDX").DoUpdateAll(),
	}
	for name, c := range ok {
		target, err := m.conflictTarget(Postgres, c, newRow)
		if err != nil || target.name != name {
			t.Errorf("%s: got %v %v", name, target, err)
		}
	}
	bad := map[string]struct {
		d    Dialect
		c    *Conflict
		rows []reflect.Value
		want string
	}{
		"part of a unique":      {Postgres, OnConflict("hospcode").DoNothing(), newRow, "no primary key or unique index of orm.opd is exactly (hospcode); it has: primary key (id); opd_visit"},
		"superset of a unique":  {Postgres, OnConflict("hospcode", "vn", "note").DoNothing(), newRow, "is exactly (hospcode, vn, note)"},
		"expression by columns": {Postgres, OnConflict("email").DoNothing(), newRow, "is exactly (email)"},
		"partial by columns":    {Postgres, OnConflict("note").DoNothing(), newRow, "is exactly (note)"},
		"unknown index":         {Postgres, OnConflictIndex("nope").DoNothing(), newRow, "declares no unique index nope"},
		"unknown column":        {Postgres, OnConflict("x").DoNothing(), newRow, "no column"},
		"no action":             {Postgres, OnConflict("hospcode", "vn"), newRow, "say once"},
		"two actions":           {Postgres, OnConflict("hospcode", "vn").DoNothing().DoUpdateAll(), newRow, "say once"},
		"empty update":          {Postgres, OnConflict("hospcode", "vn").DoUpdate(), newRow, "say once"},
		"auto key target":       {Postgres, OnConflict().DoNothing(), newRow, "every row would be inserted"},
		"duplicates in batch":   {Postgres, OnConflict("hospcode", "vn").DoNothing(), rowsOf(opd{Hospcode: "1", VN: "a"}, opd{Hospcode: "2", VN: "a"}, opd{Hospcode: "1", VN: "a"}), "rows 0 and 2"},
		"lower duplicates":      {Postgres, OnConflictIndex("opd_email_idx").DoNothing(), rowsOf(opd{Email: "A@x"}, opd{Email: "a@X"}), "rows 0 and 1"},
		"mysql partial":         {MySQL, OnConflictIndex("opd_note_idx").DoNothing(), newRow, "no partial indexes"},
		"mysql many uniques":    {MySQL, OnConflict("hospcode", "vn").DoNothing(), newRow, "any unique key starts the update"},
	}
	for name, c := range bad {
		if _, err := m.conflictTarget(c.d, c.c, c.rows); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", name, err, c.want)
		}
	}
	d, _ := modelOf(reflect.TypeFor[drug]())
	if _, err := d.conflictTarget(MySQL, OnConflict("code", "hospcode").DoUpdate("price"), rowsOf(drug{Hospcode: "1", Code: "c"})); err == nil {
		t.Error("MySQL accepted a struct with a second unique key")
	}
}

type nullable struct {
	ID    int64
	Email *string        `db:"email,unique"`
	Phone sql.NullString `db:"phone,unique"`
}

func (nullable) TableName() string { return "n" }

func TestBatchKeysAndNull(t *testing.T) {
	m, err := modelOf(reflect.TypeFor[nullable]())
	if err != nil {
		t.Fatal(err)
	}
	a, b := "a@x", "a@x"
	cases := []struct {
		name string
		c    *Conflict
		rows []reflect.Value
		dup  bool
	}{
		{"nil pointers do not collide", OnConflict("email").DoNothing(), rowsOf(nullable{}, nullable{}), false},
		{"pointers to equal values collide", OnConflict("email").DoNothing(), rowsOf(nullable{Email: &a}, nullable{Email: &b}), true},
		{"invalid NullString does not collide", OnConflict("phone").DoNothing(), rowsOf(nullable{}, nullable{}), false},
		{"valid NullString collides", OnConflict("phone").DoNothing(), rowsOf(nullable{Phone: sql.NullString{String: "1", Valid: true}}, nullable{Phone: sql.NullString{String: "1", Valid: true}}), true},
	}
	for _, c := range cases {
		_, err := m.conflictTarget(Postgres, c.c, c.rows)
		if got := err != nil && strings.Contains(err.Error(), "rows 0 and 1"); got != c.dup {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	base := OnConflict("email")
	if _, err := m.conflictTarget(Postgres, base.DoNothing(), rowsOf(nullable{})); err != nil {
		t.Fatal(err)
	}
	if _, err := m.conflictTarget(Postgres, base.DoUpdate("phone"), rowsOf(nullable{})); err != nil {
		t.Fatalf("a Conflict reused with another action: %v", err)
	}
}

func TestConflictSQL(t *testing.T) {
	m, _ := modelOf(reflect.TypeFor[opd]())
	rows := rowsOf(opd{Hospcode: "1", VN: "a"})
	cases := []struct {
		d    Dialect
		c    *Conflict
		want string
	}{
		{Postgres, OnConflict("hospcode", "vn").DoUpdate("note"), ` ON CONFLICT ("hospcode", "vn") DO UPDATE SET "note" = EXCLUDED."note", "updated_at" = EXCLUDED."updated_at"`},
		{Postgres, OnConflictIndex("opd_email_idx").DoNothing(), ` ON CONFLICT ((lower("email"))) DO NOTHING`},
		{Postgres, OnConflictIndex("opd_note_idx").DoUpdateAll(), ` ON CONFLICT ("note") WHERE note <> '' DO UPDATE SET "hospcode" = EXCLUDED."hospcode", "vn" = EXCLUDED."vn", "email" = EXCLUDED."email", "updated_at" = EXCLUDED."updated_at"`},
	}
	for _, c := range cases {
		target, err := m.conflictTarget(c.d, c.c, rows)
		if err != nil {
			t.Fatal(err)
		}
		set, err := m.conflictSet(c.c, target)
		if err != nil {
			t.Fatal(err)
		}
		if got := m.conflictSQL(c.d, target, set); got != c.want {
			t.Errorf("\n got %s\nwant %s", got, c.want)
		}
	}
	g, _ := modelOf(reflect.TypeFor[visit]())
	vrows := rowsOf(visit{Hospcode: "1", Seq: 1})
	for d, want := range map[Dialect]string{
		MySQL:   " AS goichi_new ON DUPLICATE KEY UPDATE `note` = goichi_new.`note`, `updated_at` = goichi_new.`updated_at`",
		MariaDB: " ON DUPLICATE KEY UPDATE `note` = VALUES(`note`), `updated_at` = VALUES(`updated_at`)",
	} {
		c := OnConflict().DoUpdate("note")
		target, err := g.conflictTarget(d, c, vrows)
		if err != nil {
			t.Fatal(err)
		}
		set, _ := g.conflictSet(c, target)
		if got := g.conflictSQL(d, target, set); got != want {
			t.Errorf("%s\n got %s\nwant %s", d, got, want)
		}
		nothing := OnConflict().DoNothing()
		target, _ = g.conflictTarget(d, nothing, vrows)
		if got := g.conflictSQL(d, target, nil); got != " ON DUPLICATE KEY UPDATE `hospcode` = `hospcode`" {
			t.Errorf("%s do nothing: %s", d, got)
		}
	}
}

type twiceTagged struct {
	ID   int64
	Mail string `db:"mail,unique" orm:"unique"`
	Name string
}

func (twiceTagged) TableName() string { return "twice" }

func TestUniqueTaggedTwiceIsOneKey(t *testing.T) {
	m, err := modelOf(reflect.TypeFor[twiceTagged]())
	if err != nil {
		t.Fatal(err)
	}
	if len(m.uniques) != 2 {
		t.Fatalf("keys: %s", m.uniqueList())
	}
	rows := []reflect.Value{reflect.ValueOf(twiceTagged{Mail: "a"})}
	if _, err := m.conflictTarget(MySQL, OnConflict("mail").DoUpdate("name"), rows); err != nil {
		t.Fatal(err)
	}
}

func TestIndexWhere(t *testing.T) {
	for _, c := range []struct {
		d           Dialect
		where, want string
		fails       bool
	}{
		{Postgres, "", "", false},
		{Postgres, "doc ?? 'a??'", "doc ? 'a??'", false},
		{Postgres, "doc ??| array['x'] AND n > 1", "doc ?| array['x'] AND n > 1", false},
		{SQLite, "note <> '?'", "note <> '?'", false},
		{Postgres, "n = ?", "", true},
		{Postgres, "n = $1", "", true},
		{SQLite, "n = ?", "", true},
		{Postgres, "n = 'x", "", true},
	} {
		got, err := indexWhere(c.d, c.where)
		if got != c.want || (err != nil) != c.fails {
			t.Errorf("%s %q: %q %v", c.d, c.where, got, err)
		}
	}
}

type upsertKeyed struct {
	ID   int64
	Code string `orm:"unique"`
	Rev  int64  `orm:"version"`
}

func (upsertKeyed) TableName() string { return "public.keyed" }

type lastID struct {
	captured
	id int64
}

func (l *lastID) ExecContext(_ context.Context, q string, args ...any) (sql.Result, error) {
	l.query, l.args = q, args
	return lastResult(l.id), nil
}

type lastResult int64

func (r lastResult) LastInsertId() (int64, error) { return int64(r), nil }
func (lastResult) RowsAffected() (int64, error)   { return 0, nil }

func TestUpsertKeySQL(t *testing.T) {
	ctx := context.Background()
	insert := map[Dialect]string{
		Postgres: `INSERT INTO "public"."keyed" ("id", "code", "rev") VALUES (DEFAULT, $1, $2)`,
		SQLite:   "INSERT INTO `public`.`keyed` (`code`, `rev`) VALUES (?, ?)",
		MySQL:    "INSERT INTO `public`.`keyed` (`id`, `code`, `rev`) VALUES (DEFAULT, ?, ?)",
		MariaDB:  "INSERT INTO `public`.`keyed` (`id`, `code`, `rev`) VALUES (DEFAULT, ?, ?)",
	}
	for _, c := range []struct {
		d          Dialect
		do, by, no string
	}{
		{Postgres, ` ON CONFLICT ("code") DO UPDATE SET "code" = EXCLUDED."code", "rev" = "public"."keyed"."rev" + 1 RETURNING "id"`, ` ON CONFLICT ("id") DO NOTHING`, ` ON CONFLICT ("code") DO NOTHING RETURNING "id"`},
		{SQLite, " ON CONFLICT (`code`) DO UPDATE SET `code` = EXCLUDED.`code`, `rev` = `public`.`keyed`.`rev` + 1 RETURNING `id`", " ON CONFLICT (`id`) DO NOTHING", " ON CONFLICT (`code`) DO NOTHING RETURNING `id`"},
		{MySQL, " AS goichi_new ON DUPLICATE KEY UPDATE `code` = goichi_new.`code`, `rev` = `public`.`keyed`.`rev` + 1, `id` = LAST_INSERT_ID(`public`.`keyed`.`id`)", "", " ON DUPLICATE KEY UPDATE `id` = LAST_INSERT_ID(`public`.`keyed`.`id`)"},
		{MariaDB, " ON DUPLICATE KEY UPDATE `code` = VALUES(`code`), `rev` = `public`.`keyed`.`rev` + 1, `id` = LAST_INSERT_ID(`public`.`keyed`.`id`)", "", " ON DUPLICATE KEY UPDATE `id` = LAST_INSERT_ID(`public`.`keyed`.`id`)"},
	} {
		q := &captured{}
		db := New(q, c.d)
		_ = Upsert(ctx, db, &upsertKeyed{Code: "a"}, OnConflict("code").DoUpdate("code"))
		if q.query != insert[c.d]+c.do {
			t.Errorf("%s\n got %s\nwant %s", c.d, q.query, insert[c.d]+c.do)
		}
		_ = Upsert(ctx, db, &upsertKeyed{Code: "a"}, OnConflict("code").DoNothing())
		if q.query != insert[c.d]+c.no {
			t.Errorf("%s\n got %s\nwant %s", c.d, q.query, insert[c.d]+c.no)
		}
		if c.by != "" {
			if _ = Upsert(ctx, db, &upsertKeyed{ID: 5, Code: "a"}, OnConflict().DoNothing()); !strings.HasSuffix(q.query, c.by) {
				t.Errorf("%s by the primary key: %s", c.d, q.query)
			}
		}
	}
	q := &lastID{id: 41}
	v := upsertKeyed{Code: "a"}
	if err := Upsert(ctx, New(q, MySQL), &v, OnConflict("code").DoUpdate("code")); err != nil || v.ID != 41 {
		t.Error(v, err)
	}
	q.id, v = 0, upsertKeyed{Code: "a"}
	if err := Upsert(ctx, New(q, MySQL), &v, OnConflict("code").DoUpdate("code")); err != errNoKey || v.ID != 0 {
		t.Error(v, err)
	}
}

func TestFindConflict(t *testing.T) {
	m, _ := modelOf(reflect.TypeFor[opd]())
	row := rowsOf(opd{Hospcode: "1", VN: "a", Email: "A@x", Note: "n"})[0]
	for i, want := range []string{
		"",
		`SELECT "id" FROM "public"."opd" WHERE "hospcode" = $1 AND "vn" = $2`,
		`SELECT "id" FROM "public"."opd" WHERE lower("email") = lower($1)`,
		`SELECT "id" FROM "public"."opd" WHERE "note" = $1 AND (note <> '')`,
	} {
		if got, values := m.findConflict(Postgres, row, &m.uniques[i]); want != "" && (got != want || len(values) != strings.Count(want, "$")) {
			t.Errorf("%s %v", got, values)
		}
	}
	m, _ = modelOf(reflect.TypeFor[nullable]())
	if got, values := m.findConflict(Postgres, rowsOf(nullable{})[0], &m.uniques[1]); got != `SELECT "id" FROM "n" WHERE "email" IS NULL` || len(values) != 0 {
		t.Error(got, values)
	}
}
