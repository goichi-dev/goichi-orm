package orm

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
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
		if len(ix.methods) > 0 {
			s += " USING " + strings.Join(ix.methods, ":")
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
		ixTwoMethods{}:       "two types, gin and btree",
		ixNameTwice{}:        "declared twice",
		ixDefaultNameTwice{}: "declared twice",
	} {
		_, err := modelOf(reflect.TypeOf(v))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%T: %v, want an error saying %q", v, err, want)
		}
	}
}

type ordered struct {
	ID        int64
	Hospcode  string    `orm:"index=visit_order_idx:2"`
	VisitDate string    `orm:"index=visit_order_idx:1:desc"`
	Clinic    string    `orm:"index=visit_order_idx"`
	Room      string    `orm:"index=visit_auto_idx"`
	Bed       string    `orm:"index=visit_auto_idx:desc"`
	Cid       string    `orm:"unique=visit_person_key:2"`
	Seq       int       `orm:"unique=visit_person_key:1:DESC"`
	Score     int       `gorm:"index:visit_score_idx,sort:desc"`
	Ward      string    `orm:"index=visit_ward_idx:asc"`
	Lab       string    `gorm:"index:visit_lab_idx,sort:random"`
	Unit      string    `orm:"index=visit_unit_idx:3"`
	Shift     string    `orm:"index=visit_unit_idx"`
	Team      string    `orm:"index=visit_unit_idx"`
	Code      string    `orm:"index=visit_code_idx:2"`
	Name      string    `orm:"index=visit_code_idx"`
	CreatedOn time.Time `orm:"index=visit_code_idx:3"`
}

func (ordered) TableName() string { return "visit" }

type orderedByIndexes struct {
	ID    int64
	Email string
	Day   string
}

func (orderedByIndexes) TableName() string { return "login" }

func (orderedByIndexes) Indexes() []Index {
	return []Index{UniqueIndex("login_email_day_idx", Lower("email"), Col("day").Desc())}
}

func TestIndexOrderAndDirection(t *testing.T) {
	m, err := modelOf(reflect.TypeFor[ordered]())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, ix := range m.indexes {
		s := m.describe(ix)
		if ix.opaque {
			s += " opaque"
		}
		got = append(got, s)
	}
	want := []string{
		"visit_order_idx (visit_date DESC, hospcode, clinic)",
		"visit_auto_idx (room, bed DESC)",
		"visit_score_idx (score DESC)",
		"visit_ward_idx (ward)",
		"visit_lab_idx (lab) opaque",
		"visit_unit_idx (shift, team, unit)",
		"visit_code_idx (name, code, created_on)",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("indexes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !slicesHas(m, "visit_person_key (seq DESC, cid)") {
		t.Error("unique=name:position:DESC is not read")
	}
	table := problem{text: "table does not exist", fix: fixTable}
	pg := draftOf(t, Postgres, ordered{}, table)
	for _, s := range []string{
		`CREATE INDEX "visit_order_idx" ON "visit" ("visit_date" DESC, "hospcode", "clinic")`,
		`CREATE INDEX "visit_auto_idx" ON "visit" ("room", "bed" DESC)`,
		`CREATE UNIQUE INDEX "visit_person_key" ON "visit" ("seq" DESC, "cid")`,
		`CREATE INDEX "visit_score_idx" ON "visit" ("score" DESC)`,
	} {
		if !strings.Contains(pg, s) {
			t.Errorf("Postgres draft lacks %s:\n%s", s, pg)
		}
	}
	my := draftOf(t, MySQL, ordered{}, table)
	if !strings.Contains(my, "CREATE INDEX `visit_order_idx` ON `visit` (`visit_date` DESC, `hospcode`, `clinic`)") {
		t.Errorf("MySQL draft:\n%s", my)
	}
	lg := draftOf(t, Postgres, orderedByIndexes{}, table)
	if !strings.Contains(lg, `CREATE UNIQUE INDEX "login_email_day_idx" ON "login" (lower("email"), "day" DESC)`) {
		t.Errorf("Part.Desc in Indexes():\n%s", lg)
	}
}

type ixOrderPlainAndUnique struct {
	ID int64
	A  string `orm:"unique,index=t_a_desc_idx:desc"`
}

func (ixOrderPlainAndUnique) TableName() string { return "t" }

func TestDescendingIndexIsNotTheUniqueKey(t *testing.T) {
	m, err := modelOf(reflect.TypeFor[ixOrderPlainAndUnique]())
	if err != nil {
		t.Fatal(err)
	}
	if len(m.indexes) != 1 || m.describe(m.indexes[0]) != "t_a_desc_idx (a DESC)" {
		t.Errorf("a descending index dropped as the unique key's: %d indexes", len(m.indexes))
	}
}

type ixPositionTooFar struct {
	ID int64
	A  string `orm:"index=x_idx:3"`
	B  string `orm:"index=x_idx"`
}

type ixPositionTwice struct {
	ID int64
	A  string `orm:"index=x_idx:1"`
	B  string `orm:"index=x_idx:1"`
}

type ixPositionZero struct {
	ID int64
	A  string `orm:"index=x_idx:0"`
}

type ixPositionWord struct {
	ID int64
	A  string `orm:"index=x_idx:first"`
}

type ixDirectionTwice struct {
	ID int64
	A  string `orm:"index=x_idx:desc:asc"`
}

type ixPositionNoName struct {
	ID int64
	A  string `orm:"unique=:2"`
}

type ixPositionEmpty struct {
	ID int64
	A  string `orm:"index=x_idx:"`
}

type ixUniquePositionTwice struct {
	ID int64
	A  string `orm:"unique=k:2"`
	B  string `orm:"unique=k:2"`
}

func (ixPositionTooFar) TableName() string      { return "t" }
func (ixPositionTwice) TableName() string       { return "t" }
func (ixPositionZero) TableName() string        { return "t" }
func (ixPositionWord) TableName() string        { return "t" }
func (ixDirectionTwice) TableName() string      { return "t" }
func (ixPositionNoName) TableName() string      { return "t" }
func (ixPositionEmpty) TableName() string       { return "t" }
func (ixUniquePositionTwice) TableName() string { return "t" }

func TestIndexPositionMistakes(t *testing.T) {
	for v, want := range map[any]string{
		ixPositionTooFar{}:      "has 2 columns, so it has no position 3",
		ixPositionTwice{}:       "two columns at position 1",
		ixPositionZero{}:        `"0" is not a position from 1`,
		ixPositionWord{}:        `"first" is not a position from 1, asc, desc or an index type (btree, hash, gin`,
		ixDirectionTwice{}:      "direction twice",
		ixPositionNoName{}:      "name of the index before the colon",
		ixPositionEmpty{}:       `"" is not`,
		ixUniquePositionTwice{}: "two columns at position 2",
	} {
		_, err := modelOf(reflect.TypeOf(v))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%T: %v, want an error saying %q", v, err, want)
		}
	}
}

