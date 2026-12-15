package itest

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	orm "github.com/goichi-dev/goichi-orm"
)

type pgTimes struct {
	ID      int64
	Moment  time.Time
	Maybe   *time.Time
	Wall    time.Time `gorm:"type:timestamp(6)"`
	Seconds time.Time `gorm:"type:timestamptz(0)"`
	Day     time.Time `gorm:"type:date"`
}

func (pgTimes) TableName() string { return "orm_times" }

type myTimes struct {
	ID      int64
	Moment  time.Time
	Maybe   *time.Time
	Stamp   time.Time `gorm:"type:timestamp(6)"`
	Seconds time.Time `gorm:"type:datetime"`
	Day     time.Time `gorm:"type:date"`
}

func (myTimes) TableName() string { return "orm_times" }

type clockRow struct {
	ID int64
	At time.Time
}

func (clockRow) TableName() string { return "orm_clock" }

type clockText struct {
	ID int64
	At string
}

func (clockText) TableName() string { return "orm_clock" }

func TestTimeColumns(t *testing.T) {
	bangkok, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 16, 8, 30, 15, 123456000, bangkok)
	day := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	same := func(t *testing.T, name string, got, want time.Time) {
		t.Helper()
		if !got.Equal(want) {
			t.Errorf("%s: got %s, want %s", name, got, want)
		}
	}
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_times", "orm_clock")
		if d == orm.Postgres {
			if err := orm.AutoMigrate(ctx, db, pgTimes{}); err != nil {
				t.Fatal(err)
			}
			if err := orm.Check(ctx, db, pgTimes{}); err != nil {
				t.Error(err)
			}
			in := pgTimes{Moment: at, Maybe: &at, Wall: at, Seconds: at, Day: day}
			if err := orm.Insert(ctx, db, &in); err != nil {
				t.Fatal(err)
			}
			got, err := orm.Get[pgTimes](ctx, db, "SELECT * FROM orm_times")
			if err != nil {
				t.Fatal(err)
			}
			same(t, "timestamptz", got.Moment, at)
			same(t, "NULL-able", *got.Maybe, at)
			same(t, "timestamp keeps the wall clock", got.Wall, time.Date(2026, 12, 16, 8, 30, 15, 123456000, time.UTC))
			same(t, "timestamptz(0)", got.Seconds, at.Truncate(time.Second))
			same(t, "date", got.Day, day)
		} else {
			if err := orm.AutoMigrate(ctx, db, myTimes{}); err != nil {
				t.Fatal(err)
			}
			if err := orm.Check(ctx, db, myTimes{}); err != nil {
				t.Error(err)
			}
			in := myTimes{Moment: at, Maybe: &at, Stamp: at, Seconds: at, Day: day}
			if err := orm.Insert(ctx, db, &in); err != nil {
				t.Fatal(err)
			}
			got, err := orm.Get[myTimes](ctx, db, "SELECT * FROM orm_times")
			if err != nil {
				t.Fatal(err)
			}
			same(t, "datetime(6)", got.Moment, at)
			same(t, "NULL-able", *got.Maybe, at)
			same(t, "timestamp(6)", got.Stamp, at)
			same(t, "datetime", got.Seconds, at.Truncate(time.Second))
			same(t, "date", got.Day, day)

			env := "GOICHI_ORM_MYSQL"
			if d == orm.MariaDB {
				env = "GOICHI_ORM_MARIADB"
			}
			other, err := sql.Open("mysql", strings.Replace(os.Getenv(env), "loc=UTC", "loc=Asia%2FBangkok", 1))
			if err != nil {
				t.Fatal(err)
			}
			defer other.Close()
			off, err := orm.Get[time.Time](ctx, orm.New(other, d), "SELECT moment FROM orm_times")
			if err != nil {
				t.Fatal(err)
			}
			same(t, "datetime read with another loc", off, at.Add(-7*time.Hour))
		}

		midnight := time.Date(2026, 12, 16, 0, 30, 0, 0, bangkok)
		mustExec(t, db, "UPDATE orm_times SET day = ?", midnight)
		wrote, err := orm.Get[orm.Date](ctx, db, "SELECT day FROM orm_times")
		want := orm.NewDate(2026, 12, 16)
		if d != orm.Postgres {
			want = want.AddDays(-1)
		}
		if err != nil || wrote != want {
			t.Errorf("a time.Time after midnight in a DATE: %s %v, want %s", wrote, err, want)
		}

		mustExec(t, db, "CREATE TABLE orm_clock (id BIGINT PRIMARY KEY, at TIME NOT NULL)")
		mustExec(t, db, "INSERT INTO orm_clock (id, at) VALUES (1, '08:30:00')")
		if row, err := orm.Get[clockRow](ctx, db, "SELECT id, at FROM orm_clock"); err == nil {
			t.Errorf("a TIME column was read into time.Time: %s", row.At)
		}
		if err := orm.Check(ctx, db, clockRow{}); err == nil || !strings.Contains(err.Error(), "time.Time cannot read") {
			t.Errorf("Check on a TIME column: %v", err)
		}
		if row, err := orm.Get[clockText](ctx, db, "SELECT id, at FROM orm_clock"); err != nil || !strings.HasPrefix(row.At, "08:30:00") {
			t.Errorf("a TIME column in a string: %+v %v", row, err)
		}
		if err := orm.Insert(ctx, db, &clockText{ID: 2, At: "17:45"}); err != nil {
			t.Errorf("insert a string into TIME: %v", err)
		}
		if n, err := orm.Get[int64](ctx, db, "SELECT COUNT(*) FROM orm_clock WHERE at > ?", "09:00"); err != nil || n != 1 {
			t.Errorf("compare TIME with a string: %d %v", n, err)
		}
	})
}

