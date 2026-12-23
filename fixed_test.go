package orm

import (
	"database/sql"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type fixedVisit struct {
	ID     int64   `orm:"pk"`
	Status string  `orm:"size=20,oneof=waiting called done"`
	Level  int     `orm:"oneof=-1 0 1"`
	Note   *string `orm:"size=20,oneof='it''s, ok' ไทย"`
	Kind   string  `orm:"enum=opd ipd"`
}

func (fixedVisit) TableName() string { return "app.fixed_visits" }

type fixedShared struct {
	ID int64  `orm:"pk"`
	A  string `orm:"enum=x y,type=app.letter"`
	B  string `orm:"enum=y x,type=app.letter"`
}

func (fixedShared) TableName() string { return "fixed_shared" }

type fixedClash struct {
	ID int64  `orm:"pk"`
	A  string `orm:"enum=x y,type=letter"`
	B  string `orm:"enum=x z,type=letter"`
}

func (fixedClash) TableName() string { return "fixed_clash" }

type fixedNamed struct {
	ID    int64  `orm:"pk"`
	Enum  string `orm:"enum"`
	OneOf string `orm:"oneof"`
}

func (fixedNamed) TableName() string { return "fixed_named" }

func TestDraftFixedValues(t *testing.T) {
	pg := draftOf(t, Postgres, fixedVisit{}, problem{fix: fixTable})
	for _, want := range []string{
		`CREATE TYPE "app"."fixed_visits_kind_enum" AS ENUM ('opd', 'ipd');`,
		`"kind" "app"."fixed_visits_kind_enum" NOT NULL`,
		`CONSTRAINT "fixed_visits_status_check" CHECK ("status" IN ('waiting', 'called', 'done'))`,
		`CONSTRAINT "fixed_visits_level_check" CHECK ("level" IN (-1, 0, 1))`,
		`CONSTRAINT "fixed_visits_note_check" CHECK ("note" IN ('it''s, ok', 'ไทย'))`,
	} {
		if !strings.Contains(pg, want) {
			t.Errorf("no %s in\n%s", want, pg)
		}
	}
	if strings.Index(pg, "CREATE TYPE") > strings.Index(pg, "CREATE TABLE") {
		t.Errorf("the type comes after the table\n%s", pg)
	}
	for _, d := range []Dialect{MySQL, MariaDB} {
		my := draftOf(t, d, fixedVisit{}, problem{fix: fixTable})
		if !strings.Contains(my, "`kind` ENUM('opd', 'ipd') NOT NULL") || !strings.Contains(my, "CONSTRAINT `fixed_visits_status_check` CHECK (`status` IN (") || strings.Contains(my, "CREATE TYPE") {
			t.Errorf("%s: got\n%s", d, my)
		}
	}
	if got := draftOf(t, Postgres, fixedShared{}, problem{fix: fixTable}); strings.Count(got, `CREATE TYPE "app"."letter"`) != 1 {
		t.Errorf("a shared type: got\n%s", got)
	}
	if got := draftOf(t, Postgres, fixedClash{}, problem{fix: fixTable}); strings.Contains(got, "CREATE") || !strings.Contains(got, "TODO") {
		t.Errorf("two lists for one type: got\n%s", got)
	}
	if got := draftOf(t, Postgres, fixedNamed{}, problem{fix: fixTable}); !strings.Contains(got, `"enum" TEXT`) || !strings.Contains(got, `"oneof" TEXT`) || strings.Contains(got, "CHECK") {
		t.Errorf("columns named enum and oneof: got\n%s", got)
	}
	if got := draftOf(t, Postgres, fixedVisit{}, problem{fix: fixColumn, ref: 1}, problem{fix: fixCheck, ref: 1}); !strings.Contains(got, `ADD CONSTRAINT "fixed_visits_status_check"`) || strings.Contains(got, "DEFAULT ''") {
		t.Errorf("a new column: got\n%s", got)
	}
}

type fixedNull struct {
	ID int64            `orm:"pk"`
	A  sql.NullString   `orm:"enum=a b"`
	B  sql.Null[string] `orm:"oneof=a b"`
	C  sql.Null[int64]  `orm:"oneof=1 2"`
}

func (fixedNull) TableName() string { return "fixed_null" }

func TestFixedValuesOfNulls(t *testing.T) {
	got := draftOf(t, MySQL, fixedNull{}, problem{fix: fixTable})
	for _, want := range []string{"`a` ENUM('a', 'b')", "(`b` IN ('a', 'b'))", "(`c` IN (1, 2))"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in\n%s", want, got)
		}
	}
}

