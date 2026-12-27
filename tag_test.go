package orm

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

func TestReadTag(t *testing.T) {
	type row struct {
		Plain    string
		Named    string  `orm:"title"`
		Key      int     `orm:"pk"`
		BirthDay Date    `orm:"type=date"`
		Price    float64 `orm:"price,type=numeric(10,2),default=0"`
		Enum     string  `orm:", type=enum('a,b','c)'), default='a,b' , notnull"`
		Both     string  `orm:"unique" db:"hosp"`
		Reserved string  `db:"default" orm:"size=20"`
		ReadOnly string  `orm:"readonly,omitzero,unique=a_idx,unique=b_idx"`
		Old      string  `db:"old,pk"`
		Full     string  `orm:"g,type=text,size=9,notnull,default='x'"`
		Both2    string  `orm:"mine,type=date" gorm:"column:theirs;type:text;size:9;primaryKey"`
		Skip     string  `orm:"-"`
		SkipDB   string  `db:"-"`
		SkipBoth string  `orm:"-" gorm:"column:x"`
		NotSkip  string  `db:"-" orm:"kept"`
		NotSkip2 string  `orm:"kept2" gorm:"-"`
		Empty    string  `gorm:""`
	}
	want := []fieldTag{
		{name: "plain"},
		{name: "title", tagged: true},
		{name: "key", tagged: true, pk: true},
		{name: "birth_day", tagged: true, typ: "date"},
		{name: "price", tagged: true, typ: "numeric(10,2)", def: "0"},
		{name: "enum", tagged: true, typ: "enum('a,b','c)')", def: "'a,b'", notNull: true},
		{name: "hosp", tagged: true, uniques: []uniqueTag{{}}},
		{name: "default", tagged: true, size: "20"},
		{name: "read_only", tagged: true, readOnly: true, omitZero: true, uniques: []uniqueTag{{group: "a_idx"}, {group: "b_idx"}}},
		{name: "old", tagged: true, pk: true},
		{name: "g", tagged: true, typ: "text", size: "9", notNull: true, def: "'x'"},
		{name: "mine", tagged: true, typ: "date"},
		{tagged: true, skip: true},
		{tagged: true, skip: true},
		{tagged: true, skip: true},
		{name: "kept", tagged: true},
		{name: "kept2", tagged: true},
		{name: "empty"},
	}
	typ := reflect.TypeFor[row]()
	for i := range typ.NumField() {
		got, err := readTag(typ.Field(i))
		if got.skip {
			got.name = ""
		}
		if err != nil || !reflect.DeepEqual(got, want[i]) {
			t.Errorf("%s: got %+v %v, want %+v", typ.Field(i).Name, got, err, want[i])
		}
	}
	for tag, want := range map[string]string{
		`orm:"typ=date"`:               `unknown orm tag option "typ=date"`,
		`orm:"x,primary"`:              `unknown orm tag option "primary"`,
		`db:"x,primary"`:               `unknown db tag option "primary"`,
		`orm:"x,default"`:              "omitzero",
		`orm:"default"`:                "omitzero",
		`orm:"x,type="`:                "needs a value",
		`orm:"x,size=0"`:               "positive",
		`orm:"x,size=a"`:               "positive",
		`orm:"size=a"`:                 "positive",
		`orm:"x,pk=1"`:                 "takes no value",
		`orm:"x,unique="`:              "name of the index",
		`orm:"x,type=numeric(10"`:      "open",
		`orm:"x,type=numeric)10("`:     "parenthesis",
		`orm:"x,default='a"`:           "open quote",
		`orm:"column(name);pk"`:        "unknown orm tag option",
		`orm:"column:name;primaryKey"`: "unknown orm tag option",
		`gorm:"primaryKey"`:            "a gorm tag is not read",
		`gorm:"-"`:                     `orm:"-" for -`,
		`db:"x" gorm:"primaryKey"`:     `orm:"pk" for primaryKey`,
		`gorm:"column:x" db:"-"`:       "",
	} {
		_, err := readTag(reflect.StructField{Name: "X", Type: reflect.TypeFor[string](), Tag: reflect.StructTag(tag)})
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: got %v, want %q", tag, err, want)
		}
	}
}

type gormBase struct {
	Hospcode string `gorm:"primaryKey"`
}

type gormVisit struct {
	gormBase
	ID int64
}

type gormPrefixed struct {
	ID       int64
	GormName `gorm:"embedded;embeddedPrefix:name_"`
}

type GormName struct{ First string }

type gormHidden struct {
	ID     int64
	hidden string `gorm:"column:x"`
}

func (gormVisit) TableName() string    { return "visits" }
func (gormPrefixed) TableName() string { return "people" }
func (gormHidden) TableName() string   { return "hidden" }

func TestGORMTagsAreErrors(t *testing.T) {
	ctx := context.Background()
	q := &captured{}
	db := New(q, Postgres)
	for name, err := range map[string]error{
		"Insert": Insert(ctx, db, &gormVisit{ID: 1}),
		"Update": errOf(Update(ctx, db, &gormVisit{ID: 1}, All)),
		"Delete": errOf(Delete(ctx, db, &gormVisit{ID: 1})),
		"prefix": Insert(ctx, db, &gormPrefixed{ID: 1}),
		"read":   planFor(reflect.TypeFor[gormVisit]()).err,
	} {
		if err == nil || !strings.Contains(err.Error(), "a gorm tag is not read") || q.query != "" {
			t.Errorf("%s: %v, sent %q", name, err, q.query)
		}
	}
	if err := errOf(Delete(ctx, db, &gormVisit{ID: 1})); !strings.Contains(err.Error(), "orm.gormBase.Hospcode") {
		t.Errorf("the error does not name the field: %v", err)
	}
	if _, err := modelOf(reflect.TypeFor[gormHidden]()); err != nil || (gormHidden{hidden: "x"}).hidden == "" {
		t.Errorf("a field that is no column: %v", err)
	}
}

func errOf[T any](_ T, err error) error { return err }
