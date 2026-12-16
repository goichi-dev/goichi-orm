package orm

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
)

var jsonType = reflect.TypeFor[jsonColumn]()

type jsonColumn interface{ ormJSON() }

// JSON is a column holding V as JSON (jsonb or json on Postgres, JSON on MySQL
// and MariaDB, or text):
//
//	type Visit struct {
//		ID     int64
//		Vitals orm.JSON[Vitals]
//	}
//
// In the JSON of an API it is V alone. NULL is an error; use *JSON[T] for it.
type JSON[T any] struct{ V T }

// NewJSON returns v as a JSON column.
func NewJSON[T any](v T) JSON[T] { return JSON[T]{V: v} }

func (JSON[T]) ormJSON() {}

// Value is V as JSON text.
func (j JSON[T]) Value() (driver.Value, error) {
	b, err := json.Marshal(j.V)
	if err != nil {
		return nil, fmt.Errorf("orm: JSON column: %w", err)
	}
	return string(b), nil
}

// Scan reads a JSON column, replacing V.
func (j *JSON[T]) Scan(src any) error {
	var text []byte
	switch v := src.(type) {
	case string:
		text = []byte(v)
	case []byte:
		text = v
	case nil:
		return fmt.Errorf("orm: NULL in a JSON[%s]; use *JSON", reflect.TypeFor[T]())
	default:
		return fmt.Errorf("orm: cannot read %T into a JSON[%s]", src, reflect.TypeFor[T]())
	}
	var v T
	if err := json.Unmarshal(text, &v); err != nil {
		var field *json.UnmarshalTypeError
		if errors.As(err, &field) && field.Field != "" {
			return fmt.Errorf("orm: field %s of the JSON does not fit %s", field.Field, reflect.TypeFor[T]())
		}
		return fmt.Errorf("orm: the JSON does not fit %s", reflect.TypeFor[T]())
	}
	j.V = v
	return nil
}

// MarshalJSON writes V.
func (j JSON[T]) MarshalJSON() ([]byte, error) { return json.Marshal(j.V) }

// UnmarshalJSON reads V.
func (j *JSON[T]) UnmarshalJSON(b []byte) error { return json.Unmarshal(b, &j.V) }

func isJSON(t reflect.Type) bool { return t.Kind() == reflect.Struct && t.Implements(jsonType) }
