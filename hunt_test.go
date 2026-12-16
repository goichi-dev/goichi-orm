package orm

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestFilterCopiesAreIndependent(t *testing.T) {
	var base Filter
	base.Add("a = ?", 1)
	base.Add("b = ?", 2)
	base.Add("c = ?", 3)
	if base.Empty() || !(Filter{}).Empty() {
		t.Error("Empty")
	}
	mine, theirs := base, base
	mine.Add("hosp = ?", "10001")
	theirs.Add("hosp = ?", "10002")
	_, args, err := bind(Postgres, "SELECT 1 WHERE ?", []any{mine})
	if err != nil || args[3] != "10001" {
		t.Errorf("a copy of a Filter changed another: %v %v", args, err)
	}
}

func TestPlainValueInSortList(t *testing.T) {
	for q, ok := range map[string]bool{
		"SELECT 1 ORDER BY hosp, ?":                                    false,
		"SELECT 1 ORDER BY lower(a, b), ?":                             false,
		"SELECT 1 ORDER BY 'x,(', ? DESC":                              false,
		"SELECT 1 GROUP BY hosp, ?":                                    false,
		"SELECT 1 FROM (SELECT 1 LIMIT 1) t ORDER BY hosp,\n ? ":       false,
		"SELECT 1 ORDER BY ? -- <> x":                                  false,
		"SELECT 1 ORDER BY ?::text":                                    false,
		"SELECT 1 ORDER BY hosp LIMIT 5, ?":                            true,
		"SELECT 1 ORDER BY FIELD(status, ?)":                           true,
		"SELECT 1 ORDER BY hosp, ? <-> embedding":                      true,
		"SELECT 1 ORDER BY ? <-> embedding":                            true,
		"SELECT (SELECT 1 ORDER BY a), ?":                              true,
		"UPDATE t SET a = (SELECT 1 ORDER BY x LIMIT 1), b = 1, c = ?": true,
		"INSERT INTO t VALUES (1, ?)":                                  true,
		"SELECT name, ? FROM t ORDER BY name":                          true,
	} {
		if _, _, err := bind(Postgres, q, []any{"name"}); (err == nil) != ok {
			t.Errorf("%s: %v", q, err)
		}
	}
	if q, _, err := bind(Postgres, "SELECT 1 ORDER BY hosp, ?", []any{Sort("-name", "name")}); err != nil || !strings.HasSuffix(q, `hosp, "name" DESC`) {
		t.Error(q, err)
	}
	if _, _, err := bind(Postgres, "SELECT 1 GROUP BY hosp, ?", []any{Sort("name", "name")}); err == nil {
		t.Error("a Sort in GROUP BY")
	}
	start := time.Now()
	long := "SELECT 1 WHERE a IN (?" + strings.Repeat(", ?", 60000) + ")"
	if _, err := parse(Postgres, long, false); err != nil || time.Since(start) > 2*time.Second {
		t.Error(time.Since(start), err)
	}
}

func TestEmptyFilterWhenInserting(t *testing.T) {
	for q, want := range map[string]error{
		"INSERT INTO a SELECT * FROM b WHERE ? RETURNING id":                                 ErrNoCondition,
		"MERGE INTO a USING b ON a.id = b.id WHEN MATCHED AND ? THEN DO NOTHING RETURNING 1": ErrNoCondition,
		"SELECT * FROM inserts WHERE ?":                                                      nil,
	} {
		if err := checkFilters(q, []any{Filter{}}, false); !errors.Is(err, want) {
			t.Errorf("%s: %v", q, err)
		}
	}
}

func TestUpdateWhereKeepsTheKey(t *testing.T) {
	q := &captured{}
	_, err := UpdateWhere[audited](context.Background(), New(q, MySQL), map[string]any{"ID": 9, "name": "x"}, "id = 1")
	if err == nil || q.query != "" || !strings.Contains(err.Error(), "primary key") {
		t.Errorf("%v %s", err, q.query)
	}
}

func TestStampsAreWhatTheDatabaseKeeps(t *testing.T) {
	a := audited{Name: "x"}
	_ = Insert(context.Background(), New(&captured{}, MySQL), &a)
	if a.CreatedAt.IsZero() || a.CreatedAt.Nanosecond()%1000 != 0 || a.UpdatedAt.Nanosecond()%1000 != 0 {
		t.Error(a.CreatedAt)
	}
	a.ID = 1
	_, _ = Update(context.Background(), New(&captured{}, MySQL), &a, "name")
	if a.UpdatedAt.Nanosecond()%1000 != 0 {
		t.Error(a.UpdatedAt)
	}
}

type hiddenKey struct {
	id   int64 `orm:"pk"`
	Name string
}

func (hiddenKey) TableName() string { return "hidden" }

func TestTagOnHiddenField(t *testing.T) {
	_ = hiddenKey{id: 1}.id
	if _, err := modelOf(reflect.TypeFor[hiddenKey]()); err == nil || !strings.Contains(err.Error(), "not exported") {
		t.Error(err)
	}
	if p := planFor(reflect.TypeFor[hiddenKey]()); p.err == nil {
		t.Error("a plan for it")
	}
}

type byMoment struct {
	At   time.Time `orm:"pk"`
	Name string
}

func (byMoment) TableName() string { return "moments" }

func TestUpsertSameMomentTwice(t *testing.T) {
	at := time.Date(2026, 12, 16, 8, 30, 0, 0, time.UTC)
	rows := []byMoment{{At: at, Name: "a"}, {At: at.In(time.FixedZone("+07", 7*3600)).Add(100 * time.Nanosecond), Name: "b"}}
	err := UpsertAll(context.Background(), New(&captured{}, MySQL), rows, OnConflict().DoUpdateAll())
	if err == nil || !strings.Contains(err.Error(), "same") {
		t.Error(err)
	}
}
