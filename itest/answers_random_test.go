package itest

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

var oddTexts = []string{"", "a", "A", "a ", "é", "e\u0301", "ไก่", "😀", `\`, `\'`, `"`, "?", "$1", "@a", ":b", "a.b", "$", "null", "<&>", "\t\n", "'; --", "%", "_"}

type randDoc struct {
	S    string
	I    int64
	U    uint64
	F    float64
	B    bool
	P    *string
	L    []string
	M    map[string]*randDoc
	Raw  json.RawMessage
	Tiny float32 `json:"tiny,omitempty"`
}

type randJSON struct {
	ID   int64
	Doc  orm.JSON[randDoc]
	Null *orm.JSON[map[string]string]
	Tags []string       `orm:"json"`
	Any  map[string]any `orm:"json"`
}

func (randJSON) TableName() string { return "orm_json_any" }

type randVisit struct {
	ID    int64
	Hosp  *string `orm:"size=20"`
	Ward  *string `orm:"size=20"`
	Kind  int32
	Price int64
}

func (randVisit) TableName() string { return "orm_visit_any" }

type randTotal struct {
	Hosp, Ward *string
	Kind       *int32
	Visits     int64
	Income     int64
}

type parentAny struct {
	ID int64 `orm:"pk"`
}

func (parentAny) TableName() string { return "orm_fk_parent" }

type childAny struct {
	ID    int64  `orm:"pk"`
	Falls *int64 `orm:"references=orm_fk_parent.id,ondelete=cascade"`
	Loses *int64 `orm:"references=orm_fk_parent.id,ondelete=setnull"`
	Holds *int64 `orm:"references=orm_fk_parent.id,ondelete=restrict"`
}

func (childAny) TableName() string { return "orm_fk_child" }

func roundsOr(n int) int {
	if v, err := strconv.Atoi(os.Getenv("GOICHI_ORM_ROUNDS")); err == nil {
		return v
	}
	return n
}

func oddText() string { return oddTexts[rand.IntN(len(oddTexts))] }

func maybeText() *string {
	if rand.IntN(4) == 0 {
		return nil
	}
	return new(oddText())
}

// TestAnswersRandom works out in Go what JSON fields, Related, GroupBy and
// foreign keys should give for made-up rows.
func TestAnswersRandom(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_json_any", "orm_visit_any", "orm_fk_child", "orm_fk_parent")
		answerAtRandom(t, db, d == orm.MySQL)
	})
}

func TestAnswersRandomSQLite(t *testing.T) {
	db, _ := emptySQLite(t, keysOn)
	answerAtRandom(t, db, false)
}

// answerAtRandom keeps to short fractions in JSON where the server changes long ones.
func answerAtRandom(t *testing.T, db *orm.DB, short bool) {
	if err := orm.AutoMigrate(context.Background(), db, randJSON{}, randVisit{}, childAny{}, parentAny{}); err != nil {
		t.Fatal(err)
	}
	t.Run("json", func(t *testing.T) { jsonAtRandom(t, db, short) })
	t.Run("related", func(t *testing.T) { relatedAtRandom(t, db) })
	t.Run("groups", func(t *testing.T) { groupsAtRandom(t, db) })
	t.Run("foreign", func(t *testing.T) { foreignAtRandom(t, db) })
}

func randomDoc(depth int, short bool) randDoc {
	d := randDoc{S: oddText(), I: []int64{0, 1, -1, math.MaxInt64, math.MinInt64, 1<<53 + 1}[rand.IntN(6)],
		U: []uint64{0, math.MaxUint64}[rand.IntN(2)], B: rand.IntN(2) == 0, P: maybeText(), Tiny: rand.Float32()}
	d.F = []float64{0, 1, -1.5, 1e300, 5e-324, 0.1, 1e21, rand.NormFloat64(), math.MaxFloat64}[rand.IntN(9)]
	if short {
		d.F = math.Round(d.F*1000)/1000 + 0 // MySQL keeps no -0
		if math.Abs(d.F) > 1e9 {
			d.F = 1e9
		}
		d.Tiny = 0.25
	}
	d.Raw = json.RawMessage([]string{"null", `{"a":[1,2,{"b":null}]}`, `[]`, `"x"`, `1`}[rand.IntN(5)])
	if rand.IntN(3) > 0 {
		d.L = []string{}
		for range rand.IntN(3) {
			d.L = append(d.L, oddText())
		}
	}
	if depth > 0 && rand.IntN(2) == 0 {
		d.M = map[string]*randDoc{}
		for range rand.IntN(3) {
			d.M[oddText()] = new(randomDoc(depth-1, short))
		}
	}
	return d
}

