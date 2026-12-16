package itest

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type errParent struct {
	ID   int64
	Code string `orm:"size=20,unique=orm_err_parents_code_idx"`
}

func (errParent) TableName() string { return "orm_err_parents" }

type errChild struct {
	ID     int64
	Parent int64
}

func (errChild) TableName() string { return "orm_err_children" }

func TestErrorKinds(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_err_children", "orm_err_parents")
		if err := orm.AutoMigrate(ctx, db, errParent{}, errChild{}); err != nil {
			t.Fatal(err)
		}
		mustExec(t, db, "ALTER TABLE orm_err_children ADD CONSTRAINT orm_err_children_fk FOREIGN KEY (parent) REFERENCES orm_err_parents (id)")
		a, b := errParent{Code: "a"}, errParent{Code: "b"}
		if err := errors.Join(orm.Insert(ctx, db, &a), orm.Insert(ctx, db, &b)); err != nil {
			t.Fatal(err)
		}
		dup := func(what string, err error, index string) {
			t.Helper()
			if !errors.Is(err, orm.ErrDuplicate) || errors.Is(err, orm.ErrForeignKey) || !strings.EqualFold(orm.Constraint(err), index) {
				t.Errorf("%s: %v (constraint %q)", what, err, orm.Constraint(err))
			}
		}
		key := "PRIMARY"
		if d == orm.Postgres {
			key = "orm_err_parents_pkey"
		}
		dup("Insert, key made by the database", orm.Insert(ctx, db, &errParent{Code: "a"}), "orm_err_parents_code_idx")
		dup("Insert, primary key", orm.Insert(ctx, db, &errParent{ID: a.ID, Code: "c"}), key)
		dup("InsertAll", orm.InsertAll(ctx, db, []errParent{{Code: "d"}, {Code: "it's for key 'x'"}, {Code: "a"}}), "orm_err_parents_code_idx")
		b.Code = "a"
		_, err := orm.Update(ctx, db, &b, "code")
		dup("Update", err, "orm_err_parents_code_idx")
		if d != orm.MySQL {
			_, err = orm.Get[int64](ctx, db, "INSERT INTO orm_err_parents (code) VALUES (?) RETURNING id", "a")
			dup("Get with RETURNING", err, "orm_err_parents_code_idx")
		}
		dup("inside a transaction", db.Tx(ctx, func(tx *orm.DB) error { return orm.Insert(ctx, tx, &errParent{Code: "a"}) }), "orm_err_parents_code_idx")

		_, noParent := db.Exec(ctx, "INSERT INTO orm_err_children (parent) VALUES (?)", 999)
		if err := orm.Insert(ctx, db, &errChild{Parent: a.ID}); err != nil {
			t.Fatal(err)
		}
		_, hasChild := orm.Delete(ctx, db, &a)
		for what, err := range map[string]error{"no parent": noParent, "has a child": hasChild} {
			if !errors.Is(err, orm.ErrForeignKey) || errors.Is(err, orm.ErrDuplicate) || orm.Constraint(err) != "orm_err_children_fk" {
				t.Errorf("%s: %v (constraint %q)", what, err, orm.Constraint(err))
			}
		}
		if _, err := db.Exec(ctx, "SELEC 1"); err == nil || errors.Is(err, orm.ErrDuplicate) || errors.Is(err, orm.ErrRetry) {
			t.Error(err)
		}
	})
}

func TestTxRetryAfterDeadlocks(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_err_locks")
		mustExec(t, db, "CREATE TABLE orm_err_locks (id INT PRIMARY KEY, n INT NOT NULL)")
		mustExec(t, db, "INSERT INTO orm_err_locks VALUES (1, 0), (2, 0)")
		tries := 0
		swap := func(attempts int) []error {
			var wg sync.WaitGroup
			var ready sync.WaitGroup
			ready.Add(2)
			errs := make([]error, 2)
			var mu sync.Mutex
			for i := range 2 {
				wg.Go(func() {
					first := true
					errs[i] = db.TxRetry(ctx, attempts, func(tx *orm.DB) error {
						mu.Lock()
						tries++
						mu.Unlock()
						if _, err := tx.Exec(ctx, "UPDATE orm_err_locks SET n = n + 1 WHERE id = ?", i+1); err != nil {
							return err
						}
						if first {
							first = false
							ready.Done()
							ready.Wait()
						}
						_, err := tx.Exec(ctx, "UPDATE orm_err_locks SET n = n + 1 WHERE id = ?", 2-i)
						return err
					})
				})
			}
			wg.Wait()
			return errs
		}
		errs := swap(1)
		if (errs[0] == nil) == (errs[1] == nil) || !errors.Is(errors.Join(errs...), orm.ErrRetry) {
			t.Errorf("one try each: %v", errs)
		}
		tries = 0
		if errs := swap(10); errors.Join(errs...) != nil || tries < 3 {
			t.Errorf("%d tries: %v", tries, errs)
		}
		if n, err := orm.Get[int](ctx, db, "SELECT SUM(n) FROM orm_err_locks"); err != nil || n != 6 {
			t.Error(n, err)
		}
	})
}

// A deadlock ends the whole transaction on MySQL and MariaDB. A function that
// goes on after it must not get part of its work committed.
func TestSwallowedDeadlock(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		for _, nested := range []bool{false, true} {
			dropAll(t, db, "orm_err_locks")
			mustExec(t, db, "CREATE TABLE orm_err_locks (id INT PRIMARY KEY, n INT NOT NULL)")
			mustExec(t, db, "INSERT INTO orm_err_locks VALUES (1, 0), (2, 0)")
			var wg, ready sync.WaitGroup
			ready.Add(2)
			errs, swallowed := make([]error, 2), make([]error, 2)
			for i := range 2 {
				wg.Go(func() {
					errs[i] = db.Tx(ctx, func(tx *orm.DB) error {
						_, err := tx.Exec(ctx, "UPDATE orm_err_locks SET n = n + 1 WHERE id = ?", i+1)
						ready.Done()
						if err != nil {
							return err
						}
						ready.Wait()
						second := func(tx *orm.DB) error {
							_, err := tx.Exec(ctx, "UPDATE orm_err_locks SET n = n + 1 WHERE id = ?", 2-i)
							return err
						}
						if nested {
							swallowed[i] = tx.Tx(ctx, second)
						} else {
							swallowed[i] = second(tx)
						}
						_, _ = tx.Exec(ctx, "INSERT INTO orm_err_locks VALUES (?, 0)", 10+i)
						return nil
					})
				})
			}
			wg.Wait()
			want := 0
			for i := range 2 {
				rows, err := orm.Get[int](ctx, db, "SELECT COUNT(*) FROM orm_err_locks WHERE id = ?", 10+i)
				if err != nil || (rows == 1) != (errs[i] == nil) {
					t.Errorf("nested %v: Tx said %v, but the row after the deadlock: %d %v", nested, errs[i], rows, err)
				}
				if errs[i] == nil {
					want++
					if swallowed[i] == nil {
						want++
					}
				}
			}
			if (swallowed[0] == nil) == (swallowed[1] == nil) {
				t.Errorf("nested %v: no deadlock: %v", nested, swallowed)
			}
			if n, err := orm.Get[int](ctx, db, "SELECT SUM(n) FROM orm_err_locks"); err != nil || n != want {
				t.Errorf("nested %v: the updates add up to %d, want %d: %v %v %v", nested, n, want, errs, swallowed, err)
			}
		}
	})
}
