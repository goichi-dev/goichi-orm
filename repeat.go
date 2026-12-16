package orm

import (
	"context"
	"sync"
)

const maxWatched = 1000

// Repeat is one statement that ran many times under one WatchRepeats context.
type Repeat struct {
	SQL   string
	Count int
}

type repeatKey struct{}

type watched struct {
	mu     sync.Mutex
	counts map[string]int
}

// OnRepeat calls fn when the same statement runs for the limit-th time under one
// WatchRepeats context, the sign of a query inside a loop (N+1): one query with
// IN (?), or InsertAll, would do. fn is called once per statement and context,
// on the caller's goroutine. The values are never included.
func OnRepeat(limit int, fn func(Repeat)) Option {
	if limit < 2 {
		panic("orm: OnRepeat needs a limit of 2 or more")
	}
	return func(c *config) { c.repeatLimit, c.onRepeat = limit, fn }
}

// WatchRepeats returns a context whose statements are counted for OnRepeat. Call
// it once per request, in a middleware; without it nothing is counted.
func WatchRepeats(ctx context.Context) context.Context {
	return context.WithValue(ctx, repeatKey{}, &watched{counts: map[string]int{}})
}

func (db *DB) countRepeat(ctx context.Context, q string) {
	if db.cfg.onRepeat == nil {
		return
	}
	w, ok := ctx.Value(repeatKey{}).(*watched)
	if !ok {
		return
	}
	w.mu.Lock()
	n := w.counts[q]
	if n > 0 || len(w.counts) < maxWatched {
		n++
		w.counts[q] = n
	}
	w.mu.Unlock()
	if n == db.cfg.repeatLimit {
		db.cfg.onRepeat(Repeat{SQL: q, Count: n})
	}
}