type fixedCheck struct {
	ID   int64 `orm:"pk"`
	Days int   `orm:"check=days >= 0 AND days IN (1, 2)"`
	Old  int   `gorm:"check:old_ck,old > 1"`
	Bare int   `gorm:"check:bare <> 5"`
}

func (fixedCheck) TableName() string { return "fixed_checks" }

func TestDraftChecks(t *testing.T) {
	got := draftOf(t, Postgres, fixedCheck{}, problem{fix: fixTable})
	for _, want := range []string{
		`CONSTRAINT "fixed_checks_days_check" CHECK (days >= 0 AND days IN (1, 2)),`,
		`CONSTRAINT "old_ck" CHECK (old > 1),`,
		`CONSTRAINT "fixed_checks_bare_check" CHECK (bare <> 5),`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in\n%s", want, got)
		}
	}
}

func TestDraftEnumGrows(t *testing.T) {
	m, err := modelOf(reflect.TypeFor[fixedVisit]())
	if err != nil {
		t.Fatal(err)
	}
	dr := &draft{d: Postgres, enums: map[string][]string{`"app"."fixed_visits_kind_enum"`: {"ipd"}}}
	dr.model(m, []problem{{fix: fixEnum, ref: 4}, {fix: fixEnum, ref: 4}})
	if want := []string{`ALTER TYPE "app"."fixed_visits_kind_enum" ADD VALUE 'opd' BEFORE 'ipd'`}; !slices.Equal(dr.stmts, want) {
		t.Errorf("got %q", dr.stmts)
	}
	dr = &draft{d: Postgres, enums: map[string][]string{`"app"."fixed_visits_kind_enum"`: {"ipd", "er"}}}
	dr.model(m, []problem{{fix: fixEnum, ref: 4}})
	if len(dr.stmts) != 0 || len(dr.todos) != 1 {
		t.Errorf("got %q %q", dr.stmts, dr.todos)
	}
}

func TestReadValues(t *testing.T) {
	for in, want := range map[string][]string{
		"a b":        {"a", "b"},
		"  a   b ":   {"a", "b"},
		"'a b' c":    {"a b", "c"},
		"'it''s' ''": {"it's", ""},
		"'กำลัง รอ' เสร็จ": {"กำลัง รอ", "เสร็จ"},
	} {
		if got, err := readValues("oneof", in); err != nil || !slices.Equal(got, want) {
			t.Errorf("%s: got %q %v", in, got, err)
		}
	}
	for _, in := range []string{"", " ", "a a", "'a", "'a'b", "it's", `a\b`, "a\nb", "a\x00", "\xff", "' a'"} {
		if got, err := readValues("oneof", in); err == nil {
			t.Errorf("%q: got %q, want an error", in, got)
		}
	}
	if _, err := readValues("enum", strings.Repeat("ก", 22)); err == nil {
		t.Error("an enum value of 66 bytes passed")
	}
}

type fixedBadInt struct {
	ID int64 `orm:"pk"`
	N  int   `orm:"oneof=1 two"`
}

func (fixedBadInt) TableName() string { return "fixed_bad" }

type fixedBadBoth struct {
	ID int64  `orm:"pk"`
	S  string `orm:"oneof=a,enum=a"`
}

func (fixedBadBoth) TableName() string { return "fixed_bad" }

type fixedBadFloat struct {
	ID int64   `orm:"pk"`
	F  float64 `orm:"oneof=1 2"`
}

func (fixedBadFloat) TableName() string { return "fixed_bad" }

type fixedBadEnum struct {
	ID int64 `orm:"pk"`
	N  int   `orm:"enum=1 2"`
}

func (fixedBadEnum) TableName() string { return "fixed_bad" }

func TestFixedValuesRefused(t *testing.T) {
	for _, m := range []*model{buildModel(reflect.TypeFor[fixedBadInt]()), buildModel(reflect.TypeFor[fixedBadBoth]()), buildModel(reflect.TypeFor[fixedBadFloat]()), buildModel(reflect.TypeFor[fixedBadEnum]())} {
		if m.err == nil {
			t.Errorf("%s passed", m.typ)
		}
	}
}

