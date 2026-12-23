package itest

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"unsafe"

	orm "github.com/goichi-dev/goichi-orm"
	"modernc.org/libc"
	sqlite3 "modernc.org/sqlite/lib"
)

var liteTokens = []string{
	"SELECT", "?", "?", "1", "a", "b", "t", "FROM", "WHERE", "=", ",", "(", ")", "'", "''", "'x'", "\"", "\"a\"", "`", "`a`", "[", "]", "[a]", "\\", "--", "\n", "\r", "/*", "*/",
	"#", ":a", "$a", "$1", "@a", "?1", "??", ":", "@", "$", "::", "'?'", "\"?\"", "[?]", "/*?*/", "--?\n", "LIKE", "ESCAPE", "'\\'", "AS", ";", "INSERT INTO t VALUES", "DELETE FROM t",
	"UPDATE t SET", "REPLACE INTO t VALUES", "WITH", "a AS (SELECT 1)", "RETURNING", "PRAGMA user_version", "EXPLAIN", "CREATE TABLE u (x)", "UNION", "SELECT 1", "x'00'", "e'", "\\'", "ก", "/*!", "/*M!",
	"ORDER BY", "LIMIT", "IN (?)", "||", "->", "->>", "VALUES (1)", "$$", "\f", "\v", "\x00", "BEGIN", "ATTACH 'x' AS", "$a::b(c)", "SELECT ?", "SELECT a FROM t WHERE a = ?", " ", "\t",
}

// engine asks SQLite itself what a statement is.
type engine struct {
	tls *libc.TLS
	db  uintptr
}

func word(at uintptr) uintptr { return **(**uintptr)(unsafe.Pointer(&at)) }

func newEngine(t testing.TB) *engine {
	e := &engine{tls: libc.NewTLS()}
	name, err := libc.CString(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer libc.Xfree(e.tls, name)
	out := libc.Xcalloc(e.tls, 1, 16)
	defer libc.Xfree(e.tls, out)
	if rc := sqlite3.Xsqlite3_open(e.tls, name, out); rc != 0 {
		t.Fatal(rc)
	}
	e.db = word(out)
	t.Cleanup(func() { sqlite3.Xsqlite3_close(e.tls, e.db); e.tls.Close() })
	if ok, _, _ := e.read("CREATE TABLE t (a, b)"); !ok {
		t.Fatal("cannot compile")
	}
	q, _ := libc.CString("CREATE TABLE t (a, b)")
	defer libc.Xfree(e.tls, q)
	if rc := sqlite3.Xsqlite3_exec(e.tls, e.db, q, 0, 0, 0); rc != 0 {
		t.Fatal(rc)
	}
	return e
}

func (e *engine) read(q string) (ok bool, params int, readOnly bool) {
	text, err := libc.CString(q)
	if err != nil {
		return false, 0, false
	}
	defer libc.Xfree(e.tls, text)
	out := libc.Xcalloc(e.tls, 2, 8)
	defer libc.Xfree(e.tls, out)
	readOnly = true
	for at := text; **(**byte)(unsafe.Pointer(&at)) != 0; at = word(out + 8) {
		if rc := sqlite3.Xsqlite3_prepare_v2(e.tls, e.db, at, -1, out, out+8); rc != 0 {
			return false, 0, false
		}
		stmt := word(out)
		if stmt == 0 {
			continue
		}
		params += int(sqlite3.Xsqlite3_bind_parameter_count(e.tls, stmt))
		readOnly = readOnly && (sqlite3.Xsqlite3_stmt_readonly(e.tls, stmt) != 0 || sqlite3.Xsqlite3_stmt_isexplain(e.tls, stmt) != 0)
		sqlite3.Xsqlite3_finalize(e.tls, stmt)
	}
	return true, params, readOnly
}

// FuzzSQLiteReader compares how goichi-orm reads a statement with SQLite: as
// many values as SQLite has placeholders, and nothing that writes under
// ReadOnly.
func FuzzSQLiteReader(f *testing.F) {
	f.Add([]byte{0, 1, 7, 6, 8, 4, 9, 1}, false)
	f.Add([]byte{0, 40, 10, 1}, false)
	f.Add([]byte{52, 53, 48}, true)
	f.Add([]byte(":;"), true)
	e := newEngine(f)
	ctx := context.Background()
	f.Fuzz(func(t *testing.T, in []byte, spaces bool) {
		if len(in) > 500 {
			return
		}
		var b strings.Builder
		for _, c := range in {
			b.WriteString(liteTokens[int(c)%len(liteTokens)])
			if spaces || c >= 128 {
				b.WriteByte(' ')
			}
		}
		q := b.String()
		for _, readOnly := range []bool{false, true} {
			opts := []orm.Option{}
			if readOnly {
				opts = append(opts, orm.ReadOnly())
			}
			rec := &recorder{}
			db := orm.New(rec, orm.SQLite, opts...)
			for n := range 8 {
				rec.sent, rec.args = "", 0
				args := []any{1, 2, 3, 4, 5}[:min(n, 5)]
				if n >= 6 {
					args = []any{map[string]any{"a": 1, "b": 2}}
					if n == 7 {
						args = []any{sql.Named("a", 1)}
					}
				}
				_, _ = db.Exec(ctx, orm.Unsafe(q), args...)
				if rec.sent == "" || strings.Contains(rec.sent, "\x00") {
					continue
				}
				ok, params, reads := e.read(rec.sent)
				if !ok {
					continue
				}
				if params != rec.args {
					t.Fatalf("SQLite sees %d placeholders, goichi-orm %d in %q (from %q)", params, rec.args, rec.sent, q)
				}
				if readOnly && !reads {
					t.Fatalf("ReadOnly let %q through", rec.sent)
				}
			}
		}
	})
}

type recorder struct {
	sent string
	args int
}

func (r *recorder) ExecContext(_ context.Context, q string, args ...any) (sql.Result, error) {
	if q != "BEGIN" && q != "ROLLBACK" {
		r.sent, r.args = q, len(args)
	}
	return nil, sql.ErrNoRows
}

func (r *recorder) QueryContext(_ context.Context, q string, args ...any) (*sql.Rows, error) {
	r.sent, r.args = q, len(args)
	return nil, sql.ErrNoRows
}
