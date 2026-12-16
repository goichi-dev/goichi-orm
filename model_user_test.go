package orm

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
	"uuid"
)

type captured struct {
	query string
	args  []any
}

func (c *captured) QueryContext(_ context.Context, q string, args ...any) (*sql.Rows, error) {
	c.query, c.args = q, args
	return nil, errors.New("captured")
}

func (c *captured) ExecContext(_ context.Context, q string, args ...any) (sql.Result, error) {
	c.query, c.args = q, args
	return nil, errors.New("captured")
}

type audited struct {
	Model
	Name string
}

func (audited) TableName() string { return "audited" }

type auditedText struct {
	ID        int64
	Name      string
	CreatedBy string
	UpdatedBy string
	UpdatedAt time.Time `db:"updated_at,readonly"`
}

func (auditedText) TableName() string { return "audited_text" }

func (c *captured) value(t *testing.T, m *model, col string) any {
	t.Helper()
	var cols []string
	if head, _, ok := strings.Cut(c.query, " VALUES"); ok {
		for _, n := range strings.Split(head[strings.Index(head, "(")+1:], ",") {
			if n = strings.Trim(n, "` )"); n != "id" || len(c.args) == strings.Count(head, ",")+1 {
				cols = append(cols, n)
			}
		}
	} else {
		_, set, _ := strings.Cut(c.query, " SET ")
		set, _, _ = strings.Cut(set, " WHERE")
		for _, n := range strings.Split(set, ",") {
			cols = append(cols, strings.Trim(strings.TrimSuffix(strings.TrimSpace(n), " = ?"), "`"))
		}
	}
	for i, n := range cols {
		if n == col {
			v := reflect.ValueOf(c.args[i])
			if v.Kind() == reflect.Pointer {
				if v.IsNil() {
					return nil
				}
				return v.Elem().Interface()
			}
			return c.args[i]
		}
	}
	return "not written"
}

