package itest

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type undoneRow struct {
	ID      int64
	Note    string
	Version int64 `orm:"version"`
}

func (undoneRow) TableName() string { return "orm_undone" }

func TestVersionAfterRollback(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_undone")
		checkUndone(t, db)
	})
}

func TestVersionAfterRollbackSQLite(t *testing.T) {
	db, _ := emptySQLite(t, keysOn)
	checkUndone(t, db)
}

// checkUndone changes a row in a transaction that is undone. The struct must have
// the version it was read with: one higher is the version the next writer gives the
// row, and an Update with it would undo that change without an error.
func checkUndone(t *testing.T, db *orm.DB) {
	ctx := context.Background()
	if err := orm.AutoMigrate(ctx, db, undoneRow{}); err != nil {
		t.Fatal(err)
	}
	mine := undoneRow{Note: "first"}
	if err := orm.Insert(ctx, db, &mine); err != nil {
		t.Fatal(err)
	}
	theirs := mine
	boom := errors.New("boom")
	err := db.Tx(ctx, func(tx *orm.DB) error {
		mine.Note = "mine"
		if _, err := orm.Update(ctx, tx, &mine, "note"); err != nil {
			return err
		}
		if _, err := orm.Update(ctx, tx, &mine, "note"); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) || mine.Version != 1 {
		t.Errorf("after a rollback: version %d, %v", mine.Version, err)
	}
	theirs.Note = "theirs"
	if _, err := orm.Update(ctx, db, &theirs, "note"); err != nil {
		t.Fatal(err)
	}
	if _, err := orm.Update(ctx, db, &mine, "note"); !errors.Is(err, orm.ErrStale) {
		t.Errorf("the change of another writer was lost: %v", err)
	}

	err = db.Tx(ctx, func(tx *orm.DB) error {
		if _, err := orm.Update(ctx, tx, &theirs, "note"); err != nil {
			return err
		}
		if err := tx.Tx(ctx, func(sp *orm.DB) error {
			if _, err := orm.Update(ctx, sp, &theirs, "note"); err != nil {
				return err
			}
			return boom
		}); !errors.Is(err, boom) || theirs.Version != 3 {
			t.Errorf("after a savepoint is undone: version %d, %v", theirs.Version, err)
		}
		_, err := orm.Update(ctx, tx, &theirs, "note")
		return err
	})
	if err != nil || theirs.Version != 4 {
		t.Errorf("a commit: version %d, %v", theirs.Version, err)
	}
	func() {
		defer func() { _ = recover() }()
		_ = db.Tx(ctx, func(tx *orm.DB) error {
			if _, err := orm.Update(ctx, tx, &theirs, "note"); err != nil {
				t.Error(err)
			}
			panic("p")
		})
	}()
	if theirs.Version != 4 {
		t.Errorf("after a panic: version %d", theirs.Version)
	}
	tries := 0
	err = db.TxRetry(ctx, 3, func(tx *orm.DB) error {
		tries++
		if _, err := orm.Update(ctx, tx, &theirs, "note"); err != nil {
			return err
		}
		if tries < 3 {
			return orm.ErrRetry
		}
		return nil
	})
	if err != nil || tries != 3 || theirs.Version != 5 {
		t.Errorf("TxRetry: %d tries, version %d, %v", tries, theirs.Version, err)
	}

	lost := undoneRow{Note: "lost"}
	if err := db.Tx(ctx, func(tx *orm.DB) error { return errors.Join(orm.Insert(ctx, tx, &lost), boom) }); !errors.Is(err, boom) || lost.ID != 0 {
		t.Errorf("the key of a row that was never written: %d, %v", lost.ID, err)
	}
	other := undoneRow{Note: "other"}
	if err := errors.Join(orm.Insert(ctx, db, &other), orm.Insert(ctx, db, &lost)); err != nil || lost.ID == other.ID {
		t.Errorf("inserting it again: %d next to %d, %v", lost.ID, other.ID, err)
	}
	own := undoneRow{ID: 77, Note: "own key"}
	if err := db.Tx(ctx, func(tx *orm.DB) error { return errors.Join(orm.Insert(ctx, tx, &own), boom) }); !errors.Is(err, boom) || own.ID != 77 {
		t.Errorf("a key given by the caller: %d, %v", own.ID, err)
	}
}

func TestVersionsTogetherAfterRollback(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_undone")
		checkUndoneTogether(t, db)
	})
}

func TestVersionsTogetherAfterRollbackSQLite(t *testing.T) {
	db, _ := emptySQLite(t, keysOn)
	checkUndoneTogether(t, db)
}

func checkUndoneTogether(t *testing.T, db *orm.DB) {
	ctx := context.Background()
	if err := orm.AutoMigrate(ctx, db, undoneRow{}); err != nil {
		t.Fatal(err)
	}
	rows := make([]undoneRow, 40)
	for i := range rows {
		if err := orm.Insert(ctx, db, &rows[i]); err != nil {
			t.Fatal(err)
		}
	}
	boom := errors.New("boom")
	err := db.Tx(ctx, func(tx *orm.DB) error {
		var wg sync.WaitGroup
		for i := range rows {
			wg.Go(func() {
				if _, err := orm.Update(ctx, tx, &rows[i], "note"); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.Version != 1 {
			t.Errorf("row %d has version %d after a rollback", r.ID, r.Version)
		}
	}
}