type visit struct {
	orm.Model
	Born  orm.Date
	Died  *orm.Date
	Opens orm.TimeOfDay
	Ends  *orm.TimeOfDay
}

func (visit) TableName() string { return "orm_visits" }

type visitWrong struct {
	orm.Model
	Born  orm.TimeOfDay
	Died  orm.Date
	Opens orm.Date
	Ends  *orm.TimeOfDay
}

func (visitWrong) TableName() string { return "orm_visits" }

func TestDateAndTimeOfDay(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_visits")
		if err := orm.AutoMigrate(ctx, db, visit{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, visit{}); err != nil {
			t.Error(err)
		}
		err := orm.Check(ctx, db, visitWrong{})
		for _, want := range []string{"orm.TimeOfDay cannot read", "orm.Date cannot read", "NULL"} {
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("Check says %v, want %q", err, want)
			}
		}

		died := orm.NewDate(2026, 12, 16)
		ends := orm.TimeOfDay{Hour: 16, Minute: 30, Second: 1, Microsecond: 250001}
		rows := []visit{
			{Born: orm.NewDate(1960, 2, 29), Died: &died, Opens: orm.NewTimeOfDay(0, 0, 0), Ends: &ends},
			{Born: orm.NewDate(9999, 12, 31), Opens: orm.TimeOfDay{Hour: 23, Minute: 59, Second: 59, Microsecond: 999999}},
			{Born: orm.NewDate(1900, 1, 1), Opens: orm.NewTimeOfDay(8, 30, 0)},
		}
		for i := range rows {
			if err := orm.Insert(ctx, db, &rows[i]); err != nil {
				t.Fatal(err)
			}
		}
		got, err := orm.Select[visit](ctx, db, "SELECT * FROM orm_visits ORDER BY id")
		if err != nil || len(got) != len(rows) {
			t.Fatal(len(got), err)
		}
		for i, g := range got {
			w := rows[i]
			if g.ID != w.ID || g.CreatedAt.IsZero() || g.Born != w.Born || g.Opens != w.Opens ||
				(g.Died == nil) != (w.Died == nil) || (g.Died != nil && *g.Died != *w.Died) ||
				(g.Ends == nil) != (w.Ends == nil) || (g.Ends != nil && *g.Ends != *w.Ends) {
				t.Errorf("row %d: got %+v, want %+v", i, g, w)
			}
		}

		n, err := orm.Get[int64](ctx, db, "SELECT COUNT(*) FROM orm_visits WHERE born IN (?) AND opens >= ?",
			[]orm.Date{orm.NewDate(1900, 1, 1), orm.NewDate(1960, 2, 29)}, orm.NewTimeOfDay(8, 0, 0))
		if err != nil || n != 1 {
			t.Errorf("as values: %d %v", n, err)
		}
		for name, v := range map[string]visit{
			"not set":  {Opens: orm.NewTimeOfDay(8, 0, 0)},
			"30 Feb":   {Born: orm.NewDate(2026, 2, 30)},
			"no 25:00": {Born: died, Opens: orm.NewTimeOfDay(25, 0, 0)},
			"month 13": {Born: orm.NewDate(2026, 13, 1)},
		} {
			if err := orm.Insert(ctx, db, &v); err == nil {
				t.Errorf("%s was written", name)
			}
		}
		if _, err := orm.Get[orm.Date](ctx, db, "SELECT died FROM orm_visits WHERE died IS NULL LIMIT 1"); err == nil {
			t.Error("NULL was read into a Date")
		}
		if n := count(t, db, "orm_visits"); n != 3 {
			t.Errorf("%d rows", n)
		}
	})
}
