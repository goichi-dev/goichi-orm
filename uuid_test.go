package orm

import (
	"context"
	"database/sql"
	"reflect"
	"strings"
	"testing"
	"uuid"
)

type uuidRow struct {
	ID   uuid.UUID
	Name string
}

func (uuidRow) TableName() string { return "uuid_rows" }

type uuidText struct {
	ID   string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name string
}

func (uuidText) TableName() string { return "uuid_rows" }

type uuidPart struct {
	Hosp string    `orm:"pk"`
	ID   uuid.UUID `orm:"pk"`
}

func (uuidPart) TableName() string { return "uuid_parts" }

func TestUUIDValues(t *testing.T) {
	ctx := context.Background()
	q := &captured{}
	db := New(q, Postgres)
	id := uuid.NewV7()
	var none *uuid.UUID
	args := []any{id, "x", &id, none, Array([]uuid.UUID{id})}
	_, _ = db.Exec(ctx, "SELECT $1, $2, $3, $4, $5", args...)
	want := []any{id.String(), "x", id.String(), nil, []string{id.String()}}
	if !reflect.DeepEqual(q.args, want) {
		t.Errorf("%#v", q.args)
	}
	args = []any{id, &id}
	_, _ = db.Exec(ctx, "SELECT $1, $2", args...)
	if args[0] != id || args[1] != &id {
		t.Error("the caller's values changed")
	}
	q.query = ""
	if _, err := db.Exec(ctx, "INSERT INTO t VALUES (?)", uuid.Nil()); err == nil || !strings.Contains(err.Error(), "value 1") || q.query != "" {
		t.Error(q.query, err)
	}
	var unset uuid.UUID
	for _, v := range []any{&unset, sql.Null[uuid.UUID]{Valid: true}, Array([]uuid.UUID{id, unset}), []uuid.UUID{id, unset}} {
		if _, err := db.Exec(ctx, "DELETE FROM t WHERE id IN (?)", v); err == nil || !strings.Contains(err.Error(), "not set") || q.query != "" {
			t.Errorf("%T: %s %v", v, q.query, err)
		}
	}
	if _, _ = db.Exec(ctx, "INSERT INTO t VALUES (?, ?)", sql.Null[uuid.UUID]{}, sql.Null[uuid.UUID]{V: id, Valid: true}); !reflect.DeepEqual(q.args, []any{nil, id.String()}) {
		t.Errorf("%#v", q.args)
	}
	q.query = ""
	if _, err := Get[int](ctx, db, "SELECT 1 FROM t WHERE a = ? AND b = ?", 1, uuid.Nil()); err == nil || !strings.Contains(err.Error(), "value 2") || q.query != "" {
		t.Error(q.query, err)
	}
	if _, err := Find[uuidRow](ctx, db, id.String()); err == nil || q.query != "" {
		t.Error("a string was taken for a UUID key")
	}
	if _, _ = Find[uuidRow](ctx, db, id); q.query == "" || q.args[0] != id.String() {
		t.Error(q.query, q.args)
	}
	if _, _ = Find[uuidText](ctx, db, id); q.args[0] != id.String() {
		t.Error(q.args)
	}
}

func TestInsertUUIDKey(t *testing.T) {
	ctx := context.Background()
	db := New(&captured{}, Postgres)
	r := uuidRow{Name: "a"}
	_ = Insert(ctx, db, &r)
	if r.ID == uuid.Nil() || r.ID.String()[14] != '7' {
		t.Error("no key")
	}
	own := r.ID
	if _ = Insert(ctx, db, &r); r.ID != own {
		t.Error("a key that was set changed")
	}
	rows := make([]uuidText, 3)
	_ = InsertAll(ctx, db, rows)
	if _, err := uuid.Parse(rows[0].ID); err != nil || rows[0].ID == rows[1].ID {
		t.Error(rows, err)
	}
	if err := Insert(ctx, db, &uuidPart{Hosp: "10001"}); err == nil || !strings.Contains(err.Error(), "primary key id") {
		t.Errorf("a part of a key: %v", err)
	}
	if err := Upsert(ctx, db, &uuidRow{}, OnConflict().DoUpdateAll()); err == nil || !strings.Contains(err.Error(), "primary key id") {
		t.Errorf("upsert without a key: %v", err)
	}
	for _, tt := range []struct{ typ, want string }{{"uuid", ""}, {"char(36)", ""}, {"text", ""}, {"bigint", "UUID"}, {"binary(16)", "UUID"}, {"bytea", "UUID"}} {
		if got := fieldFits(reflect.TypeFor[*uuid.UUID](), tt.typ); (got == "") != (tt.want == "") {
			t.Errorf("%s: %q", tt.typ, got)
		}
	}
}
