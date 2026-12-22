package orm

import (
	"reflect"
	"strings"
	"testing"
)

type fkOrder struct {
	Hosp      string  `orm:"pk,size=5,references=orders_visit_fk:app.visits.hosp"`
	No        int64   `orm:"pk"`
	Visit     int64   `orm:"references=orders_visit_fk:app.visits.seq,ondelete=cascade"`
	Ward      *int64  `orm:"references=wards.id,ondelete=setnull"`
	CreatedBy string  `orm:"size=20,references=users.id"`
	UpdatedBy string  `orm:"size=20,references=users.id,ondelete=restrict"`
	Named     *string `orm:"references"`
}

func (fkOrder) TableName() string { return "app.orders" }

func TestDraftForeignKeys(t *testing.T) {
	m, err := modelOf(reflect.TypeFor[fkOrder]())
	if err != nil {
		t.Fatal(err)
	}
	dr := &draft{d: Postgres}
	dr.model(m, []problem{{fix: fixTable}})
	want := `ALTER TABLE "app"."orders" ADD CONSTRAINT "orders_visit_fk" FOREIGN KEY ("hosp", "visit") REFERENCES "app"."visits" ("hosp", "seq") ON DELETE CASCADE
ALTER TABLE "app"."orders" ADD CONSTRAINT "orders_ward_fkey" FOREIGN KEY ("ward") REFERENCES "wards" ("id") ON DELETE SET NULL
ALTER TABLE "app"."orders" ADD CONSTRAINT "orders_created_by_fkey" FOREIGN KEY ("created_by") REFERENCES "users" ("id")
ALTER TABLE "app"."orders" ADD CONSTRAINT "orders_updated_by_fkey" FOREIGN KEY ("updated_by") REFERENCES "users" ("id") ON DELETE RESTRICT`
	if got := strings.Join(dr.last, "\n"); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if !strings.Contains(dr.String(), `"references" TEXT`) {
		t.Errorf("a column named references: got\n%s", dr.String())
	}
}

func TestReadReference(t *testing.T) {
	if got, err := readReference("fk:app.users.id"); err != nil || got != (refTag{"fk", "app.users", "id"}) {
		t.Errorf("got %v %v", got, err)
	}
	for _, in := range []string{"", "users", "users.", ".id", ":users.id", "a:b:users.id", "users.id)", "users .id", "us'ers.id"} {
		if got, err := readReference(in); err == nil {
			t.Errorf("%q: got %v, want an error", in, got)
		}
	}
}

type fkBadNull struct {
	ID int64
	A  string `orm:"references=users.id,ondelete=setnull"`
}

func (fkBadNull) TableName() string { return "fk_bad" }

type fkBadPartner struct {
	ID   int64
	Hosp string `orm:"references=k:visits.hosp"`
	Seq  *int64 `orm:"references=k:visits.seq,ondelete=setnull"`
}

func (fkBadPartner) TableName() string { return "fk_bad" }

type fkBadAlone struct {
	ID int64
	A  string `orm:"ondelete=cascade"`
}

func (fkBadAlone) TableName() string { return "fk_bad" }

type fkBadRule struct {
	ID int64
	A  string `orm:"references=users.id,ondelete=drop"`
}

func (fkBadRule) TableName() string { return "fk_bad" }

type fkBadGroup struct {
	ID int64
	A  string `orm:"references=k:users.id"`
	B  string `orm:"references=k:wards.no"`
}

func (fkBadGroup) TableName() string { return "fk_bad" }

func TestForeignKeysRefused(t *testing.T) {
	for _, ty := range []reflect.Type{reflect.TypeFor[fkBadNull](), reflect.TypeFor[fkBadPartner](), reflect.TypeFor[fkBadAlone](), reflect.TypeFor[fkBadRule](), reflect.TypeFor[fkBadGroup]()} {
		if m := buildModel(ty); m.err == nil {
			t.Errorf("%s passed", ty)
		}
	}
}
