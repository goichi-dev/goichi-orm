package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const batchTag = "goichi_orm_row_"

// ErrUnchanged is returned by Batch when a statement that had to change a row
// changed none: an Update or Delete of a row that is not there, or one run
// through RequireChange. Nothing of the batch was written.
var ErrUnchanged = errors.New("orm: a statement of the batch changed no row")

var (
	errBatchRead = errors.New("orm: a batch only writes, as D1 runs it after the function has returned; read before Batch")
	errBatchOver = errors.New("orm: this batch has ended; its DB cannot be used after the function returns")
	errBatchRaw  = errors.New("orm: the Querier of a batch runs nothing, as it would write outside the batch")
	errMust      = errors.New("orm: RequireChange is for the DB that Batch gives; elsewhere look at the number of rows returned")
	errMustRead  = errors.New("orm: RequireChange is for INSERT, UPDATE, DELETE and REPLACE; this statement changes no row")
)

// BatchStatement is one statement of a batch as D1 gets it. Args are nil,
// int64, float64, bool, string or []byte.
type BatchStatement struct {
	SQL  string
	Args []any
}

// D1Batch says how Batch reaches D1's batch(), which database/sql cannot. In a
// Worker send is d1js.Batch of the binding. It must run all of the statements in
// one batch, in order, and return D1's error with its text.
func D1Batch(send func(ctx context.Context, list []BatchStatement) error) Option {
	return func(c *config) { c.batch = send }
}

type batch struct {
	*batchQueue
	must error
}

type batchQueue struct {
	mu    sync.Mutex
	list  []BatchStatement
	must  []mustRow
	sent  int
	ended bool
}

type mustRow struct {
	kind error
	at   int
}

type batchQuerier struct{}

func (batchQuerier) QueryContext(context.Context, string, ...any) (*sql.Rows, error) {
	return nil, errBatchRaw
}

func (batchQuerier) ExecContext(context.Context, string, ...any) (sql.Result, error) {
	return nil, errBatchRaw
}

type batchResult int64

func (batchResult) LastInsertId() (int64, error) {
	return 0, errors.New("orm: the key of a row in a batch is not known until it has run")
}

func (r batchResult) RowsAffected() (int64, error) { return int64(r), nil }

// Batch writes everything fn writes with b, or nothing, and is what D1 has in
// place of a transaction. The statements are kept while fn runs and sent
// together when it returns nil, so fn cannot read, and an error or a panic in it
// sends nothing. A row whose key the database numbers is an error in Insert, as
// the key would not be known: give it one, such as a UUID. Update and Delete of
// one row must find it: else Batch returns ErrStale (with a version) or
// ErrUnchanged, and nothing is written. UpdateWhere, DeleteWhere and Exec cannot
// know their number of rows and return 0; run them through RequireChange when
// changing none is a mistake. It needs the option D1Batch, and on the other
// databases it is an error: use Tx.
func (db *DB) Batch(ctx context.Context, fn func(b *DB) error) error {
	switch {
	case !db.dialect.d1:
		return fmt.Errorf("orm: Batch is for D1; use Tx on %s", db.dialect)
	case db.batch != nil && db.batch.batchQueue == nil:
		return errMust
	case db.batch != nil:
		return errors.New("orm: Batch inside a batch; write with the DB of the outer one")
	case db.cfg.batch == nil:
		return errors.New("orm: Batch needs the option D1Batch, as database/sql has no way to reach batch() of D1")
	}
	q, filled, written := &batchQueue{}, &filledFields{}, false
	defer func() {
		q.end()
		if !written {
			filled.undo(0)
		}
	}()
	if err := fn(&DB{q: batchQuerier{}, dialect: db.dialect, cfg: db.cfg, inTx: true, batch: &batch{batchQueue: q}, filled: filled}); err != nil {
		return err
	}
	q.end()
	if len(q.list) == 0 {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	start := time.Now()
	err := db.cfg.batch(ctx, q.list)
	if db.cfg.onQuery != nil {
		texts, n := make([]string, len(q.list)), 0
		for i, s := range q.list {
			texts[i] = s.SQL
			n += len(s.Args)
		}
		db.report(strings.Join(texts, ";\n"), n, start, err)
	}
	written = err == nil
	return q.failed(err)
}

// RequireChange returns a DB for the same batch whose statements must each change at
// least one row, or Batch returns ErrUnchanged and writes nothing.
func (db *DB) RequireChange() *DB { return db.requireChange(ErrUnchanged) }

func (db *DB) requireChange(kind error) *DB {
	own := *db
	own.batch = &batch{must: kind}
	if db.batch != nil {
		own.batch.batchQueue = db.batch.batchQueue
	}
	return &own
}

// ofRow is db for a statement about one row found by its key, which in a batch
// has to be there.
func (db *DB) ofRow(m *model) *DB {
	switch {
	case db.batch == nil:
		return db
	case m.version >= 0:
		return db.requireChange(ErrStale)
	}
	return db.requireChange(ErrUnchanged)
}

func (b *batch) usable() error {
	if b.batchQueue == nil {
		return errMust
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.over()
}

func (b *batchQueue) over() error {
	if b.ended {
		return errBatchOver
	}
	return nil
}

func (b *batchQueue) end() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.ended = true
}

// add keeps a statement, and after one that must change a row a query that fails
// when it did not, which makes D1 undo the batch.
func (b *batch) add(q string, values []any) (sql.Result, error) {
	if err := b.usable(); err != nil {
		return nil, err
	}
	if b.must != nil && !countsChanges(q) {
		return nil, errMustRead
	}
	for i, v := range values {
		if raw, ok := v.([]byte); ok {
			values[i] = slices.Clone(raw)
		}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.over(); err != nil {
		return nil, err
	}
	b.list = append(b.list, BatchStatement{SQL: q, Args: values})
	b.sent++
	if b.must == nil {
		return batchResult(0), nil
	}
	b.list = append(b.list, BatchStatement{SQL: "SELECT CASE WHEN changes() = 0 THEN json_extract('{}', '" + batchTag + strconv.Itoa(len(b.batchQueue.must)) + "') END"})
	b.batchQueue.must = append(b.batchQueue.must, mustRow{kind: b.must, at: b.sent})
	return batchResult(1), nil
}

// countsChanges reports whether q sets SQLite's changes(), which otherwise still has
// the number of the statement before it.
func countsChanges(q string) bool {
	word, _ := nextWord(D1, q)
	switch strings.ToUpper(word) {
	case "INSERT", "UPDATE", "DELETE", "REPLACE":
		return true
	case "WITH":
		return (&DB{dialect: D1, cfg: &config{readOnly: true}}).readOnlyErr(q) != nil
	}
	return false
}

func (b *batchQueue) failed(err error) error {
	if err == nil {
		return nil
	}
	if _, msg, ok := strings.Cut(err.Error(), d1ErrorTag); ok {
		_, after, _ := strings.Cut(msg, "'"+batchTag)
		number, _, found := strings.Cut(after, "'")
		if n, bad := strconv.Atoi(number); found && bad == nil && n >= 0 && n < len(b.must) {
			return &dbError{err: fmt.Errorf("%w (statement %d of the batch)", b.must[n].kind, b.must[n].at), kind: err, d1: true}
		}
	}
	return d1Error(err)
}
