package orm

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"
)

var (
	errNullZeroKey = errors.New("nullzero writes NULL for a zero value, which a pk, version or notnull column cannot hold")
	errNullableKey = errors.New("nullable is for a column that can be NULL, which a pk, version or notnull column cannot be")
	errNullBoth    = errors.New("nullzero writes NULL for a zero value and nullable writes the value itself; take one of them")
	errNullRead    = errors.New("tag option nullread is called nullable since v0.13.0; it does the same")
)

// nullDest reads a column into a field tagged nullable or nullzero, where NULL is the zero value.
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
		return "nullable"
	}
	return "nullzero"
}

// writesNull reports whether the zero value of the field is written as NULL.
func (t *fieldTag) writesNull() bool { return t.nullZero && !t.keepZero }

func (t *fieldTag) nullKeyErr() error {
	if t.keepZero {
		return errNullableKey
	}
	return errNullZeroKey
}

// allNullable reads `_ struct{} `orm:"nullable"`, which makes every column of a struct NULL-able.
func allNullable(t reflect.Type) (bool, error) {
	all := false
	for i := range t.NumField() {
		f := t.Field(i)
		tag, ok := f.Tag.Lookup("orm")
		if f.Name != "_" || !ok {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(tag), "nullable") {
			return false, fmt.Errorf("orm: %s: the tag %q of the field _ is for every column, and takes nullable alone", t, tag)
		}
		all = true
	}
	return all, nil
}

// inherit makes a field nullable as every column of its struct, but for one that says
// otherwise or cannot be: a key, a version, notnull, nullzero, JSON, a pointer.
func (t *fieldTag) inherit(all bool, typ reflect.Type) {
	if !all || t.nullZero {
		return
	}
	t.nullZero, t.keepZero, t.allNull = true, true, true
	if t.checkNullZero(typ) != nil {
		t.never()
	}
}

func (t *fieldTag) never() { t.nullZero, t.keepZero, t.allNull = false, false, false }

// checkNullZero refuses nullzero and nullable where NULL has a meaning already or can never be.
func (t *fieldTag) checkNullZero(typ reflect.Type) error {
	switch {
	case !t.nullZero:
		return nil
	case t.pk || t.version || t.notNull:
		return t.nullKeyErr()
	case t.json || isJSON(typ):
		return fmt.Errorf("%s is not for JSON; make the field a pointer", t.nullTag())
	case slices.Contains(nullableKinds, typ.Kind()) || valueType(typ) != typ:
		return fmt.Errorf("%s is for a field that cannot be NULL by itself, and %s can; take the option out", t.nullTag(), typ)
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
// is NULL in the database, and nothing equals NULL, or nullable, where NULL reads the same.
func (c *column) checkZeros(cd cond, items []any) error {
	if cd.text != " = ?" && cd.text != " <> ?" && cd.text != " IN (?)" && cd.text != " NOT IN (?)" {
		return nil
	}
	if slices.ContainsFunc(items, c.isNullZero) {
		if c.tag.keepZero {
			why := "tagged nullable"
			if c.tag.allNull {
				why = "nullable as every column of its struct; tag it notnull if it never is"
			}
			return fmt.Errorf("orm: column %[1]s is %[2]s, so a row with NULL reads as the zero value too and Eq, NotEq, In and NotIn would miss it; write Where(\"%[1]s = ? OR %[1]s IS NULL\", v), or Where(\"%[1]s = ?\", v) for the rows without NULL", cd.column, why)
		}
		return fmt.Errorf("orm: column %s is tagged nullzero, so its zero value is NULL, which nothing equals; use IsNull or IsNotNull", cd.column)
	}
	return nil
}
