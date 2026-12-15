package orm

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

type visit struct {
	Hospcode  string `db:"hospcode,pk"`
	Seq       int64  `gorm:"column:seq;primaryKey"`
	Note      string
	Status    string `db:"status,default"`
	Total     int    `gorm:"->"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (visit) TableName() string { return "m_visit" }

type account struct {
	ID   uint32
	Name string
}

func (*account) TableName() string { return "public.accounts" }

type noTable struct{ ID int }

type noKey struct{ Name string }

func (noKey) TableName() string { return "x" }

type badOption struct {
	ID int `db:"id,primary"`
}

func (badOption) TableName() string { return "x" }

func TestModel(t *testing.T) {
	m, err := modelOf(reflect.TypeFor[visit]())
	if err != nil {
		t.Fatal(err)
	}
	if m.table != "m_visit" || len(m.pk) != 2 || m.autoPK != -1 {
		t.Fatalf("table %q pk %v auto %d", m.table, m.pk, m.autoPK)
	}
	if !m.cols[m.byName["status"]].omitZero || !m.cols[m.byName["total"]].readOnly {
		t.Fatal("tag options not read")
	}
	if m.created != m.byName["created_at"] || m.updated != m.byName["updated_at"] {
		t.Fatal("timestamps not found")
	}
	if got := len(m.writable()); got != len(m.cols)-1 {
		t.Fatalf("%d writable columns", got)
	}

	a, err := modelOf(reflect.TypeFor[account]())
	if err != nil {
		t.Fatal(err)
	}
	if a.table != "public.accounts" || a.autoPK != 0 {
		t.Fatalf("pointer TableName or ID key not used: %q %d", a.table, a.autoPK)
	}

	for typ, want := range map[reflect.Type]string{
		reflect.TypeFor[noTable]():   "TableName",
		reflect.TypeFor[noKey]():     "no primary key",
		reflect.TypeFor[badOption](): "unknown db tag option",
		reflect.TypeFor[int]():       "not a struct",
	} {
		if _, err := modelOf(typ); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", typ, err, want)
		}
	}
}

func TestUpdateColumns(t *testing.T) {
	m, _ := modelOf(reflect.TypeFor[visit]())
	set, err := m.updateColumns([]string{"note"})
	if err != nil || len(set) != 2 || m.cols[set[1]].name != "updated_at" {
		t.Fatalf("note -> %v %v", set, err)
	}
	all, err := m.updateColumns([]string{All})
	if err != nil || len(all) != 4 {
		t.Fatalf("All -> %v %v", all, err)
	}
	for cols, want := range map[string]string{
		"hospcode": "primary key", "total": "read-only", "note,note": "twice", "nope": "no column",
	} {
		if _, err := m.updateColumns(strings.Split(cols, ",")); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", cols, err, want)
		}
	}
}

func TestQuoteIdent(t *testing.T) {
	cases := map[string][2]string{
		"users":        {`"users"`, "`users`"},
		"public.users": {`"public"."users"`, "`public`.`users`"},
		"we\"ird`name": {`"we""ird` + "`" + `name"`, "`we\"ird``name`"},
		"order":        {`"order"`, "`order`"},
	}
	for in, want := range cases {
		if got := quoteIdent(Postgres, in); got != want[0] {
			t.Errorf("postgres %q -> %s, want %s", in, got, want[0])
		}
		if got := quoteIdent(MySQL, in); got != want[1] {
			t.Errorf("mysql %q -> %s, want %s", in, got, want[1])
		}
	}
}
