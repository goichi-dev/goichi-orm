package itest

import (
	"context"
	"database/sql"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type zeroByte struct {
	ID   int64
	Name string `orm:"size=50"`
}

func (zeroByte) TableName() string { return "orm_zero_byte" }

// TestZeroByteSearch looks for text with a zero byte, which SQLite takes for the
// end of a LIKE pattern: "%" and that found every row.
func TestZeroByteSearch(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_zero_byte")
		zeroByteSearch(t, db)
	})
}

func TestZeroByteSearchSQLite(t *testing.T) {
	db, _ := emptySQLite(t, keysOn)
	zeroByteSearch(t, db)
}

func zeroByteSearch(t *testing.T, db *orm.DB) {
	ctx := context.Background()
	if err := orm.AutoMigrate(ctx, db, zeroByte{}); err != nil {
		t.Fatal(err)
	}
	if err := orm.InsertAll(ctx, db, []zeroByte{{Name: "ann"}, {Name: "bob"}}); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"\x00", "a\x00", "ann\x00", "\x00ann"} {
		var has, starts orm.Filter
		has.Contains("name", text)
		starts.StartsWith("name", text)
		for _, f := range []orm.Filter{has, starts} {
			if n, err := orm.Count[zeroByte](ctx, db, f); n != 0 {
				t.Errorf("%q found %d rows, %v", text, n, err)
			}
			if n, err := orm.DeleteWhere[zeroByte](ctx, db, "?", f); n != 0 {
				t.Errorf("%q deleted %d rows, %v", text, n, err)
			}
		}
	}
	if n, err := orm.Count[zeroByte](ctx, db); n != 2 || err != nil {
		t.Errorf("%d rows are left, %v", n, err)
	}
}