func TestLimitsTo(t *testing.T) {
	same := func(a, b string) bool { return a == b }
	for def, want := range map[string]bool{
		`CHECK (((s)::text = ANY ((ARRAY['a'::character varying, 'it''s < b'::character varying])::text[])))`: true,
		`CHECK (((s)::text = 'a'::text)) NOT VALID`:                                                           true,
		`CHECK (((s IS NULL) OR (s = ANY (ARRAY['a'::text, 'b'::text]))))`:                                    true,
		"CHECK (((`s` is not null) and (`s` in (_utf8mb4'a',_utf8mb4'b'))))":                                  true,
		`CHECK ((s = ANY (ARRAY['-1'::integer, 0, 1])))`:                                                      true,
		"CHECK ((`s` in (-(1),0,1)))":                                                                         true,
		`CHECK ((s <> ALL (ARRAY['a'::text, 'b'::text])))`:                                                    false,
		"CHECK ((`s` not in (_utf8mb4'a',_utf8mb4'b')))":                                                      false,
		"CHECK (((`s` = 'a') or (`kind` = 'b')))":                                                             false,
		`CHECK (((s = 'a'::text) OR (kind = 'b'::text)))`:                                                     false,
		`CHECK (((s >= 0) AND (s <= 1)))`:                                                                     false,
		"CHECK ((`s` between 0 and 1))":                                                                       false,
		`CHECK ((length(s) = 2))`:                                                                             false,
		`CHECK (((s % 2) = 0))`:                                                                               false,
		`CHECK ((kind = 's'::text))`:                                                                          false,
		"CHECK ((`s` in (1,2))) /*!80016 NOT ENFORCED */":                                                     false,
		`CHECK (s IN ('a','b') OR 1)`:                                                                         false,
		`CHECK (s IN ('a','b') = 0)`:                                                                          false,
		`CHECK (s IN ('a','b') IS NOT NULL)`:                                                                  false,
		`CHECK ((s = 1)) NOT ENFORCED`:                                                                        false,
	} {
		if got := limitsTo(def, "s", strings.Contains(def, "'a'"), same); got != want {
			t.Errorf("%s: got %t", def, got)
		}
	}
	if !limitsTo("CHECK (`สถานะ` in ('a'))", "สถานะ", true, same) {
		t.Error("a Thai column name")
	}
}

type fixedZero struct {
	ID int64  `orm:"pk"`
	A  string `orm:"size=1,oneof=0 1"`
	B  string `orm:"size=1,oneof='' 1"`
	C  int    `orm:"oneof=1 2"`
	D  int    `orm:"oneof=0 1"`
}

func (fixedZero) TableName() string { return "fixed_zero" }

func TestZeroDefaultOfList(t *testing.T) {
	m, err := modelOf(reflect.TypeFor[fixedZero]())
	if err != nil {
		t.Fatal(err)
	}
	dr := &draft{d: Postgres}
	for ci, want := range []string{1: "", 2: "''", 3: "", 4: "0"} {
		if ci == 0 {
			continue
		}
		if got := dr.zeroDefault(m, ci, dr.column(m, ci).typ); got != want {
			t.Errorf("%s: got %q, want %q", m.cols[ci].name, got, want)
		}
	}
}

func TestStoredName(t *testing.T) {
	long := strings.Repeat("a", 62) + "กข"
	if got := storedName(Postgres, long); got != strings.Repeat("a", 62) {
		t.Errorf("got %q", got)
	}
	if got := storedName(MySQL, long); got != long {
		t.Errorf("got %q", got)
	}
}

func TestLiterals(t *testing.T) {
	for _, c := range []struct {
		def  string
		text bool
		want []string
	}{
		{`CHECK (((status)::text = ANY ((ARRAY['a'::character varying, 'it''s'::character varying])::text[])))`, true, []string{"a", "it's"}},
		{`CHECK ((level = ANY (ARRAY['-1'::integer, 0, 1])))`, false, []string{"-1", "0", "1"}},
		{"CHECK ((`level` in (-(1),0,1)))", false, []string{"-1", "0", "1"}},
		{"CHECK ((`status` in (_utf8mb4'a',_utf8mb4'ไทย')))", true, []string{"a", "ไทย"}},
		{"CHECK (`v2` in (3,4))", false, []string{"3", "4"}},
		{"enum('a','b,c')", true, []string{"a", "b,c"}},
	} {
		if got := literals(c.def, c.text); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %q", c.def, got)
		}
	}
}
