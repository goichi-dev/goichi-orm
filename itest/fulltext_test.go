package itest

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"testing"

	"github.com/goichi-dev/goichi-orm"
)

type fullNote struct {
	ID   int64  `orm:"id,key,auto"`
	Body string `orm:"type=text"`
}

func (fullNote) TableName() string { return "orm_full_notes" }

// TestFullText has the spelling of each database for a search by words; the
// README lists them.
func TestFullText(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_full_notes")
		if err := orm.AutoMigrate(ctx, db, fullNote{}); err != nil {
			t.Fatal(err)
		}
		if isPostgres(d) {
			mustExec(t, db, "CREATE INDEX orm_full_notes_body_idx ON orm_full_notes USING gin (TO_TSVECTOR('simple', body))")
			mustExec(t, db, "CREATE EXTENSION IF NOT EXISTS pg_trgm")
			mustExec(t, db, "CREATE INDEX orm_full_notes_trgm_idx ON orm_full_notes USING gin (body gin_trgm_ops)")
		} else {
			mustExec(t, db, "CREATE FULLTEXT INDEX orm_full_notes_body_idx ON orm_full_notes (body)")
		}
		if err := orm.Check(ctx, db, fullNote{}); err != nil {
			t.Errorf("Check: %v", err)
		}
		for _, body := range []string{"Fever and cough for three days", "High fever since Monday", "Dry cough at night", "ร้านไก่ทอดหน้าตลาด"} {
			if err := orm.Insert(ctx, db, &fullNote{Body: body}); err != nil {
				t.Fatal(err)
			}
		}
		ids := func(db *orm.DB, where string, args ...any) ([]int64, error) {
			return orm.Select[int64](ctx, db, orm.Unsafe("SELECT id FROM orm_full_notes WHERE "+where+" ORDER BY id"), args...)
		}
		const (
			web      = "TO_TSVECTOR('simple', body) @@ WEBSEARCH_TO_TSQUERY('simple', ?)"
			query    = "TO_TSVECTOR('simple', body) @@ TO_TSQUERY('simple', ?)"
			natural  = "MATCH(body) AGAINST (?)"
			operator = "MATCH(body) AGAINST (? IN BOOLEAN MODE)"
		)
		for _, c := range []struct {
			name, pg, pgArg, my, myArg string
			want                       []int64
		}{
			{"every word", web, "fever cough", operator, "+fever +cough", []int64{1}},
			{"any word", web, "fever or cough", natural, "fever cough", []int64{1, 2, 3}},
			{"phrase", web, `"high fever"`, operator, `"high fever"`, []int64{2}},
			{"without a word", web, "fever -cough", operator, "+fever -cough", []int64{2}},
			{"start of a word", query, "fev:*", operator, "fev*", []int64{1, 2}},
		} {
			where, arg := c.pg, c.pgArg
			if !isPostgres(d) {
				where, arg = c.my, c.myArg
			}
			if got, err := ids(db, where, arg); err != nil || !slices.Equal(got, c.want) {
				t.Errorf("%s: got %v %v, want %v", c.name, got, err, c.want)
			}
		}

		plain, rank := natural, "SELECT id FROM orm_full_notes ORDER BY MATCH(body) AGAINST (?) DESC, id LIMIT 1"
		best := "cough fever"
		if isPostgres(d) {
			plain, rank = web, "SELECT id FROM orm_full_notes ORDER BY TS_RANK(TO_TSVECTOR('simple', body), WEBSEARCH_TO_TSQUERY('simple', ?)) DESC, id LIMIT 1"
			best = "cough or fever"
		}
		if got, err := orm.Get[int64](ctx, db, orm.Unsafe(rank), best); err != nil || got != 1 {
			t.Errorf("best match: got %d %v", got, err)
		}

		var where orm.Filter
		for _, word := range strings.Fields("cough fever") {
			where.Add(orm.Unsafe(plain), word)
		}
		if got, err := orm.Select[int64](ctx, db, "SELECT id FROM orm_full_notes WHERE ?", where); err != nil || !slices.Equal(got, []int64{1}) {
			t.Errorf("a Filter with a condition for each word: got %v %v", got, err)
		}

		for _, typed := range []string{"fever +", `"fever`, "(fever", "+-fever", "fever &", "'", "fever@", "*", "", "a:b", `\`, "<>~"} {
			if _, err := ids(db, plain, typed); err != nil {
				t.Errorf("typed %q: %v", typed, err)
			}
			strict := operator
			if isPostgres(d) {
				strict = query
			}
			_, err := ids(db, strict, typed)
			t.Logf("ASK %s operators, typed %q: %v", d, typed, err)
		}

		got, err := ids(db, plain, "ไก่ทอด")
		t.Logf("ASK %s Thai word inside a sentence: %v %v", d, got, err)
		if got, err := ids(db, "body LIKE ?", "%"+orm.EscapeLike("ไก่ทอด")+"%"); err != nil || !slices.Equal(got, []int64{4}) {
			t.Errorf("LIKE for a Thai word: got %v %v", got, err)
		}
		got, err = ids(db, plain, "for")
		t.Logf("ASK %s stopword for: %v %v", d, got, err)

		err = db.Tx(ctx, func(tx *orm.DB) error {
			if err := orm.Insert(ctx, tx, &fullNote{Body: "Fever again"}); err != nil {
				return err
			}
			got, err := ids(tx, plain, "fever")
			t.Logf("ASK %s own row before commit: %v %v", d, got, err)
			if !isPostgres(d) {
				return err
			}
			if _, err := tx.Exec(ctx, "SET LOCAL enable_seqscan = off"); err != nil {
				return err
			}
			for index, q := range map[string][2]string{
				"orm_full_notes_body_idx": {web, "fever"},
				"orm_full_notes_trgm_idx": {"body LIKE ?", "%fever%"},
				"thai":                    {"body LIKE ?", "%ไก่ทอด%"},
			} {
				plan, err := orm.Select[string](ctx, tx, orm.Unsafe("EXPLAIN SELECT id FROM orm_full_notes WHERE "+q[0]), q[1])
				t.Logf("ASK plan %s: %v %v", index, plan, err)
			}
			tsv, err := orm.Get[string](ctx, tx, "SELECT TO_TSVECTOR('simple', body)::text || ' ' || SHOW_TRGM(body)::text FROM orm_full_notes WHERE id = 4")
			t.Logf("ASK tsvector: %s %v", tsv, err)
			return err
		})
		if err != nil {
			t.Error(err)
		}
	})
}
