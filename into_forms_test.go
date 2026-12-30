package orm

import (
	"context"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"time"
)

// formRow has the columns that TestIntoForms puts in the group, each once more
// outside it (Hosp2), and lacks those of the table that end in 3.
type formRow struct {
	ID     int64
	Hosp   string
	Hosp2  string
	Num    int64
	Num2   int64
	Day    time.Time
	Day2   time.Time
	Meta   string
	Meta2  string
	Ward   string
	Name   string
	Amount int64
}

func (formRow) TableName() string { return "orm_forms" }

func intoForms(t *testing.T, file string) []string {
	t.Helper()
	text, err := os.ReadFile("testdata/into_" + file + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(strings.ReplaceAll(string(text), "\r", "")), "\n")
}

func formWith(form, end string) string {
	return strings.NewReplacer("{c}", "hosp"+end, "{n}", "num"+end, "{d}", "day"+end, "{j}", "meta"+end).Replace(form)
}

// TestIntoForms reads what SQL can have next to a total, on each database: taken
// with the columns of the group, refused with others and with columns the struct
// does not have. itest asks the databases whether that is right.
func TestIntoForms(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		file string
		d    Dialect
	}{{"sqlite", SQLite}, {"sqlite", D1}, {"mysql", MySQL}, {"mysql", MariaDB}, {"postgres", Postgres}} {
		forms := intoForms(t, tt.file)
		q := New(&captured{}, tt.d).From[formRow]().GroupBy("hosp, num, day, meta")
		check := func(q Table[formRow], columns string, fine bool) {
			t.Helper()
			_, err := q.Select[map[string]any](ctx, Unsafe(columns))
			if err == nil || fine != (err.Error() == "captured") || !fine && !strings.Contains(err.Error(), " many values in a ") {
				t.Errorf("%s, %s: %v", tt.d, columns, err)
			}
		}
		having := func(form string) Table[formRow] { return q.Having(Unsafe("(" + form + ") IS NOT NULL")) }
		ends := []string{"", "2", "3"}
		if tt.d == Postgres {
			ends = ends[:1]
		}
		var plain []string
		for _, form := range forms {
			for _, end := range ends {
				if text := formWith(form, end); end == "" || text != form {
					check(q, text, end == "")
					if !strings.Contains(form, " OVER (") && !strings.Contains(form, "a_name") && !strings.Contains(form, "a name") {
						check(having(text), "COUNT(*)", end == "")
					}
				}
			}
			if strings.Contains(form, "{") {
				plain = append(plain, form)
			}
		}
		for range 300 {
			var list []string
			fine := true
			for range 1 + rand.IntN(5) {
				end := ends[max(0, rand.IntN(len(ends)+4)-4)]
				list = append(list, formWith(plain[rand.IntN(len(plain))], end))
				fine = fine && end == ""
			}
			check(q, strings.Join(list, ", "), fine)
		}
	}
}
