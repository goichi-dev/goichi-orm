package orm

import (
	"strings"
	"testing"
)

const fuzzMark = "zq\x01'zq"

func FuzzFragments(f *testing.F) {
	for _, s := range []string{
		"SELECT ?, COUNT(*) FROM v WHERE ? GROUP BY ? ORDER BY ?", "SELECT DISTINCT ? FROM v", "SELECT a, ? FROM v GROUP BY ROLLUP (?)",
		"SELECT * FROM v WHERE (?) AND NOT ? ORDER BY a, ?", "SELECT ?, n FROM (SELECT ?, 1 n FROM v GROUP BY ?) x", "SELECT 1 FROM v JOIN w ON ? HAVING ?",
		"SELECT /* ? */ ?, '?' FROM v WHERE a IN (?) AND ?", "UPDATE v SET a = ? WHERE ?", "SELECT ? -- ?\nFROM v GROUP BY ?",
	} {
		for d := range uint8(3) {
			f.Add(s, d, []byte{4, 2, 4, 3})
			f.Add(s, d, []byte{2, 2, 3, 0})
			f.Add(s, d, []byte{4, 4, 4, 1})
			f.Add(s, d, []byte{4, 2, 4, 6})
		}
	}
	f.Fuzz(func(t *testing.T, q string, dialect uint8, kinds []byte) {
		if len(kinds) > 8 || strings.Contains(q, "zq") || !strings.Contains(q, "?") {
			return
		}
		d := []Dialect{Postgres, MySQL, MariaDB}[dialect%3]
		var filter Filter
		filter.Eq("a", fuzzMark)
		filter.In("b", []string{fuzzMark, fuzzMark})
		filter.Contains("c", fuzzMark)
		filter.Where("d = ? OR e = ?", fuzzMark, fuzzMark)
		by := GroupBy("g,h", "g", "h", "i")
		sorted := New(&captured{}, d).From[listRow]().OrderExpr("id = ? DESC", fuzzMark).OrderExpr("name IN (?)", []string{fuzzMark, fuzzMark}).order
		args := make([]any, len(kinds))
		want := 0
		for i, k := range kinds {
			switch k % 7 {
			case 0:
				args[i], want = fuzzMark, want+1
			case 1:
				args[i], want = []string{fuzzMark, fuzzMark}, want+2
			case 2:
				args[i], want = filter, want+6
			case 3:
				args[i] = Sort("-g", "g")
			case 4:
				args[i] = by
			case 5:
				args[i] = by.Sort("n,-h", "n")
			case 6:
				args[i], want = sorted, want+3
			}
		}
		out, values, err := bind(d, q, args)
		if err != nil {
			return
		}
		p, err := parse(d, q, false)
		if err != nil {
			t.Fatalf("bind accepted what parse refuses: %v", err)
		}
		if p.style != styleQuestion || len(p.quests) != 0 {
			return
		}
		if len(values) != want {
			t.Fatalf("%d values, want %d", len(values), want)
		}
		if strings.Contains(out, "zq") {
			t.Fatal("a value is in the SQL")
		}
		for _, v := range values {
			if s, ok := v.(string); !ok || !strings.Contains(s, "zq") {
				t.Fatalf("a %T among the values", v)
			}
		}
		again, err := parse(d, out, false)
		if err != nil {
			t.Fatalf("output does not parse again: %v", err)
		}
		if d.kind == kindMySQL && len(again.params) != want || d.kind != kindMySQL && again.maxNum != want {
			t.Fatalf("output has other placeholders than the %d values", want)
		}
	})
}
