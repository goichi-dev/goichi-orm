package orm

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// fieldTag is what the orm, db and gorm tags of a field say together.
type fieldTag struct {
	name     string
	tagged   bool
	skip     bool
	pk       bool
	readOnly bool
	omitZero bool
	notNull  bool
	version  bool
	json     bool
	typ      string
	size     string
	def      string
	uniques  []uniqueTag
	indexes  []indexTag

	serializer string
}

type uniqueTag struct {
	group    string
	opaque   bool
	priority int
}

type indexTag struct {
	group    string
	priority int
	method   string
	opaque   bool
}

// readTag reads `orm:"name,option,..."`. The db tag, which sqlx reads too, has
// the same form and adds to it; the gorm tag fills in what neither says. In
// the orm tag the name may be left out, so `orm:"pk"` is an option; a column
// with the name of an option is named in the db tag.
func readTag(f reflect.StructField) (fieldTag, error) {
	var t fieldTag
	own, hasOwn := f.Tag.Lookup("orm")
	db, hasDB := f.Tag.Lookup("db")
	t.tagged = hasOwn || hasDB
	if own == "-" || (!hasOwn && db == "-") {
		t.skip = true
		return t, nil
	}
	if hasOwn {
		parts, err := splitTag(own)
		if err != nil {
			return t, err
		}
		var probe fieldTag
		if known, _ := probe.option(parts[0]); known {
			parts = append([]string{""}, parts...)
		}
		if strings.ContainsAny(parts[0], "=(); ") {
			return t, fmt.Errorf("unknown orm tag option %q", parts[0])
		}
		t.name = parts[0]
		if err := t.options("orm", parts[1:]); err != nil {
			return t, err
		}
	}
	if hasDB && db != "-" {
		parts, err := splitTag(db)
		if err != nil {
			return t, err
		}
		if t.name == "" {
			t.name = parts[0]
		}
		if err := t.options("db", parts[1:]); err != nil {
			return t, err
		}
	}
	t.readGORM(f)
	if t.serializer != "" {
		return t, fmt.Errorf("GORM serializer %q is not supported; json is", t.serializer)
	}
	if t.name == "" {
		t.name = snakeCase(f.Name)
	}
	return t, nil
}

func (t *fieldTag) options(tag string, opts []string) error {
	for _, opt := range opts {
		if opt == "" {
			continue
		}
		known, err := t.option(opt)
		if err != nil {
			return err
		}
		if !known {
			return fmt.Errorf("unknown %s tag option %q", tag, opt)
		}
	}
	return nil
}

func (t *fieldTag) option(opt string) (known bool, err error) {
	k, v, hasValue := strings.Cut(opt, "=")
	v = strings.TrimSpace(v)
	switch k = strings.TrimSpace(k); k {
	case "pk", "readonly", "omitzero", "notnull", "version", "json":
		if hasValue {
			return true, fmt.Errorf("tag option %s takes no value", k)
		}
	case "type", "size", "default":
		if v == "" {
			if k == "default" {
				return true, errors.New("tag option default needs the SQL value, as in default=0; to let the database fill a zero value use omitzero")
			}
			return true, fmt.Errorf("tag option %s needs a value", k)
		}
	case "unique", "index":
		if hasValue && v == "" {
			return true, fmt.Errorf("tag option %s= needs the name of the index", k)
		}
	default:
		return false, nil
	}
	switch k {
	case "pk":
		t.pk = true
	case "readonly":
		t.readOnly = true
	case "omitzero":
		t.omitZero = true
	case "notnull":
		t.notNull = true
	case "version":
		t.version = true
	case "json":
		t.json = true
	case "type":
		t.typ = v
	case "size":
		if n, err := strconv.Atoi(v); err != nil || n <= 0 {
			return true, fmt.Errorf("tag option size=%s is not a positive number", v)
		}
		t.size = v
	case "default":
		t.def = v
	case "unique":
		t.uniques = append(t.uniques, uniqueTag{group: v})
	case "index":
		t.indexes = append(t.indexes, indexTag{group: v})
	}
	return true, nil
}

