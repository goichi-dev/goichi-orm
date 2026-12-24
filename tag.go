package orm

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

var (
	// errHidden is for an orm tag on a field reflection cannot set, which would
	// otherwise do nothing.
	errHidden = errors.New("has an orm tag but is not exported")
	// indexTypes are the index methods an orm tag takes: those built into
	// Postgres, MySQL's fulltext and spatial, ngram (a MySQL fulltext index
	// that splits text without spaces, such as Thai, into pieces of two
	// characters), and those of common Postgres extensions (bloom, pgvector's
	// hnsw and ivfflat, rum). trgm is a gin index with the operator class of pg_trgm.
	indexTypes = []string{"btree", "hash", "gin", "gist", "spgist", "brin", "fulltext", "ngram", "spatial", "bloom", "hnsw", "ivfflat", "rum", trigram}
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
	comment  string
	oneOf    []string
	enum     []string
	refs     []refTag
	onDelete string
	check    string
	chkName  string
	uniques  []uniqueTag
	indexes  []indexTag

	serializer string
}

type uniqueTag struct {
	group    string
	opaque   bool
	priority int
	pos      int
	desc     bool
}

type indexTag struct {
	group    string
	priority int
	pos      int
	desc     bool
	methods  []string
	gorm     bool
	trgm     string // the column of GORM's expression:<column> gin_trgm_ops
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
	for i, ix := range t.indexes {
		if ix.trgm != "" && !strings.EqualFold(ix.trgm, t.name) {
			t.indexes[i].opaque = true
		}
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
	var (
		pos     int
		desc    bool
		methods []string
	)
	k, v, hasValue := strings.Cut(opt, "=")
	v = strings.TrimSpace(v)
	switch k = strings.TrimSpace(k); k {
	case "comment":
		if !hasValue {
			return false, nil
		}
		t.comment, err = unquoteComment(v)
		return true, err
	case "oneof", "enum":
		if !hasValue {
			return false, nil
		}
		values, err := readValues(k, v)
		if k == "oneof" {
			t.oneOf = values
		} else {
			t.enum = values
		}
		return true, err
	case "references":
		if !hasValue {
			return false, nil
		}
		ref, err := readReference(v)
		t.refs = append(t.refs, ref)
		return true, err
	case "check":
		if !hasValue {
			return false, nil
		}
		if v == "" {
			return true, errors.New("tag option check needs a condition, as in check=days >= 0")
		}
		t.check = v
		return true, nil
	case "ondelete":
		if !hasValue {
			return false, nil
		}
		if t.onDelete = onDeletes[strings.ToLower(v)]; t.onDelete == "" {
			return true, fmt.Errorf("tag option ondelete=%s is not cascade, setnull or restrict", v)
		}
		return true, nil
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
		if hasValue {
			if v, pos, desc, methods, err = indexRef(k, v); err != nil {
				return true, err
			}
			if k == "unique" && slices.ContainsFunc(methods, func(m string) bool { return m != "btree" }) {
				return true, fmt.Errorf("tag option unique=%s: a unique index is a btree; %s indexes cannot be unique", v, strings.Join(methods, ", "))
			}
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
		t.uniques = append(t.uniques, uniqueTag{group: v, pos: pos, desc: desc})
	case "index":
		t.indexes = append(t.indexes, indexTag{group: v, pos: pos, desc: desc, methods: methods})
	}
	return true, nil
}

// unquoteComment reads the value of comment=: the text itself, or the text in
// single quotes, with a quote in it doubled, when it holds a comma.
func unquoteComment(v string) (string, error) {
	if v == "" {
		return "", errors.New("tag option comment needs a value")
	}
	if v[0] != '\'' {
		return v, nil
	}
	inner, closed := strings.CutSuffix(v[1:], "'")
	if !closed || strings.Contains(strings.ReplaceAll(inner, "''", ""), "'") {
		return "", fmt.Errorf("tag option comment=%s: write a quote inside the quotes twice", v)
	}
	if inner == "" {
		return "", errors.New("tag option comment needs a value")
	}
	return strings.ReplaceAll(inner, "''", "'"), nil
}

// indexRef reads name[:position][:desc|:asc][:type...], the value of index=
// and unique=. The position is where the column goes in the index, from 1;
// columns without one fill the places left in field order. Each type, such as
// gin or fulltext, is an index method; a database takes the first one it has.
// Only known types are taken, so a typo is an error; GORM's type: takes any.
func indexRef(k, v string) (name string, pos int, desc bool, methods []string, err error) {
	fail := func(format string, args ...any) (string, int, bool, []string, error) {
		return "", 0, false, nil, fmt.Errorf("tag option %s=%s: "+format, append([]any{k, v}, args...)...)
	}
	name, rest, more := strings.Cut(v, ":")
	if name = strings.TrimSpace(name); name == "" {
		return fail("needs the name of the index before the colon")
	}
	seenDir := false
	for more {
		var part string
		part, rest, more = strings.Cut(rest, ":")
		part = strings.ToLower(strings.TrimSpace(part))
		switch {
		case part == "desc" || part == "asc":
			if seenDir {
				return fail("gives the direction twice")
			}
			seenDir, desc = true, part == "desc"
		case slices.Contains(indexTypes, part):
			if slices.Contains(methods, part) {
				return fail("gives type %s twice", part)
			}
			methods = append(methods, part)
		default:
			n, err := strconv.Atoi(part)
			switch {
			case err != nil || n < 1:
				return fail("%q is not a position from 1, asc, desc or an index type (%s)", part, strings.Join(indexTypes, ", "))
			case pos != 0:
				return fail("gives the position twice")
			}
			pos = n
		}
	}
	return name, pos, desc, methods, nil
}

func isMethodName(s string) bool {
	return s != "" && s[0] >= 'a' && s[0] <= 'z' && strings.Trim(s, "abcdefghijklmnopqrstuvwxyz0123456789_") == ""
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
		case "comment":
			if t.comment == "" {
				t.comment = v
			}
		case "check":
			if t.check == "" {
				name, cond, named := strings.Cut(v, ",")
				if named && isIdentifier(strings.TrimSpace(name)) {
					t.chkName, v = strings.TrimSpace(name), strings.TrimSpace(cond)
				}
				t.check = v
			}
		case "unique":
			t.uniques = append(t.uniques, uniqueTag{})
		case "uniqueindex":
			t.readGORMIndex(v + ",unique")
		case "index":
			t.readGORMIndex(v)
		}
	}
}

