package dropped

import (
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

func TestDropped(t *testing.T) {
	q := orm.New(nil, orm.Postgres).From[Row]()
	q.Eq("id", 3) // want
}
