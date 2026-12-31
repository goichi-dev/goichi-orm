package orm

import (
	"errors"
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

	errIndexValue = errors.New("the condition of an index takes no placeholder; write the operator ? as ??")
)

type tabler interface{ TableName() string }

type indexer interface{ Indexes() []Index }

// Index declares an index of a struct's table that tags cannot describe: on an
// expression, partial (Postgres and SQLite), or with an operator class. The
// struct returns them from an Indexes() []orm.Index method, for Draft, AutoMigrate
// and Check. Upsert can target a unique one by name with OnConflictIndex, unless
// SQL is part of it.
type Index struct {
	name    string
	parts   []Part
	where   string
	unique  bool
	methods []string
}

// Part is one key part of an Index: a column, LOWER or UPPER of one, or an expression.
type Part struct {
	col  string
	fn   string
	sql  string
	expr bool
	ops  string
	desc bool
}

// Col is a plain column of an Index.
func Col(name string) Part { return Part{col: name} }

// Lower is LOWER(column) in an Index.
func Lower(name string) Part { return Part{col: name, fn: "lower"} }

// Upper is UPPER(column) in an Index.
func Upper(name string) Part { return Part{col: name, fn: "upper"} }

// SQL is an expression in an Index, such as orm.SQL("length(hid)") or
// orm.SQL("COALESCE(ward, ”)"). It is a constant, takes no placeholder, and the
// operator ? is written ??. MariaDB has no index on an expression. Check sees that
// the index has an expression in this place, not which one.
func SQL(expression constSQL) Part { return Part{sql: string(expression), expr: true} }

// Ops gives the part an operator class of Postgres, such as jsonb_path_ops for a gin
// index or varchar_pattern_ops for LIKE 'x%'.
func (p Part) Ops(class string) Part {
	p.ops = class
	return p
}

// Desc sorts the part in descending order in the index.
func (p Part) Desc() Part {
	p.desc = true
	return p
}

// UniqueIndex declares a unique index named name over parts.
func UniqueIndex(name string, parts ...Part) Index {
	return Index{name: name, parts: parts, unique: true}
}

// NewIndex declares an index named name over parts that is not unique. For plain
// columns the tag orm:"index" does the same.
func NewIndex(name string, parts ...Part) Index {
	return Index{name: name, parts: parts}
}

// Using gives the index a type, one of those that the tag index= takes: "gin", or
// several, of which a database takes the first that it has.
func (ix Index) Using(types ...string) Index {
	ix.methods = slices.Clone(types)
	return ix
}

// Where makes the index partial: it covers only rows matching predicate, as
// written in the CREATE INDEX, a constant. The operator ? is written ??. Postgres and
// SQLite have partial indexes.
func (ix Index) Where(predicate constSQL) Index {
	ix.where = string(predicate)
	return ix
}

type uniqueKey struct {
	name    string
	parts   []keyPart
	where   string
	methods []string
	pk      bool
	// unique is set in model.indexes for a unique index with an expression, which
	// Upsert cannot target.
	unique bool
}

// keyPart is a column, or with col -1 the expression sql.
type keyPart struct {
	col  int
	fn   string
	sql  string
	ops  string
	pos  int
	desc bool
}

// text reports whether part of u is SQL text, which a database gives back in words
// of its own.
func (u *uniqueKey) text() bool {
	return u.where != "" || slices.ContainsFunc(u.parts, func(p keyPart) bool { return p.col < 0 || p.fn != "" })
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
	foreign   []foreignKey
	writes    []int
	// defaults are the written columns that Insert can leave to a DEFAULT it knows of.
	defaults []int
	quoted   ident
	head     ident
	find     ident
	sel      ident
	widest   int
	softCol  string
	err      error
	// tables are those of a query with As or Join, whose cols are named alias.column.
	tables []joinedTable
	// twice are the names of columns that more than one of tables has.
	twice map[string]bool
	// ties are the keys that tell the rows of such a query apart, for an order: those of pk without
	// the ones of a table whose row the join has settled.
	ties []int
}

