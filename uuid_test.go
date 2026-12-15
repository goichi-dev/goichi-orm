package orm

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"
)

type uuidRow struct {
	ID   UUID
	Name string
}

func (uuidRow) TableName() string { return "uuid_rows" }

type uuidText struct {
	ID   string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name string
}

func (uuidText) TableName() string { return "uuid_rows" }

type uuidPart struct {
	Hosp string `orm:"pk"`
	ID   UUID   `orm:"pk"`
}

func (uuidPart) TableName() string { return "uuid_parts" }

func TestUUID(t *testing.T) {
	seen := map[UUID]bool{}
	fractions := map[string]bool{}
	var last UUID
	for range 20000 {
		before := time.Now().UnixMilli()
		u := NewUUID()
		after := time.Now().UnixMilli()
		s := u.String()
		ms := int64(u[0])<<40 | int64(u[1])<<32 | int64(u[2])<<24 | int64(u[3])<<16 | int64(u[4])<<8 | int64(u[5])
		if len(s) != 36 || s[14] != '7' || !strings.ContainsRune("89ab", rune(s[19])) || ms < before || ms > after || seen[u] {
			t.Fatalf("%s at %d..%d", s, before, after)
		}
		seen[u] = true
		fractions[string(u[6:8])] = true
		if back, err := ParseUUID(strings.ToUpper(s)); err != nil || back != u {
			t.Fatal(back, err)
		}
		if string(last[:8]) > string(u[:8]) {
			t.Fatalf("%s came before %s", last, u)
		}
		last = u
	}
	if len(fractions) < 2 {
		t.Error("UUIDs of one millisecond are not in order")
	}
	for _, in := range []string{"", "x", "0198c5a27b1e7c3d9f102a4b6c8d0e1f", "{0198c5a2-7b1e-7c3d-9f10-2a4b6c8d0e1f}", "0198c5a2-7b1e-7c3d-9f10-2a4b6c8d0e1g",
		"0198c5a2-7b1e-7c3d-9f10-2a4b6c8d0e1", "0198c5a2_7b1e-7c3d-9f10-2a4b6c8d0e1f", "0198c5a2-7b1e-7c3d-9f1--2a4b6c8d0e1f"} {
		if u, err := ParseUUID(in); err == nil {
			t.Errorf("%q read as %s", in, u)
		}
	}
	var u UUID
	if b, err := u.MarshalText(); err != nil || string(b) != "" {
		t.Error(string(b), err)
	}
	if _, err := u.Value(); err == nil {
		t.Error("the zero UUID was written")
	}
	if err := u.UnmarshalText([]byte("nope")); err == nil || !u.IsZero() {
		t.Error(u, err)
	}
	if err := u.Scan(nil); err == nil {
		t.Error("NULL was read")
	}
	if err := u.Scan([]byte(last.String())); err != nil || u != last || u.Compare(UUID{}) != 1 {
		t.Error(u, err)
	}
}

func TestInsertUUIDKey(t *testing.T) {
	ctx := context.Background()
	db := New(&captured{}, Postgres)
	r := uuidRow{Name: "a"}
	_ = Insert(ctx, db, &r)
	if r.ID.IsZero() {
		t.Error("no key")
	}
	own := r.ID
	if _ = Insert(ctx, db, &r); r.ID != own {
		t.Error("a key that was set changed")
	}
	rows := make([]uuidText, 3)
	_ = InsertAll(ctx, db, rows)
	if _, err := ParseUUID(rows[0].ID); err != nil || rows[0].ID == rows[1].ID {
		t.Error(rows, err)
	}
	if err := Insert(ctx, db, &uuidPart{Hosp: "10001"}); err == nil || !strings.Contains(err.Error(), "primary key id") {
		t.Errorf("a part of a key: %v", err)
	}
	if err := Upsert(ctx, db, &uuidRow{}, OnConflict().DoUpdateAll()); err == nil || !strings.Contains(err.Error(), "primary key id") {
		t.Errorf("upsert without a key: %v", err)
	}
	for _, tt := range []struct{ typ, want string }{{"uuid", ""}, {"char(36)", ""}, {"text", ""}, {"bigint", "UUID"}, {"binary(16)", "UUID"}, {"bytea", "UUID"}} {
		if got := fieldFits(reflect.TypeFor[*UUID](), tt.typ); (got == "") != (tt.want == "") {
			t.Errorf("%s: %q", tt.typ, got)
		}
	}
}
