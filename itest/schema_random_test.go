package itest

import (
	"context"
	"database/sql"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type shownRow map[string]string

// randModel is one version of a table: its struct, the rows to write with it,
// and how to read them all.
type randModel struct {
	model any
	auto  bool
	fill  func(ctx context.Context, db *orm.DB) ([]shownRow, error)
	read  func(ctx context.Context, db *orm.DB) ([]shownRow, error)
}

func randStep[T any](rows []T) randModel {
	sort := orm.Sort("", "id")
	if _, ok := reflect.TypeFor[T]().FieldByName("Ka"); ok {
		sort = orm.Sort("ka,kb", "ka", "kb")
	}
	id, _ := reflect.TypeFor[T]().FieldByName("ID")
	return randModel{
		model: *new(T),
		auto:  id.Type == reflect.TypeFor[int64](),
		fill: func(ctx context.Context, db *orm.DB) (out []shownRow, err error) {
			for _, r := range rows {
				if err := orm.Insert(ctx, db, &r); err != nil {
					return nil, fmt.Errorf("row %v: %w", show(r), err)
				}
				out = append(out, show(r))
			}
			return out, nil
		},
		read: func(ctx context.Context, db *orm.DB) (out []shownRow, err error) {
			got, err := orm.List[T](ctx, db, sort, orm.NoLimit)
			for _, r := range got {
				out = append(out, show(r))
			}
			return out, err
		},
	}
}

func show(row any) shownRow {
	v := reflect.ValueOf(row)
	out := shownRow{}
	for i := range v.NumField() {
		f := v.Field(i)
		for f.Kind() == reflect.Pointer && !f.IsNil() {
			f = f.Elem()
		}
		text := fmt.Sprintf("%v", f.Interface())
		if f.Kind() == reflect.Pointer {
			text = "NULL"
		} else if at, ok := f.Interface().(time.Time); ok {
			text = at.UTC().Format(time.RFC3339Nano)
		}
		out[v.Type().Field(i).Name] = text
	}
	return out
}

func (r shownRow) key() string { return r["ID"] + "/" + r["Ka"] + "/" + r["Kb"] }

func (r shownRow) within(rows []shownRow) error {
	i := slices.IndexFunc(rows, func(o shownRow) bool { return o.key() == r.key() })
	if i < 0 {
		return fmt.Errorf("row %s is gone", r.key())
	}
	for name, text := range r {
		if rows[i][name] != text {
			return fmt.Errorf("row %s: %s is %q, was %q", r.key(), name, rows[i][name], text)
		}
	}
	return nil
}

// TestSchemaRandom grows made-up tables version by version. After each one the
// rows of the versions before are as they were, nothing is left to do, Check
// finds nothing, new rows read back as written, and the program of the version
// before can still write.
func TestSchemaRandom(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		db := orm.New(sqlDB, d)
		for _, versions := range randTables {
			name := versions[0].model.(interface{ TableName() string }).TableName()
			dropAll(t, db, map[bool]string{true: "`" + name + "`", false: `"` + name + `"`}[isMySQL(d)])
		}
		growTables(t, db)
	})
}

func TestSchemaRandomSQLite(t *testing.T) {
	db, _ := emptySQLite(t, keysOn)
	growTables(t, db)
}

func growTables(t *testing.T, db *orm.DB) {
	t.Helper()
	ctx := context.Background()
	for n, versions := range randTables {
		var kept []shownRow
		var old *randModel
		for v, step := range versions {
			plan, err := orm.AutoMigratePlan(ctx, db, step.model)
			if err == nil {
				err = growTable(ctx, db, step, old, &kept)
			}
			if err != nil {
				t.Errorf("table %d version %d: %v\n%s", n, v, err, strings.Join(plan, ";\n"))
				break
			}
			old = &step
		}
	}
}

func growTable(ctx context.Context, db *orm.DB, step randModel, old *randModel, kept *[]shownRow) error {
	if err := orm.AutoMigrate(ctx, db, step.model); err != nil {
		return err
	}
	if again, err := orm.AutoMigratePlan(ctx, db, step.model); err != nil || len(again) > 0 {
		return fmt.Errorf("a second run would still do %q: %w", again, err)
	}
	if err := orm.Check(ctx, db, step.model); err != nil {
		return fmt.Errorf("Check: %w", err)
	}
	got, err := step.read(ctx, db)
	if err != nil {
		return err
	}
	if len(got) != len(*kept) {
		return fmt.Errorf("%d rows, were %d", len(got), len(*kept))
	}
	for _, r := range *kept {
		if err := r.within(got); err != nil {
			return err
		}
	}
	added, err := step.fill(ctx, db)
	if err != nil {
		return err
	}
	if old != nil {
		if plan, err := orm.AutoMigratePlan(ctx, db, old.model); len(plan) > 0 {
			return fmt.Errorf("the version before would do %q: %w", plan, err)
		}
		if old.auto {
			more, err := old.fill(ctx, db)
			if err != nil {
				return fmt.Errorf("the version before cannot write: %w", err)
			}
			added = append(added, more...)
		}
	}
	if *kept, err = step.read(ctx, db); err != nil {
		return err
	}
	for _, r := range added {
		if err := r.within(*kept); err != nil {
			return fmt.Errorf("written now: %w", err)
		}
	}
	return nil
}
