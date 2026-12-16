package orm

import (
	"context"
	"errors"
	"fmt"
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
		{Error{}, nil, ""},
		{errors.New("plain"), nil, ""},
	} {
		for _, wrapped := range []error{tt.err, fmt.Errorf("row 3: %w", tt.err), errors.Join(errors.New("other"), tt.err)} {
			got := dbErr(wrapped)
			if got.Error() != wrapped.Error() || !errors.Is(got, tt.err) {
				t.Errorf("%v became %v", wrapped, got)
			}
			for _, kind := range []error{ErrDuplicate, ErrForeignKey, ErrRetry} {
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
