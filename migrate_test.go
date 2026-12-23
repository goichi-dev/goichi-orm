package orm

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestReadMigrations(t *testing.T) {
	fsys := fstest.MapFS{
		"0002_add_email.up.sql":   {Data: []byte("ALTER TABLE users ADD email TEXT;")},
		"0002_add_email.down.sql": {Data: []byte("ALTER TABLE users DROP email;")},
		"1_create_users.sql":      {Data: []byte("\uFEFFCREATE TABLE users (id INT);\r\n")},
		"10_index.sql":            {Data: []byte("-- comment\n-- orm:no-transaction\nCREATE INDEX CONCURRENTLY i ON users (id);")},
		"README.md":               {Data: []byte("notes")},
		"old/0001_x.sql":          {Data: []byte("SELECT 1")},
	}
	ms, err := ReadMigrations(fsys)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range ms {
		got = append(got, m.File)
	}
	if want := []string{"1_create_users.sql", "0002_add_email.up.sql", "10_index.sql"}; !slices.Equal(got, want) {
		t.Fatalf("order %v, want %v", got, want)
	}
	if ms[0].Version != 1 || ms[0].Name != "create_users" || strings.HasPrefix(ms[0].SQL, "\uFEFF") {
		t.Fatalf("first %+v", ms[0])
	}
	if ms[1].Name != "add_email" || ms[1].NoTransaction || !ms[2].NoTransaction {
		t.Fatalf("names/directives %+v %+v", ms[1], ms[2])
	}

	crlf, err := ReadMigrations(fstest.MapFS{"1_create_users.sql": {Data: []byte("CREATE TABLE users (id INT);\n")}})
	if err != nil || crlf[0].checksum != ms[0].checksum {
		t.Fatalf("CRLF and BOM must not change the checksum: %v", err)
	}
	other, _ := ReadMigrations(fstest.MapFS{"1_create_users.sql": {Data: []byte("CREATE TABLE users (id BIGINT);\n")}})
	if other[0].checksum == ms[0].checksum {
		t.Fatal("different SQL, same checksum")
	}
}

