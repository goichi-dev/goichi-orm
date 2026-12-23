package itest

import (
	"context"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type nullRow struct {
	ID    int64
	Name  string
	Phone *string
}

func (nullRow) TableName() string { return "orm_null" }

func randomCondition(r *rand.Rand, depth int, args *[]any) string {
	value := func() string {
		if r.IntN(2) == 0 {
			*args = append(*args, nil)
		} else {
			*args = append(*args, string(rune('a'+r.IntN(3))))
		}
		return "?"
	}
	column := []string{"name", "phone"}[r.IntN(2)]
	if depth > 0 {
		inner := func() string { return randomCondition(r, depth-1, args) }
		switch r.IntN(9) {
		case 0, 1, 2:
			return inner() + " AND " + inner()
		case 3:
			return "(" + inner() + " or " + inner() + ")"
		case 4:
			return "NOT (" + inner() + ")"
		case 5:
			return "COALESCE(" + inner() + ", 1)"
		case 6:
			return "(" + inner() + ") IS NULL"
		case 7:
			return "CASE WHEN " + inner() + " THEN 0 ELSE 1 END"
		case 8:
			return column + " NOT IN (SELECT name FROM orm_null WHERE " + inner() + ")"
		}
	}
	switch r.IntN(6) {
	case 0:
		return column + " IS NOT NULL"
	case 1:
		return column + " IS " + value()
	case 2:
		return column + " LIKE " + value() + ` ESCAPE '\'`
	case 3:
		return value() + " = " + column
	}
	return column + []string{" = ", "=", " <> ", " != ", " < ", " >= ", " == "}[r.IntN(7)] + value()
}

// TestWhereNilRandom gives nil to conditions made at random. One that is refused
// must find no row when SQLite runs it, and any other finds what SQLite does.
func TestWhereNilRandom(t *testing.T) {
	ctx := context.Background()
	db, _ := emptySQLite(t, keysOn)
	if err := orm.AutoMigrate(ctx, db, nullRow{}); err != nil {
		t.Fatal(err)
	}
	if err := orm.InsertAll(ctx, db, []nullRow{{Name: "a"}, {Name: "b", Phone: new("a")}, {Name: "c", Phone: new("b")}, {Name: "a", Phone: new("c")}}); err != nil {
		t.Fatal(err)
	}
	seed := uint64(time.Now().UnixNano())
	r := rand.New(rand.NewPCG(seed, 2))
	rounds, refused := 3000, 0
	if n, err := strconv.Atoi(os.Getenv("GOICHI_ORM_ROUNDS")); err == nil {
		rounds = n
	}
	for range rounds {
		var args []any
		text := randomCondition(r, r.IntN(3), &args)
		want, err := orm.Get[int64](ctx, db, orm.Unsafe("SELECT COUNT(*) FROM orm_null WHERE ("+text+")"), args...)
		if err != nil {
			t.Fatalf("seed %d: %s %v: %v", seed, text, args, err)
		}
		got, err := db.From[nullRow]().Where(orm.Unsafe(text), args...).Count(ctx)
		if err != nil {
			refused++
			if !strings.Contains(err.Error(), "comparison with NULL") || want != 0 {
				t.Fatalf("seed %d: %s %v finds %d rows and is refused: %v", seed, text, args, want, err)
			}
			continue
		}
		if got != want {
			t.Fatalf("seed %d: %s %v finds %d rows, want %d", seed, text, args, got, want)
		}
	}
	if refused < rounds/20 {
		t.Errorf("only %d of %d conditions were refused", refused, rounds)
	}
}
