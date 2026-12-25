package itest

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type stamped struct {
	ID     int64
	Name   string
	SeenAt time.Time  `gorm:"type:timestamp(6)"`
	LeftAt *time.Time `gorm:"type:timestamp(6)"`
	EndsAt *time.Time `orm:"type=timestamp"`
}

func (stamped) TableName() string { return "orm_stamped" }

type stampedReadOnly struct {
	ID     int64
	Name   string
	SeenAt time.Time  `orm:"readonly"`
	LeftAt *time.Time `orm:"readonly"`
}

func (stampedReadOnly) TableName() string { return "orm_stamped" }

type stampedByTag struct {
	ID     int64
	Name   string
	SeenAt time.Time `gorm:"type:timestamp(6);default:CURRENT_TIMESTAMP(6) on update CURRENT_TIMESTAMP(6)"`
}

func (stampedByTag) TableName() string { return "orm_stamped" }

type stampedUpdated struct {
	ID        int64
	Name      string
	UpdatedAt time.Time `orm:"seen_at"`
}

func (stampedUpdated) TableName() string { return "orm_stamped" }

// TestTimestampByItself runs on a server that gives a plain TIMESTAMP attributes
// nobody wrote, as MariaDB before 10.10 does, and on one that does not.
func TestTimestampByItself(t *testing.T) {
	forEachMySQL(t, func(t *testing.T, _ *sql.DB, d orm.Dialect) {
		for _, explicit := range []string{"ON", "OFF"} {
			t.Run(explicit, func(t *testing.T) {
				pool, err := sql.Open("mysql", mysqlDSN(d)+"&explicit_defaults_for_timestamp="+explicit)
				if err != nil {
					t.Fatal(err)
				}
				defer pool.Close()
				if err := pool.Ping(); err != nil {
					t.Skipf("this server has one way only: %v", err)
				}
				timestampByItself(t, orm.New(pool, d))
			})
		}
	})
}

func timestampByItself(t *testing.T, db *orm.DB) {
	ctx := context.Background()
	dropAll(t, db, "orm_stamped")
	if err := orm.AutoMigrate(ctx, db, stamped{}); err != nil {
		t.Fatal(err)
	}
	seen := time.Date(2020, time.January, 2, 3, 4, 5, 0, time.UTC)
	v := stamped{Name: "a", SeenAt: seen}
	if err := db.Insert(ctx, &v); err != nil {
		t.Fatal(err)
	}
	if _, err := db.From[stamped]().Eq("id", v.ID).Update(ctx, map[string]any{"name": "b"}); err != nil {
		t.Fatal(err)
	}
	got, err := db.Find[stamped](ctx, v.ID)
	if err != nil || got.Name != "b" || !got.SeenAt.Equal(seen) || got.LeftAt != nil || got.EndsAt != nil {
		t.Errorf("read back %+v %v", got, err)
	}
	mustExec(t, db, "INSERT INTO orm_stamped (name, seen_at) VALUES ('raw', '2020-01-02 03:04:05')")
	if raw, err := db.From[stamped]().Eq("name", "raw").One(ctx); err != nil || raw.LeftAt != nil || raw.EndsAt != nil {
		t.Errorf("an INSERT of another program that leaves the times out: %+v %v", raw, err)
	}
	if err := orm.Check(ctx, db, stamped{}); err != nil {
		t.Errorf("Check of the table AutoMigrate made: %v", err)
	}

	mustExec(t, db, "DROP TABLE orm_stamped")
	mustExec(t, db, `CREATE TABLE orm_stamped (id BIGINT AUTO_INCREMENT PRIMARY KEY, name VARCHAR(20) CHARACTER SET utf8mb4 NOT NULL,
		seen_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
		left_at TIMESTAMP(6) NOT NULL DEFAULT '2020-01-01 00:00:00', ends_at TIMESTAMP NULL)`)
	err = orm.Check(ctx, db, stamped{})
	if err == nil || !strings.Contains(err.Error(), "column seen_at takes the current time at every UPDATE") {
		t.Errorf("Check of a column with ON UPDATE: %v", err)
	}
	told := err != nil && strings.Contains(err.Error(), "column left_at is a TIMESTAMP NOT NULL")
	v = stamped{Name: "c", SeenAt: seen}
	if err := db.Insert(ctx, &v); told != (err == nil) {
		t.Errorf("Check says %v that a nil becomes the current time, and the server: %v", told, err)
	} else if err == nil {
		if got, err := db.Find[stamped](ctx, v.ID); err != nil || got.LeftAt == nil {
			t.Errorf("a nil in a TIMESTAMP NOT NULL is read back as nil: %v", err)
		}
	}
	for _, m := range []any{stampedReadOnly{}, stampedByTag{}, stampedUpdated{}} {
		if err := orm.Check(ctx, db, m); err != nil {
			t.Errorf("Check of %T, where it is meant: %v", m, err)
		}
	}
}
