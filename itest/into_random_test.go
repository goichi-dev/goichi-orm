package itest

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
)

type anyGroup struct {
	Age  int32
	Rank *int64 `orm:"rank_no"`
	OK   bool   `orm:"ok"`
	N    int64
	S    float64
}

func (g anyGroup) key() string {
	rank := "null"
	if g.Rank != nil {
		rank = fmt.Sprint(*g.Rank)
	}
	return fmt.Sprintf("%d %s %t", g.Age, rank, g.OK)
}

func (g anyGroup) all() string { return fmt.Sprintf("%s %d %g", g.key(), g.N, g.S) }

// askInto compares groups, totals and DISTINCT of the rows a finds, which are
// want, with the same worked out in Go, and reads them page by page.
func (a anyQuery) askInto(ctx context.Context, r *rand.Rand, want []anyRow) error {
	columns := []string{"age", "rank_no", "ok"}
	r.Shuffle(len(columns), func(i, j int) { columns[i], columns[j] = columns[j], columns[i] })
	columns = columns[:1+r.IntN(3)]
	least := int64(1 + r.IntN(3))
	groups := map[string]anyGroup{}
	var sum anyGroup
	for _, v := range want {
		var g anyGroup
		for _, c := range columns {
			switch c {
			case "age":
				g.Age = v.Age
			case "rank_no":
				g.Rank = v.Rank
			case "ok":
				g.OK = v.OK
			}
		}
		k := g.key()
		g.N, g.S = groups[k].N+1, groups[k].S+v.Score
		groups[k] = g
		sum.N, sum.S = sum.N+1, sum.S+v.Score
	}

	if len(a.by) > 0 {
		q := a.q.GroupBy("name")
		if _, err := q.Select[anyRow](ctx, "COUNT(*) AS id"); err == nil || !strings.Contains(err.Error(), "cannot sort by") {
			return fmt.Errorf("groups in an order they do not have: %v", err)
		}
		return nil
	}

	got, err := a.q.Get[anyGroup](ctx, "COUNT(*) AS n, COALESCE(SUM(score), 0) AS s")
	if err != nil || got.all() != sum.all() {
		return fmt.Errorf("a total gives %s, want %s: %w", got.all(), sum.all(), err)
	}

	q := a.q
	for _, c := range columns {
		switch c {
		case "age":
			q = q.GroupBy("age")
		case "rank_no":
			q = q.GroupBy("rank_no")
		case "ok":
			q = q.GroupBy("ok")
		}
	}
	wanted, distinct := []string{}, []string{}
	for _, g := range groups {
		distinct = append(distinct, g.key())
		if g.N >= least {
			wanted = append(wanted, g.all())
		}
	}
	q = q.Having("COUNT(*) >= ?", least).OrderBy("n DESC")
	rows, err := pages(1+r.IntN(9), func(size, skip int) ([]anyGroup, error) {
		return q.Limit(size).Offset(skip).Select[anyGroup](ctx, "COUNT(*) AS n, SUM(score) AS s")
	})
	if err != nil {
		return err
	}
	if !slices.IsSortedFunc(rows, func(x, y anyGroup) int { return cmp.Compare(y.N, x.N) }) {
		return errors.New("the groups are not in order")
	}
	if err := sameSet(rows, anyGroup.all, wanted); err != nil {
		return fmt.Errorf("groups by %v with %d or more: %w", columns, least, err)
	}

	if len(columns) == 3 {
		rows, err := pages(1+r.IntN(9), func(size, skip int) ([]anyGroup, error) {
			return a.q.OrderBy("ok").Limit(size).Offset(skip).Select[anyGroup](ctx, "DISTINCT rank_no, ok, age")
		})
		if err != nil {
			return err
		}
		if err := sameSet(rows, anyGroup.key, distinct); err != nil {
			return fmt.Errorf("DISTINCT: %w", err)
		}
	}

	type twice struct {
		ID    int64
		Twice float64
	}
	half, err := pages(1+r.IntN(20), func(size, skip int) ([]twice, error) {
		return a.q.OrderBy("twice").Limit(size).Offset(skip).Select[twice](ctx, "id, score * ? AS twice", 2)
	})
	if err != nil {
		return err
	}
	ids := []string{}
	for _, v := range want {
		ids = append(ids, fmt.Sprint(v.ID, v.Score*2))
	}
	if !slices.IsSortedFunc(half, func(x, y twice) int { return cmp.Or(cmp.Compare(x.Twice, y.Twice), cmp.Compare(x.ID, y.ID)) }) {
		return errors.New("not in the order of a name given with AS")
	}
	return sameSet(half, func(v twice) string { return fmt.Sprint(v.ID, v.Twice) }, ids)
}

func pages[T any](size int, read func(size, skip int) ([]T, error)) ([]T, error) {
	var all []T
	for {
		part, err := read(size, len(all))
		if err != nil {
			return nil, err
		}
		all = append(all, part...)
		if len(part) < size {
			return all, nil
		}
	}
}

func sameSet[T any](rows []T, text func(T) string, want []string) error {
	got := []string{}
	for _, v := range rows {
		got = append(got, text(v))
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		return fmt.Errorf("got %d rows %v, want %d %v", len(got), got, len(want), want)
	}
	return nil
}
