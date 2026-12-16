package itest

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"strings"
	"testing"
	"uuid"

	orm "github.com/goichi-dev/goichi-orm"
)

type uuidOrder struct {
	ID        uuid.UUID `orm:"pk"`
	Customer  uuid.UUID
	Coupon    *uuid.UUID
	Code      string  `orm:"order_code,size=20,unique"`
	Price     float64 `orm:"type=numeric(10,2),default=7.5"`
	Status    string  `orm:"size=10,omitzero,default='new, open'"`
	CreatedBy uuid.UUID
	UpdatedBy *uuid.UUID
}

func (uuidOrder) TableName() string { return "orm_uuid_orders" }

type uuidOrderText struct {
	ID       string  `orm:"pk,type=uuid"`
	Customer string  `gorm:"type:uuid"`
	Coupon   *string `gorm:"type:uuid"`
	Code     string  `db:"order_code,unique"`
	Price    float64
	Status   string
	By       string  `orm:"created_by"`
	Last     *string `orm:"updated_by"`
}

func (uuidOrderText) TableName() string { return "orm_uuid_orders" }

type uuidWrong struct {
	ID    uuid.UUID `orm:"pk"`
	Price uuid.UUID
}

func (uuidWrong) TableName() string { return "orm_uuid_orders" }

type auditRow struct {
	orm.Model
	Name string
}

func (auditRow) TableName() string { return "orm_audit" }

type UUID [16]byte

func (u UUID) Value() (driver.Value, error) { return uuid.UUID(u).String(), nil }

func (u *UUID) Scan(src any) (err error) {
	var text sql.NullString
	if err = text.Scan(src); err == nil {
		*(*uuid.UUID)(u), err = uuid.Parse(text.String)
	}
	return err
}

type otherUUID struct {
	ID   UUID `orm:"pk"`
	Next *UUID
}

func (otherUUID) TableName() string { return "orm_uuid_other" }

func TestUUIDOfAnotherPackage(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_uuid_other")
		if err := orm.AutoMigrate(ctx, db, otherUUID{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, otherUUID{}); err != nil {
			t.Error(err)
		}
		var row otherUUID
		if err := orm.Insert(ctx, db, &row); err != nil || row.ID == (UUID{}) {
			t.Fatal(row, err)
		}
		got, err := orm.Get[otherUUID](ctx, db, "SELECT * FROM orm_uuid_other WHERE id IN (?)", []UUID{row.ID})
		if err != nil || got != row {
			t.Error(got, err)
		}
	})
}

func TestUUID(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_uuid_orders")
		if err := orm.AutoMigrate(ctx, db, uuidOrder{}); err != nil {
			t.Fatal(err)
		}
		for _, m := range []any{uuidOrder{}, uuidOrderText{}} {
			if err := orm.Check(ctx, db, m); err != nil {
				t.Error(err)
			}
		}
		if err := orm.Check(ctx, db, uuidWrong{}); err == nil || !strings.Contains(err.Error(), "uuid.UUID cannot read") {
			t.Errorf("Check says %v", err)
		}

		somchai, malee, coupon := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
		as := func(u uuid.UUID) context.Context { return orm.WithUser(ctx, u.String()) }
		one := uuidOrder{Customer: malee, Coupon: &coupon, Code: "A", CreatedBy: malee}
		if err := orm.Insert(as(somchai), db, &one); err != nil {
			t.Fatal(err)
		}
		text := uuidOrderText{Customer: malee.String(), Code: "B", Status: "x", By: somchai.String()}
		if err := orm.Insert(ctx, db, &text); err != nil {
			t.Fatal(err)
		}
		many := []uuidOrder{{Customer: malee, Code: "C"}, {Customer: malee, Code: "D"}}
		if err := orm.InsertAll(as(malee), db, many); err != nil {
			t.Fatal(err)
		}
		if n, err := orm.Update(as(malee), db, &one, "price"); err != nil || n != 1 {
			t.Fatal(n, err)
		}
		got, err := orm.Get[uuidOrder](ctx, db, "SELECT * FROM orm_uuid_orders WHERE id = ?", one.ID)
		if err != nil || got.ID != one.ID || got.Customer != malee || got.Coupon == nil || *got.Coupon != coupon ||
			got.CreatedBy != somchai || got.UpdatedBy == nil || *got.UpdatedBy != malee || got.Price != 0 || got.Status != "new, open" {
			t.Errorf("got %+v %v", got, err)
		}
		list, err := orm.Select[uuidOrderText](ctx, db, "SELECT * FROM orm_uuid_orders WHERE id IN (?) ORDER BY id",
			[]uuid.UUID{one.ID, many[0].ID, many[1].ID})
		if err != nil || len(list) != 3 || list[0].ID != one.ID.String() || list[2].ID != many[1].ID.String() || list[0].Coupon == nil || list[1].Coupon != nil {
			t.Errorf("got %+v %v", list, err)
		}
		if id, err := orm.Get[uuid.UUID](ctx, db, "SELECT id FROM orm_uuid_orders WHERE order_code = ?", "B"); err != nil || id.String() != text.ID {
			t.Error(id, text.ID, err)
		}
		if err := orm.Insert(as(somchai), db, &uuidOrder{Code: "E"}); err == nil {
			t.Error("an unset UUID was written")
		}
		if n := count(t, db, "orm_uuid_orders"); n != 4 {
			t.Errorf("%d rows", n)
		}
	})
}

