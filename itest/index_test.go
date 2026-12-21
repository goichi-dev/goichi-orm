package itest

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type indexVisitV1 struct {
	ID       int64
	Hospcode string `gorm:"size:5"`
	Date     string `gorm:"size:10"`
	Clinic   string `gorm:"size:10"`
	Status   string `gorm:"size:1"`
}

func (indexVisitV1) TableName() string { return "index_visits" }

type indexVisit struct {
	ID       int64
	Hospcode string `gorm:"size:5;index:index_visits_date_hospcode_idx,priority:2;index"`
	Date     string `gorm:"size:10;index:index_visits_date_hospcode_idx,priority:1"`
	Clinic   string `orm:"index" gorm:"size:10"`
	Status   string `gorm:"size:1"`
}

func (indexVisit) TableName() string { return "index_visits" }

type indexVisitPartial struct {
	ID       int64
	Hospcode string `gorm:"size:5"`
	Date     string `gorm:"size:10"`
	Clinic   string `gorm:"size:10"`
	Status   string `gorm:"size:1;index:index_visits_pending_idx,where:status = 'P'"`
}

func (indexVisitPartial) TableName() string { return "index_visits" }

type indexDoc struct {
	ID  int64
	Doc string `gorm:"type:jsonb;index:index_docs_doc_idx,type:gin"`
}

func (indexDoc) TableName() string { return "index_docs" }

func TestIndexes(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "index_visits", "index_docs")

		if err := orm.AutoMigrate(ctx, db, indexVisit{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, indexVisit{}); err != nil {
			t.Fatalf("after AutoMigrate: %v", err)
		}
		if plan, err := orm.AutoMigratePlan(ctx, db, indexVisit{}); err != nil || len(plan) != 0 {
			t.Fatalf("plan after %q %v", plan, err)
		}
		cols := indexColumns(t, db, "index_visits", "index_visits_date_hospcode_idx")
		if cols != "date,hospcode" {
			t.Errorf("composite index columns %q, want date,hospcode (GORM priority)", cols)
		}

		mustExec(t, db, "DROP TABLE index_visits")
		if err := orm.AutoMigrate(ctx, db, indexVisitV1{}); err != nil {
			t.Fatal(err)
		}
		mustExec(t, db, "CREATE INDEX idx_index_visits_clinic ON index_visits (clinic)")
		mustExec(t, db, "CREATE INDEX index_visits_hospcode_date_idx ON index_visits (hospcode, date)")
		err := orm.Check(ctx, db, indexVisit{})
		if err == nil || strings.Contains(err.Error(), "clinic") || !strings.Contains(err.Error(), "index_visits_date_hospcode_idx (date, hospcode)") || !strings.Contains(err.Error(), "index_visits_hospcode_idx (hospcode)") {
			t.Fatalf("Check on an index under GORM's name and one in another order: %v", err)
		}
		plan, err := orm.AutoMigratePlan(ctx, db, indexVisit{})
		if err != nil || len(plan) != 2 {
			t.Fatalf("plan %q %v, want the two missing indexes only", plan, err)
		}
		if err := orm.AutoMigrate(ctx, db, indexVisit{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, indexVisit{}); err != nil {
			t.Fatal(err)
		}

		err = orm.AutoMigrate(ctx, db, indexVisitPartial{})
		if err == nil || !strings.Contains(err.Error(), "index_visits_pending_idx") {
			t.Fatalf("an index with GORM's where must be left to the user: %v", err)
		}
		if d == orm.Postgres {
			mustExec(t, db, "CREATE INDEX index_visits_pending_idx ON index_visits (status) WHERE status = 'P'")
		} else {
			mustExec(t, db, "CREATE INDEX index_visits_pending_idx ON index_visits (status)")
		}
		if err := orm.Check(ctx, db, indexVisitPartial{}); err != nil {
			t.Fatalf("made by hand, found by name: %v", err)
		}

		if d != orm.Postgres {
			return
		}
		if err := orm.AutoMigrate(ctx, db, indexDoc{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, indexDoc{}); err != nil {
			t.Fatal(err)
		}
		mustExec(t, db, "DROP INDEX index_docs_doc_idx")
		mustExec(t, db, "CREATE INDEX index_docs_doc_btree ON index_docs ((doc::text))")
		if err := orm.Check(ctx, db, indexDoc{}); err == nil || !strings.Contains(err.Error(), "index_docs_doc_idx") {
			t.Fatalf("an index on an expression of the column is not the gin index: %v", err)
		}
	})
}

func indexColumns(t *testing.T, db *orm.DB, table, index string) string {
	t.Helper()
	q := `SELECT string_agg(a.attname, ',' ORDER BY k.n) FROM pg_index i
		CROSS JOIN LATERAL unnest(i.indkey::int2[]) WITH ORDINALITY AS k(attnum, n)
		JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = k.attnum
		WHERE i.indexrelid = to_regclass(?) AND i.indrelid = to_regclass(?)`
	args := []any{index, table}
	if db.Dialect() != orm.Postgres {
		q = `SELECT GROUP_CONCAT(COLUMN_NAME ORDER BY SEQ_IN_INDEX) FROM information_schema.STATISTICS
			WHERE TABLE_SCHEMA = DATABASE() AND INDEX_NAME = ? AND TABLE_NAME = ?`
	}
	cols, err := orm.Get[sql.NullString](context.Background(), db, orm.Unsafe(q), args...)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ToLower(cols.String)
}