type typed struct {
	ID    int64
	Tags  string `orm:"index=place_tags_idx:gin"`
	Geo   string `orm:"index=place_geo_idx:gist:spatial"`
	Body  string `orm:"index=place_body_idx:fulltext"`
	Title string `gorm:"index:place_title_idx,class:FULLTEXT"`
	Code  string `orm:"index=place_code_idx:hash"`
	Zone  string `orm:"index=place_zone_idx:hash:btree"`
	Near  string `orm:"index=place_near_idx:hnsw"`
	A     string `orm:"index=place_a_b_idx"`
	B     string `orm:"index=place_a_b_idx:brin"`
}

func (typed) TableName() string { return "place" }

func TestIndexTypesPerDatabase(t *testing.T) {
	m, err := modelOf(reflect.TypeFor[typed]())
	if err != nil {
		t.Fatal(err)
	}
	for _, ix := range m.indexes {
		if ix.name == "place_a_b_idx" && !slices.Equal(ix.methods, []string{"brin"}) {
			t.Errorf("a column without a type does not take its index's: %v", ix.methods)
		}
	}
	table := problem{text: "table does not exist", fix: fixTable}
	for d, wants := range map[Dialect][]string{
		Postgres: {
			`CREATE INDEX "place_tags_idx" ON "place" USING gin ("tags")`,
			`CREATE INDEX "place_geo_idx" ON "place" USING gist ("geo")`,
			`-- TODO place: index place_body_idx is of type fulltext, which postgres does not have; Postgres searches text with a gin index on to_tsvector`,
			`-- TODO place: index place_title_idx is of type fulltext, which postgres does not have`,
			`CREATE INDEX "place_code_idx" ON "place" USING hash ("code")`,
			`CREATE INDEX "place_zone_idx" ON "place" USING hash ("zone")`,
			`CREATE INDEX "place_near_idx" ON "place" USING hnsw ("near")`,
			`CREATE INDEX "place_a_b_idx" ON "place" USING brin ("a", "b")`,
		},
		MySQL: {
			"-- TODO place: index place_tags_idx is of type gin, which mysql does not have; list a type it has after it, as in index=place_tags_idx:gin:btree",
			"CREATE SPATIAL INDEX `place_geo_idx` ON `place` (`geo`)",
			"CREATE FULLTEXT INDEX `place_body_idx` ON `place` (`body`)",
			"CREATE FULLTEXT INDEX `place_title_idx` ON `place` (`title`)",
			"-- TODO place: index place_code_idx is of type hash, which mysql does not have; InnoDB makes a hash index a btree (a MEMORY or NDB table has hash",
			"CREATE INDEX `place_zone_idx` ON `place` (`zone`)",
			"-- TODO place: index place_near_idx is of type hnsw",
		},
		MariaDB: {
			"CREATE SPATIAL INDEX `place_geo_idx` ON `place` (`geo`)",
			"-- TODO place: index place_a_b_idx is of type brin, which mariadb does not have",
		},
	} {
		got := draftOf(t, d, typed{}, table)
		for _, s := range wants {
			if !strings.Contains(got, s) {
				t.Errorf("%s draft lacks %s:\n%s", d, s, got)
			}
		}
	}
}

type ixDescGin struct {
	ID int64
	A  string `orm:"index=x_idx:gin"`
	B  string `orm:"index=x_idx:desc"`
}

type ixDescGORMType struct {
	ID int64
	A  string `gorm:"index:x_idx,type:gist,sort:desc"`
}

type ixUniqueGin struct {
	ID int64
	A  string `orm:"unique=k:gin"`
}

type ixTypeTwice struct {
	ID int64
	A  string `orm:"index=x_idx:gin:GIN"`
}

func (ixDescGin) TableName() string      { return "t" }
func (ixDescGORMType) TableName() string { return "t" }
func (ixUniqueGin) TableName() string    { return "t" }
func (ixTypeTwice) TableName() string    { return "t" }

func TestIndexTypeMistakes(t *testing.T) {
	for v, want := range map[any]string{
		ixDescGin{}:      "index x_idx is gin and has a desc column",
		ixDescGORMType{}: "index x_idx is gist and has a desc column",
		ixUniqueGin{}:    "a unique index is a btree",
		ixTypeTwice{}:    "gives type gin twice",
	} {
		_, err := modelOf(reflect.TypeOf(v))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%T: %v, want an error saying %q", v, err, want)
		}
	}
}
