package itest

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"unicode"

	orm "github.com/goichi-dev/goichi-orm"
)

type icdRow struct {
	Code string `orm:"pk,size=10"`
	Eng  string `orm:"desc_eng,size=300,index=orm_icd_desc_idx:trgm"`
	Thai string `orm:"desc_thai,size=300,index=orm_icd_desc_idx"`
}

func (icdRow) TableName() string { return "orm_icd" }

// TestTrigramIndex uses databases of its own, made without pg_trgm and in
// several locales, since a locale says what a letter is.
func TestTrigramIndex(t *testing.T) {
	dsn, err := url.Parse(os.Getenv("GOICHI_ORM_POSTGRES"))
	if err != nil || dsn.Host == "" {
		t.Skip("set GOICHI_ORM_POSTGRES to a URL")
	}
	ctx := context.Background()
	admin, err := sql.Open("pgx", dsn.String())
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	for name, locale := range map[string]string{
		"c":    "LOCALE 'C'",
		"utf8": "LOCALE 'en_US.utf8'",
		"icu":  "LOCALE_PROVIDER icu ICU_LOCALE 'und' LOCALE 'C'",
	} {
		t.Run(name, func(t *testing.T) {
			base := "orm_trgm_" + name
			drop := "DROP DATABASE IF EXISTS " + base + " WITH (FORCE)"
			if _, err := admin.ExecContext(ctx, drop); err != nil {
				t.Fatal(err)
			}
			if _, err := admin.ExecContext(ctx, "CREATE DATABASE "+base+" TEMPLATE template0 ENCODING 'UTF8' "+locale); err != nil {
				if name == "c" {
					t.Fatal(err)
				}
				t.Skip(err)
			}
			t.Cleanup(func() { _, _ = admin.ExecContext(ctx, drop) })
			at := *dsn
			at.Path = "/" + base
			pool, err := sql.Open("pgx", at.String())
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()
			trigramIndex(t, orm.New(pool, orm.Postgres))
		})
	}
}

func trigramIndex(t *testing.T, db *orm.DB) {
	ctx := context.Background()
	draft, err := orm.Draft(ctx, db, icdRow{})
	if err != nil || !strings.Contains(draft, "-- NOTE orm_icd: index orm_icd_desc_idx") {
		t.Errorf("Draft without pg_trgm: %s %v", draft, err)
	}
	search := func(q orm.Table[icdRow]) string {
		codes, err := q.OrderBy("code").Select[string](ctx, "code")
		if err != nil {
			t.Error(err)
		}
		return strings.Join(codes, " ")
	}
	settled := func(when string) {
		t.Helper()
		if err := orm.AutoMigrate(ctx, db, icdRow{}); err != nil {
			t.Fatalf("%s: AutoMigrate: %v", when, err)
		}
		if err := orm.Check(ctx, db, icdRow{}); err != nil {
			t.Errorf("%s: Check: %v", when, err)
		}
		if plan, err := orm.AutoMigratePlan(ctx, db, icdRow{}); err != nil || len(plan) != 0 {
			t.Errorf("%s: a second AutoMigrate runs %q %v", when, plan, err)
		}
		from := db.From[icdRow]()
		for name, c := range map[string][2]string{
			"fold":       {search(from.ContainsIgnoreCase("desc_eng", "FEVER")), "A01 A90"},
			"exact":      {search(from.Contains("desc_eng", "fever")), "A90"},
			"start":      {search(from.StartsWithIgnoreCase("desc_eng", "tYPH")), "A01"},
			"thai":       {search(from.ContainsIgnoreCase("desc_thai", "เลือดออก")), "A90"},
			"percent":    {search(from.ContainsIgnoreCase("desc_eng", "%")), "Z99"},
			"either":     {search(from.Where("desc_eng ILIKE ? OR desc_thai ILIKE ?", "%typhoid%", "%เลือดออก%")), "A01 A90"},
			"two letter": {search(from.ContainsIgnoreCase("desc_eng", "OI")), "A01"},
		} {
			if c[0] != c[1] {
				t.Errorf("%s: %s: got %q, want %q", when, name, c[0], c[1])
			}
		}
	}
	if err := orm.AutoMigrate(ctx, db, icdRow{}); err != nil {
		t.Fatal(err)
	}
	if err := db.InsertAll(ctx, []icdRow{{"A01", "Typhoid Fever", "ไข้ไทฟอยด์"}, {"A90", "Dengue fever", "ไข้เลือดออกเดงกี"}, {"Z99", "100% other", "อื่นๆ"}}); err != nil {
		t.Fatal(err)
	}
	settled("without pg_trgm")
	file := fstest.MapFS{"1_icd.sql": {Data: []byte("DO $orm$ BEGIN\n  IF EXISTS (SELECT 1 FROM pg_opclass WHERE opcname = 'gin_trgm_ops') THEN\n    CREATE INDEX orm_icd_file_idx ON orm_icd USING gin (desc_eng gin_trgm_ops);\n  END IF;\nEND $orm$;\n")}}
	if _, err := orm.Migrate(ctx, db, file); err != nil {
		t.Errorf("a file for pg_trgm on a database without it: %v", err)
	}

	mustExec(t, db, "CREATE SCHEMA ext")
	mustExec(t, db, "CREATE EXTENSION pg_trgm SCHEMA ext")
	if err := orm.Check(ctx, db, icdRow{}); err == nil || !strings.Contains(err.Error(), "no index on orm_icd_desc_idx") {
		t.Errorf("Check with pg_trgm and no index: %v", err)
	}
	settled("with pg_trgm")

	err = db.Tx(ctx, func(tx *orm.DB) error {
		if _, err := tx.Exec(ctx, "SET LOCAL enable_seqscan = off"); err != nil {
			return err
		}
		for _, q := range []struct {
			where string
			args  []any
		}{
			{"desc_eng ILIKE ?", []any{"%fever%"}},
			{"desc_eng LIKE ?", []any{"%fever%"}},
			{"desc_eng ILIKE ? OR desc_thai ILIKE ?", []any{"%fever%", "%เลือดออก%"}},
		} {
			plan, err := tx.Select[string](ctx, orm.Unsafe("EXPLAIN SELECT code FROM orm_icd WHERE "+q.where), q.args...)
			if err != nil || !strings.Contains(strings.Join(plan, "\n"), "orm_icd_desc_idx") {
				t.Errorf("%s does not use the index: %q %v", q.where, plan, err)
			}
		}
		cuts, err := tx.Get[int](ctx, "SELECT CARDINALITY(ext.show_trgm('เลือดออก'))")
		t.Logf("a Thai word is cut into %d trigrams in this locale, %v", cuts, err)
		return err
	})
	if err != nil {
		t.Error(err)
	}

	mustExec(t, db, "DROP INDEX orm_icd_desc_idx")
	mustExec(t, db, "CREATE INDEX by_hand ON orm_icd USING gin (desc_eng ext.gin_trgm_ops, desc_thai ext.gin_trgm_ops)")
	settled("made by hand under another name")
}

