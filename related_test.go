package orm

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

func refuses[K comparable](t *testing.T) {
	t.Helper()
	q := &captured{}
	k := func(int) K { var zero K; return zero }
	if _, err := Related(context.Background(), New(q, MySQL), []int{1}, k, k, "SELECT a FROM t WHERE a IN (?)"); err == nil || q.query != "" {
		t.Errorf("%T: %v %q", *new(K), err, q.query)
	}
}

func TestRelatedRefusesKeysThatDoNotCompare(t *testing.T) {
	refuses[*int64](t)
	refuses[any](t)
	refuses[time.Time](t)
	refuses[sql.NullTime](t)
	refuses[[1]*string](t)
	q := &captured{}
	k := func(int) sql.Null[int64] { return sql.Null[int64]{} }
	if _, _ = Related(context.Background(), New(q, MySQL), []int{1, 2}, k, k, "SELECT a FROM t WHERE a IN (?)"); q.query != "SELECT a FROM t WHERE a IN (?)" {
		t.Error(q.query)
	}
}
