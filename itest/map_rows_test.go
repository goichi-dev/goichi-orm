package itest

import (
	"context"
	"database/sql"
	"reflect"
	"strings"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

func TestSelectMap(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "map_items")
		ddl := "CREATE TABLE map_items (id BIGINT PRIMARY KEY, name VARCHAR(20), price DECIMAL(10,2), photo BYTEA, note TEXT, seen TIMESTAMP, ok BOOLEAN, meta JSONB)"
		if d != orm.Postgres {
			ddl = "CREATE TABLE map_items (id BIGINT PRIMARY KEY, name VARCHAR(20), price DECIMAL(10,2), photo BLOB, note TEXT, seen DATETIME, ok BOOLEAN, meta JSON)"
		}
		if _, err := db.Exec(ctx, orm.Unsafe(ddl)); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, "INSERT INTO map_items (id, name, price, photo, note, seen, ok, meta) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			1, "ชาเขียว", "12.30", []byte{0xff, 0x00}, nil, "2026-12-21 10:00:00", true, `{"a":1}`); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]any{nil, {1}} {
			q := orm.Unsafe("SELECT id, name, price, photo, note, seen, ok, meta FROM map_items")
			if args != nil {
				q = "SELECT id, name, price, photo, note, seen, ok, meta FROM map_items WHERE id = ?"
			}
			rows, err := orm.Select[map[string]any](ctx, db, q, args...)
			if err != nil || len(rows) != 1 {
				t.Fatal(rows, err)
			}
			m := rows[0]
			var ok any = int64(1)
			if d == orm.Postgres {
				ok = true
			}
			want := map[string]any{"id": int64(1), "name": "ชาเขียว", "price": "12.30", "photo": []byte{0xff, 0x00}, "note": nil,
				"seen": time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC), "ok": ok}
			for k, v := range want {
				if !reflect.DeepEqual(m[k], v) {
					t.Errorf("args=%d %s = %#v (%T), want %#v", len(args), k, m[k], m[k], v)
				}
			}
			if len(m) != 8 {
				t.Errorf("keys: %v", m)
			}
			if meta, isText := m["meta"].(string); !isText || strings.ReplaceAll(meta, " ", "") != `{"a":1}` {
				t.Errorf("args=%d meta = %#v", len(args), m["meta"])
			}
		}
		if _, err := orm.Select[map[string]any](ctx, db, "SELECT a.id, b.id FROM map_items a JOIN map_items b ON b.id = a.id"); err == nil {
			t.Error("a column returned twice must be an error")
		}
	})
}
