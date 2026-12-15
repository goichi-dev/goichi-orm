package itest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type member struct {
	ID        int64
	Name      string
	Active    bool
	Score     int
	Note      string
	Level     string `db:"level,default"`
	Order     int    `db:"order"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (member) TableName() string { return "orm_members" }

type visitRow struct {
	Hospcode string `db:"hospcode,pk"`
	Seq      int64  `db:"seq,pk"`
	Note     string
}

func (visitRow) TableName() string { return "orm_visits" }

func createMembers(t *testing.T, db *orm.DB) {
	t.Helper()
	id, text, ts, boolean := "BIGSERIAL PRIMARY KEY", "TEXT", "TIMESTAMP(6)", "BOOLEAN"
	order := `"order"`
	if isMySQL(db.Dialect()) {
		id, text, boolean, order = "BIGINT AUTO_INCREMENT PRIMARY KEY", "VARCHAR(200) CHARACTER SET utf8mb4", "BOOL", "`order`"
	}
	mustExec(t, db, "DROP TABLE IF EXISTS orm_members")
	mustExec(t, db, fmt.Sprintf(`CREATE TABLE orm_members (id %s, name %s NOT NULL, active %s NOT NULL DEFAULT TRUE,
		score INT NOT NULL DEFAULT 7, note %s NOT NULL, level VARCHAR(20) NOT NULL DEFAULT 'basic', %s INT NOT NULL,
		created_at %s NOT NULL, updated_at %s NOT NULL)`, id, text, boolean, text, order, ts, ts))
	mustExec(t, db, "DROP TABLE IF EXISTS orm_visits")
	mustExec(t, db, "CREATE TABLE orm_visits (hospcode VARCHAR(5) NOT NULL, seq BIGINT NOT NULL, note VARCHAR(50) NOT NULL, PRIMARY KEY (hospcode, seq))")
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), "DROP TABLE IF EXISTS orm_members")
		_, _ = db.Exec(context.Background(), "DROP TABLE IF EXISTS orm_visits")
	})
}

func TestInsert(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		createMembers(t, db)

		zero := member{Name: "ศรี"}
		if err := orm.Insert(ctx, db, &zero); err != nil {
			t.Fatal(err)
		}
		if zero.ID == 0 || zero.CreatedAt.IsZero() || zero.UpdatedAt.IsZero() {
			t.Fatalf("key or timestamps not set: %+v", zero)
		}
		got, err := orm.Get[member](ctx, db, "SELECT * FROM orm_members WHERE id = ?", zero.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Active || got.Score != 0 || got.Note != "" || got.Order != 0 {
			t.Fatalf("zero values were not written (database defaults used instead): %+v", got)
		}
		if got.Level != "basic" {
			t.Fatalf("db:\",default\" column did not get its default: %q", got.Level)
		}

		second := member{Name: "b", Active: true, Score: 3, Level: "gold", Order: 2}
		if err := orm.Insert(ctx, db, &second); err != nil {
			t.Fatal(err)
		}
		if second.ID != zero.ID+1 {
			t.Fatalf("second key %d after %d", second.ID, zero.ID)
		}
		lvl, _ := orm.Get[string](ctx, db, "SELECT level FROM orm_members WHERE id = ?", second.ID)
		if lvl != "gold" {
			t.Fatalf("level %q", lvl)
		}

		v := visitRow{Hospcode: "10001", Seq: 1, Note: "x"}
		if err := orm.Insert(ctx, db, &v); err != nil {
			t.Fatal(err)
		}
		if err := orm.Insert(ctx, db, &visitRow{Seq: 2}); err == nil || !strings.Contains(err.Error(), "hospcode") {
			t.Fatalf("empty key part: %v", err)
		}
		if err := orm.Insert(ctx, db, &visitRow{Hospcode: "10001", Seq: 1}); err == nil {
			t.Fatal("duplicate key accepted")
		}
	})
}

func TestInsertAll(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		statements := 0
		db := orm.New(sqlDB, d, orm.OnQuery(func(q orm.Query) {
			if strings.HasPrefix(q.SQL, "INSERT") {
				statements++
			}
		}))
		createMembers(t, db)
		if err := orm.InsertAll(ctx, db, []visitRow{}); err != nil {
			t.Fatal(err)
		}

		rows := make([]visitRow, 25000)
		for i := range rows {
			rows[i] = visitRow{Hospcode: "10002", Seq: int64(i + 1), Note: "n"}
		}
		if err := orm.InsertAll(ctx, db, rows); err != nil {
			t.Fatal(err)
		}
		if statements != 2 {
			t.Fatalf("%d INSERT statements for 25000 rows x 3 columns, want 2", statements)
		}
		if n := count(t, db, "orm_visits"); n != 25000 {
			t.Fatalf("%d rows", n)
		}

		bad := []visitRow{{Hospcode: "10003", Seq: 1}, {Hospcode: "10003", Seq: 1}}
		if err := orm.InsertAll(ctx, db, bad); err == nil {
			t.Fatal("duplicate rows accepted")
		}
		if n, _ := orm.Get[int64](ctx, db, "SELECT COUNT(*) FROM orm_visits WHERE hospcode = ?", "10003"); n != 0 {
			t.Fatalf("%d rows left from a failed statement", n)
		}

		big := make([]visitRow, 30000)
		for i := range big {
			big[i] = visitRow{Hospcode: "10004", Seq: int64(i + 1), Note: "n"}
		}
		big[29999].Seq = 1
		if err := orm.InsertAll(ctx, db, big); err == nil {
			t.Fatal("duplicate in the second statement accepted")
		}
		if n, _ := orm.Get[int64](ctx, db, "SELECT COUNT(*) FROM orm_visits WHERE hospcode = ?", "10004"); n != 0 {
			t.Fatalf("%d rows of the first statement kept after the second failed", n)
		}

		members := []member{{Name: "a"}, {Name: "b", Level: "gold"}}
		if err := orm.InsertAll(ctx, db, members); err != nil {
			t.Fatal(err)
		}
		levels, err := orm.Select[string](ctx, db, "SELECT level FROM orm_members ORDER BY id")
		if err != nil || strings.Join(levels, ",") != "basic,gold" {
			t.Fatalf("levels %v %v", levels, err)
		}
	})
}

func TestUpdateAndDelete(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		createMembers(t, db)
		m := member{Name: "a", Active: true, Score: 5, Note: "keep", Level: "gold", Order: 1}
		other := member{Name: "other", Active: true, Score: 5, Note: "other", Order: 1}
		for _, p := range []*member{&m, &other} {
			if err := orm.Insert(ctx, db, p); err != nil {
				t.Fatal(err)
			}
		}
		stored, err := orm.Get[member](ctx, db, "SELECT * FROM orm_members WHERE id = ?", m.ID)
		if err != nil {
			t.Fatal(err)
		}
		before := stored.UpdatedAt
		time.Sleep(5 * time.Millisecond)

		m.Active, m.Score, m.Note, m.Name = false, 0, "changed", "b"
		n, err := orm.Update(ctx, db, &m, "active", "score")
		if err != nil || n != 1 {
			t.Fatalf("Update: %d %v", n, err)
		}
		got, _ := orm.Get[member](ctx, db, "SELECT * FROM orm_members WHERE id = ?", m.ID)
		if got.Active || got.Score != 0 {
			t.Fatalf("zero values not written: %+v", got)
		}
		if got.Note != "keep" || got.Name != "a" {
			t.Fatalf("columns that were not listed changed: %+v", got)
		}
		if !got.UpdatedAt.After(before) {
			t.Fatalf("updated_at %v not after %v", got.UpdatedAt, before)
		}
		if _, err := orm.Update(ctx, db, &m); !errors.Is(err, orm.ErrNoColumns) {
			t.Fatalf("no columns: %v", err)
		}
		if _, err := orm.Update(ctx, db, &member{Name: "x"}, "name"); err == nil || !strings.Contains(err.Error(), "primary key") {
			t.Fatalf("zero key: %v", err)
		}
		if _, err := orm.Update(ctx, db, &m, "name; DROP TABLE orm_members"); err == nil {
			t.Fatal("unknown column accepted")
		}
		if n, err := orm.Update(ctx, db, &m, orm.All); err != nil || n != 1 {
			t.Fatalf("All: %d %v", n, err)
		}
		got, _ = orm.Get[member](ctx, db, "SELECT * FROM orm_members WHERE id = ?", m.ID)
		if got.Note != "changed" || got.Name != "b" {
			t.Fatalf("All did not write every column: %+v", got)
		}

		v := visitRow{Hospcode: "10001", Seq: 1, Note: "x"}
		w := visitRow{Hospcode: "10002", Seq: 1, Note: "x"}
		for _, p := range []*visitRow{&v, &w} {
			if err := orm.Insert(ctx, db, p); err != nil {
				t.Fatal(err)
			}
		}
		v.Note = "y"
		if n, err := orm.Update(ctx, db, &v, "note"); err != nil || n != 1 {
			t.Fatalf("composite key update: %d %v", n, err)
		}
		notes, _ := orm.Select[string](ctx, db, "SELECT note FROM orm_visits ORDER BY hospcode")
		if strings.Join(notes, ",") != "y,x" {
			t.Fatalf("composite key update touched %v", notes)
		}

		n, err = orm.UpdateWhere[member](ctx, db, map[string]any{"note": "bulk", "order": 9}, "score = ?", 5)
		if err != nil || n != 1 {
			t.Fatalf("UpdateWhere: %d %v", n, err)
		}
		if _, err := orm.UpdateWhere[member](ctx, db, map[string]any{"note": "all"}, "  "); !errors.Is(err, orm.ErrNoCondition) {
			t.Fatalf("UpdateWhere without a condition: %v", err)
		}
		if _, err := orm.UpdateWhere[member](ctx, db, map[string]any{"note = 'x', name": "y"}, "1 = 1"); err == nil || !strings.Contains(err.Error(), "has no column") {
			t.Fatal("a key that is not a column reached the SQL")
		}
		if c, _ := orm.Get[int64](ctx, db, orm.Unsafe("SELECT COUNT(*) FROM orm_members WHERE note = 'bulk' AND "+quote(d, "order")+" = 9")); c != 1 {
			t.Fatalf("%d rows changed by UpdateWhere", c)
		}

		if _, err := orm.DeleteWhere[member](ctx, db, ""); !errors.Is(err, orm.ErrNoCondition) {
			t.Fatalf("DeleteWhere without a condition: %v", err)
		}
		if _, err := orm.Delete(ctx, db, &member{}); err == nil {
			t.Fatal("Delete with a zero key ran")
		}
		if n, err := orm.Delete(ctx, db, &w); err != nil || n != 1 {
			t.Fatalf("Delete: %d %v", n, err)
		}
		if n, err := orm.DeleteWhere[member](ctx, db, "id IN (?)", []int64{m.ID, other.ID}); err != nil || n != 2 {
			t.Fatalf("DeleteWhere: %d %v", n, err)
		}
		if c := count(t, db, "orm_members") + count(t, db, "orm_visits"); c != 1 {
			t.Fatalf("%d rows left, want 1", c)
		}
	})
}

func quote(d orm.Dialect, name string) string {
	if isMySQL(d) {
		return "`" + name + "`"
	}
	return `"` + name + `"`
}