func (t *fieldTag) readGORM(f reflect.StructField) {
	for part := range strings.SplitSeq(f.Tag.Get("gorm"), ";") {
		k, v, hasValue := strings.Cut(strings.TrimSpace(part), ":")
		v = strings.TrimSpace(v)
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "-":
			if !t.tagged && (!hasValue || v == "all") {
				t.skip = true
			}
		case "column":
			if t.name == "" {
				t.name = v
			}
		case "primarykey", "primary_key":
			t.pk = true
		case "->":
			t.readOnly = true
		case "serializer":
			if strings.EqualFold(v, "json") {
				t.json = true
			} else {
				t.serializer = v
			}
		case "not null":
			t.notNull = true
		case "type":
			if t.typ == "" {
				t.typ = v
			}
		case "size":
			if t.size == "" {
				t.size = v
			}
		case "default":
			if t.def == "" {
				t.def = v
			}
		case "unique":
			t.uniques = append(t.uniques, uniqueTag{})
		case "uniqueindex":
			group, rest, _ := strings.Cut(v, ",")
			lower := strings.ToLower(rest)
			t.uniques = append(t.uniques, uniqueTag{
				group:  strings.TrimSpace(group),
				opaque: strings.Contains(lower, "where:") || strings.Contains(lower, "expression:"),
			})
		case "index":
			t.readGORMIndex(v)
		}
	}
}

// readGORMIndex reads GORM's index:name,option:value,... An index with
// unique is a unique key. priority orders the columns of a composite index
// (GORM's default is 10); type is the index method. Anything else, such as
// where, expression, class, sort or length, makes the index one this package
// only checks by name.
func (t *fieldTag) readGORMIndex(v string) {
	group, rest, _ := strings.Cut(v, ",")
	ix := indexTag{group: strings.TrimSpace(group), priority: 10}
	unique := false
	for opt := range strings.SplitSeq(rest, ",") {
		k, val, _ := strings.Cut(strings.TrimSpace(opt), ":")
		val = strings.TrimSpace(val)
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "":
		case "unique":
			unique = true
		case "priority":
			n, err := strconv.Atoi(val)
			if err != nil {
				ix.opaque = true
				continue
			}
			ix.priority = n
		case "type":
			ix.method = strings.ToLower(val)
			if ix.method == "" || strings.Trim(ix.method, "abcdefghijklmnopqrstuvwxyz_") != "" {
				ix.opaque = true
			}
		default:
			ix.opaque = true
		}
	}
	if unique {
		t.uniques = append(t.uniques, uniqueTag{group: ix.group, opaque: ix.opaque || ix.method != "", priority: ix.priority})
		return
	}
	t.indexes = append(t.indexes, ix)
}

// errHidden is for an orm tag on a field reflection cannot set, which would
// otherwise do nothing.
var errHidden = errors.New("has an orm tag but is not exported")

// splitTag splits at commas outside parentheses and quotes, so numeric(10,2)
// and 'a,b' stay whole.
func splitTag(s string) ([]string, error) {
	var parts []string
	depth, start, quoted := 0, 0, false
	for i := range len(s) {
		switch c := s[i]; {
		case c == '\'':
			quoted = !quoted
		case quoted:
		case c == '(':
			depth++
		case c == ')':
			depth--
			if depth < 0 {
				return nil, fmt.Errorf("tag %q closes a parenthesis it did not open", s)
			}
		case c == ',' && depth == 0:
			parts = append(parts, strings.TrimSpace(s[start:i]))
			start = i + 1
		}
	}
	if quoted || depth != 0 {
		return nil, fmt.Errorf("tag %q has an open quote or parenthesis", s)
	}
	return append(parts, strings.TrimSpace(s[start:])), nil
}
