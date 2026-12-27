package orm

import (
	"container/list"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"hash/maphash"
	"reflect"
	"sync"
	"time"
)

const (
	maxCachedSQL = 16 << 10
	seenSlots    = 1024
)

// statements holds the prepared statements of a *sql.DB, the least recently
// used one leaving first.
type statements struct {
	db   *sql.DB
	max  int
	seed maphash.Seed

	mu    sync.Mutex
	items map[statementKey]*list.Element
	order list.List
	seen  [seenSlots]uint64
}

// statementKey is the SQL and the kind of each value. MySQL settles what a
// parameter is at the first run, and reads a value of another kind in a later one
// as that: an emoji after a number became 0, without an error.
type statementKey struct{ query, kinds string }

type statement struct {
	key   statementKey
	stmt  *sql.Stmt
	users int
	out   bool
}

// txStatements are the prepared statements a transaction has taken over.
type txStatements struct {
	mu    sync.Mutex
	items map[*statement]*sql.Stmt
}

// CacheStatements keeps up to n statements prepared on MySQL and MariaDB, where
// every statement with values otherwise costs a round trip to prepare it and one
// to run it. Values are still sent apart from the SQL. A statement is prepared
// when it comes a second time, so SQL that runs once takes no place, and the one
// unused for longest leaves when a new one needs the room. In a transaction only
// statements already prepared outside one are used.
//
// Each connection of the pool prepares its own, so the server holds up to n
// times the open connections, for every pool of every process: keep the sum
// well under its max_prepared_stmt_count (16382 by default). A statement keeps
// the database and sql_mode its connection had when it was prepared, so do not
// use this with USE or SET sql_mode on connections of the pool.
//
// New panics when q is not a *sql.DB (give the DB field of a *sqlx.DB), when n
// is not positive, and for Postgres, where pgx keeps statements itself. Open returns
// an error for the last two.
func CacheStatements(n int) Option {
	return func(c *config) { c.cacheStatements, c.statementLimit = true, n }
}

func checkStatementCache(d Dialect, n int) error {
	switch {
	case d.kind == kindSQLite:
		return errors.New("orm: CacheStatements is for MySQL and MariaDB; SQLite has no round trip to save")
	case d.kind != kindMySQL:
		return errors.New("orm: CacheStatements is for MySQL and MariaDB; on Postgres pgx keeps statements prepared itself")
	case n <= 0:
		return errors.New("orm: CacheStatements needs room for at least one statement")
	}
	return nil
}

func newStatements(q Querier, n int) *statements {
	sqlDB, ok := q.(*sql.DB)
	if !ok {
		panic("orm: CacheStatements needs a *sql.DB")
	}
	return &statements{db: sqlDB, max: n, seed: maphash.MakeSeed(), items: map[statementKey]*list.Element{}}
}

// take returns the prepared statement of q for the caller to release, or nil
// when q is to be sent as it is.
func (s *statements) take(ctx context.Context, q string, kinds []byte, prepare bool) *statement {
	if len(q) > maxCachedSQL {
		return nil
	}
	s.mu.Lock()
	if e, ok := s.items[statementKey{q, string(kinds)}]; ok {
		defer s.mu.Unlock()
		st := e.Value.(*statement)
		if st.stmt == nil {
			return nil
		}
		s.order.MoveToFront(e)
		st.users++
		return st
	}
	if !prepare || !s.again(q, kinds) {
		s.mu.Unlock()
		return nil
	}
	st := &statement{key: statementKey{q, string(kinds)}, users: 1}
	s.items[st.key] = s.order.PushFront(st)
	var unused *sql.Stmt
	if s.order.Len() > s.max {
		unused = s.remove(s.order.Back().Value.(*statement))
	}
	s.mu.Unlock()
	closeStmt(unused)

	stmt, err := s.db.PrepareContext(ctx, q)
	s.mu.Lock()
	if err != nil {
		s.remove(st)
		s.mu.Unlock()
		return nil
	}
	st.stmt = stmt
	s.mu.Unlock()
	return st
}

// again reports whether q came before with values of these kinds, as far as a table of fixed size
// remembers.
func (s *statements) again(q string, kinds []byte) bool {
	h := maphash.String(s.seed, q)*31 + maphash.Bytes(s.seed, kinds)
	slot := &s.seen[h%seenSlots]
	if *slot == h {
		*slot = 0
		return true
	}
	*slot = h
	return false
}

// remove takes st out and returns what to close, nil while st is in use.
func (s *statements) remove(st *statement) *sql.Stmt {
	if st.out {
		return nil
	}
	st.out = true
	s.order.Remove(s.items[st.key])
	delete(s.items, st.key)
	if st.users > 0 {
		return nil
	}
	return st.stmt
}

func (s *statements) release(st *statement) {
	s.mu.Lock()
	st.users--
	var unused *sql.Stmt
	if st.out && st.users == 0 {
		unused = st.stmt
	}
	s.mu.Unlock()
	closeStmt(unused)
}

// refused reports an error that says the server did not run a statement because
// of how it was prepared, so that it can be sent the plain way.
func (s *statements) refused(st *statement, err error) bool {
	switch mysqlNumber(err) {
	case 1243, 1615, 3988:
		s.mu.Lock()
		unused := s.remove(st)
		s.mu.Unlock()
		closeStmt(unused)
		return true
	case 1461:
		s.clear()
		return true
	}
	return false
}

// madeRoom reports whether err says the server holds no more prepared statements
// and those kept here were given up for it.
func (s *statements) madeRoom(err error) bool {
	return s != nil && err != nil && mysqlNumber(err) == 1461 && s.clear()
}

