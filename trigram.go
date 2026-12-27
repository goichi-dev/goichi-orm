package orm

import (
	"context"
	"database/sql"
	"errors"
	"slices"
)

const (
	trigram      = "trgm"
	trigramClass = "gin_trgm_ops"
)

// optional reports whether the database may be without the index: a trigram
// index makes a search faster and changes none of its rows, and pg_trgm is an
// extension that not every Postgres has.
func (u *uniqueKey) optional() bool { return slices.Contains(u.methods, trigram) }

// trigramClass is the operator class of pg_trgm as a statement names it, or ""
// where the extension is not enabled or no index of m asks for it.
func (m *model) trigramClass(ctx context.Context, db *DB) (string, error) {
	if db.dialect.kind != kindPostgres || !slices.ContainsFunc(m.indexes, func(u uniqueKey) bool { return u.optional() }) {
		return "", nil
	}
	class, err := Get[string](ctx, db, `SELECT CASE WHEN pg_opclass_is_visible(o.oid) THEN '' ELSE quote_ident(n.nspname) || '.' END || o.opcname
		FROM pg_opclass o JOIN pg_namespace n ON n.oid = o.opcnamespace JOIN pg_am a ON a.oid = o.opcmethod
		WHERE o.opcname = ? AND a.amname = 'gin' ORDER BY pg_opclass_is_visible(o.oid) DESC LIMIT 1`, trigramClass)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return class, err
}

// whereTrigrams keeps a migration file from failing on a database without pg_trgm.
func whereTrigrams(create string) string {
	return "DO $orm$ BEGIN\n  IF EXISTS (SELECT 1 FROM pg_opclass WHERE opcname = '" + trigramClass + "') THEN\n    " + create + ";\n  END IF;\nEND $orm$"
}
