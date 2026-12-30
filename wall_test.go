package orm

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestReadTimestampsInOption(t *testing.T) {
	bangkok := time.FixedZone("+07", 7*3600)
	for name, tt := range map[string]struct {
		d    Dialect
		loc  *time.Location
		want string
	}{
		"nil":     {Postgres, nil, "it is nil"},
		"mysql":   {MySQL, bangkok, "loc=... in the DSN"},
		"mariadb": {MariaDB, bangkok, "loc=... in the DSN"},
		"sqlite":  {SQLite, bangkok, "without a zone is UTC"},
		"d1":      {D1, bangkok, "without a zone is UTC"},
	} {
		if _, err := configOf(tt.d, []Option{ReadTimestampsIn(tt.loc)}); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: %v, want %q", name, err, tt.want)
		}
	}
	db := New(&captured{}, Postgres, ReadTimestampsIn(bangkok))
	if at := db.stamp(); at.Location() != bangkok || time.Since(at) > time.Minute {
		t.Errorf("CreatedAt is stamped %v", at)
	}
}

func TestOnClock(t *testing.T) {
	bangkok := time.FixedZone("+07", 7*3600)
	at := time.Date(2026, 12, 31, 23, 59, 59, 123456000, time.UTC)
	if got := onClock(at, bangkok).(time.Time); !got.Equal(at.Add(-7*time.Hour)) || got.Format("15:04:05.000000") != "23:59:59.123456" {
		t.Errorf("got %v", got)
	}
	if got := onClock(at, nil); got != any(at) {
		t.Errorf("without a zone %v", got)
	}
	if got := onClock("infinity", bangkok); got != any("infinity") {
		t.Errorf("text became %v", got)
	}
}

func TestOrZero(t *testing.T) {
	if v, err := OrZero(7, nil); v != 7 || err != nil {
		t.Errorf("a row: %v %v", v, err)
	}
	if v, err := OrZero(7, errors.Join(errors.New("x"), ErrNoRows)); v != 0 || err != nil {
		t.Errorf("no row: %v %v", v, err)
	}
	if _, err := OrZero(7, ErrManyRows); !errors.Is(err, ErrManyRows) {
		t.Errorf("another error was lost: %v", err)
	}
}

func TestAddIf(t *testing.T) {
	where := Where("a = ?", 1)
	copied := where
	where.WhereIf(true, "b = ?", 2)
	where.WhereIf(false, "c = ?", 3)
	query, args, err := bind(Postgres, "SELECT 1 WHERE ?", []any{where})
	if err != nil || strings.Contains(query, "c =") || !strings.Contains(query, "b =") || len(args) != 2 {
		t.Errorf("%s %v %v", query, args, err)
	}
	if query, _, _ := bind(Postgres, "SELECT 1 WHERE ?", []any{copied}); strings.Contains(query, "b =") {
		t.Errorf("the copy changed too: %s", query)
	}
	var none Filter
	none.WhereIf(false, "a = ?", 1)
	if !none.Empty() {
		t.Error("a condition that was left out makes the filter not empty")
	}
}

type leftToDB struct {
	ID    int64
	Name  string
	Plain string    `orm:"default='x'"`
	State string    `orm:"omitzero,default='new'"`
	Other int       `orm:"omitzero"`
	At    time.Time `orm:"default=now()"`
}

func (leftToDB) TableName() string { return "left_to_db" }

func TestInsertAsksForDefaults(t *testing.T) {
	ctx := context.Background()
	set := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for name, tt := range map[string]struct {
		d    Dialect
		v    leftToDB
		want string
	}{
		"both":         {Postgres, leftToDB{ID: 1}, ` RETURNING "state", "at"`},
		"one":          {Postgres, leftToDB{ID: 1, State: "old"}, ` RETURNING "at"`},
		"with the key": {Postgres, leftToDB{At: set}, ` RETURNING "state", "id"`},
		"the key only": {Postgres, leftToDB{At: set, State: "old"}, ` RETURNING "id"`},
		"none":         {Postgres, leftToDB{ID: 1, At: set, State: "old"}, ""},
		"sqlite":       {SQLite, leftToDB{ID: 1}, " RETURNING `state`, `at`"},
		"mariadb":      {MariaDB, leftToDB{ID: 1}, " RETURNING `state`, `at`"},
		"mysql cannot": {MySQL, leftToDB{ID: 1}, ""},
	} {
		c := &captured{}
		_ = Insert(ctx, New(c, tt.d), &tt.v)
		got := ""
		if i := strings.Index(c.query, " RETURNING"); i >= 0 {
			got = strings.ReplaceAll(c.query[i:], `"`, "`")
		}
		if want := strings.ReplaceAll(tt.want, `"`, "`"); got != want {
			t.Errorf("%s: %q, want %q in %s", name, got, want, c.query)
		}
	}
}