func TestModelAndUser(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_audit")
		if err := orm.AutoMigrate(ctx, db, auditRow{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, auditRow{}); err != nil {
			t.Error(err)
		}
		forged := "admin"
		row := auditRow{Model: orm.Model{CreatedBy: &forged}, Name: "a"}
		if err := orm.Insert(orm.WithUser(ctx, "somchai"), db, &row); err != nil {
			t.Fatal(err)
		}
		check := func(step, created, updated string) {
			t.Helper()
			got, err := orm.Get[auditRow](ctx, db, "SELECT * FROM orm_audit WHERE id = ?", row.ID)
			if err != nil || got.CreatedBy == nil || got.UpdatedBy == nil || *got.CreatedBy != created || *got.UpdatedBy != updated || got.CreatedAt.IsZero() {
				t.Errorf("%s: %+v %v", step, got, err)
			}
		}
		check("insert", "somchai", "somchai")
		malee := orm.WithUser(ctx, "malee")
		if _, err := orm.Update(malee, db, &auditRow{Model: orm.Model{ID: row.ID}, Name: "b"}, orm.All); err != nil {
			t.Fatal(err)
		}
		check("update all", "somchai", "malee")
		if _, err := orm.UpdateWhere[auditRow](orm.WithUser(ctx, "job"), db, map[string]any{"name": "c", "updated_by": "admin"}, "id = ?", row.ID); err != nil {
			t.Fatal(err)
		}
		check("update where", "somchai", "job")
		if err := orm.Upsert(malee, db, &auditRow{Model: orm.Model{ID: row.ID}, Name: "d"}, orm.OnConflict().DoUpdate("name")); err != nil {
			t.Fatal(err)
		}
		check("upsert", "somchai", "malee")
		if _, err := orm.Update(ctx, db, &auditRow{Model: orm.Model{ID: row.ID}, Name: "e"}, "name"); err != nil {
			t.Fatal(err)
		}
		check("update without a user", "somchai", "malee")
	})
}

func TestStandardUUIDInRawSQL(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_uuid_raw")
		typ := "CHAR(36)"
		if d == orm.Postgres {
			typ = "UUID"
		}
		mustExec(t, db, "CREATE TABLE orm_uuid_raw (id "+typ+" PRIMARY KEY, next "+typ+" NULL)")
		a, b := uuid.NewV7(), uuid.NewV4()
		var none *uuid.UUID
		if _, err := db.Exec(ctx, "INSERT INTO orm_uuid_raw (id, next) VALUES (?, ?), (?, ?)", a, &b, b, none); err != nil {
			t.Fatal(err)
		}
		type row struct {
			ID   uuid.UUID
			Next *uuid.UUID
		}
		got, err := orm.Get[row](ctx, db, "SELECT id, next FROM orm_uuid_raw WHERE id = @id", sql.Named("id", a))
		if err != nil || got.ID != a || got.Next == nil || *got.Next != b {
			t.Error(got, err)
		}
		if got, err := orm.Get[row](ctx, db, "SELECT id, next FROM orm_uuid_raw WHERE next IS NULL"); err != nil || got.ID != b || got.Next != nil {
			t.Error(got, err)
		}
		if _, err := orm.Get[uuid.UUID](ctx, db, "SELECT next FROM orm_uuid_raw WHERE id = ?", b); err == nil {
			t.Error("NULL was read into a UUID")
		}
		ids, err := orm.Select[uuid.UUID](ctx, db, "SELECT id FROM orm_uuid_raw WHERE id IN (?)", []uuid.UUID{a, b})
		if err != nil || len(ids) != 2 {
			t.Error(ids, err)
		}
		if d == orm.Postgres {
			n, err := orm.Get[int](ctx, db, "SELECT COUNT(*) FROM orm_uuid_raw WHERE id = ANY(?)", orm.Array([]uuid.UUID{a, b}))
			if err != nil || n != 2 {
				t.Error(n, err)
			}
			if _, err := orm.Get[row](ctx, db, "SELECT id, next FROM orm_uuid_raw WHERE id = $1", a); err != nil {
				t.Error(err)
			}
		}
		c := uuid.NewV7()
		if _, err := db.Exec(ctx, "INSERT INTO orm_uuid_raw (id, next) VALUES (?, ?)", sql.Null[uuid.UUID]{V: c, Valid: true}, sql.Null[uuid.UUID]{}); err != nil {
			t.Error(err)
		}
		if n, err := orm.Get[sql.Null[uuid.UUID]](ctx, db, "SELECT next FROM orm_uuid_raw WHERE id = ?", c); err != nil || n.Valid {
			t.Error(n, err)
		}
		if n, err := orm.Get[sql.Null[uuid.UUID]](ctx, db, "SELECT id FROM orm_uuid_raw WHERE id = ?", c); err != nil || n.V != c {
			t.Error(n, err)
		}
		if _, err := db.Exec(ctx, "INSERT INTO orm_uuid_raw (id) VALUES (?)", uuid.UUID{}); err == nil || !strings.Contains(err.Error(), "not set") {
			t.Error(err)
		}
	})
}
