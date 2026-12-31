package orm

import (
	"database/sql"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestColumnLine(t *testing.T) {
	text := "CREATE TABLE `x` (\n  `id` bigint(20) NOT NULL AUTO_INCREMENT,\n  `a` varchar(20) COLLATE utf8mb4_bin DEFAULT 'a, ''b',\n" +
		"  `up` datetime DEFAULT current_timestamp() ON UPDATE current_timestamp(),\n  `sum` int GENERATED ALWAYS AS (`id` + 1) VIRTUAL,\n" +
		"  `lim` int DEFAULT NULL CHECK (`lim` > 0),\n  `hid` int /*!80023 INVISIBLE */,\n  `odd` varchar(9) DEFAULT 'a\n',\n  `semi` varchar(9) DEFAULT ';',\n" +
		"  `cr` varchar(9) DEFAULT 'a\rb',\n  `old` int COMMENT 'x',\n  `back` varchar(9) DEFAULT 'a\\\\b',\n  `raw` binary(2) DEFAULT '\xff0',\n  `last` int DEFAULT NULL\n) ENGINE=InnoDB"
	for name, want := range map[string]string{
		"id": "bigint(20) NOT NULL AUTO_INCREMENT", "a": "varchar(20) COLLATE utf8mb4_bin DEFAULT 'a, ''b'",
		"up":  "datetime DEFAULT current_timestamp() ON UPDATE current_timestamp()",
		"sum": "", "lim": "", "hid": "", "odd": "", "semi": "", "cr": "", "old": "", "back": "", "raw": "", "none": "", "last": "int DEFAULT NULL",
	} {
		if want != "" {
			want = "`" + name + "` " + want
		}
		if got := columnLine(text, "`"+name+"`"); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}

func TestCommentOutsideOfUTF8MB3(t *testing.T) {
	for d, bad := range map[Dialect]bool{Postgres: false, MySQL: true, MariaDB: true} {
		if got := (&draft{d: d}).badComment("ก 😀") != ""; got != bad || (&draft{d: d}).badComment("ก €") != "" {
			t.Errorf("%s: %v", d, got)
		}
	}
}

func TestDraftKeepsTextInItsComment(t *testing.T) {
	dr := &draft{d: Postgres, notes: []string{"a\rDROP TABLE x;\nDROP"}, todos: []string{"b\rDROP TABLE y;\nDROP"}}
	if s := dr.String(); strings.Contains(s, "\r") || strings.Contains(s, "\nDROP") {
		t.Errorf("%q", s)
	}
}

func TestBadCommentIsANote(t *testing.T) {
	dr := &draft{d: Postgres}
	for _, c := range []string{"a\\b", "a\nb", "a\xffb"} {
		m := &model{table: "x", cols: []column{{name: "a", tag: fieldTag{comment: c}}}}
		dr.stmts, dr.notes = nil, nil
		if dr.writeComments(m, []dbComment{{Name: "a", Can: true}}); len(dr.stmts) != 0 || len(dr.notes) != 1 || len(dr.todos) != 0 {
			t.Errorf("%q: %q %q %q", c, dr.stmts, dr.notes, dr.todos)
		}
	}
}

type saidUnit struct {
	ID     int64        `json:"id" orm:"pk,comment=รหัสหน่วย"`
	Code   string       `json:"unit_code" orm:"code,comment=รหัส"`
	Name   string       `json:"name" orm:"comment=ชื่อหน่วย"`
	Type   string       `json:"type" orm:"comment=ชนิด"`
	Tags   []string     `json:"tags" orm:"json,comment=ป้าย"`
	Active *bool        `json:"active" orm:"comment=ใช้งาน"`
	Bare   string       `json:"bare"`
	May    sql.NullBool `json:"may" orm:"comment=อนุญาต"`
	Seen   time.Time    `json:"seen" orm:"comment=เห็นล่าสุด"`
	Secret string       `json:"-" orm:"comment=ลับ"`
}

func (saidUnit) TableName() string { return "said_units" }

type saidAsset struct {
	ID   int64  `json:"id" orm:"pk,comment=รหัสครุภัณฑ์"`
	Name string `json:"name"`
	Type string `json:"type" orm:"comment=ชนิด"`
}

func (saidAsset) TableName() string { return "said_assets" }

func TestColumnCommentsOfFields(t *testing.T) {
	text := reflect.TypeFor[string]()
	say := ColumnComments(saidUnit{}, &saidAsset{})
	for _, c := range []struct {
		typ       reflect.Type
		tag, want string
	}{
		{reflect.TypeFor[int64](), `json:"id"`, ""},
		{text, `json:"unit_code"`, "รหัส"},
		{reflect.TypeFor[*string](), `query:"code"`, "รหัส"},
		{text, `json:"name"`, ""},
		{text, `json:"type,omitempty"`, "ชนิด"},
		{text, `param:"type"`, "ชนิด"},
		{text, `form:"type"`, "ชนิด"},
		{text, `header:"type"`, "ชนิด"},
		{reflect.TypeFor[[]string](), `json:"type"`, ""},
		{reflect.TypeFor[struct{}](), `json:"type"`, ""},
		{reflect.TypeFor[any](), `json:"type"`, "ชนิด"},
		{reflect.TypeFor[[]string](), `json:"tags"`, "ป้าย"},
		{text, `json:"tags"`, ""},
		{reflect.TypeFor[bool](), `json:"active"`, "ใช้งาน"},
		{reflect.TypeFor[*bool](), `query:"active"`, "ใช้งาน"},
		{reflect.TypeFor[bool](), `json:"may"`, "อนุญาต"},
		{reflect.TypeFor[int64](), `json:"active"`, ""},
		{text, `query:"active"`, ""},
		{reflect.TypeFor[any](), `query:"active"`, "ใช้งาน"},
		{reflect.TypeFor[bool](), `json:"type"`, ""},
		{text, `json:"seen"`, "เห็นล่าสุด"},
		{reflect.TypeFor[Date](), `json:"seen"`, "เห็นล่าสุด"},
		{text, `json:"bare"`, ""},
		{text, `json:"-"`, ""},
		{text, `json:"secret"`, "ลับ"},
		{text, `json:"type" query:"code"`, ""},
		{text, `json:"unit_code" query:"code"`, "รหัส"},
		{text, `json:"Type"`, ""},
		{text, ``, ""},
		{text, `json:"name" orm:"x,comment=ของตัวเอง"`, "ของตัวเอง"},
		{text, `json:"type" orm:"-"`, "ชนิด"},
		{text, `json:"type" orm:"nosuch=1"`, "ชนิด"},
	} {
		if got := say(nil, reflect.StructField{Name: "X", Type: c.typ, Tag: reflect.StructTag(c.tag)}); got != c.want {
			t.Errorf("%s `%s`: %q, want %q", c.typ, c.tag, got, c.want)
		}
	}
	if got := ColumnComments(saidUnit{})(nil, reflect.StructField{Name: "X", Type: text, Tag: `json:"name"`}); got != "ชื่อหน่วย" {
		t.Errorf("one model: %q", got)
	}
	for _, bad := range []any{nil, 5, struct{ ID int }{}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%T is taken", bad)
				}
			}()
			ColumnComments(bad)
		}()
	}
}
