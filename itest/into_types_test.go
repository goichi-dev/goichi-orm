package itest

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"testing"
	"time"
	"uuid"

	orm "github.com/goichi-dev/goichi-orm"
)

type typedMeta struct {
	A int64
	B string
}

type typedRow struct {
	ID    int64
	Hosp  string `orm:"size=10"`
	N     int64
	Small int16
	Price float64
	OK    bool `orm:"ok"`
	Born  orm.Date
	Tod   orm.TimeOfDay
	Seen  time.Time
	Last  *time.Time `orm:"last_at"`
	Code  uuid.UUID
	Meta  orm.JSON[typedMeta]
	Bin   []byte
}

func (typedRow) TableName() string { return "orm_typed" }

type typedTotal struct {
	Hosp      string
	Visits    int64
	Sum       int64
	SumSmall  int
	Avg       float64
	Price     float64
	FirstBorn orm.Date
	LastTod   orm.TimeOfDay
	FirstSeen time.Time
	LastSeen  *time.Time
	Days      int64
	Good      int64
	Any       bool
	Early     int64
	Codes     int
}

// TestIntoTypes reads totals, groups and expressions of every type through Into and
// compares them with the same worked out in Go.
func TestIntoTypes(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_typed")
		migrateTyped(t, db)
		checkTypes(t, db)
	})
}

func TestIntoTypesSQLite(t *testing.T) {
	db, _ := emptySQLite(t, keysOn)
	migrateTyped(t, db)
	checkTypes(t, db)
}

func TestIntoTypesD1(t *testing.T) {
	db, _ := openD1(t)
	createD1(t, db, typedRow{})
	checkTypes(t, db)
}

func migrateTyped(t *testing.T, db *orm.DB) {
	t.Helper()
	if err := orm.AutoMigrate(context.Background(), db, typedRow{}); err != nil {
		t.Fatal(err)
	}
}

