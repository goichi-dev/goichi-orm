package orm

import (
	"fmt"
	"reflect"
	"slices"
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
	method string
	pk     bool
	opaque bool
}

type keyPart struct {
	col  int
	fn   string
	prio int
}

// Model is the usual start of a table, to embed in a struct: a key the
// database numbers, and when and by whom the row was made and last changed,
// which Insert, Update and Upsert set. The user comes from WithUser; without
// it CreatedBy and UpdatedBy are ordinary fields.
//
//	type Patient struct {
//		orm.Model
//		Name string
//	}
//
// Unlike gorm.Model it has no DeletedAt: Delete removes the row.
type Model struct {
	ID        int64     `db:"id" orm:"pk" json:"id"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
	CreatedBy *string   `db:"created_by" json:"created_by"`
	UpdatedBy *string   `db:"updated_by" json:"updated_by"`
}

type model struct {
	typ       reflect.Type
	table     string
	cols      []column
	byName    map[string]int
	pk        []int
	autoPK    int
	uuidPK    int
	created   int
	updated   int
	createdBy int
	updatedBy int
	version   int
	uniques   []uniqueKey
	groups    map[string]int
	indexes   []uniqueKey
	igroups   map[string]int
	writes    []int
	quoted    ident
	head      ident
	find      ident
	widest    int
	err       error
}

type column struct {
	name     string
	index    []int
	pk       bool
	auto     bool
	readOnly bool
	omitZero bool
	tag      fieldTag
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
	m := &model{typ: t, byName: map[string]int{}, autoPK: -1, uuidPK: -1, created: -1, updated: -1, createdBy: -1, updatedBy: -1, version: -1, groups: map[string]int{}, igroups: map[string]int{}}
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
		m.err = fmt.Errorf("orm: %s has no primary key; tag it orm:\"pk\" or gorm:\"primaryKey\", or name it ID", t)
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
		if isUUIDKey(t.FieldByIndex(c.index).Type, c.tag.typ) {
			m.uuidPK = m.pk[0]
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
		switch {
		case c.readOnly || c.pk:
		case f.Name == "CreatedAt" && f.Type == timeType:
			m.created = i
		case f.Name == "UpdatedAt" && f.Type == timeType:
			m.updated = i
		case f.Name == "CreatedBy":
			m.createdBy = i
		case f.Name == "UpdatedBy":
			m.updatedBy = i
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
		m.widest = max(m.widest, len(c.quoted.ansi), len(c.quoted.mysql))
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
	m.find = ident{ansi: m.findSQL(Postgres), mysql: m.findSQL(MySQL)}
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
		tag, err := readTag(f)
		if tag.skip {
			continue
		}
		if f.Anonymous && !tag.tagged && f.Type.Kind() == reflect.Struct && f.Type != timeType && !reflect.PointerTo(f.Type).Implements(scannerType) {
			m.collect(f.Type, index)
			continue
		}
		if !f.IsExported() {
			if _, ok := f.Tag.Lookup("orm"); ok {
				m.err = fmt.Errorf("orm: %s.%s: %w", t, f.Name, errHidden)
				return
			}
			continue
		}
		if err != nil {
			m.err = fmt.Errorf("orm: %s.%s: %w", t, f.Name, err)
			return
		}
		if tag.json && (tag.pk || tag.version || isJSON(f.Type)) {
			m.err = fmt.Errorf("orm: %s.%s: a json field is not a key, a version or an orm.JSON", t, f.Name)
			return
		}
		name := tag.name
		c := column{name: name, index: index, pk: tag.pk, readOnly: tag.readOnly, omitZero: tag.omitZero, tag: tag}
		for _, u := range tag.uniques {
			m.addUnique(u.group, len(m.cols), u.opaque, u.priority)
		}
		for _, ix := range tag.indexes {
			if err := m.addIndex(ix, len(m.cols)); err != nil {
				m.err = fmt.Errorf("orm: %s.%s: %w", t, f.Name, err)
				return
			}
		}
		key := strings.ToLower(name)
		if _, dup := m.byName[key]; dup {
			m.err = fmt.Errorf("orm: %s has two fields for column %s", t, name)
			return
		}
		m.byName[key] = len(m.cols)
		if tag.version {
			switch {
			case m.version >= 0:
				m.err = fmt.Errorf("orm: %s has two version fields", t)
			case tag.pk || tag.readOnly || tag.omitZero || !isInteger(f.Type.Kind()):
				m.err = fmt.Errorf("orm: %s.%s: a version is an integer, and not pk, readonly or omitzero", t, f.Name)
			}
			if m.err != nil {
				return
			}
			m.version = len(m.cols)
		}
		if c.pk {
			m.pk = append(m.pk, len(m.cols))
		}
		m.cols = append(m.cols, c)
	}
}

func (m *model) addUnique(group string, ci int, opaque bool, prio int) {
	part := keyPart{col: ci, prio: prio}
	if group == "" {
		for _, u := range m.uniques {
			if !opaque && !u.opaque && u.name == "" && len(u.parts) == 1 && u.parts[0].col == ci {
				return
			}
		}
		m.uniques = append(m.uniques, uniqueKey{parts: []keyPart{part}, opaque: opaque})
		return
	}
	key := strings.ToLower(group)
	if i, ok := m.groups[key]; ok {
		m.uniques[i].parts = append(m.uniques[i].parts, part)
		m.uniques[i].opaque = m.uniques[i].opaque || opaque
		return
	}
	m.groups[key] = len(m.uniques)
	m.uniques = append(m.uniques, uniqueKey{name: group, parts: []keyPart{part}, opaque: opaque})
}

func (m *model) addIndex(ix indexTag, ci int) error {
	part := keyPart{col: ci, prio: ix.priority}
	if ix.group == "" {
		for _, u := range m.indexes {
			if !ix.opaque && !u.opaque && u.name == "" && u.method == ix.method && len(u.parts) == 1 && u.parts[0].col == ci {
				return nil
			}
		}
		m.indexes = append(m.indexes, uniqueKey{parts: []keyPart{part}, method: ix.method, opaque: ix.opaque})
		return nil
	}
	key := strings.ToLower(ix.group)
	if i, ok := m.igroups[key]; ok {
		u := &m.indexes[i]
		if u.method != ix.method {
			return fmt.Errorf("index %s is given two methods, %q and %q", ix.group, u.method, ix.method)
		}
		u.parts = append(u.parts, part)
		u.opaque = u.opaque || ix.opaque
		return nil
	}
	m.igroups[key] = len(m.indexes)
	m.indexes = append(m.indexes, uniqueKey{name: ix.group, parts: []keyPart{part}, method: ix.method, opaque: ix.opaque})
	return nil
}

func sameColumns(a, b []keyPart) bool {
	return slices.EqualFunc(a, b, func(x, y keyPart) bool { return x.col == y.col && x.fn == y.fn })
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
	name := func(u *uniqueKey) {
		slices.SortStableFunc(u.parts, func(a, b keyPart) int { return a.prio - b.prio })
		if u.name != "" || u.pk {
			return
		}
		names := make([]string, len(u.parts))
		for j, p := range u.parts {
			names[j] = m.cols[p.col].name
		}
		u.name = table + "_" + strings.Join(names, "_") + "_idx"
		if u.opaque {
			u.name = "idx_" + table + "_" + strings.Join(names, "_")
		}
	}
	for i := range m.uniques {
		name(&m.uniques[i])
	}
	plain := m.indexes[:0]
	for _, ix := range m.indexes {
		name(&ix)
		if !ix.opaque && ix.method == "" && slices.ContainsFunc(m.uniques, func(u uniqueKey) bool { return !u.opaque && sameColumns(u.parts, ix.parts) }) {
			continue
		}
		for _, u := range slices.Concat(m.uniques, plain) {
			if strings.EqualFold(u.name, ix.name) {
				return fmt.Errorf("orm: %s: index %s declared twice", t, ix.name)
			}
		}
		plain = append(plain, ix)
	}
	m.indexes = plain
	for _, ix := range list {
		if ix.name == "" || len(ix.parts) == 0 {
			return fmt.Errorf("orm: %s.Indexes(): an index needs a name and columns", t)
		}
		for _, u := range slices.Concat(m.uniques, m.indexes) {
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

func (c *column) arg(f reflect.Value) any {
	v := f.Interface()
	if c.tag.json {
		return jsonArg{v}
	}
	return v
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