func asJSON(t *testing.T, v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func jsonAtRandom(t *testing.T, db *orm.DB, short bool) {
	ctx := context.Background()
	for range roundsOr(200) {
		r := randJSON{Doc: orm.NewJSON(randomDoc(2, short))}
		if rand.IntN(2) == 0 {
			r.Null = new(orm.NewJSON(map[string]string{oddText(): oddText()}))
			r.Tags = []string{oddText(), oddText()}
			r.Any = map[string]any{oddText(): oddText(), "n": 1.5, "l": []any{nil, true}}
		}
		if err := orm.Insert(ctx, db, &r); err != nil {
			t.Fatalf("%s: %v", asJSON(t, r), err)
		}
		got, err := orm.Find[randJSON](ctx, db, r.ID)
		if err != nil {
			t.Fatalf("%s: %v", asJSON(t, r), err)
		}
		if a, b := asJSON(t, got), asJSON(t, r); strings.ReplaceAll(a, " ", "") != strings.ReplaceAll(b, " ", "") {
			t.Fatalf("read %s\nwrote %s", a, b)
		}
		tags := []string{oddText()}
		if _, err := orm.UpdateWhere[randJSON](ctx, db, map[string]any{"tags": tags, "doc": r.Doc}, "id = ?", r.ID); err != nil {
			t.Fatal(err)
		}
		if got, err = orm.Find[randJSON](ctx, db, r.ID); err != nil || !slices.Equal(got.Tags, tags) {
			t.Fatalf("after UpdateWhere: %q %v, want %q", got.Tags, err, tags)
		}
	}
}

func fillVisits(t *testing.T, db *orm.DB) []randVisit {
	ctx := context.Background()
	if _, err := orm.DeleteWhere[randVisit](ctx, db, "1 = 1"); err != nil {
		t.Fatal(err)
	}
	rows := make([]randVisit, rand.IntN(40))
	for i := range rows {
		rows[i] = randVisit{Hosp: maybeText(), Ward: maybeText(), Kind: rand.Int32N(3), Price: rand.Int64N(100)}
	}
	if err := orm.InsertAll(ctx, db, rows); err != nil {
		t.Fatal(err)
	}
	kept, err := orm.List[randVisit](ctx, db, orm.Sort("", "id"), orm.NoLimit)
	if err != nil || len(kept) != len(rows) {
		t.Fatalf("%d of %d rows: %v", len(kept), len(rows), err)
	}
	slices.SortFunc(kept, func(a, b randVisit) int { return int(a.ID - b.ID) })
	return kept
}

func relatedAtRandom(t *testing.T, db *orm.DB) {
	ctx := context.Background()
	for range max(1, roundsOr(200)/5) {
		rows := fillVisits(t, db)
		asked := make([]string, rand.IntN(8))
		for i := range asked {
			asked[i] = oddText()
		}
		kind := rand.Int32N(3)
		want := map[string][]int64{}
		for _, r := range rows {
			if r.Hosp != nil && r.Kind != kind && slices.Contains(asked, *r.Hosp) {
				want[*r.Hosp] = append(want[*r.Hosp], r.ID)
			}
		}
		text := func(s string) string { return s }
		hosp := func(v randVisit) string { return *v.Hosp }
		got, err := orm.Related(ctx, db, asked, text, hosp, "SELECT * FROM orm_visit_any WHERE kind <> ? AND hosp IN (?) ORDER BY id", kind)
		if err != nil {
			t.Fatalf("%q: %v", asked, err)
		}
		ids := map[string][]int64{}
		twice := false
		for k, list := range got {
			for _, v := range list {
				ids[k] = append(ids[k], v.ID)
			}
			twice = twice || len(list) > 1
		}
		if asJSON(t, ids) != asJSON(t, want) {
			t.Fatalf("%q: got %v, want %v", asked, ids, want)
		}
		one, err := orm.RelatedOne(ctx, db, asked, text, hosp, "SELECT * FROM orm_visit_any WHERE kind <> ? AND hosp IN (?) ORDER BY id", kind)
		if (err != nil) != twice || (err == nil && len(one) != len(want)) {
			t.Fatalf("RelatedOne %q: %v %v, want %v", asked, one, err, want)
		}
	}
}

func groupsAtRandom(t *testing.T, db *orm.DB) {
	ctx := context.Background()
	names := []string{"hosp", "ward", "kind"}
	for range max(1, roundsOr(200)/5) {
		rows := fillVisits(t, db)
		rand.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
		picked := names[:1+rand.IntN(3)]
		least := rand.Int64N(100)
		name := func(hosp, ward *string, kind *int32) string {
			var b strings.Builder
			for _, p := range []struct {
				n string
				v any
			}{{"hosp", hosp}, {"ward", ward}, {"kind", kind}} {
				if slices.Contains(picked, p.n) {
					b.WriteString(p.n + "=" + asJSON(t, p.v) + " ")
				}
			}
			return b.String()
		}
		visits, income := map[string]int64{}, map[string]int64{}
		for _, r := range rows {
			if r.Price >= least {
				k := name(r.Hosp, r.Ward, &r.Kind)
				visits[k]++
				income[k] += r.Price
			}
		}
		by := orm.GroupBy(strings.Join(picked, " , "), "hosp", "ward", "kind")
		var where orm.Filter
		where.Where("price >= ?", least)
		got, err := orm.Select[randTotal](ctx, db, "SELECT @by, COUNT(*) AS visits, SUM(price) AS income FROM orm_visit_any WHERE @where GROUP BY @by ORDER BY @sort",
			map[string]any{"by": by, "where": where, "sort": by.Sort("-income,visits", "visits", "income")})
		if err != nil {
			t.Fatalf("%q: %v", picked, err)
		}
		if len(got) != len(visits) {
			t.Fatalf("%q: %d groups, want %d: %v", picked, len(got), len(visits), visits)
		}
		for i, g := range got {
			k := name(g.Hosp, g.Ward, g.Kind)
			if visits[k] != g.Visits || income[k] != g.Income {
				t.Fatalf("%q: %s has %d, %d; want %d, %d", picked, k, g.Visits, g.Income, visits[k], income[k])
			}
			if i > 0 && (got[i-1].Income < g.Income || got[i-1].Income == g.Income && got[i-1].Visits > g.Visits) {
				t.Fatalf("%q: out of order at %d", picked, i)
			}
		}
	}
}

func foreignAtRandom(t *testing.T, db *orm.DB) {
	ctx := context.Background()
	parents := map[int64]bool{}
	children := map[int64]childAny{}
	text := func(rows []childAny) string {
		slices.SortFunc(rows, func(a, b childAny) int { return int(a.ID - b.ID) })
		return asJSON(t, rows)
	}
	next := int64(0)
	for range roundsOr(200) {
		id := 1 + rand.Int64N(6)
		said := ""
		switch rand.IntN(3) {
		case 0:
			said = fmt.Sprint("insert parent ", id)
			err := orm.Insert(ctx, db, &parentAny{ID: id})
			if (err != nil) != parents[id] {
				t.Fatalf("%s: %v", said, err)
			}
			parents[id] = true
		case 1:
			next++
			point := func() *int64 {
				if rand.IntN(3) > 0 {
					return nil
				}
				return new(1 + rand.Int64N(6))
			}
			c := childAny{next, point(), point(), point()}
			ok := true
			for _, p := range []*int64{c.Falls, c.Loses, c.Holds} {
				ok = ok && (p == nil || parents[*p])
			}
			said = "insert child " + asJSON(t, c)
			if err := orm.Insert(ctx, db, &c); (err == nil) != ok {
				t.Fatalf("%s: %v, parents %v", said, err, parents)
			}
			if ok {
				children[c.ID] = c
			}
		case 2:
			said = fmt.Sprint("delete parent ", id)
			held, falls := false, false
			for _, c := range children {
				if c.Holds != nil && *c.Holds == id {
					held = true
					falls = falls || c.Falls != nil && *c.Falls == id
				}
			}
			if falls {
				continue
			}
			_, err := orm.DeleteWhere[parentAny](ctx, db, "id = ?", id)
			if (err != nil) != held {
				t.Fatalf("%s: %v, children %v", said, err, children)
			}
			if !held {
				delete(parents, id)
				for k, c := range children {
					if c.Loses != nil && *c.Loses == id {
						c.Loses = nil
						children[k] = c
					}
					if c.Falls != nil && *c.Falls == id {
						delete(children, k)
					}
				}
			}
		}
		got, err := orm.List[childAny](ctx, db, orm.Sort("", "id"), orm.NoLimit)
		if err != nil {
			t.Fatal(err)
		}
		want := make([]childAny, 0, len(children))
		for _, c := range children {
			want = append(want, c)
		}
		if len(got) == 0 {
			got = want[:0]
		}
		if a, b := text(got), text(want); a != b {
			t.Fatalf("%s: %s\nwant %s", said, a, b)
		}
	}
}
