package itest

import (
	"context"
	"database/sql"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

const oddComment = `x; -- '' " # /* */ ? $1 @a %s ไทย`

type commentRandom struct {
	ID int64   `orm:"pk,comment=k"`
	A  *string `orm:"type=text,comment=c1"`
	B  *string `orm:"type=text,comment='x; -- '' \" # /* */ ? $1 @a %s ไทย'"`
	C  *string `orm:"type=text,comment=c3"`
	D  *string `orm:"type=text,comment=c4"`
}

func (commentRandom) TableName() string { return "comment_random" }

// TestCommentsRandom writes comments onto columns of many definitions, under the sql_modes
// that read them in another way, and wants the rest of the table as it was.
func TestCommentsRandom(t *testing.T) {
	defs := []string{
		"varchar(20) DEFAULT 'a''b'", `varchar(20) DEFAULT 'a\\b'`, "varchar(30) DEFAULT 'x COMMENT y'", "varchar(30) DEFAULT '`q`, (z'",
		"longtext", "int DEFAULT 5", "int unsigned DEFAULT NULL", "bigint zerofill DEFAULT NULL", "timestamp NULL DEFAULT NULL",
		"timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP", "datetime(6) DEFAULT CURRENT_TIMESTAMP(6)", "bit(3) DEFAULT b'101'",
		"binary(4) DEFAULT 'ab'", "varbinary(9) DEFAULT x'00ff'", "json DEFAULT NULL", "set('a','c') DEFAULT 'c'", "enum('x''y','จ') DEFAULT 'จ'",
		"double DEFAULT 1e30", "year DEFAULT 2020", "char(3) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT 'é'", "point", "blob", "int CHECK (id > 0)",
		"int INVISIBLE", "varchar(20) DEFAULT 'a;b'", `varchar(20) DEFAULT 'a\nb'`, "text DEFAULT (concat('a','b'))", "varchar(36) DEFAULT (uuid())",
		"int GENERATED ALWAYS AS (1 + 1) STORED", "decimal(10,2) DEFAULT -1.50", "varchar(20) COLLATE utf8mb4_unicode_ci UNIQUE", "date DEFAULT '2020-01-01'",
	}
	rounds := 25
	if n, err := strconv.Atoi(os.Getenv("GOICHI_ORM_ROUNDS")); err == nil {
		rounds = n
	}
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		if d == orm.Postgres {
			t.Skip("Postgres takes a comment alone")
		}
		ctx := context.Background()
		conn, err := sqlDB.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		exec := func(q string) error {
			_, err := conn.ExecContext(ctx, q)
			return err
		}
		defer exec("DROP TABLE IF EXISTS comment_random")
		made := func() string {
			var name, text string
			if err := conn.QueryRowContext(ctx, "SHOW CREATE TABLE comment_random").Scan(&name, &text); err != nil {
				t.Fatal(err)
			}
			return text
		}
		written, tables := 0, 0
		for _, mode := range []string{"", "ANSI_QUOTES", "NO_BACKSLASH_ESCAPES", "ANSI,STRICT_ALL_TABLES,NO_ZERO_DATE", "STRICT_TRANS_TABLES,NO_ZERO_IN_DATE"} {
			for range rounds {
				if err := exec("SET SESSION sql_mode = DEFAULT"); err != nil {
					t.Fatal(err)
				}
				create := "CREATE TABLE comment_random (id bigint NOT NULL AUTO_INCREMENT PRIMARY KEY"
				for _, name := range []string{"a", "b", "c", "d"} {
					create += ", " + name + " " + defs[rand.IntN(len(defs))]
				}
				if exec("DROP TABLE IF EXISTS comment_random") != nil || exec(create+") DEFAULT CHARSET=utf8mb4") != nil {
					continue
				}
				if err := exec("SET SESSION sql_mode = '" + mode + "'"); err != nil {
					t.Fatal(err)
				}
				tables++
				before := made()
				draft, err := orm.Draft(ctx, orm.New(conn, d), commentRandom{})
				if err != nil {
					t.Fatal(err)
				}
				for line := range strings.Lines(draft) {
					if !strings.HasPrefix(line, "ALTER TABLE ") || !strings.Contains(line, "ALGORITHM=INSTANT") {
						continue
					}
					if err := exec(strings.TrimSuffix(strings.TrimSpace(line), ";")); err != nil {
						t.Errorf("mode %q: %v in %s", mode, err, line)
					}
				}
				after := made()
				for _, c := range []string{"k", "c1", oddComment, "c3", "c4"} {
					written += strings.Count(after, " COMMENT '"+c+"'")
					after = strings.Replace(after, " COMMENT '"+c+"'", "", 1)
				}
				if after != before {
					t.Errorf("mode %q changed more than the comments:\n%s\n%s", mode, before, after)
				}
			}
		}
		if t.Logf("%d comments in %d tables", written, tables); written < tables {
			t.Errorf("only %d comments in %d tables", written, tables)
		}
	})
}