type foldRow struct {
	ID   int64
	Name string `orm:"size=100"`
}

func (foldRow) TableName() string { return "orm_fold" }

// TestContainsIgnoreCase has the same rows from every database.
func TestContainsIgnoreCase(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_fold")
		containsFold(t, db)
	})
}

func TestContainsIgnoreCaseSQLite(t *testing.T) {
	ctx := context.Background()
	db, _ := emptySQLite(t, keysOn)
	containsFold(t, db)
	rows := []foldRow{{Name: "groß"}, {Name: "GROẞ"}, {Name: "ǆ"}, {Name: "ǅ"}, {Name: "Ǆ"}}
	if err := db.InsertAll(ctx, rows); err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]int64{"ß": 2, "ẞ": 2, "ǆ": 3, "ǅ": 3, "Ǆ": 3} {
		if n, err := db.From[foldRow]().ContainsIgnoreCase("name", text).Count(ctx); err != nil || n != want {
			t.Errorf("%q: %d rows of %d, %v", text, n, want, err)
		}
	}
}

func containsFold(t *testing.T, db *orm.DB) {
	ctx := context.Background()
	if err := orm.AutoMigrate(ctx, db, foldRow{}); err != nil {
		t.Fatal(err)
	}
	names := []string{"Fever", "fever", "FEVER high", "Émile Café", "émile café", "ÉMILE CAFÉ", "Emile", "Ünal ñandú", "ünal ÑANDÚ", "Жук", "жук", "ไข้ Fever", "ไข้", "ไข", "50%", "50x", `a\b`, `A\B`, "a_b", "aXb", "İzmir", "ılık", "Ilık", "Σ σ"}
	rows := make([]foldRow, len(names))
	for i, n := range names {
		rows[i].Name = n
	}
	if err := db.InsertAll(ctx, rows); err != nil {
		t.Fatal(err)
	}
	if db.Dialect() == orm.Postgres {
		if up, err := db.Get[string](ctx, "SELECT LOWER('É')"); err != nil || up != "é" {
			t.Skipf("the locale of this database has no É: %q %v", up, err)
		}
	}
	for _, text := range []string{"fever", "FEVER", "Fever", "é", "É", "CAFÉ", "ñandú", "Ñ", "ü", "ЖУК", "ไข้", "ไข้ f", "50%", "0%", `A\b`, "A_B", "e"} {
		for name, q := range map[string]struct {
			table orm.Table[foldRow]
			match func(s, sub string) bool
		}{
			"ContainsIgnoreCase":   {db.From[foldRow]().ContainsIgnoreCase("name", text), strings.Contains},
			"StartsWithIgnoreCase": {db.From[foldRow]().StartsWithIgnoreCase("name", text), strings.HasPrefix},
		} {
			var want []string
			for _, n := range names {
				if q.match(strings.Map(unicode.ToLower, n), strings.Map(unicode.ToLower, text)) {
					want = append(want, n)
				}
			}
			got, err := q.table.OrderBy("id").Select[string](ctx, "name")
			if err != nil || !slices.Equal(got, want) {
				t.Errorf("%s %q: got %q %v, want %q", name, text, got, err, want)
			}
		}
	}
}
