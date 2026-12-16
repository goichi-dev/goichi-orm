package orm

import (
	"testing"
	"time"
)

func TestDateText(t *testing.T) {
	for in, want := range map[string]Date{
		"2026-12-16": {2026, 12, 16}, "0001-01-01": {1, 1, 1}, "9999-12-31": {9999, 12, 31}, "2024-02-29": {2024, 2, 29},
	} {
		got, err := ParseDate(in)
		if err != nil || got != want || got.String() != in {
			t.Errorf("%s: %+v %v", in, got, err)
		}
	}
	for _, in := range []string{"", "2026-2-3", "2026-02-30", "2023-02-29", "1900-02-29", "2026-13-01", "2026-00-10", "2026-01-00", "0000-01-01", "16/12/2026",
		"2026-12-16T00:00:00Z", " 2026-12-16", "2026-12-1६", "+026-12-16", "2026:12:16", "2026-12-161"} {
		if d, err := ParseDate(in); err == nil {
			t.Errorf("%q read as %v", in, d)
		}
	}
	var d Date
	if err := d.UnmarshalText(nil); err != nil || !d.IsZero() {
		t.Error(d, err)
	}
	if b, err := (Date{}).MarshalText(); err != nil || string(b) != "" {
		t.Error(string(b), err)
	}
	for _, bad := range []Date{{2026, 2, 30}, {0, 1, 1}, {10000, 1, 1}, {2026, 0, 1}, {2026, 1, -1}} {
		if _, err := bad.MarshalText(); err == nil {
			t.Errorf("%+v marshalled", bad)
		}
		if _, err := bad.Value(); err == nil {
			t.Errorf("%+v written", bad)
		}
	}
	if _, err := (Date{}).Value(); err == nil {
		t.Error("the zero Date was written")
	}
}

func TestDateArithmetic(t *testing.T) {
	bangkok := time.FixedZone("+07", 7*3600)
	late := time.Date(2026, 12, 15, 18, 0, 0, 0, time.UTC)
	if got := DateOf(late.In(bangkok)); got != NewDate(2026, 12, 16) {
		t.Error(got)
	}
	if got := TimeOfDayOf(time.Date(2026, 12, 15, 18, 30, 15, 123456789, time.UTC).In(bangkok)); got != (TimeOfDay{1, 30, 15, 123456}) {
		t.Error(got)
	}
	if got := NewDate(2026, 12, 31).AddDays(1); got != NewDate(2027, 1, 1) {
		t.Error(got)
	}
	if got := NewDate(2024, 3, 1).AddDays(-1); got != NewDate(2024, 2, 29) {
		t.Error(got)
	}
	if got := NewDate(2026, 12, 16).At(NewTimeOfDay(8, 30, 0), bangkok); !got.Equal(time.Date(2026, 12, 16, 1, 30, 0, 0, time.UTC)) {
		t.Error(got)
	}
	if NewDate(2026, 1, 31).Compare(NewDate(2026, 2, 1)) != -1 || NewDate(2026, 1, 2).Compare(NewDate(2026, 1, 1)) != 1 || NewDate(2026, 1, 1).Compare(NewDate(2026, 1, 1)) != 0 {
		t.Error("Compare")
	}
}

func TestTimeOfDayText(t *testing.T) {
	for in, want := range map[string]TimeOfDay{
		"08:30": {8, 30, 0, 0}, "00:00": {}, "23:59:59.999999": {23, 59, 59, 999999}, "08:30:15": {8, 30, 15, 0}, "08:30:15.5": {8, 30, 15, 500000}, "08:30:00.000001": {8, 30, 0, 1},
	} {
		got, err := ParseTimeOfDay(in)
		if err != nil || got != want || got.String() != in {
			t.Errorf("%s: %+v %v", in, got, err)
		}
	}
	if got, err := ParseTimeOfDay("08:30:00.000000"); err != nil || got.String() != "08:30" {
		t.Error(got, err)
	}
	for _, in := range []string{"", "8:30", "24:00", "24:00:00", "08:60", "08:30:60", "08:30:15+07", "08:30:15.", "08:30.5", "08:30:15.1234567", "-01:00", "100:00:00", "08:30:15.-1", "08.30"} {
		if got, err := ParseTimeOfDay(in); err == nil {
			t.Errorf("%q read as %v", in, got)
		}
	}
	for _, bad := range []TimeOfDay{{24, 0, 0, 0}, {-1, 0, 0, 0}, {8, 60, 0, 0}, {8, 0, 60, 0}, {8, 0, 0, 1000000}, {8, 0, 0, -1}} {
		if _, err := bad.Value(); err == nil {
			t.Errorf("%+v written", bad)
		}
		if _, err := bad.MarshalText(); err == nil {
			t.Errorf("%+v marshalled", bad)
		}
	}
	if NewTimeOfDay(8, 30, 0).Compare(NewTimeOfDay(8, 29, 59)) != 1 || NewTimeOfDay(8, 0, 0).Compare(NewTimeOfDay(17, 0, 0)) != -1 {
		t.Error("Compare")
	}
}

func TestDateAndTimeOfDayScan(t *testing.T) {
	utc := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	dates := []struct {
		src  any
		want Date
		ok   bool
	}{
		{utc, Date{2026, 12, 16}, true},
		{utc.In(time.FixedZone("+07", 7*3600)), Date{}, false},
		{utc.Add(time.Nanosecond), Date{}, false},
		{time.Time{}, Date{}, true},
		{"2026-12-16", Date{2026, 12, 16}, true},
		{[]byte("2026-12-16"), Date{2026, 12, 16}, true},
		{"0000-00-00", Date{}, true},
		{"infinity", Date{}, false},
		{nil, Date{}, false},
		{int64(1), Date{}, false},
	}
	for _, tt := range dates {
		var got Date
		if err := got.Scan(tt.src); (err == nil) != tt.ok || got != tt.want {
			t.Errorf("Date from %v: %v %v", tt.src, got, err)
		}
	}
	times := []struct {
		src  any
		want TimeOfDay
		ok   bool
	}{
		{"08:30:15.5", TimeOfDay{8, 30, 15, 500000}, true},
		{[]byte("08:30:00.000000"), TimeOfDay{8, 30, 0, 0}, true},
		{time.Date(0, 1, 1, 8, 30, 0, 1000, time.UTC), TimeOfDay{8, 30, 0, 1}, true},
		{time.Date(0, 1, 1, 8, 30, 0, 0, time.FixedZone("", 3600)), TimeOfDay{}, false},
		{utc, TimeOfDay{}, false},
		{"838:59:59", TimeOfDay{}, false},
		{"08:30:15+07", TimeOfDay{}, false},
		{nil, TimeOfDay{}, false},
		{1.5, TimeOfDay{}, false},
	}
	for _, tt := range times {
		var got TimeOfDay
		if err := got.Scan(tt.src); (err == nil) != tt.ok || got != tt.want {
			t.Errorf("TimeOfDay from %v: %v %v", tt.src, got, err)
		}
	}
}
