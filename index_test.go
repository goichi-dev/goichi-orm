package orm

import (
	"reflect"
	"strings"
	"testing"
)

type indexed struct {
	ID       int64
	Hospcode string `gorm:"index:idx_visit_hosp_date,priority:2;index"`
	Date     string `gorm:"index:idx_visit_hosp_date,priority:1"`
	Clinic   string `orm:"index=visit_clinic_room_idx"`
	Room     string `orm:"index=visit_clinic_room_idx"`
	Cid      string `gorm:"index:visit_cid_idx,unique"`
	Doc      string `gorm:"type:jsonb;index:visit_doc_idx,type:gin"`
	Status   string `gorm:"index:visit_pending_idx,where:status = 'P'"`
	Email    string `orm:"unique,index"`
	Note     string `orm:"index"`
}

func (indexed) TableName() string { return "visit" }

func TestIndexTags(t *testing.T) {
	m, err := modelOf(reflect.TypeFor[indexed]())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, ix := range m.indexes {
		s := m.describe(ix)
		if ix.method != "" {
			s += " USING " + ix.method
		}
		if ix.opaque {
			s += " opaque"
		}
		got = append(got, s)
	}
	want := []string{
		"idx_visit_hosp_date (date, hospcode)",
		"visit_hospcode_idx (hospcode)",
		"visit_clinic_room_idx (clinic, room)",
		"visit_doc_idx (doc) USING gin",
		"visit_pending_idx (status) opaque",
		"visit_note_idx (note)",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("indexes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !slicesHas(m, "visit_cid_idx (cid)") {
		t.Error("index:...,unique is not a unique key")
	}
}

func slicesHas(m *model, want string) bool {
	for _, u := range m.uniques {
		if m.describe(u) == want {
			return true
		}
	}
	return false
}

func TestDraftIndexes(t *testing.T) {
	table := problem{text: "table does not exist", fix: fixTable}
	pg := draftOf(t, Postgres, indexed{}, table)
	for _, s := range []string{
		`CREATE UNIQUE INDEX "visit_cid_idx" ON "visit" ("cid")`,
		`CREATE INDEX "idx_visit_hosp_date" ON "visit" ("date", "hospcode")`,
		`CREATE INDEX "visit_hospcode_idx" ON "visit" ("hospcode")`,
		`CREATE INDEX "visit_clinic_room_idx" ON "visit" ("clinic", "room")`,
		`CREATE INDEX "visit_doc_idx" ON "visit" USING gin ("doc")`,
		`CREATE INDEX "visit_note_idx" ON "visit" ("note")`,
		`-- TODO visit: index visit_pending_idx uses GORM options`,
	} {
		if !strings.Contains(pg, s) {
			t.Errorf("Postgres draft lacks %s:\n%s", s, pg)
		}
	}
	if strings.Contains(pg, `CREATE INDEX "visit_email_idx"`) || !strings.Contains(pg, `CREATE UNIQUE INDEX "visit_email_idx"`) {
		t.Errorf("an index the unique key already gives is created twice:\n%s", pg)
	}
	my := draftOf(t, MySQL, indexed{}, problem{fix: fixIndex, ref: 3}, problem{fix: fixIndex, ref: 2})
	if !strings.Contains(my, "-- TODO visit: index visit_doc_idx is of type gin") || !strings.Contains(my, "CREATE INDEX `visit_clinic_room_idx` ON `visit` (`clinic`, `room`)") {
		t.Errorf("MySQL draft:\n%s", my)
	}
}

type ixEmptyName struct {
	ID int64
	A  string `orm:"index="`
}

type ixTwoMethods struct {
	ID int64
	A  string `gorm:"index:x_idx,type:gin"`
	B  string `gorm:"index:x_idx,type:btree"`
}

type ixNameTwice struct {
	ID int64
	A  string `orm:"unique=dup_idx"`
	B  string `orm:"index=dup_idx"`
}

type ixDefaultNameTwice struct {
	ID int64
	A  string `gorm:"index;index:,type:hash"`
}

func (ixEmptyName) TableName() string        { return "t" }
func (ixTwoMethods) TableName() string       { return "t" }
func (ixNameTwice) TableName() string        { return "t" }
func (ixDefaultNameTwice) TableName() string { return "t" }

func TestIndexTagMistakes(t *testing.T) {
	for v, want := range map[any]string{
		ixEmptyName{}:        "needs the name of the index",
		ixTwoMethods{}:       "two methods",
		ixNameTwice{}:        "declared twice",
		ixDefaultNameTwice{}: "declared twice",
	} {
		_, err := modelOf(reflect.TypeOf(v))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%T: %v, want an error saying %q", v, err, want)
		}
	}
}
