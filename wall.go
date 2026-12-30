package orm

import (
	"database/sql"
	"database/sql/driver"
	"reflect"
	"time"
)

// wallDest reads a timestamp without a time zone as the clock of loc.
type wallDest struct {
	to  reflect.Value
	loc *time.Location
}

func (d *wallDest) Scan(src any) error {
	return sql.ConvertAssign(driver.ScanContext{}, d.to.Addr().Interface(), onClock(src, d.loc))
}

// onClock keeps what the clock shows and says that it hangs in loc.
func onClock(src any, loc *time.Location) any {
	t, ok := src.(time.Time)
	if !ok || loc == nil {
		return src
	}
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), loc)
}

// wallColumns tells which columns are timestamps without a time zone, and is nil
// when none is or they are read as the driver gives them.
func (db *DB) wallColumns(rows *sql.Rows) ([]bool, error) {
	if db.cfg == nil || db.cfg.wall == nil {
		return nil, nil
	}
	types, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}
	var on []bool
	for i, t := range types {
		if t.DatabaseTypeName() != "TIMESTAMP" {
			continue
		}
		if on == nil {
			on = make([]bool, len(types))
		}
		on[i] = true
	}
	return on, nil
}
