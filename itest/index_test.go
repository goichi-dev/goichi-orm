package itest

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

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

type orderVisitV1 struct {
	ID        int64
	Hospcode  string `gorm:"size:5"`
	VisitDate string `gorm:"size:10"`
	Clinic    string `gorm:"size:10"`
	Cid       string `gorm:"size:13"`
	Seq       int
}

func (orderVisitV1) TableName() string { return "order_visits" }

type orderVisit struct {
	ID        int64
	Hospcode  string `orm:"index=order_visits_list_idx:2" gorm:"size:5"`
	VisitDate string `orm:"index=order_visits_list_idx:1:desc" gorm:"size:10"`
	Clinic    string `orm:"index=order_visits_list_idx" gorm:"size:10"`
	Cid       string `orm:"unique=order_visits_person_key:2" gorm:"size:13"`
	Seq       int    `orm:"unique=order_visits_person_key:1:desc"`
}

func (orderVisit) TableName() string { return "order_visits" }

func TestIndexOrderAndDirection(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "order_visits")

		if err := orm.AutoMigrate(ctx, db, orderVisit{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, orderVisit{}); err != nil {
			t.Fatalf("after AutoMigrate: %v", err)
		}
		if plan, err := orm.AutoMigratePlan(ctx, db, orderVisit{}); err != nil || len(plan) != 0 {
			t.Fatalf("plan after %q %v", plan, err)
		}
		if got := indexParts(t, db, "order_visits", "order_visits_list_idx"); got != "visit_date desc,hospcode,clinic" {
			t.Errorf("index made as %q, want visit_date desc,hospcode,clinic", got)
		}
		if got := indexParts(t, db, "order_visits", "order_visits_person_key"); got != "seq desc,cid" {
			t.Errorf("unique key made as %q, want seq desc,cid", got)
		}

		mustExec(t, db, "DROP TABLE order_visits")
		if err := orm.AutoMigrate(ctx, db, orderVisitV1{}); err != nil {
			t.Fatal(err)
		}
		mustExec(t, db, "CREATE INDEX order_visits_asc ON order_visits (visit_date, hospcode, clinic)")
		mustExec(t, db, "CREATE UNIQUE INDEX order_visits_person_key ON order_visits (seq DESC, cid)")
		err := orm.Check(ctx, db, orderVisit{})
		if err == nil || !strings.Contains(err.Error(), "order_visits_list_idx (visit_date DESC, hospcode, clinic)") {
			t.Fatalf("Check took an ascending index for the descending one: %v", err)
		}
		if err := orm.AutoMigrate(ctx, db, orderVisit{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, orderVisit{}); err != nil {
			t.Fatal(err)
		}
	})
}

func indexParts(t *testing.T, db *orm.DB, table, index string) string {
	t.Helper()
	q := `SELECT string_agg(a.attname || CASE WHEN (i.indoption[k.n - 1] & 1) = 1 THEN ' desc' ELSE '' END, ',' ORDER BY k.n) FROM pg_index i
		CROSS JOIN LATERAL unnest(i.indkey::int2[]) WITH ORDINALITY AS k(attnum, n)
		JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = k.attnum
		WHERE i.indexrelid = to_regclass(?) AND i.indrelid = to_regclass(?)`
	if db.Dialect() != orm.Postgres {
		q = `SELECT GROUP_CONCAT(CONCAT(COLUMN_NAME, IF(COLLATION = 'D', ' desc', '')) ORDER BY SEQ_IN_INDEX) FROM information_schema.STATISTICS
			WHERE TABLE_SCHEMA = DATABASE() AND INDEX_NAME = ? AND TABLE_NAME = ?`
	}
	parts, err := orm.Get[sql.NullString](context.Background(), db, orm.Unsafe(q), index, table)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ToLower(parts.String)
}

