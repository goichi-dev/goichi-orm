package orm

import (
	"database/sql"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"uuid"
)

var uuidType = reflect.TypeFor[uuid.UUID]()

// uuidValues writes the UUIDs among values as text, which every driver takes,
// and refuses one that was never set: it would be stored as
// 00000000-0000-0000-0000-000000000000.
func uuidValues(values []any) ([]any, error) {
	out, copied := values, false
	for i, v := range values {
		var text any
		unset := false
		switch u := v.(type) {
		case uuid.UUID:
			unset = u == uuid.Nil()
			text = u.String()
		case *uuid.UUID:
			if u != nil {
				unset = *u == uuid.Nil()
				text = u.String()
			}
		case sql.Null[uuid.UUID]:
			if u.Valid {
				unset = u.V == uuid.Nil()
				text = u.V.String()
			}
		case []uuid.UUID:
			unset = slices.Contains(u, uuid.Nil())
			list := make([]string, len(u))
			for j, item := range u {
				list[j] = item.String()
			}
			text = list
		default:
			continue
		}
		if unset {
			return nil, fmt.Errorf("orm: value %d is a UUID that is not set; NULL is a nil *uuid.UUID", i+1)
		}
		if !copied {
			out, copied = append([]any(nil), values...), true
		}
		out[i] = text
	}
	return out, nil
}

// isUUID reports whether t is uuid.UUID or a type like it from another package.
func isUUID(t reflect.Type) bool {
	return t.Kind() == reflect.Array && t.Len() == 16 && t.Elem().Kind() == reflect.Uint8 && t.Name() == "UUID"
}

func isUUIDKey(t reflect.Type, sqlType string) bool {
	return isUUID(t) || (t.Kind() == reflect.String && strings.EqualFold(sqlType, "uuid"))
}

func setNewUUID(f reflect.Value) {
	u := uuid.NewV7()
	if f.Kind() == reflect.String {
		f.SetString(u.String())
		return
	}
	reflect.Copy(f, reflect.ValueOf(u))
}
