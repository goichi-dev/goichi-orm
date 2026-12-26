package orm

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
)

func TestWhereNil(t *testing.T) {
	ctx := context.Background()
	var none *string
	for _, c := range []struct {
		where  constSQL
		args   []any
		refuse bool
	}{
		{"phone = ?", []any{nil}, true},
		{"phone <> ?", []any{none}, true},
		{"phone=?", []any{sql.NullString{}}, true},
		{"phone != ?", []any{sql.Null[string]{}}, true},
		{"id >= ? AND id < ?", []any{1, nil}, true},
		{"phone LIKE ?", []any{none}, true},
		{"NOT (phone = ?)", []any{nil}, true},
		{"phone = ?", []any{""}, false},
		{"phone = ?", []any{sql.NullString{Valid: true}}, false},
		{"phone = ?", []any{sql.Null[string]{V: "x", Valid: true}}, false},
		{"phone <=> ?", []any{nil}, false},
		{"phone IS NOT DISTINCT FROM ?", []any{nil}, false},
		{"? IS NULL OR phone = ?", []any{none, none}, false},
		{"id = 1 or phone = ?", []any{nil}, false},
		{"COALESCE(phone = ?, TRUE)", []any{nil}, false},
		{"phone = COALESCE(?, 'x')", []any{nil}, false},
		{"tags @> ?", []any{nil}, false},
		{"phone NOT IN (SELECT a FROM x WHERE a = ?)", []any{nil}, false},
		{"NOT (id = 1 AND phone = ?)", []any{nil}, false},
		{"(phone = ?) <=> NULL", []any{nil}, false},
		{"NOT EXISTS (SELECT 1 FROM x WHERE a = ?)", []any{nil}, false},
	} {
		q := &captured{}
		_, err := New(q, MySQL).From[listRow]().Where(c.where, c.args...).Delete(ctx)
		if c.refuse != errors.Is(err, errNull) || c.refuse != (q.query == "") {
			t.Errorf("%s with %v: %v, sent %q", string(c.where), c.args, err, q.query)
		}
	}
}

func TestWhereNamed(t *testing.T) {
	for _, args := range [][]any{{sql.Named("n", 1)}, {map[string]any{"n": 1}}} {
		q := &captured{}
		_, err := New(q, Postgres).From[listRow]().Where("id = @n", args...).Delete(context.Background())
		if err == nil || !strings.Contains(err.Error(), "takes ? placeholders") || q.query != "" {
			t.Errorf("%v: %v", args, err)
		}
	}
}

type softPointer struct {
	ID        int64
	DeletedAt *DeletedAt
}

func (softPointer) TableName() string { return "soft_pointer" }

func TestSoftDeletePointer(t *testing.T) {
	q := &captured{}
	_, err := New(q, Postgres).From[softPointer]().Eq("id", 1).Delete(context.Background())
	if err == nil || !strings.Contains(err.Error(), "soft delete") || q.query != "" {
		t.Errorf("%v, sent %q", err, q.query)
	}
}
