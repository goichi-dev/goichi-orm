package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
)

type PgError struct{ Code, Message, ConstraintName string }

func (e *PgError) Error() string    { return e.Message }
func (e *PgError) SQLState() string { return e.Code }

type MySQLError struct {
	Number   uint16
	SQLState [5]byte
	Message  string
}

func (e *MySQLError) Error() string { return e.Message }

type inner struct{ Number uint16 }

type Error struct{ *inner }

func (Error) Error() string { return "embedded nil" }

func TestErrorKinds(t *testing.T) {
	for _, tt := range []struct {
		err        error
		kind       error
		constraint string
	}{
		{&PgError{"23505", "dup", "patients_cid_idx"}, ErrDuplicate, "patients_cid_idx"},
		{&PgError{"23503", "fk", "visits_pid_fkey"}, ErrForeignKey, "visits_pid_fkey"},
		{&PgError{"40001", "serialize", ""}, ErrRetry, ""},
		{&PgError{"40P01", "deadlock", ""}, ErrRetry, ""},
		{&PgError{"42601", "syntax", "x"}, nil, ""},
		{&MySQLError{Number: 1062, Message: "Duplicate entry 'a for key 'b.c' for key 'patients.cid_idx'"}, ErrDuplicate, "cid_idx"},
		{&MySQLError{Number: 1062, Message: "Duplicate entry '7' for key 'PRIMARY'"}, ErrDuplicate, "PRIMARY"},
		{&MySQLError{Number: 1062, Message: "Duplicate entry 'a' for key 'b' for key 'PRIMARY'"}, ErrDuplicate, "PRIMARY"},
		{&MySQLError{Number: 1452, Message: "Cannot add or update a child row: a foreign key constraint fails (`d`.`v`, CONSTRAINT `v_fk` FOREIGN KEY (`p`) REFERENCES `p` (`id`))"}, ErrForeignKey, "v_fk"},
		{&MySQLError{Number: 1213, Message: "Deadlock"}, ErrRetry, ""},
		{&MySQLError{Number: 1205, Message: "Lock wait"}, ErrRetry, ""},
		{&MySQLError{Number: 1020, Message: "Record has changed since last read in table 't'"}, ErrRetry, ""},
		{&MySQLError{Number: 3572, Message: "Statement aborted because lock(s) could not be acquired immediately and NOWAIT is set."}, ErrRetry, ""},
		{&MySQLError{Number: 1064, Message: "syntax"}, nil, ""},
		{&PgError{"22021", "encoding", ""}, ErrValue, ""},
		{&PgError{"23502", "null", "t_a_not_null"}, ErrValue, ""},
		{&PgError{"23514", "check", "t_n_check"}, ErrValue, "t_n_check"},
		{&PgError{"22012", "division by zero", ""}, nil, ""},
		{&MySQLError{Number: 1406, Message: "Data too long for column 'a' at row 1"}, ErrValue, ""},
		{&MySQLError{Number: 3819, Message: "Check constraint 't_chk_1' is violated."}, ErrValue, "t_chk_1"},
		{&MySQLError{Number: 4025, Message: "CONSTRAINT `t.n` failed for `d`.`t`"}, ErrValue, "n"},
		{&MySQLError{Number: 1364, Message: "Field 'a' doesn't have a default value"}, nil, ""},
		{errors.New("failed to encode args[0]: unable to encode 70000 into binary format for int2 (OID 21): 70000 is greater than maximum value for int2"), ErrValue, ""},
		{errors.New("failed to encode args[0]: unable to encode true into binary format for int2 (OID 21): cannot find encode plan"), nil, ""},
		{Error{}, nil, ""},
		{errors.New("plain"), nil, ""},
	} {
		for _, wrapped := range []error{tt.err, fmt.Errorf("row 3: %w", tt.err), errors.Join(errors.New("other"), tt.err)} {
			got := dbErr(wrapped)
			if got.Error() != wrapped.Error() || !errors.Is(got, tt.err) {
				t.Errorf("%v became %v", wrapped, got)
			}
			for _, kind := range []error{ErrDuplicate, ErrForeignKey, ErrRetry, ErrValue} {
				if errors.Is(got, kind) != (kind == tt.kind) {
					t.Errorf("%v is %v: %v", wrapped, kind, errors.Is(got, kind))
				}
			}
			if c := Constraint(got); c != tt.constraint {
				t.Errorf("%v: constraint %q", wrapped, c)
			}
			if again := dbErr(got); again != got {
				t.Errorf("%v was wrapped twice", wrapped)
			}
		}
	}
	if dbErr(nil) != nil || Constraint(nil) != "" {
		t.Error("nil")
	}
	var pg *PgError
	if err := dbErr(&PgError{"23505", "dup", "x"}); !errors.As(err, &pg) || pg.Code != "23505" {
		t.Error("the driver's error is hidden")
	}
}

