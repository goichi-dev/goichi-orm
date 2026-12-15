package orm

import (
	"fmt"
	"reflect"
	"strings"
	"sync"
)

var (
	models     sync.Map
	tablerType = reflect.TypeFor[tabler]()
)

type tabler interface{ TableName() string }

type model struct {
	typ     reflect.Type
	table   string
	cols    []column
	byName  map[string]int
	pk      []int
	autoPK  int
	created int
	updated int
	err     error
}

type column struct {
	name     string
	index    []int
	pk       bool
	auto     bool
	readOnly bool
	omitZero bool
}

func modelOf(t reflect.Type) (*model, error) {
	if m, ok := models.Load(t); ok {
		return m.(*model), m.(*model).err
	}
	m := buildModel(t)
	actual, _ := models.LoadOrStore(t, m)
	return actual.(*model), actual.(*model).err
}

func buildModel(t reflect.Type) *model {
	m := &model{typ: t, byName: map[string]int{}, autoPK: -1, created: -1, updated: -1}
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
	return m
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
		_, opts, _ := strings.Cut(tag, ",")
		for opt := range strings.SplitSeq(opts, ",") {
			switch strings.TrimSpace(opt) {
			case "":
			case "pk":
				c.pk = true
			case "default":
				c.omitZero = true
			case "readonly":
				c.readOnly = true
			default:
				m.err = fmt.Errorf("orm: %s.%s: unknown db tag option %q", t, f.Name, opt)
				return
			}
		}
		for part := range strings.SplitSeq(f.Tag.Get("gorm"), ";") {
			k, _, _ := strings.Cut(strings.TrimSpace(part), ":")
			switch strings.ToLower(strings.TrimSpace(k)) {
			case "primarykey", "primary_key":
				c.pk = true
			case "->":
				c.readOnly = true
			}
		}
		key := strings.ToLower(name)
		if _, dup := m.byName[key]; dup {
			m.err = fmt.Errorf("orm: %s has two fields for column %s", t, name)
			return
		}
		m.byName[key] = len(m.cols)
		if c.pk {
			m.pk = append(m.pk, len(m.cols))
		}
		m.cols = append(m.cols, c)
	}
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
