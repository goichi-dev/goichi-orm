//go:build js && wasm

package d1js

import (
	"context"
	"errors"
	"fmt"
	"syscall/js"

	orm "github.com/goichi-dev/goichi-orm"
)

// Batch returns what orm.D1Batch needs for the binding db, the one the *sql.DB
// was opened with. A batch that has been sent is waited for even when ctx ends,
// as it cannot be called back.
func Batch(db js.Value) func(ctx context.Context, list []orm.BatchStatement) error {
	return func(_ context.Context, list []orm.BatchStatement) error {
		if db.Type() != js.TypeObject || db.Get("batch").Type() != js.TypeFunction {
			return errors.New("d1js: the value given to Batch is not a D1 binding")
		}
		statements := make([]any, len(list))
		for i, s := range list {
			args := make([]any, len(s.Args))
			for k, v := range s.Args {
				switch x := v.(type) {
				case nil, int64, float64, bool, string:
					args[k] = x
				case []byte:
					raw := js.Global().Get("Uint8Array").New(len(x))
					js.CopyBytesToJS(raw, x)
					args[k] = raw
				default:
					return fmt.Errorf("d1js: statement %d: value %d is a %T, which D1 cannot take", i+1, k+1, v)
				}
			}
			st, err := call(db, "prepare", s.SQL)
			if err == nil {
				st, err = call(st, "bind", args...)
			}
			if err != nil {
				return fmt.Errorf("d1js: statement %d: %w", i+1, err)
			}
			statements[i] = st
		}
		promise, err := call(db, "batch", statements)
		if err != nil {
			return err
		}
		return wait(promise)
	}
}

func call(v js.Value, name string, args ...any) (res js.Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			thrown, ok := r.(js.Error)
			if !ok {
				panic(r)
			}
			err = thrown
		}
	}()
	return v.Call(name, args...), nil
}

func wait(promise js.Value) error {
	done := make(chan error, 1)
	ok := js.FuncOf(func(js.Value, []js.Value) any {
		done <- nil
		return nil
	})
	defer ok.Release()
	failed := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- errors.New(js.Global().Get("String").Invoke(args[0]).String())
		return nil
	})
	defer failed.Release()
	promise.Call("then", ok, failed)
	return <-done
}
