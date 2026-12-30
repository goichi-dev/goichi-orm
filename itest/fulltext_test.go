package itest

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/goichi-dev/goichi-orm"
)

type fullNote struct {
	ID   int64  `orm:"pk"`
	Body string `orm:"type=text"`
}

func (fullNote) TableName() string { return "orm_full_notes" }

type fullNoteMySQL struct {
	ID   int64  `orm:"pk"`
	Body string `orm:"type=text COLLATE utf8mb4_unicode_ci,index=orm_full_notes_body_idx:fulltext"`
}

func (fullNoteMySQL) TableName() string { return "orm_full_notes" }

type fullCased struct {
	ID   int64  `orm:"pk"`
	Body string `orm:"type=text,index=orm_full_cased_body_idx:fulltext"`
}

func (fullCased) TableName() string { return "orm_full_cased" }

func searchWords(typed string) []string {
	return strings.FieldsFunc(typed, func(r rune) bool { return !unicode.In(r, unicode.L, unicode.M, unicode.N) })
}

// TestFullText has the spelling of each database for a search by words; the
// README lists them.
func TestFullText(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_full_notes")
		var model any = fullNoteMySQL{}
		if isPostgres(d) {
			model = fullNote{}
		}
		if err := orm.AutoMigrate(ctx, db, model); err != nil {
			t.Fatal(err)
		}
		if isPostgres(d) {
			mustExec(t, db, "CREATE INDEX orm_full_notes_body_idx ON orm_full_notes USING gin (TO_TSVECTOR('simple', body))")
			mustExec(t, db, "CREATE EXTENSION IF NOT EXISTS pg_trgm")
			mustExec(t, db, "CREATE INDEX orm_full_notes_trgm_idx ON orm_full_notes USING gin (body gin_trgm_ops)")
		}
		if err := orm.Check(ctx, db, model); err != nil {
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
		for _, word := range searchWords("cough, (fever") {
			where.Where(orm.Unsafe(plain), word)
		}
		if got, err := orm.Select[int64](ctx, db, "SELECT id FROM orm_full_notes WHERE ?", where); err != nil || !slices.Equal(got, []int64{1}) {
			t.Errorf("a Filter with a condition for each word: got %v %v", got, err)
		}

		for _, typed := range []string{"fever +", `"fever`, "(fever", "+-fever", "fever &", "'", "fever@", "*", "", "a:b", `\`, "<>~", "ไก่*"} {
			var where orm.Filter
			for _, word := range searchWords(typed) {
				where.Where(orm.Unsafe(plain), word)
			}
			if _, err := orm.Select[int64](ctx, db, "SELECT id FROM orm_full_notes WHERE ?", where); err != nil {
				t.Errorf("the words of %q: %v", typed, err)
			}
		}
		for _, typed := range []string{"fever +", "(fever", "<>~"} {
			strict := operator
			if isPostgres(d) {
				strict = query
			}
			if got, err := ids(db, strict, typed); err == nil {
				t.Errorf("typed %q as operators: got %v, want a syntax error", typed, got)
			}
		}
		if _, err := ids(db, plain, "*"); (err == nil) != isPostgres(d) {
			t.Errorf("typed *: %v", err)
		}

		if got, err := ids(db, plain, "ไก่ทอด"); err != nil || len(got) != 0 {
			t.Errorf("a Thai word inside a sentence: got %v %v", got, err)
		}
		if got, err := ids(db, "body LIKE ?", "%"+orm.EscapeLike("ไก่ทอด")+"%"); err != nil || !slices.Equal(got, []int64{4}) {
			t.Errorf("LIKE for a Thai word: got %v %v", got, err)
		}
		if got, err := ids(db, plain, "for"); err != nil || (len(got) == 1) != isPostgres(d) {
			t.Errorf("a stopword: got %v %v", got, err)
		}

		if !isPostgres(d) {
			dropAll(t, db, "orm_full_cased")
			if err := orm.AutoMigrate(ctx, db, fullCased{}); err != nil {
				t.Fatal(err)
			}
			if err := orm.Insert(ctx, db, &fullCased{Body: "Fever"}); err != nil {
				t.Fatal(err)
			}
			for word, want := range map[string]int64{"Fever": 1, "fever": 0} {
				if n, err := orm.Get[int64](ctx, db, "SELECT COUNT(*) FROM orm_full_cased WHERE MATCH(body) AGAINST (?)", word); err != nil || n != want {
					t.Errorf("%s in the collation of Draft: got %d %v, want %d", word, n, err, want)
				}
			}
		}

		err := db.Tx(ctx, func(tx *orm.DB) error {
			if err := orm.Insert(ctx, tx, &fullNote{Body: "Fever again"}); err != nil {
				return err
			}
			got, err := ids(tx, plain, "fever")
			if err != nil || (len(got) == 3) != isPostgres(d) {
				t.Errorf("a row of this transaction: got %v %v", got, err)
			}
			if !isPostgres(d) {
				return nil
			}
			if _, err := tx.Exec(ctx, "SET LOCAL enable_seqscan = off"); err != nil {
				return err
			}
			for _, q := range [][3]string{
				{"orm_full_notes_body_idx", web, "fever"},
				{"orm_full_notes_trgm_idx", "body LIKE ?", "%ไก่ทอด%"},
			} {
				plan, err := orm.Select[string](ctx, tx, orm.Unsafe("EXPLAIN SELECT id FROM orm_full_notes WHERE "+q[1]), q[2])
				if err != nil || !strings.Contains(strings.Join(plan, "\n"), q[0]) {
					t.Errorf("%s is not used: %v %v", q[0], plan, err)
				}
			}
			return nil
		})
		if err != nil {
			t.Error(err)
		}
	})
}
