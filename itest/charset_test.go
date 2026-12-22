package itest

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type charsetShop struct {
	ID   int64
	Name string `orm:"unique" gorm:"size:50"`
	Note string `gorm:"size:50"`
}

func (charsetShop) TableName() string { return "charset_shops" }

type charsetWide struct {
	ID int64
	A  string `orm:"index=charset_wide_idx"`
	B  string `orm:"index=charset_wide_idx"`
	C  string `orm:"index=charset_wide_idx"`
	D  string `orm:"index=charset_wide_idx"`
}

func (charsetWide) TableName() string { return "charset_wide" }

type charsetSearch struct {
	ID   int64
	Body string `orm:"type=text,index=charset_search_body_idx:ngram:fulltext"`
}

func (charsetSearch) TableName() string { return "charset_search" }

type collationFacts struct {
	Tone   sql.NullBool `db:"tone"`
	Accent sql.NullBool `db:"accent"`
	Case   sql.NullBool `db:"case_"`
}

func TestMySQLCharsetAndCollation(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		if d == orm.Postgres {
			return
		}
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "charset_shops", "charset_wide", "charset_search")

		for _, coll := range []string{"utf8mb4_0900_ai_ci", "utf8mb4_uca1400_ai_ci", "utf8mb4_general_ci", "utf8mb4_unicode_ci", "utf8mb4_0900_as_cs", "utf8mb4_uca1400_as_cs", "utf8mb4_bin"} {
			r, err := orm.Get[collationFacts](ctx, db, orm.Unsafe("SELECT _utf8mb4'ไก่' COLLATE "+coll+" = _utf8mb4'ไก้' AS tone, _utf8mb4'e' COLLATE "+coll+" = _utf8mb4'é' AS accent, _utf8mb4'a' COLLATE "+coll+" = _utf8mb4'A' AS case_"))
			if err != nil {
				t.Logf("%s: not on this server", coll)
				continue
			}
			t.Logf("%s: ไก่=ไก้ %v, e=é %v, a=A %v", coll, r.Tone.Bool, r.Accent.Bool, r.Case.Bool)
		}

		if err := orm.AutoMigrate(ctx, db, charsetShop{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, charsetShop{}); err != nil {
			t.Fatalf("after AutoMigrate: %v", err)
		}
		coll, err := orm.Get[string](ctx, db, `SELECT COLLATION_NAME FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'charset_shops' AND COLUMN_NAME = 'name'`)
		if err != nil {
			t.Fatal(err)
		}
		if coll != "utf8mb4_0900_bin" && coll != "utf8mb4_nopad_bin" {
			t.Errorf("AutoMigrate made the table %s", coll)
		}
		for _, name := range []string{"ไก่", "ไก้", "Cafe", "café", "cafe\u0301", "cafe", "1", "๑", "กข", "ก\u200bข", "ก", "ก "} {
			if err := orm.Insert(ctx, db, &charsetShop{Name: name}); err != nil {
				t.Fatalf("insert %s next to the others: %v", name, err)
			}
		}
		got, err := orm.Get[charsetShop](ctx, db, "SELECT * FROM charset_shops WHERE name = ?", "ไก้")
		if err != nil || got.Name != "ไก้" {
			t.Fatalf("read by name: %+v %v", got, err)
		}

		mustExec(t, db, "DROP TABLE charset_shops")
		loose := "utf8mb4_0900_ai_ci"
		if d == orm.MariaDB {
			loose = "utf8mb4_general_ci"
		}
		mustExec(t, db, "CREATE TABLE charset_shops (id BIGINT AUTO_INCREMENT PRIMARY KEY, name VARCHAR(50) NOT NULL, note VARCHAR(50) CHARACTER SET latin1 NOT NULL, UNIQUE KEY charset_shops_name_idx (name)) CHARACTER SET utf8mb4 COLLATE "+loose)
		err = orm.Check(ctx, db, charsetShop{})
		if err == nil || !strings.Contains(err.Error(), "unique key charset_shops_name_idx compares column name with collation "+loose) {
			t.Errorf("Check passed a unique key under %s: %v", loose, err)
		}
		if err == nil || !strings.Contains(err.Error(), "column note is latin1") {
			t.Errorf("Check passed a latin1 column: %v", err)
		}
		if err := orm.AutoMigrate(ctx, db, charsetShop{}); err == nil {
			t.Error("AutoMigrate went on over a key it cannot trust")
		}

		err = orm.AutoMigrate(ctx, db, charsetWide{})
		if err == nil || !strings.Contains(err.Error(), "past InnoDB's 3072") {
			t.Fatalf("a key MySQL refuses must stay a TODO: %v", err)
		}

		if err := orm.AutoMigrate(ctx, db, charsetSearch{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, charsetSearch{}); err != nil {
			t.Fatal(err)
		}
		for _, body := range []string{"ร้านไก่ทอดหน้าตลาด", "ร้านก๋วยเตี๋ยวเรือ"} {
			if err := orm.Insert(ctx, db, &charsetSearch{Body: body}); err != nil {
				t.Fatal(err)
			}
		}
		found, err := orm.Select[charsetSearch](ctx, db, "SELECT * FROM charset_search WHERE MATCH(body) AGAINST (? IN BOOLEAN MODE)", `"ไก่ทอด"`)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s fulltext search for ไก่ทอด found %d rows", d, len(found))
		if d == orm.MySQL && (len(found) != 1 || found[0].Body != "ร้านไก่ทอดหน้าตลาด") {
			t.Errorf("ngram search for a Thai word inside a sentence: %+v", found)
		}
	})
}
