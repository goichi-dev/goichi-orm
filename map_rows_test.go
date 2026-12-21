package orm

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
)

var mapDrivers int

type mapDriver struct {
	cols  []string
	types []string
	rows  [][]driver.Value
}

func (d *mapDriver) Open(string) (driver.Conn, error) { return mapConn{d}, nil }

type mapConn struct{ d *mapDriver }

func (c mapConn) Prepare(string) (driver.Stmt, error) { return mapStmt(c), nil }
func (mapConn) Close() error                          { return nil }
func (mapConn) Begin() (driver.Tx, error)             { return nil, driver.ErrSkip }

type mapStmt struct{ d *mapDriver }

func (mapStmt) Close() error                               { return nil }
func (mapStmt) NumInput() int                              { return -1 }
func (mapStmt) Exec([]driver.Value) (driver.Result, error) { return nil, driver.ErrSkip }
func (s mapStmt) Query([]driver.Value) (driver.Rows, error) {
	return &mapRows{d: s.d}, nil
}

type mapRows struct {
	d *mapDriver
	i int
}

func (r *mapRows) Columns() []string                       { return r.d.cols }
func (r *mapRows) Close() error                            { return nil }
func (r *mapRows) ColumnTypeDatabaseTypeName(i int) string { return r.d.types[i] }
func (r *mapRows) Next(dest []driver.Value) error {
	if r.i >= len(r.d.rows) {
		return io.EOF
	}
	copy(dest, r.d.rows[r.i])
	r.i++
	return nil
}

func mapDB(t *testing.T, d *mapDriver) *DB {
	mapDrivers++
	name := fmt.Sprintf("orm-map-%d", mapDrivers)
	sql.Register(name, d)
	sqlDB, err := sql.Open(name, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return New(sqlDB, MySQL)
}

func TestSelectMap(t *testing.T) {
	ctx := context.Background()
	raw := []byte{0xff, 0x00}
	db := mapDB(t, &mapDriver{
		cols:  []string{"id", "Name", "price", "photo", "note", "seen"},
		types: []string{"BIGINT", "VARCHAR", "DECIMAL", "BLOB", "TEXT", "DATETIME"},
		rows: [][]driver.Value{
			{int64(1), []byte("ชา"), []byte("12.30"), raw, nil, []byte("2026-12-21 10:00:00")},
			{int64(2), "tea", []byte("0.10"), []byte("x"), []byte(""), nil},
		},
	})
	got, err := Select[map[string]any](ctx, db, "SELECT id, Name, price, photo, note, seen FROM items")
	if err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{
		{"id": int64(1), "Name": "ชา", "price": "12.30", "photo": raw, "note": nil, "seen": "2026-12-21 10:00:00"},
		{"id": int64(2), "Name": "tea", "price": "0.10", "photo": []byte("x"), "note": "", "seen": nil},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %#v\nwant %#v", got, want)
	}
	if _, err := Get[map[string]any](ctx, db, "SELECT id FROM items"); !errors.Is(err, ErrManyRows) {
		t.Errorf("Get of two rows: %v", err)
	}
	var each []map[string]any
	for m, err := range Each[map[string]any](ctx, db, "SELECT id FROM items") {
		if err != nil {
			t.Fatal(err)
		}
		each = append(each, m)
	}
	if len(each) != 2 || each[1]["Name"] != "tea" || each[0]["Name"] != "ชา" {
		t.Errorf("Each: %v", each)
	}
}

func TestSelectMapTwice(t *testing.T) {
	db := mapDB(t, &mapDriver{
		cols:  []string{"id", "name", "id"},
		types: []string{"BIGINT", "VARCHAR", "BIGINT"},
		rows:  [][]driver.Value{{int64(1), "a", int64(9)}},
	})
	_, err := Select[map[string]any](context.Background(), db, "SELECT * FROM a JOIN b ON b.a_id = a.id")
	if err == nil || !strings.Contains(err.Error(), `"id" twice`) {
		t.Errorf("a column returned twice: %v", err)
	}
	db = mapDB(t, &mapDriver{cols: []string{"id", ""}, types: []string{"BIGINT", "VARCHAR"}, rows: [][]driver.Value{{int64(1), "x"}}})
	if _, err := Select[map[string]any](context.Background(), db, "SELECT id, '' FROM a"); err == nil || !strings.Contains(err.Error(), "no name") {
		t.Errorf("a column with no name: %v", err)
	}
}