type typedNotePg struct {
	ID   int64
	Tags string    `orm:"type=jsonb,index=typed_notes_tags_idx:gin:fulltext"`
	Body string    `orm:"type=text,index=typed_notes_body_idx:hash"`
	Span string    `orm:"type=tstzrange,index=typed_notes_span_idx:gist:spatial"`
	Code string    `orm:"type=text,index=typed_notes_code_idx:spgist"`
	At   time.Time `orm:"type=timestamptz,index=typed_notes_at_idx:brin"`
}

func (typedNotePg) TableName() string { return "typed_notes" }

type typedNoteMy struct {
	ID   int64
	Tags string `orm:"type=text,index=typed_notes_tags_idx:gin:fulltext"`
	Body string `orm:"type=varchar(100),index=typed_notes_body_idx:hash:btree"`
}

func (typedNoteMy) TableName() string { return "typed_notes" }

type typedNoteMyPlain struct {
	ID   int64
	Tags string `orm:"type=text"`
	Body string `orm:"type=varchar(100)"`
}

func (typedNoteMyPlain) TableName() string { return "typed_notes" }

func TestIndexTypes(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "typed_notes")
		var model any = typedNoteMy{}
		tags, body := "fulltext", "btree"
		if d == orm.Postgres {
			model, tags, body = typedNotePg{}, "gin", "hash"
		}
		if err := orm.AutoMigrate(ctx, db, model); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, model); err != nil {
			t.Fatalf("after AutoMigrate: %v", err)
		}
		if plan, err := orm.AutoMigratePlan(ctx, db, model); err != nil || len(plan) != 0 {
			t.Fatalf("plan after %q %v", plan, err)
		}
		if got := indexType(t, db, "typed_notes", "typed_notes_tags_idx"); got != tags {
			t.Errorf("tags index is %q, want %s", got, tags)
		}
		if got := indexType(t, db, "typed_notes", "typed_notes_body_idx"); got != body {
			t.Errorf("body index is %q, want %s", got, body)
		}
		if d == orm.Postgres {
			for index, want := range map[string]string{"typed_notes_span_idx": "gist", "typed_notes_code_idx": "spgist", "typed_notes_at_idx": "brin"} {
				if got := indexType(t, db, "typed_notes", index); got != want {
					t.Errorf("%s is %q, want %s", index, got, want)
				}
			}
			mustExec(t, db, "DROP INDEX typed_notes_at_idx")
			mustExec(t, db, "CREATE INDEX typed_notes_at_btree ON typed_notes (at)")
			if err := orm.Check(ctx, db, model); err == nil || !strings.Contains(err.Error(), "no index on typed_notes_at_idx (at)") {
				t.Fatalf("Check took a btree index for the brin one: %v", err)
			}
			return
		}
		mustExec(t, db, "DROP TABLE typed_notes")
		if err := orm.AutoMigrate(ctx, db, typedNoteMyPlain{}); err != nil {
			t.Fatal(err)
		}
		mustExec(t, db, "CREATE INDEX typed_notes_tags_btree ON typed_notes (tags(20))")
		err := orm.Check(ctx, db, typedNoteMy{})
		if err == nil || !strings.Contains(err.Error(), "typed_notes_tags_idx") {
			t.Fatalf("Check took a btree index for the fulltext one: %v", err)
		}
	})
}

func indexType(t *testing.T, db *orm.DB, table, index string) string {
	t.Helper()
	q := `SELECT am.amname FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid JOIN pg_am am ON am.oid = c.relam
		WHERE i.indexrelid = to_regclass(?) AND i.indrelid = to_regclass(?)`
	if db.Dialect() != orm.Postgres {
		q = `SELECT DISTINCT INDEX_TYPE FROM information_schema.STATISTICS
			WHERE TABLE_SCHEMA = DATABASE() AND INDEX_NAME = ? AND TABLE_NAME = ?`
	}
	got, err := orm.Get[sql.NullString](context.Background(), db, orm.Unsafe(q), index, table)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ToLower(got.String)
}
