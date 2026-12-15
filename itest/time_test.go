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
		wrote, err := orm.Get[time.Time](ctx, db, "SELECT day FROM orm_times")
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("PROBE date written from %s: %s", midnight, wrote)
		mustExec(t, db, "UPDATE orm_times SET day = ?", "2026-12-16")
		if wrote, err = orm.Get[time.Time](ctx, db, "SELECT day FROM orm_times"); err != nil || !wrote.Equal(day) {
			t.Errorf("date written as a string: %s %v", wrote, err)
		}
		if text, err := orm.Get[string](ctx, db, "SELECT day FROM orm_times"); true {
			t.Logf("PROBE date in a string: %q %v", text, err)
		}
		if d == orm.Postgres {
			for _, q := range []string{"SELECT TIME '08:30:15.5'", "SELECT TIMETZ '08:30:15+07'", "SELECT INTERVAL '1 day 02:03:04'"} {
				text, err := orm.Get[string](ctx, db, orm.Unsafe(q))
				_, terr := orm.Get[time.Time](ctx, db, orm.Unsafe(q))
				t.Logf("PROBE %s: string %q %v; time.Time %v", q, text, err, terr)
			}
			_, derr := orm.Get[time.Duration](ctx, db, "SELECT INTERVAL '02:03:04'")
			t.Logf("PROBE interval in a Duration: %v", derr)
			_, werr := orm.Get[string](ctx, db, "SELECT CAST(? AS TIME)::text", at)
			t.Logf("PROBE time.Time written to TIME: %v", werr)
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
		if err := orm.Check(ctx, db, clockText{}); err != nil {
			t.Errorf("Check on a string: %v", err)
		}
	})
}
