package itest

import (
	"context"
	"database/sql"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

func TestServerVersion(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, _ orm.Dialect) {
		var v string
		if err := sqlDB.QueryRowContext(context.Background(), "SELECT version()").Scan(&v); err != nil {
			t.Fatal(err)
		}
		t.Logf("server version: %s", v)
	})
}
