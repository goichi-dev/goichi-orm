package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type filterRow struct {
	ID   int64
	Name string
}

func (filterRow) TableName() string { return "t" }

type refuseQuerier struct{ calls int }

func (r *refuseQuerier) QueryContext(context.Context, string, ...any) (*sql.Rows, error) {
	r.calls++
	return nil, errors.New("reached the database")
}

func (r *refuseQuerier) ExecContext(context.Context, string, ...any) (sql.Result, error) {
	r.calls++
	return nil, errors.New("reached the database")
}

func TestFilterSQL(t *testing.T) {
	var none, f Filter
	f.Add("hosp = ?", "10001")
	f.Add("name LIKE ? OR cid = ?", "a%", "1")
	f.Add("id IN (?)", []int{7, 8})
	f.Add("deleted_at IS NULL")
	const want = "((hosp = %s) AND (name LIKE %s OR cid = %s) AND (id IN (%s, %s)) AND (deleted_at IS NULL))"
	tests := []struct {
		d     Dialect
		query string
		args  []any
		want  string
		vals  []any
	}{
		{Postgres, "SELECT * FROM t WHERE ? LIMIT ?", []any{f, 5}, "SELECT * FROM t WHERE " + fmt.Sprintf(want, "$1", "$2", "$3", "$4", "$5") + " LIMIT $6", []any{"10001", "a%", "1", 7, 8, 5}},
		{MySQL, "SELECT * FROM t WHERE ? LIMIT ?", []any{&f, 5}, "SELECT * FROM t WHERE " + fmt.Sprintf(want, "?", "?", "?", "?", "?") + " LIMIT ?", []any{"10001", "a%", "1", 7, 8, 5}},
		{Postgres, "SELECT * FROM t WHERE a = ? AND ?", []any{1, none}, "SELECT * FROM t WHERE a = $1 AND (1 = 1)", []any{1}},
		{Postgres, "SELECT * FROM t WHERE ?", []any{(*Filter)(nil)}, "SELECT * FROM t WHERE (1 = 1)", []any{}},
		{Postgres, "SELECT * FROM t WHERE @f AND b = @b ORDER BY @s", []any{map[string]any{"f": f, "b": 2, "s": Sort("-id", "name", "id")}}, "SELECT * FROM t WHERE " + fmt.Sprintf(want, "$1", "$2", "$3", "$4", "$5") + ` AND b = $6 ORDER BY "id" DESC`, []any{"10001", "a%", "1", 7, 8, 2}},
		{MariaDB, "SELECT * FROM t order\n by ?", []any{Sort("name,-p.id", "name", "p.id")}, "SELECT * FROM t order\n by `name`, `p`.`id` DESC", []any{}},
		{Postgres, "SELECT * FROM t ORDER BY urgent DESC, ?", []any{Sort("", "name", "id")}, `SELECT * FROM t ORDER BY urgent DESC, "name"`, []any{}},
	}
	for _, tt := range tests {
		got, vals, err := bind(tt.d, tt.query, tt.args)
		if err != nil || got != tt.want || !reflect.DeepEqual(vals, tt.vals) {
			t.Errorf("%s\n got %s %v %v\nwant %s %v", tt.query, got, vals, err, tt.want, tt.vals)
		}
	}
}

func TestFilterMisuse(t *testing.T) {
	with := func(text constSQL, args ...any) Filter {
		var f Filter
		f.Add(text, args...)
		return f
	}
	ok := with("a = ?", 1)
	var self Filter
	self.Add("?", &self)
	tests := []struct {
		query string
		args  []any
		want  string
	}{
		{"SELECT 1 WHERE ?", []any{with("a = ?")}, "0 values given for 1"},
		{"SELECT 1 WHERE ?", []any{with("a = 1", 2)}, "1 values given for 0"},
		{"SELECT 1 WHERE ?", []any{with(" ")}, "empty condition"},
		{"SELECT 1 WHERE ?", []any{with("a = $1", 1)}, "use ?"},
		{"SELECT 1 WHERE ?", []any{with("a = 1 -- x")}, "comment"},
		{"SELECT 1 WHERE ?", []any{with("a = 1 /* x")}, "comment"},
		{"SELECT 1 WHERE ?", []any{with("a IN (?)", []int{})}, "empty list"},
		{"SELECT 1 WHERE ?", []any{self}, "inside a Filter"},
		{"SELECT 1 WHERE $1", []any{ok}, "not for $1"},
		{"SELECT 1 WHERE ?", []any{Array(ok)}, "not for $1"},
		{"SELECT 1 WHERE a IN (?)", []any{[]any{ok}}, "not for $1"},
		{"SELECT 1 WHERE a = ?", []any{ok}, "goes after WHERE"},
		{"SELECT 1 WHERE a IN (?)", []any{ok}, "goes after WHERE"},
		{"SELECT 1 ORDER BY ?", []any{ok}, "goes after WHERE"},
		{"SELECT 1 WHERE ?", []any{Sort("a", "a")}, "goes after ORDER BY"},
		{"SELECT 1 ORDER BY ?", []any{"name"}, "use orm.Sort"},
		{"SELECT 1 GROUP BY ?", []any{"name"}, "does not group"},
		{"SELECT 1 ORDER BY ?", []any{Order{}}, "comes from orm.Sort"},
		{"SELECT 1 ORDER BY ?", []any{Sort("a")}, "needs the columns"},
	}
	for _, tt := range tests {
		if _, _, err := bind(Postgres, tt.query, tt.args); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s %v: %v, want %q", tt.query, tt.args, err, tt.want)
		}
	}
	if _, _, err := bind(MySQL, "SELECT 1 WHERE ?", []any{with("a = 1 # x")}); err == nil {
		t.Error("# comment accepted on MySQL")
	}
}

