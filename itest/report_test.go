package itest

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type (
	repLine struct {
		ID       int64
		Customer string `orm:"size=20"`
		ItemID   int64
		StaffID  *int64
		CashBill *string `orm:"size=20"`
		DebtBill *string `orm:"size=20"`
		SoldOn   orm.Date
		Kind     string `orm:"size=3"`
		Cash     float64
		Debt     float64
	}
	repItem struct {
		ID   int64
		Name string `orm:"size=50"`
	}
	repStaff struct {
		ID   int64
		Name string `orm:"size=50"`
	}
	repBill struct {
		ID    int64
		No    string `orm:"size=20,unique"`
		State string `orm:"size=10"`
	}
	repFee struct {
		ID      int64
		ItemID  int64
		Percent *float64
		Fixed   float64
	}
)

func (repLine) TableName() string  { return "orm_rep_line" }
func (repItem) TableName() string  { return "orm_rep_item" }
func (repStaff) TableName() string { return "orm_rep_staff" }
func (repBill) TableName() string  { return "orm_rep_bill" }
func (repFee) TableName() string   { return "orm_rep_fee" }

// The parts that every branch of the UNION shares are constants, written once.
const (
	repFeeOf   = "CASE WHEN f.percent IS NOT NULL THEN f.percent / 100 * "
	repShareOf = " ELSE f.fixed * "
	repTotal   = " / NULLIF(l.cash + l.debt, 0) END"

	repColumns = `l.id AS id, l.customer, i.name AS item, s.name AS staff, b.no AS bill, b.state, l.kind,
		` + repFeeOf + "l.cash" + repShareOf + "l.cash" + repTotal + ` AS cash_fee,
		` + repFeeOf + "l.debt" + repShareOf + "l.debt" + repTotal + ` AS debt_fee`

	repFrom = `
		FROM orm_rep_line l
		LEFT JOIN orm_rep_item i ON i.id = l.item_id
		LEFT JOIN orm_rep_staff s ON s.id = l.staff_id
		LEFT JOIN orm_rep_fee f ON f.item_id = l.item_id `

	repQuery = "SELECT 'cash' AS part, " + repColumns + repFrom + `
		JOIN orm_rep_bill b ON b.no = l.cash_bill WHERE @where
		UNION ALL
		SELECT 'debt' AS part, ` + repColumns + repFrom + `
		JOIN orm_rep_bill b ON b.no = l.debt_bill WHERE @where
		ORDER BY @sort`
)

type repRow struct {
	Part     string
	ID       int64
	Customer string
	Item     string
	Staff    *string
	Bill     string
	State    string
	Kind     string
	CashFee  *float64
	DebtFee  *float64
}

type repSearch struct {
	from, to              orm.Date
	kind, state, bill, by string
	customer              string
}

func (s repSearch) where() orm.Filter {
	f := orm.Where("l.sold_on BETWEEN ? AND ?", s.from, s.to)
	if s.kind != "" {
		f.Eq("l.kind", s.kind)
	}
	if s.state != "" {
		f.Eq("b.state", s.state)
	}
	if s.bill != "" {
		f.Contains("b.no", s.bill)
	}
	if s.customer != "" {
		f.Contains("l.customer", s.customer)
	}
	return f
}

// TestReport is a report as they grow in practice: the same joins and conditions
// in every branch of a UNION, search fields that may be empty, a fee that is a
// part of the price or shared out by what was paid, and joins that find nothing.
func TestReport(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_rep_line", "orm_rep_item", "orm_rep_staff", "orm_rep_bill", "orm_rep_fee")
		checkReport(t, db)
	})
}

func TestReportSQLite(t *testing.T) {
	db, _ := emptySQLite(t, keysOn)
	checkReport(t, db)
}