// readGORMIndex reads GORM's index:name,option:value,... An index with
// unique is a unique key. priority orders the columns of a composite index
// (GORM's default is 10); sort is asc or desc; type is the index method and
// class FULLTEXT or SPATIAL the MySQL kind of index. Anything else, such as
// where, an expression other than <column> gin_trgm_ops, another class or length,
// makes the index one this package only checks by name.
func (t *fieldTag) readGORMIndex(v string) {
	group, rest, _ := strings.Cut(v, ",")
	ix := indexTag{group: strings.TrimSpace(group), priority: 10, gorm: true}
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
		case "sort":
			switch strings.ToLower(val) {
			case "asc":
			case "desc":
				ix.desc = true
			default:
				ix.opaque = true
			}
		case "type":
			if m := strings.ToLower(val); isMethodName(m) {
				ix.methods = append(ix.methods, m)
			} else {
				ix.opaque = true
			}
		case "class":
			switch m := strings.ToLower(val); m {
			case "fulltext", "spatial":
				ix.methods = append(ix.methods, m)
			default:
				ix.opaque = true
			}
		case "expression":
			words := strings.Fields(val)
			if len(words) != 2 || !strings.EqualFold(words[1], trigramClass) {
				ix.opaque = true
				continue
			}
			ix.trgm = strings.Trim(words[0], `"`)
		default:
			ix.opaque = true
		}
	}
	if ix.trgm != "" {
		if len(ix.methods) == 1 && ix.methods[0] == "gin" {
			ix.methods = []string{trigram}
		} else {
			ix.opaque = true
		}
	}
	if unique {
		t.uniques = append(t.uniques, uniqueTag{group: ix.group, opaque: ix.opaque || len(ix.methods) > 0, priority: ix.priority, desc: ix.desc})
		return
	}
	t.indexes = append(t.indexes, ix)
}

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
