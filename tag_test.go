package orm

import (
	"reflect"
	"strings"
	"testing"
)

func TestReadTag(t *testing.T) {
	type row struct {
		Plain     string
		Named     string  `orm:"title"`
		Key       int     `orm:"pk"`
		BirthDay  Date    `orm:"type=date"`
		Price     float64 `orm:"price,type=numeric(10,2),default=0"`
		Enum      string  `orm:", type=enum('a,b','c)'), default='a,b' , notnull"`
		Both      string  `orm:"unique" db:"hosp"`
		Reserved  string  `db:"default" orm:"size=20"`
		ReadOnly  string  `orm:"readonly,omitzero,unique=a_idx,unique=b_idx"`
		Old       string  `db:"old,pk"`
		Gorm      string  `gorm:"column:g;type:text;size:9;not null;default:'x'"`
		OrmFirst  string  `orm:"mine,type=date" gorm:"column:theirs;type:text;size:9"`
		Skip      string  `orm:"-"`
		SkipDB    string  `db:"-"`
		SkipGorm  string  `gorm:"-"`
		NotSkip   string  `db:"-" orm:"kept"`
		NotSkip2  string  `orm:"kept2" gorm:"-"`
		Migration string  `gorm:"-:migration"`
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
		{name: "g", typ: "text", size: "9", notNull: true, def: "'x'"},
		{name: "mine", tagged: true, typ: "date", size: "9"},
		{tagged: true, skip: true},
		{tagged: true, skip: true},
		{skip: true},
		{name: "kept", tagged: true},
		{name: "kept2", tagged: true},
		{name: "migration"},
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
	} {
		_, err := readTag(reflect.StructField{Name: "X", Type: reflect.TypeFor[string](), Tag: reflect.StructTag(tag)})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", tag, err, want)
		}
	}
}
