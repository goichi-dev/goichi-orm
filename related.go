package orm

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
)

const maxRelatedKeys = 10000

var errNotAsked = errors.New("orm: a related row has a key that was not asked for; check both key functions and the IN condition, and whether the column ignores case")

// Related reads the rows that belong to a list already read, with one query
// instead of one for each row, and groups them by the key they share. The keys
// take the last placeholder, after args:
//
//	orders, err := orm.Related(ctx, db, visits,
//		func(v Visit) int64 { return v.ID },
//		func(o Order) int64 { return o.VisitID },
//		"SELECT * FROM orders WHERE status = ? AND visit_id IN (?) ORDER BY id", "paid")
//	for _, v := range visits {
//		show(v, orders[v.ID])
//	}
//
// Rows of one key keep the order of the query. An empty list asks nothing. A
// LIMIT counts the rows of every key together. More than 10,000 keys are asked
// for in several queries; run it in a transaction if they must see the same
// moment.
func Related[P, T any, K comparable](ctx context.Context, db *DB, of []P, key func(P) K, rowKey func(T) K, query constSQL, args ...any) (map[K][]T, error) {
	out := make(map[K][]T, len(of))
	err := related(ctx, db, of, key, rowKey, query, args, func(k K, v T) error {
		out[k] = append(out[k], v)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// RelatedOne is Related for rows that are one of their kind, such as the patient
// of each visit. Two rows with the same key are an error. A key without a row is
// not in the map.
func RelatedOne[P, T any, K comparable](ctx context.Context, db *DB, of []P, key func(P) K, rowKey func(T) K, query constSQL, args ...any) (map[K]T, error) {
	out := make(map[K]T, len(of))
	err := related(ctx, db, of, key, rowKey, query, args, func(k K, v T) error {
		if _, ok := out[k]; ok {
			return errors.New("orm: RelatedOne found two rows with the same key; use Related, or narrow the condition")
		}
		out[k] = v
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func related[P, T any, K comparable](ctx context.Context, db *DB, of []P, key func(P) K, rowKey func(T) K, query constSQL, args []any, add func(K, T) error) error {
	if t := reflect.TypeFor[K](); !keyCompares(t) {
		return fmt.Errorf("orm: a related key cannot be %s, which compares more than its value; return the value itself", t)
	}
	asked := make(map[K]struct{}, len(of))
	keys := make([]K, 0, len(of))
	for _, p := range of {
		k := key(p)
		if _, ok := asked[k]; !ok {
			asked[k] = struct{}{}
			keys = append(keys, k)
		}
	}
	most := maxRelatedKeys
	if db.dialect.d1 {
		most = d1Keys(args)
	}
	for part := range slices.Chunk(keys, most) {
		rows, err := Select[T](ctx, db, query, append(slices.Clone(args), part)...)
		if err != nil {
			return err
		}
		for _, v := range rows {
			k := rowKey(v)
			if _, ok := asked[k]; !ok {
				return errNotAsked
			}
			if err := add(k, v); err != nil {
				return err
			}
		}
		ctx = context.WithValue(ctx, repeatKey{}, nil)
	}
	return nil
}

// keyCompares tells whether == on t means the same value: not for a pointer or
// an interface, nor for what holds one, such as time.Time with its zone.
func keyCompares(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Chan, reflect.UnsafePointer:
		return false
	case reflect.Array:
		return keyCompares(t.Elem())
	case reflect.Struct:
		for f := range t.Fields() {
			if !keyCompares(f.Type) {
				return false
			}
		}
	}
	return true
}
