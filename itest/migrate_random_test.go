package itest

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	orm "github.com/goichi-dev/goichi-orm"
)

// TestMigrateRandom writes files of made-up statements and runs them a few at a
// time, some failing first. Every text arrives once, in order.
func TestMigrateRandom(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		migrateAtRandom(t, orm.New(sqlDB, d), isMySQL(d), isPostgres(d))
	})
}

func TestMigrateRandomSQLite(t *testing.T) {
	db, _ := emptySQLite(t, keysOn)
	migrateAtRandom(t, db, false, false)
}

func migrateAtRandom(t *testing.T, db *orm.DB, mysql, postgres bool) {
	t.Helper()
	ctx := context.Background()
	pieces := []string{"a", ";", "--", "/*", "*/", "''", "?", "$1", "$$", "`", `"`, "\n", "#", " ", "ไก่", "DELIMITER //", "BEGIN;", "@x", ":y"}
	if mysql {
		pieces = append(pieces, `\\`, `\'`)
	}
	gaps := []string{"", "\n", " -- it's; a note\n", "/* a ; ' \" ` note */", "\r\n", " -- ไทย ;\n", ";", "\n\n"}
	if mysql {
		gaps = append(gaps, "# it's; one\n")
	}
	pick := func(from []string) string { return from[rand.IntN(len(from))] }
	table := orm.MigrationsTable("orm_mig_any_v")
	for range max(1, roundsOr(200)/20) {
		dropAll(t, db, "orm_mig_any", "orm_mig_any_v")
		files := fstest.MapFS{"1_table.sql": {Data: []byte("CREATE TABLE orm_mig_any (id INTEGER PRIMARY KEY, body VARCHAR(400) NOT NULL)")}}
		var want []string
		id, version := 0, 1
		for range 1 + rand.IntN(5) {
			added := 0
			broken := ""
			for range 1 + rand.IntN(3) {
				version++
				added++
				var b strings.Builder
				b.WriteString(pick(gaps[:4]))
				for range 1 + rand.IntN(4) {
					var body strings.Builder
					for range rand.IntN(6) {
						body.WriteString(pick(pieces))
					}
					id++
					text := "'" + body.String() + "'"
					if postgres && rand.IntN(3) == 0 && !strings.Contains(body.String(), "$") {
						text = "$t$" + body.String() + "$t$"
						want = append(want, body.String())
					} else {
						want = append(want, strings.NewReplacer("''", "'", `\\`, `\`, `\'`, "'").Replace(body.String()))
					}
					fmt.Fprintf(&b, "INSERT INTO orm_mig_any (id, body)%sVALUES (%d, %s)%s;%s", pick([]string{" ", "\n", "/* ; */", " -- ;\n"}), id, text, pick(gaps[:3]), pick(gaps))
				}
				name := fmt.Sprintf("%d_some.sql", version)
				files[name] = &fstest.MapFile{Data: []byte(b.String())}
				broken = name
			}
			if !mysql && rand.IntN(2) == 0 {
				good := files[broken]
				files[broken] = &fstest.MapFile{Data: []byte(string(good.Data) + "\n;INSERT INTO orm_mig_nope VALUES (1)")}
				if _, err := orm.Migrate(ctx, db, files, table); err == nil {
					t.Fatalf("%s did not fail:\n%s", broken, files[broken].Data)
				}
				files[broken] = good
				added = 1
			}
			done, err := orm.Migrate(ctx, db, files, table)
			if err != nil {
				t.Fatalf("%v\n%s", err, shownFiles(files))
			}
			if n := len(done); n != added && n != added+1 {
				t.Fatalf("%d files ran, %d were new", n, added)
			}
			got, err := orm.Select[string](ctx, db, "SELECT body FROM orm_mig_any ORDER BY id")
			if err != nil || !slices.Equal(got, want) {
				t.Fatalf("got %q %v\nwant %q\n%s", got, err, want, shownFiles(files))
			}
			if done, err = orm.Migrate(ctx, db, files, table); err != nil || len(done) > 0 {
				t.Fatalf("a second run: %+v %v", done, err)
			}
		}
	}
}

func shownFiles(files fstest.MapFS) string {
	var b strings.Builder
	for name, f := range files {
		fmt.Fprintf(&b, "== %s\n%s\n", name, f.Data)
	}
	return b.String()
}