func TestReadMigrationsRefuses(t *testing.T) {
	cases := map[string]struct {
		fs   fstest.MapFS
		want string
	}{
		"no version":    {fstest.MapFS{"create.sql": {}}, "no version number"},
		"no underscore": {fstest.MapFS{"1create.sql": {}}, "no underscore"},
		"no name":       {fstest.MapFS{"1_.sql": {}}, "no name"},
		"zero":          {fstest.MapFS{"0_x.sql": {}}, "1 or more"},
		"too long":      {fstest.MapFS{"1234567890123456789_x.sql": {}}, "longer than 18"},
		"duplicate":     {fstest.MapFS{"1_a.sql": {Data: []byte("x")}, "001_b.sql": {Data: []byte("x")}}, "same version 1"},
		"directive":     {fstest.MapFS{"1_a.sql": {Data: []byte("-- orm:no-transation\nSELECT 1")}}, "unknown directive"},
		"empty":         {fstest.MapFS{"README.md": {}}, "no migration files"},
		"only folder":   {fstest.MapFS{"migrations/1_a.sql": {}}, `fs.Sub(fsys, "migrations")`},
		"not utf8":      {fstest.MapFS{"1_a.sql": {Data: []byte{0xff}}}, "not UTF-8"},
	}
	for name, c := range cases {
		if _, err := ReadMigrations(c.fs); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}

func TestDirectiveOnlyBeforeSQL(t *testing.T) {
	ms, err := ReadMigrations(fstest.MapFS{"1_a.sql": {Data: []byte("SELECT 1;\n-- orm:no-transaction\n")}})
	if err != nil || ms[0].NoTransaction {
		t.Fatalf("a directive after SQL must not count: %+v %v", ms, err)
	}
}

func TestSplitSQL(t *testing.T) {
	cases := []struct {
		d    Dialect
		in   string
		want []string
	}{
		{Postgres, "CREATE TABLE a (x TEXT DEFAULT ';');\n-- c;\nINSERT INTO a VALUES ($$;$$); ", []string{"CREATE TABLE a (x TEXT DEFAULT ';')", "-- c;\nINSERT INTO a VALUES ($$;$$)"}},
		{Postgres, "CREATE FUNCTION f() RETURNS int AS $body$ BEGIN RETURN 1; END $body$ LANGUAGE plpgsql;", []string{"CREATE FUNCTION f() RETURNS int AS $body$ BEGIN RETURN 1; END $body$ LANGUAGE plpgsql"}},
		{Postgres, "SELECT E'a\\';b'; SELECT 'a\\'; /* x; /* y; */ ; */ SELECT \"a;b\"", []string{"SELECT E'a\\';b'", "SELECT 'a\\'", "/* x; /* y; */ ; */ SELECT \"a;b\""}},
		{Postgres, "-- only a comment;\n /* and another */", nil},
		{MySQL, "SELECT 'a\\';b'; # x;\nSELECT `a;b`;-- y;\nSELECT 1--1;", []string{"SELECT 'a\\';b'", "# x;\nSELECT `a;b`", "-- y;\nSELECT 1--1"}},
		{MySQL, "/*!40101 SET NAMES utf8mb4 */;\nSELECT 1", []string{"/*!40101 SET NAMES utf8mb4 */", "SELECT 1"}},
		{MySQL, "CREATE TABLE t (n INT);\nDELIMITER //\nCREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW BEGIN SET NEW.n = 1; END//\ndelimiter ;\nINSERT INTO t VALUES (1);",
			[]string{"CREATE TABLE t (n INT)", "CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW BEGIN SET NEW.n = 1; END", "INSERT INTO t VALUES (1)"}},
		{MariaDB, "SELECT 'DELIMITER //'; SELECT 1", []string{"SELECT 'DELIMITER //'", "SELECT 1"}},
	}
	for _, c := range cases {
		got, err := splitSQL(c.d, c.in)
		if err != nil || !slices.Equal(got, c.want) {
			t.Errorf("%s %q:\n got %q %v\nwant %q", c.d, c.in, got, err, c.want)
		}
	}
	for _, bad := range []struct {
		d  Dialect
		in string
	}{
		{Postgres, "SELECT 'x"}, {Postgres, "SELECT $a$ x"}, {Postgres, "/* x"}, {MySQL, "SELECT `x"},
		{MySQL, "DELIMITER \nSELECT 1"}, {MySQL, "DELIMITER a b\nSELECT 1"},
	} {
		if _, err := splitSQL(bad.d, bad.in); err == nil {
			t.Errorf("%s %q: no error", bad.d, bad.in)
		}
	}
}

func TestPendingMigrations(t *testing.T) {
	files, err := ReadMigrations(fstest.MapFS{
		"1_a.sql": {Data: []byte("CREATE TABLE a (x INT);")},
		"2_b.sql": {Data: []byte("CREATE TABLE b (x INT);")},
		"3_c.sql": {Data: []byte("CREATE TABLE c (x INT);")},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg := migrateConfig{table: defaultMigrationsTable}
	row := func(m Migration) appliedRow {
		return appliedRow{Version: m.Version, Name: m.Name, Checksum: m.checksum}
	}

	p, err := pendingMigrations(Postgres, files, []appliedRow{row(files[0])}, cfg)
	if err != nil || len(p) != 2 || p[0].Version != 2 || len(p[0].stmts) != 1 {
		t.Fatalf("pending %+v %v", p, err)
	}

	gap := []appliedRow{row(files[0]), row(files[2])}
	if _, err := pendingMigrations(Postgres, files, gap, cfg); err == nil || !strings.Contains(err.Error(), "older than applied migration 3") {
		t.Fatalf("out of order: %v", err)
	}
	cfg.outOfOrder = true
	if p, err := pendingMigrations(Postgres, files, gap, cfg); err != nil || len(p) != 1 || p[0].Version != 2 {
		t.Fatalf("out of order allowed: %+v %v", p, err)
	}
	cfg.outOfOrder = false

	changed := row(files[0])
	changed.Checksum = "x"
	dirty := row(files[1])
	dirty.Dirty = true
	gone := appliedRow{Version: 9, Name: "gone"}
	_, err = pendingMigrations(Postgres, files, []appliedRow{changed, dirty, gone}, cfg)
	for _, want := range []string{"1_a.sql was changed", "2 (b) did not finish", "9 (gone) was applied but its file is gone"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q in %v", want, err)
		}
	}

	txFiles, _ := ReadMigrations(fstest.MapFS{
		"1_a.sql": {Data: []byte("BEGIN;\nCREATE TABLE a (x INT);\nCOMMIT;")},
		"2_b.sql": {Data: []byte("-- orm:no-transaction\nBEGIN;\nCREATE TABLE b (x INT);\nCOMMIT;")},
		"3_c.sql": {Data: []byte("-- nothing here;")},
	})
	_, err = pendingMigrations(Postgres, txFiles, nil, cfg)
	if err == nil || !strings.Contains(err.Error(), "1_a.sql runs BEGIN") || strings.Contains(err.Error(), "2_b.sql") || !strings.Contains(err.Error(), "3_c.sql has no SQL") {
		t.Fatalf("transaction control: %v", err)
	}
	if _, err := pendingMigrations(MySQL, txFiles[:2], nil, cfg); err != nil {
		t.Fatalf("MySQL files are not wrapped: %v", err)
	}
}

func TestPostgresAtomicBody(t *testing.T) {
	f := Migration{Version: 1, File: "1_f.sql", SQL: "CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC SELECT 1; END;"}
	if _, err := pendingMigrations(Postgres, []Migration{f}, nil, migrateConfig{}); err != nil {
		t.Fatal(err)
	}
}

func TestMigrationsTableOption(t *testing.T) {
	for _, ok := range []string{"goichi_orm_migrations", "ops.app_migrations", "m2"} {
		if _, err := migrateOptions([]MigrateOption{MigrationsTable(ok)}); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "Migrations", "a.b.c", "2m", "a;drop", `a"b`, "a.", strings.Repeat("a", 64)} {
		if _, err := migrateOptions([]MigrateOption{MigrationsTable(bad)}); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestFirstWord(t *testing.T) {
	for in, want := range map[string]string{
		"begin":                      "BEGIN",
		"-- x\n/* y */ Commit;":      "COMMIT",
		"  start transaction":        "START",
		"CREATE TABLE begin (x int)": "CREATE",
		"":                           "",
	} {
		if got := firstWord(Postgres, in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func FuzzSplitSQL(f *testing.F) {
	for _, s := range []string{
		"SELECT 1; SELECT 2", "SELECT ';'; SELECT \";\"", "SELECT $$;$$; SELECT $a$ $$; $a$", "SELECT E'\\';'; SELECT 1",
		"SELECT 1 -- ;\n; SELECT 2", "/* ; /* ; */ ; */ SELECT 1;", "SELECT `;`; SELECT 1 # ;\n", "/*!40101 SET x=1 */;",
		"DELIMITER //\nCREATE TRIGGER t BEFORE INSERT ON a FOR EACH ROW BEGIN SET NEW.n = 1; END//\nDELIMITER ;\nSELECT 1;",
		"SELECT 'ทดสอบ;'; SELECT 1--1;",
	} {
		f.Add(s, true)
		f.Add(s, false)
	}
	f.Fuzz(func(t *testing.T, s string, pg bool) {
		d := MySQL
		if pg {
			d = Postgres
		}
		stmts, err := splitSQL(d, s)
		if err != nil {
			return
		}
		at := 0
		for i, st := range stmts {
			if st == "" || st != strings.Trim(st, asciiSpace) {
				t.Fatalf("statement %d of %d is empty or untrimmed", i+1, len(stmts))
			}
			j := strings.Index(s[at:], st)
			if j < 0 {
				t.Fatalf("statement %d of %d is not in the input in order", i+1, len(stmts))
			}
			at += j + len(st)
		}
		if strings.Contains(strings.ToUpper(s), "DELIMITER") {
			return
		}
		for i, st := range stmts {
			again, err := splitSQL(d, st)
			if !pg && err == nil && len(again) == 0 && strings.HasSuffix(st, "--") {
				continue
			}
			if err != nil || len(again) != 1 || again[0] != st {
				t.Fatalf("statement %d of %d splits again into %d (%v)", i+1, len(stmts), len(again), err)
			}
		}
	})
}