func TestTxRetryRefuses(t *testing.T) {
	never := func(*DB) error { t.Error("ran"); return nil }
	if err := New(noBegin{&done{}}, MySQL).TxRetry(context.Background(), 3, never); err == nil {
		t.Error("retried inside a transaction")
	}
}

// failing answers the statements in order with errs, then without one.
type failing struct {
	Querier
	errs []error
	sent []string
}

func (f *failing) ExecContext(_ context.Context, q string, _ ...any) (sql.Result, error) {
	f.sent = append(f.sent, q)
	if n := len(f.sent); n <= len(f.errs) && f.errs[n-1] != nil {
		return nil, f.errs[n-1]
	}
	return result(1), nil
}

func TestEndedTransaction(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		d    Dialect
		err  error
		ends bool
	}{
		{MySQL, &MySQLError{Number: 1213, Message: "Deadlock"}, true},
		{MariaDB, &MySQLError{Number: 1020, Message: "changed"}, true},
		{MySQL, &MySQLError{Number: 1205, Message: "Lock wait"}, false},
		{MySQL, &MySQLError{Number: 3572, Message: "NOWAIT"}, false},
		{MySQL, &MySQLError{Number: 1062, Message: "Duplicate"}, false},
		{Postgres, &PgError{"40P01", "deadlock", ""}, false},
	} {
		q := &failing{errs: []error{nil, tt.err}}
		tx := New(q, tt.d)
		err := tx.Tx(ctx, func(tx *DB) error {
			if _, err := tx.Exec(ctx, "UPDATE a"); !errors.Is(err, tt.err) {
				t.Error(err)
			}
			_, err := tx.Exec(ctx, "UPDATE b")
			if (err != nil) != tt.ends || tt.ends && !errors.Is(err, ErrRetry) {
				t.Errorf("%v: the next statement: %v", tt.err, err)
			}
			if tt.ends {
				if _, err := tx.Rows(ctx, "SELECT 1"); !errors.Is(err, ErrRetry) {
					t.Error("a query ran:", err)
				}
			}
			return nil
		})
		if (err != nil) != tt.ends || tt.ends && !errors.Is(err, ErrRetry) {
			t.Errorf("%v: Tx: %v", tt.err, err)
		}
		if tt.ends && strings.Count(err.Error(), "rolled this transaction back") != 1 {
			t.Error(err)
		}
		if want := map[bool]int{true: 2, false: 4}[tt.ends]; len(q.sent) != want {
			t.Errorf("%v: sent %q", tt.err, q.sent)
		}
		if _, err := tx.Exec(ctx, "UPDATE c"); (err != nil) != tt.ends {
			t.Errorf("%v: after the savepoint: %v", tt.err, err)
		}

		q = &failing{errs: []error{nil, tt.err}}
		mine := errors.New("mine")
		err = New(q, tt.d).Tx(ctx, func(tx *DB) error {
			_, _ = tx.Exec(ctx, "UPDATE a")
			return mine
		})
		if err != mine {
			t.Errorf("%v: an error of fn became %v", tt.err, err)
		}
		if want := map[bool]int{true: 2, false: 3}[tt.ends]; len(q.sent) != want {
			t.Errorf("%v: sent %q", tt.err, q.sent)
		}
	}
}
