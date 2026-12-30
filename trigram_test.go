package orm

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode"
)

type trgmORM struct {
	Code string `orm:"pk"`
	Eng  string `orm:"desc_eng,index=icd_desc_idx:trgm"`
	Thai string `orm:"desc_thai,index=icd_desc_idx"`
}

func (trgmORM) TableName() string { return "icd" }

type trgmMixed struct {
	Code string `orm:"pk"`
	Hosp string `orm:"index=icd_mix_idx:gin"`
	Note string `orm:"index=icd_mix_idx:trgm"`
}

func (trgmMixed) TableName() string { return "icd" }

func foldedBy(d Dialect, text string) int {
	if d != SQLite {
		return 0
	}
	c, err := foldLike(d, "c", text)
	if err != nil {
		return 0
	}
	return len(c.args) - 1
}

func TestTrigramTags(t *testing.T) {
	m, err := modelOf(reflect.TypeFor[trgmORM]())
	if err != nil || len(m.indexes) != 1 || len(m.indexes[0].parts) != 2 || !m.indexes[0].optional() {
		t.Errorf("%+v %v", m.indexes, err)
	}
	if _, err := modelOf(reflect.TypeFor[trgmMixed]()); err == nil || !strings.Contains(err.Error(), "icd_mix_idx is given two types, gin and trgm") {
		t.Errorf("gin with another operator class for each column: %v", err)
	}
	type unique struct {
		ID   int64
		Name string `orm:"unique=u_idx:trgm"`
	}
	if _, err := readTag(reflect.TypeFor[unique]().Field(1)); err == nil || !strings.Contains(err.Error(), "cannot be unique") {
		t.Error(err)
	}
}

func TestTrigramDraft(t *testing.T) {
	m, err := modelOf(reflect.TypeFor[trgmORM]())
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []Dialect{Postgres, MySQL, MariaDB, SQLite} {
		dr := &draft{d: d}
		dr.createIndex(m, 0)
		if len(dr.stmts) != 0 || len(dr.todos) != 0 || (len(dr.notes) == 1) != (d == Postgres) {
			t.Errorf("%s without pg_trgm: %q %q %q", d, dr.stmts, dr.todos, dr.notes)
		}
	}
	dr := &draft{d: Postgres, class: "ext.gin_trgm_ops"}
	dr.createIndex(m, 0)
	want := `CREATE INDEX "icd_desc_idx" ON "icd" USING gin ("desc_eng" ext.gin_trgm_ops, "desc_thai" ext.gin_trgm_ops);`
	if len(dr.stmts) != 1 || !strings.Contains(dr.stmts[0], want) || len(dr.notes) != 0 {
		t.Errorf("%q %q", dr.stmts, dr.notes)
	}
	if parts, err := splitSQL(Postgres, dr.String()); err != nil || len(parts) != 1 {
		t.Errorf("a migration file of it is %d statements: %q", len(parts), parts)
	}
}

func TestContainsIgnoreCase(t *testing.T) {
	ctx := context.Background()
	for d, want := range map[Dialect]struct {
		sql  string
		args []any
	}{
		Postgres: {`("name" ILIKE $1)`, []any{"%É\\%x%"}},
		MySQL:    {"(LOWER(`name`) LIKE LOWER(?))", []any{"%É\\%x%"}},
		MariaDB:  {"(LOWER(`name`) LIKE LOWER(?))", []any{"%É\\%x%"}},
		SQLite:   {"(REPLACE(`name`, ?, ?) LIKE ? ESCAPE '\\')", []any{"É", "é", "%é\\%x%"}},
	} {
		c := &captured{}
		_, _ = New(c, d).From[listRow]().ContainsIgnoreCase("name", "É%x").All(ctx)
		if !strings.Contains(c.query, want.sql) || !slices.Equal(c.args, want.args) {
			t.Errorf("%s: %s %q", d, c.query, c.args)
		}
		_, _ = New(c, d).From[listRow]().StartsWithIgnoreCase("name", "ไก่ab").All(ctx)
		if c.args[len(c.args)-1] != "ไก่ab%" {
			t.Errorf("%s: %q", d, c.args)
		}
	}
	db := New(&captured{}, Postgres)
	for _, q := range []Table[listRow]{db.From[listRow]().ContainsIgnoreCase("name", ""), db.From[listRow]().ContainsIgnoreCase("id", "1"), New(&captured{}, SQLite).From[listRow]().ContainsIgnoreCase("name", "\x00")} {
		if _, err := q.All(ctx); err == nil || !strings.HasPrefix(err.Error(), "orm: ") {
			t.Error(err)
		}
	}
	var many strings.Builder
	for r := 'А'; r < 'А'+maxFolded+1; r++ {
		many.WriteRune(unicode.ToUpper(r))
	}
	for r := 'Α'; r < 'Α'+maxFolded; r++ {
		many.WriteRune(unicode.ToUpper(r))
	}
	c := &captured{}
	if _, err := New(c, SQLite).From[listRow]().ContainsIgnoreCase("name", many.String()).All(ctx); !errors.Is(err, ErrValue) || c.query != "" {
		t.Errorf("a REPLACE for each of too many letters: %v", err)
	}
	if _, err := New(c, SQLite).From[listRow]().ContainsIgnoreCase("name", strings.Repeat("АБВГДЕЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ", 9)).All(ctx); errors.Is(err, ErrValue) || c.query == "" {
		t.Errorf("a long text in one alphabet: %v", err)
	}
	base := Where("id = ?", 1)
	a, b := base, base
	a.Contains("name", "x")
	b.ContainsIgnoreCase("name", "x")
	if a.conds[1].fold || !b.conds[1].fold {
		t.Error("two copies of a Filter share a condition")
	}
}

func tooManyFolded(text string) bool {
	_, err := foldLike(SQLite, "c", text)
	return err != nil
}
