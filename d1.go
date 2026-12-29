package orm

import (
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	d1Params   = 100
	d1MaxValue = 2_000_000
	maxSafeInt = 1<<53 - 1
	d1ErrorTag = "D1_ERROR: "
	d1ListHint = "for a list write IN (SELECT value FROM json_each(?)) and give it as orm.NewJSON(list)"
)

var (
	d1Refused = []string{checkFailed, "NOT NULL constraint failed: ", "cannot store ", "datatype mismatch", "string or blob too big", "LIKE or GLOB pattern too complex"}

	errD1Tx = errors.New("orm: D1 has no transactions; write with Batch, and InsertAll and UpsertAll write all of their rows or none by themselves")
)

func errD1Migrate(what string) error {
	return fmt.Errorf("orm: %s needs transactions, which D1 does not have; save what Draft writes as a file for wrangler d1 migrations", what)
}

// d1Values refuses what D1 would change without an error on the way through
// JavaScript: integers above 2^53, infinite numbers and text that is not UTF-8.
func d1Values(values []any) ([]any, error) {
	if len(values) > d1Params {
		return nil, fmt.Errorf("orm: the statement has %d values and D1 takes %d; %s", len(values), d1Params, d1ListHint)
	}
	out := make([]any, len(values))
	for i, v := range values {
		held, err := d1Value(v)
		if err != nil {
			return nil, fmt.Errorf("orm: value %d %w", i+1, err)
		}
		out[i] = held
	}
	return out, nil
}

func d1Value(v any) (driver.Value, error) {
	held, err := driver.DefaultParameterConverter.ConvertValue(v)
	if err != nil {
		return nil, fmt.Errorf("cannot be sent: %w", err)
	}
	switch x := held.(type) {
	case int64:
		if !safeInt(x) {
			return nil, valueErr(errors.New("is an integer above 2^53, which D1 rounds; keep it as text"))
		}
	case float64:
		if math.IsInf(x, 0) || math.IsNaN(x) {
			return nil, valueErr(errors.New("is not a finite number, which D1 gives back as NULL"))
		}
	case string:
		if !utf8.ValidString(x) {
			return nil, valueErr(errors.New("is not valid UTF-8, which D1 changes; send it as []byte"))
		}
	case []byte:
		if x == nil {
			return nil, nil
		}
	}
	return held, nil
}

func safeInt(n int64) bool { return n >= -maxSafeInt && n <= maxSafeInt }

// changedNumber reports a number D1 gave back that may not be the one it holds: an
// integer that lost its last digits, or a float its driver made an int64 of.
func changedNumber(v reflect.Value) bool {
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return false
		}
		v = v.Elem()
	}
	switch {
	case v.CanInt():
		return !safeInt(v.Int())
	case v.CanUint():
		return v.Uint() > maxSafeInt
	case v.CanFloat():
		return math.Abs(v.Float()) >= 1<<63
	case v.Kind() == reflect.Struct && v.Type() != timeType && !isJSON(v.Type()):
		if val, ok := v.Interface().(driver.Valuer); ok {
			held, err := val.Value()
			if n := reflect.ValueOf(held); err == nil && (n.CanInt() || n.CanUint() || n.CanFloat()) {
				return changedNumber(n)
			}
		}
	}
	return false
}

func errRounded(column string) error {
	return fmt.Errorf("orm: the number in column %s is above 2^53, and D1 may have changed it; read it with CAST(... AS TEXT) into a string", column)
}

// d1Keys is how many keys Related can ask for beside args, half of the most when
// a Filter in them has values of its own.
func d1Keys(args []any) int {
	n := d1Params
	for _, a := range args {
		if _, ok := asFragment(a); ok {
			n -= d1Params / 2
		} else if items, ok := listItems(a); ok {
			n -= len(items)
		} else {
			n--
		}
	}
	return max(1, n)
}

