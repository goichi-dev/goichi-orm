package orm

import (
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"
)

var (
	models      sync.Map
	tablerType  = reflect.TypeFor[tabler]()
	indexerType = reflect.TypeFor[indexer]()
)

type tabler interface{ TableName() string }

type indexer interface{ Indexes() []Index }

// Index declares a unique index of a struct's table, for indexes that tags
// cannot describe: on LOWER or UPPER of a column, or partial (Postgres). The
// struct returns them from an Indexes() []orm.Index method, and Upsert can
// target one by name with OnConflictIndex.
type Index struct {
	name  string
	parts []Part
	where string
}

// Part is one key part of an Index: a column, or LOWER / UPPER of one.
type Part struct {
	col string
	fn  string
}

// Col is a plain column of an Index.
func Col(name string) Part { return Part{col: name} }

// Lower is LOWER(column) in an Index.
func Lower(name string) Part { return Part{col: name, fn: "lower"} }

// Upper is UPPER(column) in an Index.
func Upper(name string) Part { return Part{col: name, fn: "upper"} }

// UniqueIndex declares a unique index named name over parts.
func UniqueIndex(name string, parts ...Part) Index {
	return Index{name: name, parts: parts}
}

// Where makes the index partial: it covers only rows matching predicate, as
// written in the CREATE INDEX, a constant. Partial indexes exist on Postgres only.
func (ix Index) Where(predicate constSQL) Index {
	ix.where = string(predicate)
	return ix
}

type uniqueKey struct {
	name   string
	parts  []keyPart
	where  string
	pk     bool
	opaque bool
}

type keyPart struct {
	col int
	fn  string
}

