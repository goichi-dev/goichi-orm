package orm

import "errors"

const (
	lockUpdate = 1 + iota
	lockShare
)

const (
	waitNone = 1 + iota
	waitSkip
)

var errNoLock = errors.New("orm: SQLite and D1 lock no single rows, so there is no ForUpdate or ForShare; a transaction that writes keeps other writers out")

// rowLock is what goes after a SELECT that locks its rows.
type rowLock struct{ mode, wait byte }

func (l rowLock) sql(d Dialect) (string, error) {
	switch {
	case l.mode == 0 && l.wait == 0:
		return "", nil
	case l.mode == 0:
		return "", errors.New("orm: SkipLocked and NoWait say what ForUpdate or ForShare does with a locked row; add one of them")
	case d.kind == kindSQLite:
		return "", errNoLock
	}
	s := " FOR UPDATE"
	if l.mode == lockShare {
		s = " FOR SHARE"
		if d.maria {
			s = " LOCK IN SHARE MODE"
		}
	}
	switch l.wait {
	case waitNone:
		s += " NOWAIT"
	case waitSkip:
		s += " SKIP LOCKED"
	}
	return s, nil
}

// ForUpdate locks the rows that All, Each, First, One or Select reads until the
// transaction ends: another one that wants to change or lock them waits. Read a
// row so before a change that depends on what is in it. Outside a transaction it
// is an error, as the lock would end at once, and so it is on SQLite and D1.
//
//	err := db.TxRetry(ctx, 3, func(tx *orm.DB) error {
//		s, err := tx.From[Stock]().Eq("code", code).ForUpdate().One(ctx)
//		if err != nil {
//			return err
//		}
//		s.Left -= n
//		_, err = tx.Update(ctx, &s, "left")
//		return err
//	})
//
// Transactions that lock the same rows in another order can stop each other,
// which is ErrRetry.
func (t Table[T]) ForUpdate() Table[T] { t.lock.mode = lockUpdate; return t }

// ForShare is ForUpdate that lets others read the rows with ForShare too, but not
// change them. Two that then change such a row stop each other: read it with
// ForUpdate when it is to be changed.
func (t Table[T]) ForShare() Table[T] { t.lock.mode = lockShare; return t }

// SkipLocked leaves out the rows that another transaction has locked instead of
// waiting for them, for workers that each take the next jobs of a queue:
//
//	jobs, err := tx.From[Job]().IsNull("done_at").OrderBy("id").Limit(10).
//		ForUpdate().SkipLocked().All(ctx)
//
// What it reads is not all there is, so take no total or decision from it.
func (t Table[T]) SkipLocked() Table[T] { t.lock.wait = waitSkip; return t }

// NoWait makes a row that another transaction has locked an ErrRetry at once,
// instead of waiting for it.
func (t Table[T]) NoWait() Table[T] { t.lock.wait = waitNone; return t }