// d1Error gives the kind of an error of D1, which has only its text.
func d1Error(err error) error {
	if _, ok := errors.AsType[*dbError](err); ok {
		return err
	}
	_, msg, ok := strings.Cut(err.Error(), d1ErrorTag)
	switch {
	case !ok:
		return err
	case strings.HasPrefix(msg, uniqueFailed):
		return &dbError{err: err, kind: ErrDuplicate, d1: true}
	case strings.HasPrefix(msg, "FOREIGN KEY constraint failed"):
		return &dbError{err: err, kind: ErrForeignKey, d1: true}
	case slices.ContainsFunc(d1Refused, func(s string) bool { return strings.HasPrefix(msg, s) }):
		return &dbError{err: err, kind: ErrValue, d1: true}
	}
	return err
}

// insertJSON writes rows that need more values than D1 takes as one JSON text,
// so that one statement writes all of them or none.
func (m *model) insertJSON(b *strings.Builder, row rowAt, n int) (string, error) {
	first := row(0)
	var cols []int
	for _, ci := range m.writes {
		if ci == m.autoPK || !m.leftOut(first, ci) {
			cols = append(cols, ci)
		}
		for i := 1; i < n && ci != m.autoPK; i++ {
			if m.leftOut(row(i), ci) != m.leftOut(first, ci) {
				return "", fmt.Errorf("orm: row %d and row 0 differ in leaving column %s to its DEFAULT, and D1 cannot write both in one statement; give them in two calls", i, m.cols[ci].name)
			}
		}
	}
	if len(cols) == 0 {
		return "", errors.New("orm: the rows have no values to write")
	}
	rows := make([][]any, n)
	binary, plain := make([]bool, len(cols)), make([]bool, len(cols))
	for i := range rows {
		rv := row(i)
		values := make([]any, len(cols))
		for k, ci := range cols {
			if ci != m.autoPK || !m.leftOut(rv, ci) {
				values[k] = m.cols[ci].arg(rv.FieldByIndex(m.cols[ci].index))
			}
		}
		values, err := uuidValues(values)
		if err != nil {
			return "", fmt.Errorf("row %d: %w", i, err)
		}
		if values, err = sqliteValues(values); err != nil {
			return "", fmt.Errorf("row %d: %w", i, err)
		}
		for k, v := range values {
			held, err := d1Value(v)
			if err != nil {
				return "", fmt.Errorf("orm: row %d: column %s %w", i, m.cols[cols[k]].name, err)
			}
			_, isBytes := held.([]byte)
			binary[k] = binary[k] || isBytes
			plain[k] = plain[k] || !isBytes && held != nil
			if binary[k] && plain[k] {
				return "", fmt.Errorf("orm: column %s is []byte in some rows and not in others", m.cols[cols[k]].name)
			}
			values[k] = held
		}
		rows[i] = values
	}
	text := jsonRows(rows)
	if len(text) > d1MaxValue {
		return "", fmt.Errorf("orm: the %d rows take %d bytes and D1 takes %d in one statement; give fewer rows at a time", n, len(text), d1MaxValue)
	}
	b.WriteString("INSERT INTO ")
	b.WriteString(m.quoted.in(D1))
	for k, ci := range cols {
		b.WriteString([...]string{", ", " ("}[btoi(k == 0)])
		b.WriteString(m.cols[ci].quoted.in(D1))
	}
	b.WriteString(") SELECT ")
	for k := range cols {
		if k > 0 {
			b.WriteString(", ")
		}
		if binary[k] {
			fmt.Fprintf(b, "unhex(value->>%d)", k)
		} else {
			fmt.Fprintf(b, "value->>%d", k)
		}
	}
	b.WriteString(" FROM json_each(?) WHERE true")
	return text, nil
}

func jsonRows(rows [][]any) string {
	var b []byte
	for i, values := range rows {
		b = append(b, "[,"[btoi(i > 0)], '[')
		for k, v := range values {
			if k > 0 {
				b = append(b, ',')
			}
			switch x := v.(type) {
			case nil:
				b = append(b, "null"...)
			case int64:
				b = strconv.AppendInt(b, x, 10)
			case float64:
				b = strconv.AppendFloat(b, x, 'g', -1, 64)
			case bool:
				b = strconv.AppendInt(b, int64(btoi(x)), 10)
			case []byte:
				b = append(b, '"')
				b = hex.AppendEncode(b, x)
				b = append(b, '"')
			case string:
				text, _ := json.Marshal(x)
				b = append(b, text...)
			}
		}
		b = append(b, ']')
	}
	return string(append(b, ']'))
}