func checkReport(t *testing.T, db *orm.DB) {
	ctx := context.Background()
	if err := orm.AutoMigrate(ctx, db, repLine{}, repItem{}, repStaff{}, repBill{}, repFee{}); err != nil {
		t.Fatal(err)
	}
	day := func(n int) orm.Date { return orm.NewDate(2026, time.December, n) }
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(db.InsertAll(ctx, []repItem{{Name: "a"}, {Name: "b"}, {Name: "no fee"}}))
	must(db.InsertAll(ctx, []repStaff{{Name: "สมชาย"}}))
	must(db.InsertAll(ctx, []repFee{{ItemID: 1, Percent: new(10.0)}, {ItemID: 2, Fixed: 50}}))
	must(db.InsertAll(ctx, []repBill{{No: "C1", State: "print"}, {No: "C_2", State: "cancel"}, {No: "D1", State: "print"}}))
	must(db.InsertAll(ctx, []repLine{
		{Customer: "100", ItemID: 1, StaffID: new(int64(1)), CashBill: new("C1"), DebtBill: new("D1"), SoldOn: day(1), Kind: "OUT", Cash: 200, Debt: 100},
		{Customer: "101", ItemID: 2, CashBill: new("C1"), DebtBill: new("D1"), SoldOn: day(2), Kind: "OUT", Cash: 75, Debt: 25},
		{Customer: "102", ItemID: 2, CashBill: new("C_2"), SoldOn: day(3), Kind: "IN"},
		{Customer: "103", ItemID: 3, CashBill: new("C1"), SoldOn: day(4), Kind: "IN", Cash: 10},
		{Customer: "104", ItemID: 1, CashBill: new("C1"), SoldOn: day(20), Kind: "IN", Cash: 10},
	}))

	ask := func(s repSearch) (string, error) {
		s.from, s.to = day(1), day(10)
		rows, err := db.Select[repRow](ctx, repQuery, map[string]any{"where": s.where(), "sort": orm.Sort(s.by, "id", "part", "cash_fee")})
		var b strings.Builder
		fee := func(f *float64) string {
			if f == nil {
				return "-"
			}
			return fmt.Sprint(*f)
		}
		for _, r := range rows {
			fmt.Fprintf(&b, "%s%d %s/%s ", r.Part[:1], r.ID, fee(r.CashFee), fee(r.DebtFee))
		}
		return strings.TrimSpace(b.String()), err
	}
	for what, tt := range map[string]struct {
		s    repSearch
		want string
	}{
		"everything":        {repSearch{by: "id,part"}, "c1 20/10 d1 20/10 c2 37.5/12.5 d2 37.5/12.5 c3 -/- c4 -/-"},
		"one kind":          {repSearch{by: "part,-id", kind: "OUT"}, "c2 37.5/12.5 c1 20/10 d2 37.5/12.5 d1 20/10"},
		"one state":         {repSearch{state: "cancel"}, "c3 -/-"},
		"part of a number":  {repSearch{bill: "_"}, "c3 -/-"},
		"several":           {repSearch{by: "id", kind: "OUT", state: "print", bill: "D", customer: "10"}, "d1 20/10 d2 37.5/12.5"},
		"text that is SQL":  {repSearch{customer: "' OR 1=1 --"}, ""},
		"a sort not listed": {repSearch{by: "state"}, "error"},
	} {
		got, err := ask(tt.s)
		if tt.want == "error" {
			if err == nil {
				t.Errorf("%s: no error", what)
			}
			continue
		}
		if err != nil || got != tt.want {
			t.Errorf("%s:\n got %s %v\nwant %s", what, got, err, tt.want)
		}
	}

	type noNull struct{ Staff string }
	_, err := db.Select[noNull](ctx, "SELECT s.name AS staff "+repFrom+"WHERE l.id = 2")
	if err == nil || !strings.Contains(err.Error(), "COALESCE") {
		t.Errorf("a NULL of a LEFT JOIN read into a string: %v", err)
	}
	type name struct{ Name string }
	_, err = db.Select[name](ctx, "SELECT i.name, s.name "+repFrom)
	if err == nil || !strings.Contains(err.Error(), "twice") {
		t.Errorf("two columns with one name: %v", err)
	}
}
