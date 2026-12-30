package orm

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"slices"
)

var errNullZeroKey = errors.New("nullzero writes NULL for a zero value, which a pk, version or notnull column cannot hold")

// nullDest reads a column into a field tagged nullzero, whose zero value is NULL.
type nullDest struct {
	to   reflect.Value
	null bool
	text bool
}

func (d *nullDest) Scan(src any) error {
	if src == nil {
		d.to.SetZero()
		return nil
	}
	if d.text {
		return (&timeDest{to: d.to}).Scan(src)
	}
	return sql.ConvertAssign(driver.ScanContext{}, d.to.Addr().Interface(), src)
}

// checkNullZero refuses nullzero where NULL has a meaning already or can never be.
func (t *fieldTag) checkNullZero(typ reflect.Type) error {
	switch {
	case !t.nullZero:
		return nil
	case t.pk || t.version || t.notNull:
		return errNullZeroKey
	case t.json || isJSON(typ):
		return errors.New("nullzero is not for JSON; make the field a pointer")
	case slices.Contains(nullableKinds, typ.Kind()) || valueType(typ) != typ:
		return fmt.Errorf("nullzero is for a field that cannot be NULL by itself, and %s can", typ)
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

// checkZeros refuses Eq and the like with the zero value of a field tagged nullzero: it
// is NULL in the database, and nothing equals NULL.
func (c *column) checkZeros(cd cond, items []any) error {
	if cd.text != " = ?" && cd.text != " <> ?" && cd.text != " IN (?)" && cd.text != " NOT IN (?)" {
		return nil
	}
	if slices.ContainsFunc(items, c.isNullZero) {
		return fmt.Errorf("orm: column %s is tagged nullzero, so its zero value is NULL, which nothing equals; use Null or NotNull", cd.column)
	}
	return nil
}
