//go:build js && wasm

package d1js

import (
	"context"
	"strings"
	"syscall/js"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

const fakeD1 = `(fail => ({
	sent: "",
	prepare(sql) { return { bind(...args) { return { sql, args } } } },
	async batch(list) {
		await new Promise(ok => setTimeout(ok, 5))
		this.sent = list.map(s => s.sql + "|" + s.args.map(a => a instanceof Uint8Array ? "bytes:" + a.join("-") : typeof a + ":" + a).join(",")).join("\n")
		if (fail) throw new Error("D1_ERROR: " + fail)
		return []
	},
}))`

func TestBatch(t *testing.T) {
	list := []orm.BatchStatement{
		{SQL: "INSERT INTO a VALUES (?, ?, ?, ?, ?, ?)", Args: []any{int64(1<<53 - 1), 1.5, true, "ก\x00😀", []byte{0, 255}, nil}},
		{SQL: "DELETE FROM b"},
	}
	db := js.Global().Call("eval", fakeD1).Invoke("")
	if err := Batch(db)(context.Background(), list); err != nil {
		t.Fatal(err)
	}
	want := "INSERT INTO a VALUES (?, ?, ?, ?, ?, ?)|number:9007199254740991,number:1.5,boolean:true,string:ก\x00😀,bytes:0-255,object:null\nDELETE FROM b|"
	if got := db.Get("sent").String(); got != want {
		t.Fatalf("sent\n%q\nwant\n%q", got, want)
	}
	db = js.Global().Call("eval", fakeD1).Invoke("UNIQUE constraint failed: a.n: SQLITE_CONSTRAINT")
	if err := Batch(db)(context.Background(), list); err == nil || !strings.Contains(err.Error(), "D1_ERROR: UNIQUE constraint failed: a.n") {
		t.Fatalf("a batch that failed: %v", err)
	}
	for name, bad := range map[string]js.Value{"undefined": js.Undefined(), "null": js.Null(), "a string": js.ValueOf("DB"), "another binding": js.ValueOf(map[string]any{})} {
		if err := Batch(bad)(context.Background(), list); err == nil || !strings.Contains(err.Error(), "not a D1 binding") {
			t.Errorf("%s: %v", name, err)
		}
	}
	thrower := js.Global().Call("eval", `({prepare() { throw new Error("D1_ERROR: no") }, batch() {}})`)
	if err := Batch(thrower)(context.Background(), list); err == nil || !strings.Contains(err.Error(), "D1_ERROR: no") {
		t.Errorf("a prepare that throws: %v", err)
	}
	if err := Batch(db)(context.Background(), []orm.BatchStatement{{SQL: "SELECT ?", Args: []any{time.Now()}}}); err == nil || !strings.Contains(err.Error(), "time.Time") {
		t.Errorf("a time: %v", err)
	}
}