func (s *statements) clear() bool {
	var unused []*sql.Stmt
	s.mu.Lock()
	n := s.order.Len()
	for s.order.Len() > 0 {
		unused = append(unused, s.remove(s.order.Back().Value.(*statement)))
	}
	s.mu.Unlock()
	for _, stmt := range unused {
		closeStmt(stmt)
	}
	return n > 0
}

func closeStmt(stmt *sql.Stmt) {
	if stmt != nil {
		_ = stmt.Close()
	}
}

func (t *txStatements) of(ctx context.Context, tx *sql.Tx, st *statement) *sql.Stmt {
	t.mu.Lock()
	defer t.mu.Unlock()
	stmt, ok := t.items[st]
	if !ok {
		stmt = tx.StmtContext(ctx, st.stmt)
		if t.items == nil {
			t.items = map[*statement]*sql.Stmt{}
		}
		t.items[st] = stmt
	}
	return stmt
}

func (t *txStatements) forget(st *statement) {
	t.mu.Lock()
	delete(t.items, st)
	t.mu.Unlock()
}

func (db *DB) prepared(ctx context.Context, q string, values []any) (*statement, *sql.Stmt, []any) {
	if db.stmts == nil || len(values) == 0 {
		return nil, nil, values
	}
	var buf [64]byte
	values, kinds, ok := valueKinds(values, buf[:0])
	if !ok {
		return nil, nil, values
	}
	st := db.stmts.take(ctx, q, kinds, !db.inTx)
	switch {
	case st == nil:
		return nil, nil, values
	case !db.inTx:
		return st, st.stmt, values
	}
	return st, db.ended.stmts.of(ctx, db.q.(*sql.Tx), st), values
}

// valueKinds adds a letter for the kind of each value to kinds, and gives the
// values with what each driver.Valuer holds. ok is false for a value it does not
// know, which goes without a kept statement.
func valueKinds(values []any, kinds []byte) (out []any, _ []byte, ok bool) {
	out = values
	for i, v := range values {
		if val, isValuer := v.(driver.Valuer); isValuer {
			var held any
			if rv := reflect.ValueOf(v); rv.Kind() != reflect.Pointer || !rv.IsNil() {
				var err error
				if held, err = val.Value(); err != nil {
					return values, nil, false
				}
			}
			if &out[0] == &values[0] {
				out = append([]any(nil), values...)
			}
			out[i], v = held, held
		}
		k := valueKind(v)
		if k == 0 {
			return values, nil, false
		}
		kinds = append(kinds, k)
	}
	return out, kinds, true
}

func valueKind(v any) byte {
	switch x := v.(type) {
	case nil:
		return 'n'
	case string:
		return textKind(x)
	case []byte:
		if x == nil {
			return 'n'
		}
		return textKind(x) - 'a' + 'A'
	case time.Time:
		return 't'
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Pointer:
		if rv.IsNil() {
			return 'n'
		}
		return valueKind(rv.Elem().Interface())
	case reflect.Bool:
		return 'b'
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return 'i'
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return 'u'
	case reflect.Float32, reflect.Float64:
		return 'f'
	case reflect.String:
		return textKind(rv.String())
	case reflect.Slice:
		if rv.Type().Elem().Kind() != reflect.Uint8 {
			return 0
		}
		if rv.IsNil() {
			return 'n'
		}
		return textKind(rv.Bytes()) - 'a' + 'A'
	}
	return 0
}

// textKind tells texts apart that MySQL reads differently where it wants a number
// or a time, as it settles that from the first one too.
func textKind[T string | []byte](s T) byte {
	if len(s) == 0 {
		return 'e'
	}
	digits, dots, first := 0, 0, 0
	if s[0] == '-' || s[0] == '+' {
		first = 1
	}
	for i := first; i < len(s); i++ {
		switch {
		case isDigit(s[i]):
			digits++
		case s[i] == '.':
			dots++
		}
	}
	number := digits > 0 && digits+dots+first == len(s)
	switch c := s[0]; {
	case number && dots == 0 && digits <= 18:
		return 'd'
	case number && dots <= 1:
		return 'm'
	case isDigit(c), first == 1, c == '.', c <= ' ':
		return 'p'
	}
	return 's'
}

// plain finishes the use of st and reports whether the statement must be sent
// again without it.
func (db *DB) plain(st *statement, err error) bool {
	db.stmts.release(st)
	if err == nil {
		return false
	}
	if db.inTx {
		db.ended.stmts.forget(st)
	}
	return db.stmts.refused(st, err)
}

func (db *DB) queryContext(ctx context.Context, q string, values []any) (*sql.Rows, error) {
	if db.stmts == nil {
		return db.q.QueryContext(ctx, q, values...)
	}
	st, stmt, values := db.prepared(ctx, q, values)
	if st != nil {
		rows, err := stmt.QueryContext(ctx, values...)
		if !db.plain(st, err) {
			return rows, err
		}
	}
	rows, err := db.q.QueryContext(ctx, q, values...)
	if db.stmts.madeRoom(err) {
		return db.q.QueryContext(ctx, q, values...)
	}
	return rows, err
}

func (db *DB) execContext(ctx context.Context, q string, values []any) (sql.Result, error) {
	if db.stmts == nil {
		return db.q.ExecContext(ctx, q, values...)
	}
	st, stmt, values := db.prepared(ctx, q, values)
	if st != nil {
		res, err := stmt.ExecContext(ctx, values...)
		if !db.plain(st, err) {
			return res, err
		}
	}
	res, err := db.q.ExecContext(ctx, q, values...)
	if db.stmts.madeRoom(err) {
		return db.q.ExecContext(ctx, q, values...)
	}
	return res, err
}