func checkTypes(t *testing.T, db *orm.DB) {
	ctx := context.Background()
	r := rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), 1))
	base := time.Date(2026, 12, 25, 23, 30, 0, 0, time.UTC)
	var rows []typedRow
	for i := range 80 {
		v := typedRow{ID: int64(i + 1), Hosp: fmt.Sprint(r.IntN(4)), N: r.Int64N(1 << 40), Small: int16(r.IntN(200) - 100), Price: float64(r.IntN(1000)) / 4, OK: r.IntN(4) == 0,
			Born: orm.NewDate(1990, time.May, 1+r.IntN(5)), Tod: orm.TimeOfDay{Hour: r.IntN(24), Minute: r.IntN(3)}, Seen: base.Add(time.Duration(r.IntN(5)) * 1000001 * time.Microsecond),
			Code: uuid.NewV7(), Meta: orm.JSON[typedMeta]{V: typedMeta{A: int64(i), B: "ก'"}}, Bin: []byte{0, byte(i), 255}}
		if r.IntN(3) > 0 {
			v.Last = new(base.Add(time.Duration(r.IntN(5)) * time.Hour))
		}
		rows = append(rows, v)
	}
	if err := db.InsertAll(ctx, rows); err != nil {
		t.Fatal(err)
	}
	cut := base.Add(2 * time.Second)
	want := map[string]*typedTotal{}
	days := map[string]map[string]bool{}
	for _, v := range rows {
		w := want[v.Hosp]
		if w == nil {
			w = &typedTotal{Hosp: v.Hosp, FirstBorn: v.Born, FirstSeen: v.Seen}
			want[v.Hosp], days[v.Hosp] = w, map[string]bool{}
		}
		w.Visits++
		w.Codes++
		w.Sum += v.N
		w.SumSmall += int(v.Small)
		w.Price += v.Price
		if v.Born.Compare(w.FirstBorn) < 0 {
			w.FirstBorn = v.Born
		}
		if v.Tod.String() > w.LastTod.String() {
			w.LastTod = v.Tod
		}
		if v.Seen.Before(w.FirstSeen) {
			w.FirstSeen = v.Seen
		}
		if v.Last != nil && (w.LastSeen == nil || v.Last.After(*w.LastSeen)) {
			w.LastSeen = v.Last
		}
		days[v.Hosp][v.Born.String()] = true
		if v.OK {
			w.Good++
			w.Any = true
		}
		if v.Seen.Before(cut) {
			w.Early++
		}
	}
	got, err := db.From[typedRow]().GroupBy("hosp").OrderBy("hosp").Into[typedTotal](ctx, `COUNT(*) AS visits, SUM(n) AS sum, SUM(small) AS sum_small, AVG(n) AS avg, SUM(price) AS price,
		MIN(born) AS first_born, MAX(tod) AS last_tod, MIN(seen) AS first_seen, MAX(last_at) AS last_seen, COUNT(DISTINCT born) AS days,
		SUM(CASE WHEN ok THEN 1 ELSE 0 END) AS good, MAX(CASE WHEN ok THEN 1 ELSE 0 END) = 1 AS any, SUM(CASE WHEN seen < ? THEN 1 ELSE 0 END) AS early, COUNT(DISTINCT code) AS codes`, cut)
	if err != nil {
		t.Errorf("totals: %v", err)
	}
	for _, g := range got {
		w := *want[g.Hosp]
		w.Days, w.Avg = int64(len(days[g.Hosp])), float64(w.Sum)/float64(w.Visits)
		if math.Abs(g.Avg-w.Avg) > 1 {
			t.Errorf("%s: average %v, want %v", g.Hosp, g.Avg, w.Avg)
		}
		g.Avg = w.Avg
		same := g.FirstSeen.Equal(w.FirstSeen) && (g.LastSeen == nil) == (w.LastSeen == nil) && (g.LastSeen == nil || g.LastSeen.Equal(*w.LastSeen))
		if !same {
			t.Errorf("%s: seen %v %v, want %v %v", g.Hosp, g.FirstSeen, g.LastSeen, w.FirstSeen, w.LastSeen)
		}
		g.FirstSeen, g.LastSeen, w.FirstSeen, w.LastSeen = time.Time{}, nil, time.Time{}, nil
		if g != w {
			t.Errorf("%s:\n got %+v\nwant %+v", g.Hosp, g, w)
		}
	}

	count := func(what string, n int, err error, want int) {
		t.Helper()
		if err != nil || n != want {
			t.Errorf("%s: %d of %d, %v", what, n, want, err)
		}
	}
	distinct := func(key func(typedRow) string) int {
		m := map[string]bool{}
		for _, v := range rows {
			m[key(v)] = true
		}
		return len(m)
	}
	q := db.From[typedRow]()
	born, err := q.Into[orm.Date](ctx, "DISTINCT born")
	count("DISTINCT born", len(born), err, distinct(func(v typedRow) string { return v.Born.String() }))
	seen, err := q.OrderBy("seen").Limit(100).Into[time.Time](ctx, "DISTINCT seen")
	count("DISTINCT seen", len(seen), err, distinct(func(v typedRow) string { return v.Seen.String() }))
	last, err := q.Into[*time.Time](ctx, "DISTINCT last_at")
	count("DISTINCT last_at", len(last), err, distinct(func(v typedRow) string { return fmt.Sprint(v.Last) }))
	tod, err := q.Into[orm.TimeOfDay](ctx, "DISTINCT tod")
	count("DISTINCT tod", len(tod), err, distinct(func(v typedRow) string { return v.Tod.String() }))
	code, err := q.Into[uuid.UUID](ctx, "DISTINCT code")
	count("DISTINCT code", len(code), err, len(rows))
	meta, err := q.OrderBy("id").Into[orm.JSON[typedMeta]](ctx, "meta")
	count("meta", len(meta), err, len(rows))
	for i, m := range meta {
		if m.V != rows[i].Meta.V {
			t.Errorf("meta %d: %+v", i, m)
		}
	}
	bin, err := q.OrderBy("id").Into[[]byte](ctx, "bin")
	count("bin", len(bin), err, len(rows))
	for i, b := range bin {
		if string(b) != string(rows[i].Bin) {
			t.Errorf("bin %d: %v", i, b)
		}
	}

	type byDay struct {
		Born orm.Date
		Tod  orm.TimeOfDay
		OK   bool `orm:"ok"`
		N    int
	}
	groups, err := q.GroupBy("born, tod, ok").Into[byDay](ctx, "COUNT(*) AS n")
	n := 0
	for _, g := range groups {
		for _, v := range rows {
			if v.Born == g.Born && v.Tod == g.Tod && v.OK == g.OK {
				n++
				g.N--
			}
		}
		if g.N != 0 {
			t.Errorf("a group that is wrong by %d: %+v", g.N, g)
		}
	}
	count("rows of the groups", n, err, len(rows))
	type bySeen struct {
		Seen time.Time
		Last *time.Time `orm:"last_at"`
		N    int
	}
	times, err := q.GroupBy("seen, last_at").Into[bySeen](ctx, "COUNT(*) AS n")
	n = 0
	for _, g := range times {
		for _, v := range rows {
			if v.Seen.Equal(g.Seen) && (v.Last == nil) == (g.Last == nil) && (v.Last == nil || v.Last.Equal(*g.Last)) {
				n++
				g.N--
			}
		}
		if g.N != 0 {
			t.Errorf("a group that is wrong by %d: %+v", g.N, g)
		}
	}
	count("rows of the times", n, err, len(rows))

	asTime := "COALESCE(last_at, ?) AS x"
	if d := db.Dialect(); d == orm.MySQL || d == orm.MariaDB {
		if _, err := q.Into[time.Time](ctx, "COALESCE(last_at, ?) AS x", cut); err == nil || !strings.Contains(err.Error(), "AS DATETIME(6)") {
			t.Errorf("a time that comes as text: %v", err)
		}
		asTime = "CAST(COALESCE(last_at, ?) AS DATETIME(6)) AS x"
	}
	filled, err := q.OrderBy("id").Into[time.Time](ctx, orm.Unsafe(asTime), cut)
	count("COALESCE", len(filled), err, len(rows))
	for i, v := range filled {
		if w := rows[i].Last; w == nil && !v.Equal(cut) || w != nil && !v.Equal(*w) {
			t.Errorf("row %d gives %v, want %v or else %v", i, v, w, cut)
		}
	}
	day := orm.NewDate(2000, time.January, 1)
	either, err := q.OrderBy("id").Into[orm.Date](ctx, "CASE WHEN ok THEN ? ELSE born END AS x", day)
	count("CASE", len(either), err, len(rows))
	for i, v := range either {
		if w := rows[i].Born; rows[i].OK && v != day || !rows[i].OK && v != w {
			t.Errorf("row %d gives %v, want %v or %v", i, v, w, day)
		}
	}

	none := q.Eq("id", -1)
	if at, err := none.IntoOne[*time.Time](ctx, "MAX(seen)"); at != nil || err != nil {
		t.Errorf("the last time of no rows: %v %v", at, err)
	}
	if day, err := none.IntoOne[*orm.Date](ctx, "MAX(born)"); day != nil || err != nil {
		t.Errorf("the last day of no rows: %v %v", day, err)
	}
	if n, err := none.IntoOne[*int64](ctx, "SUM(n)"); n != nil || err != nil {
		t.Errorf("the sum of no rows: %v %v", n, err)
	}
	if at, err := q.IntoOne[*time.Time](ctx, "MAX(seen)"); at == nil || err != nil || at.Before(base) {
		t.Errorf("the last time: %v %v", at, err)
	}
	if day, err := q.IntoOne[*orm.Date](ctx, "MIN(born)"); day == nil || err != nil || day.Year != 1990 {
		t.Errorf("the first day: %v %v", day, err)
	}
	if n, err := none.IntoOne[int64](ctx, "SUM(n)"); err == nil || !strings.Contains(err.Error(), "COALESCE") {
		t.Errorf("the sum of no rows as an int64: %d %v", n, err)
	}
	if n, err := q.IntoOne[int64](ctx, "SUM(price) * 0 + 0.5"); err == nil {
		t.Errorf("a half as an int64: %d", n)
	}
}