// Model is the usual start of a table, to embed in a struct: a key the
// database numbers, and the times Insert and Update set.
//
//	type Patient struct {
//		orm.Model
//		Name string
//	}
//
// Unlike gorm.Model it has no DeletedAt: Delete removes the row.
type Model struct {
	ID        int64     `db:"id,pk" json:"id"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

type model struct {
	typ     reflect.Type
	table   string
	cols    []column
	byName  map[string]int
	pk      []int
	autoPK  int
	created int
	updated int
	uniques []uniqueKey
	groups  map[string]int
	writes  []int
	quoted  ident
	head    ident
	err     error
}

type column struct {
	name     string
	index    []int
	pk       bool
	auto     bool
	readOnly bool
	omitZero bool
	quoted   ident
}

type ident struct{ ansi, mysql string }

func modelOf(t reflect.Type) (*model, error) {
	if m, ok := models.Load(t); ok {
		return m.(*model), m.(*model).err
	}
	m := buildModel(t)
	actual, _ := models.LoadOrStore(t, m)
	return actual.(*model), actual.(*model).err
}

func buildModel(t reflect.Type) *model {
	m := &model{typ: t, byName: map[string]int{}, autoPK: -1, created: -1, updated: -1, groups: map[string]int{}}
	if t.Kind() != reflect.Struct {
		m.err = fmt.Errorf("orm: %s is not a struct", t)
		return m
	}
	switch {
	case t.Implements(tablerType):
		m.table = reflect.Zero(t).Interface().(tabler).TableName()
	case reflect.PointerTo(t).Implements(tablerType):
		m.table = reflect.New(t).Interface().(tabler).TableName()
	default:
		m.err = fmt.Errorf("orm: %s needs a TableName() string method", t)
		return m
	}
	if m.table == "" {
		m.err = fmt.Errorf("orm: %s.TableName() is empty", t)
		return m
	}
	m.collect(t, nil)
	if m.err != nil {
		return m
	}
	if len(m.pk) == 0 {
		if i, ok := m.byName["id"]; ok {
			m.cols[i].pk = true
			m.pk = []int{i}
		}
	}
	if len(m.pk) == 0 {
		m.err = fmt.Errorf("orm: %s has no primary key; tag it db:\"name,pk\" or gorm:\"primaryKey\", or name it ID", t)
		return m
	}
	if len(m.pk) == 1 {
		c := &m.cols[m.pk[0]]
		switch t.FieldByIndex(c.index).Type.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			c.auto = true
			m.autoPK = m.pk[0]
		}
	}
	pkKey := uniqueKey{name: "primary key", pk: true}
	for _, ci := range m.pk {
		pkKey.parts = append(pkKey.parts, keyPart{col: ci})
	}
	m.uniques = append([]uniqueKey{pkKey}, m.uniques...)
	if err := m.declaredIndexes(t); err != nil {
		m.err = err
		return m
	}
	for i, c := range m.cols {
		f := t.FieldByIndex(c.index)
		if f.Type != timeType {
			continue
		}
		switch f.Name {
		case "CreatedAt":
			m.created = i
		case "UpdatedAt":
			m.updated = i
		}
	}
	m.prepareSQL()
	return m
}

func (m *model) prepareSQL() {
	m.quoted = newIdent(m.table)
	names := make([]ident, 0, len(m.cols))
	for i := range m.cols {
		c := &m.cols[i]
		c.quoted = newIdent(c.name)
		if !c.readOnly {
			m.writes = append(m.writes, i)
			names = append(names, c.quoted)
		}
	}
	head := func(d Dialect) string {
		cols := make([]string, len(names))
		for i, n := range names {
			cols[i] = n.in(d)
		}
		return "INSERT INTO " + m.quoted.in(d) + " (" + strings.Join(cols, ", ") + ") VALUES "
	}
	m.head = ident{ansi: head(Postgres), mysql: head(MySQL)}
}

func newIdent(name string) ident {
	return ident{ansi: quoteIdent(Postgres, name), mysql: quoteIdent(MySQL, name)}
}

func (n ident) in(d Dialect) string {
	if d.kind == kindMySQL {
		return n.mysql
	}
	return n.ansi
}

func (m *model) collect(t reflect.Type, prefix []int) {
	for i := range t.NumField() {
		f := t.Field(i)
		index := append(append([]int(nil), prefix...), i)
		tag, hasTag := f.Tag.Lookup("db")
		if tag == "-" {
			continue
		}
		if f.Anonymous && !hasTag && f.Type.Kind() == reflect.Struct && f.Type != timeType && !reflect.PointerTo(f.Type).Implements(scannerType) {
			m.collect(f.Type, index)
			continue
		}
		if !f.IsExported() {
			continue
		}
		name := columnName(f, tag)
		if name == "" {
			continue
		}
		c := column{name: name, index: index}
		ci := len(m.cols)
		_, opts, _ := strings.Cut(tag, ",")
		for opt := range strings.SplitSeq(opts, ",") {
			opt = strings.TrimSpace(opt)
			switch {
			case opt == "":
			case opt == "pk":
				c.pk = true
			case opt == "default":
				c.omitZero = true
			case opt == "readonly":
				c.readOnly = true
			case opt == "unique":
				m.addUnique("", ci, false)
			case strings.HasPrefix(opt, "unique="):
				m.addUnique(strings.TrimPrefix(opt, "unique="), ci, false)
			default:
				m.err = fmt.Errorf("orm: %s.%s: unknown db tag option %q", t, f.Name, opt)
				return
			}
		}
		for part := range strings.SplitSeq(f.Tag.Get("gorm"), ";") {
			k, v, _ := strings.Cut(strings.TrimSpace(part), ":")
			switch strings.ToLower(strings.TrimSpace(k)) {
			case "primarykey", "primary_key":
				c.pk = true
			case "->":
				c.readOnly = true
			case "unique":
				m.addUnique("", ci, false)
			case "uniqueindex":
				group, rest, _ := strings.Cut(v, ",")
				lower := strings.ToLower(rest)
				m.addUnique(strings.TrimSpace(group), ci, strings.Contains(lower, "where:") || strings.Contains(lower, "expression:"))
			}
		}
		key := strings.ToLower(name)
		if _, dup := m.byName[key]; dup {
			m.err = fmt.Errorf("orm: %s has two fields for column %s", t, name)
			return
		}
		m.byName[key] = ci
		if c.pk {
			m.pk = append(m.pk, len(m.cols))
		}
		m.cols = append(m.cols, c)
	}
}

func (m *model) addUnique(group string, ci int, opaque bool) {
	if group == "" {
		for _, u := range m.uniques {
			if !opaque && !u.opaque && u.name == "" && len(u.parts) == 1 && u.parts[0].col == ci {
				return
			}
		}
		m.uniques = append(m.uniques, uniqueKey{parts: []keyPart{{col: ci}}, opaque: opaque})
		return
	}
	key := strings.ToLower(group)
	if i, ok := m.groups[key]; ok {
		m.uniques[i].parts = append(m.uniques[i].parts, keyPart{col: ci})
		m.uniques[i].opaque = m.uniques[i].opaque || opaque
		return
	}
	m.groups[key] = len(m.uniques)
	m.uniques = append(m.uniques, uniqueKey{name: group, parts: []keyPart{{col: ci}}, opaque: opaque})
}

func (m *model) declaredIndexes(t reflect.Type) error {
	var list []Index
	switch {
	case t.Implements(indexerType):
		list = reflect.Zero(t).Interface().(indexer).Indexes()
	case reflect.PointerTo(t).Implements(indexerType):
		list = reflect.New(t).Interface().(indexer).Indexes()
	}
	table := m.table[strings.LastIndexByte(m.table, '.')+1:]
	for i := range m.uniques {
		u := &m.uniques[i]
		if u.name != "" || u.pk {
			continue
		}
		names := make([]string, len(u.parts))
		for j, p := range u.parts {
			names[j] = m.cols[p.col].name
		}
		u.name = table + "_" + strings.Join(names, "_") + "_idx"
	}
	for _, ix := range list {
		if ix.name == "" || len(ix.parts) == 0 {
			return fmt.Errorf("orm: %s.Indexes(): an index needs a name and columns", t)
		}
		for _, u := range m.uniques {
			if strings.EqualFold(u.name, ix.name) {
				return fmt.Errorf("orm: %s: index %s declared twice", t, ix.name)
			}
		}
		u := uniqueKey{name: ix.name, where: ix.where}
		for _, p := range ix.parts {
			ci, err := m.column(p.col)
			if err != nil {
				return fmt.Errorf("orm: %s.Indexes() %s: %w", t, ix.name, err)
			}
			u.parts = append(u.parts, keyPart{col: ci, fn: p.fn})
		}
		m.uniques = append(m.uniques, u)
	}
	return nil
}

func (m *model) describe(u uniqueKey) string {
	parts := make([]string, len(u.parts))
	for i, p := range u.parts {
		parts[i] = m.cols[p.col].name
		if p.fn != "" {
			parts[i] = strings.ToUpper(p.fn) + "(" + parts[i] + ")"
		}
	}
	s := u.name + " (" + strings.Join(parts, ", ") + ")"
	if u.where != "" {
		s += " WHERE " + u.where
	}
	return s
}

func (m *model) column(name string) (int, error) {
	i, ok := m.byName[strings.ToLower(name)]
	if !ok {
		return 0, fmt.Errorf("orm: %s has no column %q", m.typ, name)
	}
	return i, nil
}

func quoteIdent(d Dialect, name string) string {
	q := byte('"')
	if d.kind == kindMySQL {
		q = '`'
	}
	var b strings.Builder
	for i, part := range strings.Split(name, ".") {
		if i > 0 {
			b.WriteByte('.')
		}
		b.WriteByte(q)
		b.WriteString(strings.ReplaceAll(part, string(q), string(q)+string(q)))
		b.WriteByte(q)
	}
	return b.String()
}
