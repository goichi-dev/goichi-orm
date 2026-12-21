package itest

import (
	"context"
	"database/sql"
	"reflect"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type jsonVitals struct {
	Pulse int    `json:"pulse"`
	Note  string `json:"note,omitempty"`
}

type jsonRow struct {
	ID     int64
	Tags   []string          `gorm:"serializer:json"`
	Meta   map[string]string `orm:"json"`
	Vitals jsonVitals        `gorm:"serializer:json"`
	Extra  *jsonVitals       `gorm:"serializer:json"`
}

func (jsonRow) TableName() string { return "json_rows" }

func TestJSONFields(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "json_rows")
		if err := orm.AutoMigrate(ctx, db, jsonRow{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, jsonRow{}); err != nil {
			t.Fatal(err)
		}
		in := jsonRow{Tags: []string{"a", "ไทย"}, Meta: map[string]string{"k": "v"}, Vitals: jsonVitals{Pulse: 72, Note: "ok"}}
		if err := orm.Insert(ctx, db, &in); err != nil {
			t.Fatal(err)
		}
		got, err := orm.Find[jsonRow](ctx, db, in.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, in) {
			t.Fatalf("read back %+v, wrote %+v", got, in)
		}
		got.Extra, got.Tags = &jsonVitals{Pulse: 60}, nil
		if _, err := orm.Update(ctx, db, &got, "extra", "tags"); err != nil {
			t.Fatal(err)
		}
		if _, err := orm.UpdateWhere[jsonRow](ctx, db, map[string]any{"meta": map[string]string{"x": "y"}}, "id = ?", in.ID); err != nil {
			t.Fatal(err)
		}
		rows, err := orm.Select[jsonRow](ctx, db, "SELECT * FROM json_rows WHERE id = ?", in.ID)
		if err != nil || len(rows) != 1 {
			t.Fatal(rows, err)
		}
		r := rows[0]
		if r.Extra == nil || r.Extra.Pulse != 60 || r.Tags != nil || r.Meta["x"] != "y" || r.Vitals.Pulse != 72 {
			t.Fatalf("after updates %+v", r)
		}
		mustExec(t, db, "UPDATE json_rows SET extra = NULL")
		if r, err := orm.Find[jsonRow](ctx, db, in.ID); err != nil || r.Extra != nil {
			t.Fatalf("NULL into a pointer: %+v %v", r, err)
		}
		if _, err := orm.Get[jsonRow](ctx, db, "SELECT id, tags, meta, NULL AS vitals, extra FROM json_rows"); err == nil {
			t.Fatal("NULL into a struct field must be an error")
		}
	})
}
