package orm

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"
)

type ownTimes struct {
	ID        int64
	Name      string
	CreatedAt *time.Time
	UpdatedAt sql.NullTime
	SeenAt    time.Time  `orm:"default=now()"`
	LeftAt    *time.Time `orm:"default=now()"`
	DueAt     time.Time
}

func (ownTimes) TableName() string { return "own_times" }

type ownTimesNull struct {
	ID        int64
	Name      string
	CreatedAt sql.Null[time.Time]
	UpdatedAt *time.Time
}

func (ownTimesNull) TableName() string { return "own_times" }

type ownNumbers struct {
	ID        int64
	Name      string
	CreatedAt int64
	UpdatedAt string
}

func (ownNumbers) TableName() string { return "own_numbers" }

func TestOwnTimes(t *testing.T) {
	ctx := context.Background()
	q := &captured{}
	db := New(q, Postgres)
	recent := func(at time.Time) bool { return time.Since(at).Abs() < time.Minute }

	row := ownTimes{ID: 1}
	_ = Insert(ctx, db, &row)
	if row.CreatedAt == nil || !recent(*row.CreatedAt) || !row.UpdatedAt.Valid || !recent(row.UpdatedAt.Time) {
		t.Errorf("not set by Insert: %v %v", row.CreatedAt, row.UpdatedAt)
	}
	if !strings.HasSuffix(q.query, "VALUES ($1, $2, $3, $4, DEFAULT, $5, $6) RETURNING \"seen_at\"") || q.args[4] != (*time.Time)(nil) || !q.args[5].(time.Time).IsZero() {
		t.Errorf("an unset time with a default is left to it, a nil and a time without one are not: %s %v", q.query, q.args)
	}

	then := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	row = ownTimes{ID: 1, CreatedAt: &then, UpdatedAt: sql.NullTime{Time: then, Valid: true}, SeenAt: then}
	_ = Insert(ctx, db, &row)
	if !row.CreatedAt.Equal(then) || !row.UpdatedAt.Time.Equal(then) || strings.Contains(q.query, "DEFAULT") {
		t.Errorf("a value given was replaced: %v %v %s", row.CreatedAt, row.UpdatedAt, q.query)
	}

	old := &then
	null := ownTimesNull{ID: 1, UpdatedAt: old}
	copied := null
	_, _ = Update(ctx, db, &null, "name")
	if null.UpdatedAt == nil || !recent(*null.UpdatedAt) || !strings.Contains(q.query, `"updated_at" = $2`) {
		t.Errorf("Update: %v %s", null.UpdatedAt, q.query)
	}
	if !then.Equal(time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)) || copied.UpdatedAt != old {
		t.Error("Update wrote through a pointer that a copy of the struct holds too")
	}
	_, _ = Update(ctx, db, &null, All)
	if strings.Contains(q.query, "created_at") {
		t.Errorf("All writes CreatedAt: %s", q.query)
	}
	rows := []ownTimesNull{{ID: 1}, {ID: 2}}
	_ = InsertAll(ctx, db, rows)
	if !rows[1].CreatedAt.Valid || rows[0].UpdatedAt == nil || rows[0].UpdatedAt == rows[1].UpdatedAt {
		t.Errorf("InsertAll: %v", rows)
	}
	_, _ = UpdateWhere[ownTimesNull](ctx, db, map[string]any{"name": "x"}, "id = 1")
	if !strings.Contains(q.query, `"updated_at" = $2`) || !recent(q.args[1].(time.Time)) {
		t.Errorf("UpdateWhere: %s %v", q.query, q.args)
	}

	n := ownNumbers{ID: 1}
	if _ = Insert(ctx, db, &n); n.CreatedAt != 0 || n.UpdatedAt != "" {
		t.Errorf("a field that is no time was set: %+v", n)
	}
	if _, _ = Update(ctx, db, &n, "name"); q.query != `UPDATE "own_numbers" SET "name" = $1 WHERE "id" = $2` {
		t.Errorf("Update writes a field that is no time: %s", q.query)
	}
}
