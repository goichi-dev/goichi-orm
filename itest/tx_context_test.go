package itest

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

func TestTxSaysWhyItEnded(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		if db.Dialect() == orm.D1 {
			t.Skip("no transactions")
		}
		// ended cancels the context and waits until database/sql has rolled back.
		ended := func(cancel func(), tx *orm.DB) error {
			cancel()
			for range 200 {
				if _, err := orm.Get[int](context.Background(), tx, "SELECT 1"); errors.Is(err, sql.ErrTxDone) {
					return err
				}
				time.Sleep(5 * time.Millisecond)
			}
			t.Error("the transaction goes on")
			return nil
		}
		for what, fn := range map[string]func(cancel func(), tx *orm.DB) error{
			"a statement": ended,
			"the commit":  func(cancel func(), tx *orm.DB) error { _ = ended(cancel, tx); return nil },
			"a savepoint": func(cancel func(), tx *orm.DB) error {
				return tx.Tx(context.Background(), func(tx *orm.DB) error { return ended(cancel, tx) })
			},
		} {
			ctx, cancel := context.WithCancel(context.Background())
			err := db.Tx(ctx, func(tx *orm.DB) error { return fn(cancel, tx) })
			if !errors.Is(err, context.Canceled) || !errors.Is(err, sql.ErrTxDone) {
				t.Errorf("%s: %v", what, err)
			}
			cancel()
		}
		own := errors.New("own")
		if err := db.Tx(context.Background(), func(*orm.DB) error { return own }); err != own {
			t.Errorf("own error: %v", err)
		}
	})
}