type column struct {
	name     string
	index    []int
	pk       bool
	auto     bool
	readOnly bool
	omitZero bool
	altered  bool
	tag      fieldTag
	quoted   ident
	// of is the struct of a column of a query with As or Join, at the place of its
	// table there, and left says that a row can be without that table.
	of   reflect.Type
	at   int
	left bool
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

// modelIn is modelOf with the table that Table.Table picked.
func modelIn[T any](db *DB) (*model, error) {
	if t := reflect.TypeFor[T](); db.named == nil || db.named.typ != t {
		return modelOf(t)
	}
	return db.named, nil
}

type namedModel struct {
	typ  reflect.Type
	name string
}

// withTable is m for another table with the same columns. The names are constants
// of the program, so there are no more of them than it lists.
func (m *model) withTable(name string) *model {
	if name == m.table {
		return m
	}
	key := namedModel{m.typ, name}
	if other, ok := models.Load(key); ok {
		return other.(*model)
	}
	other := *m
	other.table, other.writes, other.cols = name, nil, slices.Clone(m.cols)
	other.prepareSQL()
	actual, _ := models.LoadOrStore(key, &other)
	return actual.(*model)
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
	m.collect(t, nil, false)
	if m.err != nil {
		return m
	}
	if len(m.pk) == 0 {
		if i, ok := m.byName["id"]; ok {
			if m.cols[i].tag.allNull {
				m.cols[i].tag.never()
			}
			if m.cols[i].tag.nullZero {
				m.err = fmt.Errorf("orm: %s.%s: %w", t, t.FieldByIndex(m.cols[i].index).Name, m.cols[i].tag.nullKeyErr())
				return m
			}
			m.cols[i].pk = true
			m.pk = []int{i}
		}
	}
	if len(m.pk) == 0 {
		m.err = fmt.Errorf("orm: %s has no primary key; tag it orm:\"pk\", or name it ID", t)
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
	if m.err = m.addForeign(); m.err != nil {
		return m
	}
	for i, c := range m.cols {
		f := t.FieldByIndex(c.index)
		switch {
		case c.readOnly || c.pk:
		case f.Name == "CreatedAt" && isTimeDest(f.Type):
			m.created = i
		case f.Name == "UpdatedAt" && isTimeDest(f.Type):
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
			if c.omitZero && !c.pk && c.tag.def != "" {
				m.defaults = append(m.defaults, i)
			}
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
	m.sel = ident{ansi: m.selectSQL(Postgres), mysql: m.selectSQL(MySQL)}
	m.find = ident{ansi: m.findSQL(Postgres), mysql: m.findSQL(MySQL)}
}

func newIdent(name string) ident {
	return ident{ansi: quoteIdent(Postgres, name), mysql: quoteIdent(MySQL, name)}
}

func (n ident) in(d Dialect) string {
	if d.kind != kindPostgres {
		return n.mysql
	}
	return n.ansi
}

func (m *model) collect(t reflect.Type, prefix []int, all bool) {
	own, err := allNullable(t)
	if err != nil {
		m.err = err
		return
	}
	all = all || own
	for i := range t.NumField() {
		f := t.Field(i)
		if f.Name == "_" {
			continue
		}
		index := append(append([]int(nil), prefix...), i)
		tag, err := readTag(f)
		if tag.skip {
			continue
		}
		if err != nil && (f.IsExported() || f.Anonymous) {
			m.err = fmt.Errorf("orm: %s.%s: %w", t, f.Name, err)
			return
		}
		if f.Anonymous && !tag.tagged && f.Type.Kind() == reflect.Struct && f.Type != timeType && !reflect.PointerTo(f.Type).Implements(scannerType) {
			if m.collect(f.Type, index, all); m.err != nil {
				return
			}
			continue
		}
		if !f.IsExported() {
			if _, ok := f.Tag.Lookup("orm"); ok {
				m.err = fmt.Errorf("orm: %s.%s: %w", t, f.Name, errHidden)
				return
			}
			continue
		}
		if tag.json && (tag.pk || tag.version || isJSON(f.Type)) {
			m.err = fmt.Errorf("orm: %s.%s: a json field is not a key, a version or an orm.JSON", t, f.Name)
			return
		}
		tag.inherit(all, f.Type)
		if err := fixedValues(f.Type, &tag); err != nil {
			m.err = fmt.Errorf("orm: %s.%s: %w", t, f.Name, err)
			return
		}
		name := tag.name
		c := column{name: name, index: index, pk: tag.pk, readOnly: tag.readOnly, omitZero: tag.omitZero || tag.def != "" && f.Type == timeType, altered: tag.json || tag.writesNull(), tag: tag}
		for _, u := range tag.uniques {
			m.addUnique(u, len(m.cols))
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
		if m.softCol == "" && (f.Type.Name() == "DeletedAt" || f.Type.Kind() == reflect.Pointer && f.Type.Elem().Name() == "DeletedAt") {
			m.softCol = c.name
		}
		m.cols = append(m.cols, c)
	}
}

func (m *model) addUnique(u uniqueTag, ci int) {
	part := keyPart{col: ci, pos: u.pos, desc: u.desc}
	if u.group == "" {
		for _, k := range m.uniques {
			if k.name == "" && len(k.parts) == 1 && k.parts[0].col == ci {
				return
			}
		}
		m.uniques = append(m.uniques, uniqueKey{parts: []keyPart{part}})
		return
	}
	key := strings.ToLower(u.group)
	if i, ok := m.groups[key]; ok {
		m.uniques[i].parts = append(m.uniques[i].parts, part)
		return
	}
	m.groups[key] = len(m.uniques)
	m.uniques = append(m.uniques, uniqueKey{name: u.group, parts: []keyPart{part}})
}

func (m *model) addIndex(ix indexTag, ci int) error {
	part := keyPart{col: ci, pos: ix.pos, desc: ix.desc}
	if ix.group == "" {
		for _, u := range m.indexes {
			if u.name == "" && slices.Equal(u.methods, ix.methods) && len(u.parts) == 1 && u.parts[0].col == ci {
				return nil
			}
		}
		m.indexes = append(m.indexes, uniqueKey{parts: []keyPart{part}, methods: ix.methods})
		return nil
	}
	key := strings.ToLower(ix.group)
	if i, ok := m.igroups[key]; ok {
		u := &m.indexes[i]
		switch {
		case len(ix.methods) == 0:
		case len(u.methods) == 0:
			u.methods = ix.methods
		case !slices.Equal(u.methods, ix.methods):
			return fmt.Errorf("index %s is given two types, %s and %s", ix.group, strings.Join(u.methods, ":"), strings.Join(ix.methods, ":"))
		}
		u.parts = append(u.parts, part)
		return nil
	}
	m.igroups[key] = len(m.indexes)
	m.indexes = append(m.indexes, uniqueKey{name: ix.group, parts: []keyPart{part}, methods: ix.methods})
	return nil
}

// methodIn is the index method d takes for an index of the given types: the
// first one d has, "" for none given, and false when d has none of them.
// Postgres has its own methods and those of extensions, but not MySQL's
// fulltext, ngram and spatial; MySQL and MariaDB have btree, fulltext and
// spatial, MySQL also ngram, and InnoDB makes a hash index a btree. SQLite has
// btree alone. trgm is there when class, the operator class of pg_trgm, is not "".
func methodIn(d Dialect, methods []string, class string) (string, bool) {
	if len(methods) == 0 {
		return "", true
	}
	for _, m := range methods {
		switch d.kind {
		case kindSQLite:
			if m == "btree" {
				return m, true
			}
		case kindPostgres:
			if (m != trigram || class != "") && m != "fulltext" && m != "spatial" && m != "ngram" {
				return m, true
			}
		default:
			if m == "btree" || m == "fulltext" || m == "spatial" || m == "ngram" && !d.maria {
				return m, true
			}
		}
	}
	return "", false
}

func sameColumns(a, b []keyPart) bool {
	return slices.EqualFunc(a, b, func(x, y keyPart) bool { return x.col == y.col && x.fn == y.fn && x.desc == y.desc })
}

// placeParts puts each part that has a position at that place and the others
// in the places left, in the order they came.
func placeParts(name string, parts []keyPart) error {
	if !slices.ContainsFunc(parts, func(p keyPart) bool { return p.pos > 0 }) {
		return nil
	}
	placed := make([]keyPart, len(parts))
	taken := make([]bool, len(parts))
	for _, p := range parts {
		switch {
		case p.pos == 0:
		case p.pos > len(parts):
			return fmt.Errorf("index %s has %d columns, so it has no position %d", name, len(parts), p.pos)
		case taken[p.pos-1]:
			return fmt.Errorf("index %s has two columns at position %d", name, p.pos)
		default:
			placed[p.pos-1], taken[p.pos-1] = p, true
		}
	}
	next := 0
	for _, p := range parts {
		if p.pos > 0 {
			continue
		}
		for taken[next] {
			next++
		}
		placed[next], taken[next] = p, true
	}
	copy(parts, placed)
	return nil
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
	name := func(u *uniqueKey) error {
		if err := placeParts(u.name, u.parts); err != nil {
			return fmt.Errorf("orm: %s: %w", t, err)
		}
		if u.name != "" || u.pk {
			return nil
		}
		names := make([]string, len(u.parts))
		for j, p := range u.parts {
			names[j] = m.cols[p.col].name
		}
		u.name = table + "_" + strings.Join(names, "_") + "_idx"
		return nil
	}
	for i := range m.uniques {
		if err := name(&m.uniques[i]); err != nil {
			return err
		}
	}
	plain := m.indexes[:0]
	for _, ix := range m.indexes {
		if err := name(&ix); err != nil {
			return err
		}
		if len(ix.methods) == 0 && slices.ContainsFunc(m.uniques, func(u uniqueKey) bool { return sameColumns(u.parts, ix.parts) }) {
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
	for _, ix := range m.indexes {
		if slices.ContainsFunc(ix.parts, func(p keyPart) bool { return p.desc }) && slices.ContainsFunc(ix.methods, func(m string) bool { return m != "btree" }) {
			return fmt.Errorf("orm: %s: index %s is %s and has a desc column; only a btree index has an order", t, ix.name, strings.Join(ix.methods, " or "))
		}
	}
	for _, ix := range list {
		if ix.name == "" || len(ix.parts) == 0 {
			return fmt.Errorf("orm: %s.Indexes(): an index needs a name and columns", t)
		}
		for _, u := range slices.Concat(m.uniques, m.indexes) {
			if strings.EqualFold(u.name, ix.name) {
				return fmt.Errorf("orm: %s: index %s declared twice", t, ix.name)
			}
		}
		u, err := m.declared(ix)
		if err != nil {
			return fmt.Errorf("orm: %s.Indexes() %s: %w", t, ix.name, err)
		}
		if ix.unique && !slices.ContainsFunc(u.parts, func(p keyPart) bool { return p.col < 0 }) {
			m.uniques = append(m.uniques, u)
			continue
		}
		u.unique = ix.unique
		m.indexes = append(m.indexes, u)
	}
	return nil
}

func (m *model) declared(ix Index) (uniqueKey, error) {
	u := uniqueKey{name: ix.name, where: ix.where, methods: ix.methods}
	other := func(method string) bool { return method != "btree" }
	for i, method := range ix.methods {
		if !slices.Contains(indexTypes, method) || slices.Contains(ix.methods[:i], method) {
			return u, fmt.Errorf("Using(%q) is not an index type, or is given twice; the types are %s", method, strings.Join(indexTypes, ", "))
		}
	}
	if ix.unique && slices.ContainsFunc(ix.methods, other) {
		return u, errors.New("a unique index is a btree")
	}
	for _, p := range ix.parts {
		part := keyPart{col: -1, fn: p.fn, sql: p.sql, ops: p.ops, desc: p.desc}
		if p.expr && strings.TrimSpace(p.sql) == "" {
			return u, errors.New("SQL without an expression")
		}
		if !p.expr {
			ci, err := m.column(p.col)
			if err != nil {
				return u, err
			}
			part.col = ci
		}
		switch {
		case p.ops != "" && !isIdentifier(strings.ReplaceAll(p.ops, ".", "_")):
			return u, fmt.Errorf("Ops(%q) is not the name of an operator class", p.ops)
		case p.ops != "" && slices.Contains(ix.methods, trigram):
			return u, fmt.Errorf("%s has an operator class of its own; for another write Using(\"gin\")", trigram)
		case p.desc && slices.ContainsFunc(ix.methods, other):
			return u, errors.New("only a btree index has an order, and it has a Desc")
		}
		u.parts = append(u.parts, part)
	}
	return u, nil
}

func (m *model) describe(u uniqueKey) string {
	parts := make([]string, len(u.parts))
	for i, p := range u.parts {
		if p.col < 0 {
			parts[i] = "(" + p.sql + ")"
		} else {
			parts[i] = m.cols[p.col].name
		}
		if p.fn != "" {
			parts[i] = strings.ToUpper(p.fn) + "(" + parts[i] + ")"
		}
		if p.ops != "" {
			parts[i] += " " + p.ops
		}
		if p.desc {
			parts[i] += " DESC"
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
	if c.altered {
		return c.alter(v)
	}
	return v
}

// alter is what a JSON or nullzero column makes of its value.
func (c *column) alter(v any) any {
	if c.tag.json {
		return jsonArg{v}
	}
	if c.tag.writesNull() && isZero(v) {
		return nil
	}
	return v
}

func quoteIdent(d Dialect, name string) string {
	q := byte('"')
	if d.kind != kindPostgres {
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
