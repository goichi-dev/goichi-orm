package orm

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

type findKeys struct {
	Hosp string    `orm:"pk"`
	Seq  int32     `orm:"pk"`
	Day  Date      `orm:"pk"`
	At   time.Time `orm:"pk"`
	Note string    `orm:"readonly"`
}

func (findKeys) TableName() string { return "find_keys" }

func TestFind(t *testing.T) {
	ctx := context.Background()
	q := &captured{}
	day, at := NewDate(2026, 12, 16), time.Now()
	_, _ = Find[findKeys](ctx, New(q, Postgres), "10001", 5, day, at)
	if want := `SELECT "hosp", "seq", "day", "at", "note" FROM "find_keys" WHERE "hosp" = $1 AND "seq" = $2 AND "day" = $3 AND "at" = $4`; q.query != want || len(q.args) != 4 {
		t.Errorf("%s %v", q.query, q.args)
	}
	_, _ = Find[audited](ctx, New(q, MySQL), int64(7))
	if want := "SELECT `id`, `created_at`, `updated_at`, `created_by`, `updated_by`, `name` FROM `audited` WHERE `id` = ?"; q.query != want {
		t.Error(q.query)
	}
	q.query = ""
	for _, key := range [][]any{
		{}, {"10001", 5, day}, {"10001", 5, day, at, 1}, {10001, 5, day, at}, {"10001", "5", day, at}, {"10001", 5.0, day, at},
		{"10001", 5, 20261216, at}, {"10001", 5, day, "2026-12-16"}, {nil, 5, day, at}, {"10001", nil, day, at}, {[]string{"10001"}, 5, day, at},
	} {
		if _, err := Find[findKeys](ctx, New(q, MySQL), key...); err == nil || q.query != "" {
			t.Errorf("%v: %s", key, q.query)
		}
	}
	if _, err := Find[audited](ctx, New(q, MySQL), "12abc"); err == nil || strings.Contains(err.Error(), "12abc") {
		t.Error(err)
	}
}

func TestEachReportsTheQueryError(t *testing.T) {
	n := 0
	for _, err := range Each[int](context.Background(), New(&captured{}, MySQL), "SELECT ?", 1, 2) {
		if n++; err == nil {
			t.Error("no error")
		}
	}
	if n != 1 {
		t.Errorf("%d turns", n)
	}
}

type vitals struct {
	Pulse int8              `json:"pulse"`
	Notes map[string]string `json:"notes,omitempty"`
}

func TestJSON(t *testing.T) {
	j := NewJSON(vitals{Pulse: 72, Notes: map[string]string{"a": "ไทย"}})
	v, err := j.Value()
	if err != nil || v != `{"pulse":72,"notes":{"a":"ไทย"}}` {
		t.Error(v, err)
	}
	if err := j.Scan([]byte(`{"pulse":60}`)); err != nil || j.V.Pulse != 60 || j.V.Notes != nil {
		t.Error(j, err)
	}
	for _, src := range []any{nil, 5, `{"pulse":300}`, `{"pulse":"secret"}`, `secret`, `"secret"`, ``} {
		if err := j.Scan(src); err == nil || strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "300") || j.V.Pulse != 60 {
			t.Errorf("%v: %v %v", src, j, err)
		}
	}
	if err := j.Scan(`{"pulse":300}`); !strings.Contains(err.Error(), "pulse") {
		t.Error(err)
	}
	b, err := json.Marshal(struct{ V JSON[vitals] }{j})
	if err != nil || string(b) != `{"V":{"pulse":60}}` {
		t.Error(string(b), err)
	}
	var back struct{ V JSON[vitals] }
	if err := json.Unmarshal(b, &back); err != nil || back.V.V.Pulse != 60 {
		t.Error(back, err)
	}
	if _, err := NewJSON(make(chan int)).Value(); err == nil {
		t.Error("a channel was written")
	}
	for ty, ok := range map[string]bool{"jsonb": true, "json": true, "longtext": true, "bigint": false, "date": false} {
		if got := fieldFits(reflect.TypeFor[*JSON[[]int]](), ty); (got == "") != ok {
			t.Errorf("%s: %q", ty, got)
		}
	}
	if canHoldNull(reflect.TypeFor[JSON[int]]()) || !canHoldNull(reflect.TypeFor[*JSON[int]]()) {
		t.Error("canHoldNull")
	}
	if got, args, err := bind(Postgres, "SELECT ?", []any{NewJSON([]int{1, 2})}); err != nil || got != "SELECT $1" || len(args) != 1 {
		t.Error(got, args, err)
	}
}
