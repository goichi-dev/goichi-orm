package itest

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"
	orm "github.com/goichi-dev/goichi-orm"
	"github.com/jackc/pgx/v5/pgconn"
)

// TestIntoForms asks the databases about testdata/into_*.txt, which the test of
// that name in the root holds the check of Select against: each form is one they
// take, and with a column outside the group one that they refuse too, where they
// look. SQLite does not, nor does MariaDB in the OVER of a window.
func TestIntoForms(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		if isMySQL(d) {
			sqlDB.SetMaxOpenConns(1)
			mustExec(t, orm.New(sqlDB, d), "SET SESSION sql_mode = 'ONLY_FULL_GROUP_BY'")
			askForms(t, sqlDB, d, "mysql", "LONGTEXT", ", FULLTEXT (hosp), FULLTEXT (hosp2)", ") DEFAULT CHARSET = utf8mb4")
			return
		}
		askForms(t, sqlDB, d, "postgres", "JSONB", "", ")")
	})
}

func TestIntoFormsSQLite(t *testing.T) {
	_, sqlDB := emptySQLite(t, keysOn)
	askForms(t, sqlDB, orm.SQLite, "sqlite", "TEXT", "", ")")
}

func askForms(t *testing.T, sqlDB *sql.DB, d orm.Dialect, file, json, index, end string) {
	db := orm.New(sqlDB, d)
	dropAll(t, db, "orm_forms", "orm_form_beds")
	mustExec(t, db, `CREATE TABLE orm_forms (id BIGINT PRIMARY KEY, hosp VARCHAR(20), hosp2 VARCHAR(20), num BIGINT, num2 BIGINT,
		day TIMESTAMP NULL, day2 TIMESTAMP NULL, meta `+json+`, meta2 `+json+`, ward VARCHAR(20), name VARCHAR(20), amount BIGINT`+index+end)
	mustExec(t, db, "CREATE TABLE orm_form_beds (hosp VARCHAR(20), n BIGINT"+end)

	text, err := os.ReadFile("../testdata/into_" + file + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	ask := func(form, end string) error {
		form = strings.NewReplacer("??", "?", "{c}", "hosp"+end, "{n}", "num"+end, "{d}", "day"+end, "{j}", "meta"+end).Replace(form)
		rows, err := sqlDB.QueryContext(context.Background(), "SELECT "+form+" FROM orm_forms GROUP BY hosp, num, day, meta")
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
		}
		return rows.Err()
	}
	forms := strings.Split(strings.TrimSpace(string(text)), "\n")
	var unknown []string
	for _, form := range forms {
		form = strings.TrimSpace(form)
		err := ask(form, "")
		if outsideGroup(err) {
			t.Errorf("%s: %v", form, err)
			continue
		}
		if err != nil {
			unknown = append(unknown, form+": "+err.Error())
			continue
		}
		if !strings.Contains(form, "{") || d == orm.SQLite || d == orm.MariaDB && strings.Contains(form, " OVER (") {
			continue
		}
		if err := ask(form, "2"); !outsideGroup(err) {
			t.Errorf("%s with a column outside the group: %v", form, err)
		}
	}
	if len(unknown) > len(forms)/10 {
		t.Errorf("%d of %d forms are not known here:\n%s", len(unknown), len(forms), strings.Join(unknown, "\n"))
	} else if len(unknown) > 0 {
		t.Logf("not known here:\n%s", strings.Join(unknown, "\n"))
	}
}

func outsideGroup(err error) bool {
	if e, ok := errors.AsType[*mysql.MySQLError](err); ok {
		return e.Number == 1055 || e.Number == 1140
	}
	e, ok := errors.AsType[*pgconn.PgError](err)
	return ok && e.Code == "42803"
}
