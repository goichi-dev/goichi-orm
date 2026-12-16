package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"

	orm "github.com/goichi-dev/goichi-orm"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Patient struct {
	ID       int64
	Name     string
	Hospcode string `orm:"hosp"`
	Phone    sql.NullString
}

func main() {
	ctx := context.Background()
	sqlDB, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	db := orm.New(sqlDB, orm.Postgres, orm.OnQuery(func(q orm.Query) {
		fmt.Printf("sql: %s (%d values)\n", q.SQL, q.Args)
	}))

	if _, err := db.Exec(ctx, "DROP TABLE IF EXISTS patients"); err != nil {
		log.Fatal(err)
	}
	if _, err := db.Exec(ctx, "CREATE TABLE patients (id BIGINT PRIMARY KEY, name TEXT NOT NULL, hosp TEXT NOT NULL, phone TEXT)"); err != nil {
		log.Fatal(err)
	}

	err = db.Tx(ctx, func(tx *orm.DB) error {
		_, err := tx.Exec(ctx, "INSERT INTO patients (id, name, hosp, phone) VALUES (?, ?, ?, ?), (?, ?, ?, ?)",
			1, "สมชาย ใจดี", "10001", "0812345678",
			2, "Mary", "10002", nil)
		return err
	})
	if err != nil {
		log.Fatal(err)
	}

	patients, err := orm.Select[Patient](ctx, db,
		"SELECT id, name, hosp, phone FROM patients WHERE hosp IN (?) ORDER BY id", []string{"10001", "10002"})
	if err != nil {
		log.Fatal(err)
	}
	for _, p := range patients {
		fmt.Printf("%d %s %s phone=%v\n", p.ID, p.Name, p.Hospcode, p.Phone.Valid)
	}

	n, err := orm.Get[int64](ctx, db, "SELECT COUNT(*) FROM patients WHERE hosp = @hosp", sql.Named("hosp", "10001"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("in 10001:", n)

	_, err = orm.Get[Patient](ctx, db, "SELECT id, name FROM patients WHERE id = ?", 99)
	fmt.Println("missing:", errors.Is(err, sql.ErrNoRows))
}
