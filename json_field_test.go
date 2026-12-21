package orm

import (
	"context"
	"database/sql/driver"
	"reflect"
	"strings"
	"testing"
)

type jsonFields struct {
	ID     int64
	Tags   []string          `gorm:"serializer:json"`
	Meta   map[string]any    `orm:"json"`
	Vitals vitals            `gorm:"serializer:json"`
	Extra  *vitals           `gorm:"type:jsonb;serializer:json"`
	Labels map[string]string `orm:"json" gorm:"serializer:json"`
}

func (jsonFields) TableName() string { return "json_fields" }

type jsonGob struct {
	ID   int64
	Data []byte `gorm:"serializer:gob"`
}

func (jsonGob) TableName() string { return "json_gob" }

type jsonKey struct {
	ID map[string]int `orm:"pk,json"`
}

func (jsonKey) TableName() string { return "json_key" }

func written(t *testing.T, q *captured, m *model, col string) any {
	t.Helper()
	v := q.value(t, m, col)
	valuer, ok := v.(driver.Valuer)
	if !ok {
		return v
	}
	dv, err := valuer.Value()
	if err != nil {
		t.Fatal(err)
	}
	return dv
}

func TestJSONFieldsWritten(t *testing.T) {
	ctx := context.Background()
	q := &captured{}
	db := New(q, MySQL)
	m, err := modelOf(reflect.TypeFor[jsonFields]())
	if err != nil {
		t.Fatal(err)
	}
	row := jsonFields{Tags: []string{"a", "ไทย"}, Meta: map[string]any{"n": 1}, Vitals: vitals{Pulse: 72}}
	_ = Insert(ctx, db, &row)
	for col, want := range map[string]any{
		"tags":   `["a","ไทย"]`,
		"meta":   `{"n":1}`,
		"vitals": `{"pulse":72}`,
		"extra":  nil,
		"labels": `null`,
	} {
		if got := written(t, q, m, col); got != want {
			t.Errorf("Insert %s: %#v, want %#v", col, got, want)
		}
	}
	row.ID, row.Extra = 7, &vitals{Pulse: 60}
	_, _ = Update(ctx, db, &row, "extra", "tags")
	if got := written(t, q, m, "extra"); got != `{"pulse":60}` {
		t.Errorf("Update extra: %#v", got)
	}
	_, _ = UpdateWhere[jsonFields](ctx, db, map[string]any{"meta": map[string]any{"k": "v"}}, "id = ?", 7)
	if got := written(t, q, m, "meta"); got != `{"k":"v"}` {
		t.Errorf("UpdateWhere meta: %#v", got)
	}
}

func TestJSONFieldsRead(t *testing.T) {
	var row jsonFields
	v := reflect.ValueOf(&row).Elem()
	read := func(field string, src any) error {
		d := jsonDest{to: v.FieldByName(field), json: true}
		return d.Scan(src)
	}
	if err := read("Tags", []byte(`["x"]`)); err != nil || len(row.Tags) != 1 || row.Tags[0] != "x" {
		t.Error(row.Tags, err)
	}
	if err := read("Vitals", `{"pulse":80}`); err != nil || row.Vitals.Pulse != 80 {
		t.Error(row.Vitals, err)
	}
	row.Extra = &vitals{}
	if err := read("Extra", nil); err != nil || row.Extra != nil {
		t.Error(row.Extra, err)
	}
	if err := read("Tags", nil); err != nil || row.Tags != nil {
		t.Error(row.Tags, err)
	}
	if err := read("Vitals", nil); err == nil || !strings.Contains(err.Error(), "pointer") {
		t.Errorf("NULL into a struct: %v", err)
	}
	for _, src := range []any{`{"pulse":"secret"}`, `secret`, 5} {
		if err := read("Vitals", src); err == nil || strings.Contains(err.Error(), "secret") || row.Vitals.Pulse != 80 {
			t.Errorf("%v: %v %v", src, row.Vitals, err)
		}
	}
}

func TestJSONFieldMistakes(t *testing.T) {
	for _, c := range []struct {
		typ  reflect.Type
		want string
	}{
		{reflect.TypeFor[jsonGob](), `serializer "gob" is not supported`},
		{reflect.TypeFor[jsonKey](), "a json field is not a key"},
	} {
		if _, err := modelOf(c.typ); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.typ, err, c.want)
		}
	}
	got := draftOf(t, Postgres, jsonFields{}, problem{fix: fixTable})
	for _, s := range []string{`"tags" JSONB NOT NULL`, `"meta" JSONB NOT NULL`, `"extra" jsonb,`, `"vitals" JSONB NOT NULL`} {
		if !strings.Contains(got, s) {
			t.Errorf("draft lacks %s:\n%s", s, got)
		}
	}
	if got := draftOf(t, MySQL, jsonFields{}, problem{fix: fixTable}); !strings.Contains(got, "`tags` JSON NOT NULL") {
		t.Errorf("MySQL draft:\n%s", got)
	}
}