func TestWithUser(t *testing.T) {
	const absent = "not written"
	q := &captured{}
	db := New(q, MySQL)
	m, err := modelOf(reflect.TypeFor[audited]())
	if err != nil {
		t.Fatal(err)
	}
	none := context.Background()
	somchai := WithUser(none, "somchai")
	forged := "admin"
	row := func(id int64) *audited {
		return &audited{Model: Model{ID: id, CreatedBy: &forged, UpdatedBy: &forged}, Name: "x"}
	}
	for _, tt := range []struct {
		name             string
		run              func()
		created, updated any
	}{
		{"insert", func() { _ = Insert(somchai, db, row(0)) }, "somchai", "somchai"},
		{"insert without a user", func() { _ = Insert(none, db, &audited{Name: "x"}) }, nil, nil},
		{"insert without a user keeps the struct's", func() { _ = Insert(none, db, row(0)) }, "admin", "admin"},
		{"insert all", func() { _ = InsertAll(somchai, db, []audited{*row(0)}) }, "somchai", "somchai"},
		{"upsert", func() { _ = Upsert(somchai, db, row(1), OnConflict().DoUpdateAll()) }, "somchai", "somchai"},
		{"update", func() { _, _ = Update(somchai, db, row(1), "name") }, absent, "somchai"},
		{"update all", func() { _, _ = Update(somchai, db, row(1), All) }, absent, "somchai"},
		{"update listed", func() { _, _ = Update(somchai, db, row(1), "name", "updated_by") }, absent, "somchai"},
		{"update without a user", func() { _, _ = Update(none, db, row(1), "name") }, absent, absent},
		{"update listed without a user", func() { _, _ = Update(none, db, row(1), "UPDATED_BY") }, absent, "admin"},
		{"update where", func() { _, _ = UpdateWhere[audited](somchai, db, map[string]any{"name": "y"}, "id = 1") }, absent, "somchai"},
		{"update where, forged", func() {
			_, _ = UpdateWhere[audited](somchai, db, map[string]any{"name": "y", "updated_by": "admin"}, "id = 1")
		}, absent, "somchai"},
		{"update where without a user", func() { _, _ = UpdateWhere[audited](none, db, map[string]any{"name": "y"}, "id = 1") }, absent, absent},
		{"update where, listed without a user", func() { _, _ = UpdateWhere[audited](none, db, map[string]any{"updated_by": "batch"}, "id = 1") }, absent, "batch"},
	} {
		q.query = ""
		tt.run()
		if q.query == "" {
			t.Errorf("%s: nothing sent", tt.name)
			continue
		}
		if c, u := q.value(t, m, "created_by"), q.value(t, m, "updated_by"); c != tt.created || u != tt.updated {
			t.Errorf("%s: created_by %v, updated_by %v, want %v, %v\n%s", tt.name, c, u, tt.created, tt.updated, q.query)
		}
	}
	_ = Upsert(somchai, db, row(1), OnConflict().DoUpdateAll())
	_, set, _ := strings.Cut(q.query, "ON DUPLICATE KEY UPDATE")
	if strings.Contains(set, "created_") || !strings.Contains(set, "`updated_by` = goichi_new.`updated_by`") {
		t.Errorf("upsert sets %s", set)
	}
	for ctx, want := range map[context.Context]bool{somchai: true, none: false} {
		_ = Upsert(ctx, db, row(1), OnConflict().DoUpdate("name"))
		if _, set, _ := strings.Cut(q.query, "ON DUPLICATE KEY UPDATE"); strings.Contains(set, "updated_by") != want {
			t.Errorf("upsert of one column, with a user %v: %s", want, set)
		}
	}
	if _, _ = Update(none, db, row(1), "created_at", "created_by"); !strings.Contains(q.query, "`created_at` = ?, `created_by` = ?") {
		t.Errorf("listed by name: %s", q.query)
	}

	text := &auditedText{ID: 1, CreatedBy: "admin", UpdatedBy: "admin"}
	if _, _ = Update(somchai, db, text, All); text.UpdatedBy != "somchai" || strings.Contains(q.query, "updated_at") || strings.Contains(q.query, "created_by") {
		t.Errorf("string fields: %+v %s", text, q.query)
	}
	if forged != "admin" {
		t.Error("the caller's string was changed")
	}
}

func TestWithUserTypes(t *testing.T) {
	type codeName string
	id := uuid.NewV7()
	var (
		text  string
		named codeName
		ptr   *codeName
		num   int64
		small *uint8
		key   uuid.UUID
		keyp  *uuid.UUID
		at    time.Time
	)
	set := func(dest any, user string) error { return setUser(reflect.ValueOf(dest).Elem(), user) }
	for _, err := range []error{set(&text, "a"), set(&named, "b"), set(&ptr, "c"), set(&num, "-7"), set(&small, "255"), set(&key, id.String()), set(&keyp, id.String())} {
		if err != nil {
			t.Error(err)
		}
	}
	if text != "a" || named != "b" || *ptr != "c" || num != -7 || *small != 255 || key != id || *keyp != id {
		t.Error(text, named, *ptr, num, *small, key, *keyp)
	}
	for _, err := range []error{set(&num, "x"), set(&small, "256"), set(&key, "x"), set(&at, "x")} {
		if err == nil {
			t.Error("a user that does not fit was taken")
		}
	}
	if *small != 255 || key != id {
		t.Error("a refused user changed the field")
	}

	q := &captured{}
	db := New(q, MySQL)
	empty := WithUser(context.Background(), "")
	row := &audited{Model: Model{ID: 1}, Name: "x"}
	_, updateErr := Update(empty, db, row, "name")
	_, whereErr := UpdateWhere[audited](empty, db, map[string]any{"name": "x"}, "id = 1")
	for _, err := range []error{Insert(empty, db, row), InsertAll(empty, db, []audited{*row}), Upsert(empty, db, row, OnConflict().DoUpdateAll()), updateErr, whereErr} {
		if err == nil || !strings.Contains(err.Error(), "empty user") {
			t.Errorf("an empty user: %v", err)
		}
	}
	if q.query != "" {
		t.Errorf("sent %s", q.query)
	}
}
