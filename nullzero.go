package orm

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"time"
)

var (
	errNullZeroKey = errors.New("nullzero writes NULL for a zero value, which a pk, version or notnull column cannot hold")
	errNullReadKey = errors.New("nullread is for a column that can be NULL, which a pk, version or notnull column cannot be")
	errNullBoth    = errors.New("nullzero writes NULL for a zero value and nullread writes the value itself; take one of them")
)

// nullDest reads a column into a field tagged nullzero or nullread, where NULL is the zero value.
type nullDest struct {
	to   reflect.Value
	null bool
	text bool
	wall *time.Location
}

func (d *nullDest) Scan(src any) error {
	if src == nil {
		d.to.SetZero()
		return nil
	}
	if d.text {
		return (&timeDest{to: d.to}).Scan(src)
	}
	return sql.ConvertAssign(driver.ScanContext{}, d.to.Addr().Interface(), onClock(src, d.wall))
}

// nullTag is the option a field with nullZero was tagged with.
func (t *fieldTag) nullTag() string {
	if t.keepZero {
		return "nullread"
	}
	return "nullzero"
}

// writesNull reports whether the zero value of the field is written as NULL.
func (t *fieldTag) writesNull() bool { return t.nullZero && !t.keepZero }

func (t *fieldTag) nullKeyErr() error {
	if t.keepZero {
		return errNullReadKey
	}
	return errNullZeroKey
}

// checkNullZero refuses nullzero and nullread where NULL has a meaning already or can never be.
func (t *fieldTag) checkNullZero(typ reflect.Type) error {
	switch {
	case !t.nullZero:
		return nil
	case t.pk || t.version || t.notNull:
		return t.nullKeyErr()
	case t.json || isJSON(typ):
		return fmt.Errorf("%s is not for JSON; make the field a pointer", t.nullTag())
	case slices.Contains(nullableKinds, typ.Kind()) || valueType(typ) != typ:
		return fmt.Errorf("%s is for a field that cannot be NULL by itself, and %s can", t.nullTag(), typ)
	}
	return nil
}

// isZero asks the value itself where it can say, as encoding/json does for its
// omitzero: a time.Time in another zone and a decimal 0.00 are zero too.
func isZero(v any) bool {
	if z, ok := v.(interface{ IsZero() bool }); ok {
		return z.IsZero()
	}
	return reflect.ValueOf(v).IsZero()
}

// isNullZero is isZero for a value of the caller, which may be behind a pointer or in a sql.Null.
func (c *column) isNullZero(v any) bool {
	if !c.tag.nullZero {
		return false
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer && !rv.IsNil() {
		rv = rv.Elem()
	}
	if rv.IsValid() && valueType(rv.Type()) != rv.Type() {
		in, null := keyValue(rv)
		return null || isZero(in)
	}
	return rv.IsValid() && isZero(rv.Interface())
}

// checkZeros refuses Eq and the like with the zero value of a field tagged nullzero, which
// is NULL in the database, and nothing equals NULL, or nullread, where NULL reads the same.
func (c *column) checkZeros(cd cond, items []any) error {
	if cd.text != " = ?" && cd.text != " <> ?" && cd.text != " IN (?)" && cd.text != " NOT IN (?)" {
		return nil
	}
	if slices.ContainsFunc(items, c.isNullZero) {
		if c.tag.keepZero {
			return fmt.Errorf("orm: column %[1]s is tagged nullread, so a row with NULL reads as the zero value too and Eq, NotEq, In and NotIn would miss it; write Where(\"%[1]s = ? OR %[1]s IS NULL\", v), or Where(\"%[1]s = ?\", v) for the rows without NULL", cd.column)
		}
		return fmt.Errorf("orm: column %s is tagged nullzero, so its zero value is NULL, which nothing equals; use Null or NotNull", cd.column)
	}
	return nil
}