func TestSortInput(t *testing.T) {
	for _, in := range []string{"cid", "name,cid", "name,name", "name,-name", "-", ",", "name,", "--name", "NAME", "name DESC", "name; DROP TABLE t", `name" DESC, "cid`, "1", "name\x00", "(SELECT 1)"} {
		q, _, err := bind(Postgres, "SELECT 1 ORDER BY ?", []any{Sort(in, "name", "id")})
		if !errors.Is(err, ErrSort) {
			t.Errorf("%q: %q %v", in, q, err)
		}
		if err != nil && strings.Contains(err.Error(), "DROP") {
			t.Errorf("input echoed: %v", err)
		}
	}
	for in, want := range map[string]string{"": `"name"`, " ": `"name"`, "name": `"name"`, "-id": `"id" DESC`, " -id , name ": `"id" DESC, "name"`} {
		q, _, err := bind(Postgres, "SELECT 1 ORDER BY ?", []any{Sort(in, "name", "id")})
		if err != nil || q != "SELECT 1 ORDER BY "+want {
			t.Errorf("%q: %q %v", in, q, err)
		}
	}
}

func TestEmptyFilterNeverChangesRows(t *testing.T) {
	ctx := context.Background()
	q := &refuseQuerier{}
	db := New(q, Postgres)
	for name, run := range map[string]func(f any) error{
		"DeleteWhere": func(f any) error { _, err := DeleteWhere[filterRow](ctx, db, "?", f); return err },
		"UpdateWhere": func(f any) error {
			_, err := UpdateWhere[filterRow](ctx, db, map[string]any{"name": "x"}, "?", f)
			return err
		},
		"Exec":       func(f any) error { _, err := db.Exec(ctx, "DELETE FROM t WHERE ?", f); return err },
		"Exec named": func(f any) error { _, err := db.Exec(ctx, "DELETE FROM t WHERE @f", sql.Named("f", f)); return err },
		"Exec map": func(f any) error {
			_, err := db.Exec(ctx, "DELETE FROM t WHERE @f", map[string]any{"f": f})
			return err
		},
		"Select": func(f any) error {
			_, err := Select[filterRow](ctx, db, "WITH d AS (delete FROM t WHERE ? RETURNING *) SELECT * FROM d", f)
			return err
		},
		"Get": func(f any) error {
			_, err := Get[filterRow](ctx, db, "UPDATE t SET name = '' WHERE ? RETURNING *", f)
			return err
		},
	} {
		for _, f := range []any{Filter{}, &Filter{}, (*Filter)(nil)} {
			if err := run(f); !errors.Is(err, ErrNoCondition) {
				t.Errorf("%s %T: %v", name, f, err)
			}
		}
		if q.calls != 0 {
			t.Fatalf("%s reached the database", name)
		}
		var f Filter
		f.Add("id = ?", 1)
		if err := run(f); err == nil || !strings.Contains(err.Error(), "reached") {
			t.Errorf("%s with a condition: %v", name, err)
		}
		q.calls = 0
	}
	if _, err := Select[filterRow](ctx, db, "SELECT updated_at, deleted FROM t WHERE ?", Filter{}); err == nil || !strings.Contains(err.Error(), "reached") {
		t.Errorf("reading with an empty filter: %v", err)
	}
}

func TestFilterKeepsItsArguments(t *testing.T) {
	args := []any{1, 2}
	var f Filter
	f.Add("a = ? AND b = ?", args...)
	args[0] = 9
	_, vals, err := bind(MySQL, "SELECT 1 WHERE ?", []any{f})
	if err != nil || !slices.Equal(vals, []any{1, 2}) {
		t.Fatal(vals, err)
	}
}

func TestRequestTextDoesNotCompile(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module x\n\ngo 1.25.0\n\nrequire github.com/goichi-dev/goichi-orm v0.0.0\n\nreplace github.com/goichi-dev/goichi-orm => "+filepath.ToSlash(root)+"\n")
	for body, compiles := range map[string]bool{
		`f.Add("name = ?", input)`:                 true,
		`const c = "name = ?"; f.Add(c, input)`:    true,
		`_ = orm.Sort(input, "name")`:              true,
		`f.Add("name = '" + input + "'")`:          false,
		`f.Add(fmt.Sprintf("name = '%s'", input))`: false,
		`f.Add(input)`:                             false,
		`_ = orm.Sort("", input)`:                  false,
	} {
		write("main.go", "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\n\torm \"github.com/goichi-dev/goichi-orm\"\n)\n\nfunc main() {\n\tinput := fmt.Sprint(os.Args)\n\tvar f orm.Filter\n\t"+body+"\n\t_ = f\n}\n")
		cmd := exec.Command("go", "vet", ".")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOWORK=off")
		out, err := cmd.CombinedOutput()
		if (err == nil) != compiles || (err != nil && !strings.Contains(string(out), "constSQL")) {
			t.Errorf("%s: compiles %v, want %v\n%s", body, err == nil, compiles, out)
		}
	}
}
