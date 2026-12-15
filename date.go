package orm

import (
	"cmp"
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"
)

var (
	dateType      = reflect.TypeFor[Date]()
	timeOfDayType = reflect.TypeFor[TimeOfDay]()
)

// Date is a day without a time or a zone, for a DATE column: a birth date or
// an appointment day, which a time.Time can move to the day before when its
// zone changes. It is "2026-12-16" in JSON and in text. Values compare with
// ==. The zero Date means not set: it is "" in JSON and an error to write;
// use *Date for a column that may be NULL.
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

// TimeOfDay is a time on the clock without a day or a zone, for a TIME
// column: an opening hour or an appointment slot. It is "08:30" in JSON and
// in text, with ":15" or ":15.5" added when there are seconds. Values compare
// with ==. The zero TimeOfDay is midnight; use *TimeOfDay for a column that
// may be NULL.
type TimeOfDay struct {
	Hour        int
	Minute      int
	Second      int
	Microsecond int
}

// NewDate returns the day. One that does not exist, such as 30 February, is
// not changed into another; Valid reports it and writing it is an error.
func NewDate(year int, month time.Month, day int) Date { return Date{year, month, day} }

// DateOf returns the day t falls on in t's own zone. For today in Bangkok:
// DateOf(time.Now().In(bangkok)).
func DateOf(t time.Time) Date {
	y, m, d := t.Date()
	return Date{y, m, d}
}

// ParseDate reads "2026-12-16".
func ParseDate(s string) (Date, error) {
	n, ok := digits(s, "dddd-dd-dd")
	d := Date{n[0], time.Month(n[1]), n[2]}
	if !ok || !d.Valid() {
		return Date{}, errors.New("orm: not a date written as 2026-12-16")
	}
	return d, nil
}

// Valid reports whether the day exists, in the years 1 to 9999.
func (d Date) Valid() bool {
	return d.Year >= 1 && d.Year <= 9999 && d.Month >= 1 && d.Month <= 12 && d.Day >= 1 && DateOf(d.At(TimeOfDay{}, time.UTC)) == d
}

// IsZero reports whether d is not set.
func (d Date) IsZero() bool { return d == Date{} }

// String returns "2026-12-16", or "" for the zero Date.
func (d Date) String() string {
	if d.IsZero() {
		return ""
	}
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, int(d.Month), d.Day)
}

// At returns the moment the clock shows t on day d in loc.
func (d Date) At(t TimeOfDay, loc *time.Location) time.Time {
	return time.Date(d.Year, d.Month, d.Day, t.Hour, t.Minute, t.Second, t.Microsecond*1000, loc)
}

// AddDays returns the day n days later, or earlier when n is negative.
func (d Date) AddDays(n int) Date {
	return DateOf(time.Date(d.Year, d.Month, d.Day+n, 0, 0, 0, 0, time.UTC))
}

// Compare returns -1, 0 or 1 as d is before, the same as or after e.
func (d Date) Compare(e Date) int {
	return cmp.Or(cmp.Compare(d.Year, e.Year), cmp.Compare(d.Month, e.Month), cmp.Compare(d.Day, e.Day))
}

// MarshalText writes String; a day that does not exist is an error.
func (d Date) MarshalText() ([]byte, error) {
	if !d.IsZero() && !d.Valid() {
		return nil, errors.New("orm: the Date does not exist")
	}
	return []byte(d.String()), nil
}

// UnmarshalText reads what ParseDate does, and "" as the zero Date.
func (d *Date) UnmarshalText(text []byte) (err error) {
	if len(text) == 0 {
		*d = Date{}
		return nil
	}
	*d, err = ParseDate(string(text))
	return err
}

// Value is the day as the database reads it.
func (d Date) Value() (driver.Value, error) {
	if d.IsZero() {
		return nil, errors.New("orm: the Date is not set; use *Date for NULL")
	}
	if !d.Valid() {
		return nil, errors.New("orm: the Date does not exist")
	}
	return d.String(), nil
}

// Scan reads a DATE column. A column that also holds a time is an error, as
// its day depends on the zone. MySQL's 0000-00-00 is the zero Date.
func (d *Date) Scan(src any) (err error) {
	switch v := src.(type) {
	case time.Time:
		if v.IsZero() {
			*d = Date{}
			return nil
		}
		if h, m, s := v.Clock(); h|m|s|v.Nanosecond() != 0 {
			return errors.New("orm: the column holds a time too; read it into time.Time")
		}
		*d = DateOf(v)
		return nil
	case string:
		return d.scanText(v)
	case []byte:
		return d.scanText(string(v))
	case nil:
		return errors.New("orm: NULL in a Date; use *Date")
	}
	return fmt.Errorf("orm: cannot read %T into a Date", src)
}

func (d *Date) scanText(s string) (err error) {
	if s == "0000-00-00" {
		*d = Date{}
		return nil
	}
	*d, err = ParseDate(s)
	return err
}

// NewTimeOfDay returns the time on the clock. One that does not exist, such as
// 25:00, is not changed; Valid reports it and writing it is an error.
func NewTimeOfDay(hour, minute, second int) TimeOfDay { return TimeOfDay{hour, minute, second, 0} }

// TimeOfDayOf returns what the clock shows at t in t's own zone, cut to the
// microseconds a database keeps.
func TimeOfDayOf(t time.Time) TimeOfDay {
	h, m, s := t.Clock()
	return TimeOfDay{h, m, s, t.Nanosecond() / 1000}
}

// ParseTimeOfDay reads "08:30", "08:30:15" or "08:30:15.5", up to
// microseconds.
func ParseTimeOfDay(s string) (TimeOfDay, error) {
	clock, fraction, hasFraction := strings.Cut(s, ".")
	layout := "dd:dd:dd"
	if len(clock) == 5 && !hasFraction {
		layout = "dd:dd"
	}
	n, ok := digits(clock, layout)
	t := TimeOfDay{Hour: n[0], Minute: n[1], Second: n[2]}
	if hasFraction {
		ok = ok && len(fraction) >= 1 && len(fraction) <= 6
		if ok {
			us, good := digits(fraction+strings.Repeat("0", 6-len(fraction)), "dddddd")
			t.Microsecond, ok = us[0], good
		}
	}
	if !ok || !t.Valid() {
		return TimeOfDay{}, errors.New("orm: not a time of day written as 08:30 or 08:30:15")
	}
	return t, nil
}

// Valid reports whether the time is from 00:00 to 23:59:59.999999.
func (t TimeOfDay) Valid() bool {
	return t.Hour >= 0 && t.Hour < 24 && t.Minute >= 0 && t.Minute < 60 && t.Second >= 0 && t.Second < 60 &&
		t.Microsecond >= 0 && t.Microsecond < 1000000
}

// String returns "08:30", "08:30:15" or "08:30:15.5".
func (t TimeOfDay) String() string {
	s := fmt.Sprintf("%02d:%02d", t.Hour, t.Minute)
	if t.Second != 0 || t.Microsecond != 0 {
		s += fmt.Sprintf(":%02d", t.Second)
	}
	if t.Microsecond != 0 {
		s += strings.TrimRight(fmt.Sprintf(".%06d", t.Microsecond), "0")
	}
	return s
}

// Compare returns -1, 0 or 1 as t is before, the same as or after u.
func (t TimeOfDay) Compare(u TimeOfDay) int {
	return cmp.Or(cmp.Compare(t.Hour, u.Hour), cmp.Compare(t.Minute, u.Minute), cmp.Compare(t.Second, u.Second), cmp.Compare(t.Microsecond, u.Microsecond))
}

// MarshalText writes String; a time that does not exist is an error.
func (t TimeOfDay) MarshalText() ([]byte, error) {
	if !t.Valid() {
		return nil, errors.New("orm: the TimeOfDay does not exist")
	}
	return []byte(t.String()), nil
}

// UnmarshalText reads what ParseTimeOfDay does. "" is an error, not midnight.
func (t *TimeOfDay) UnmarshalText(text []byte) (err error) {
	*t, err = ParseTimeOfDay(string(text))
	return err
}

// Value is the time as the database reads it.
func (t TimeOfDay) Value() (driver.Value, error) {
	if !t.Valid() {
		return nil, errors.New("orm: the TimeOfDay does not exist")
	}
	return t.String(), nil
}

// Scan reads a TIME column. A value outside one day (MySQL's TIME goes to 838
// hours, Postgres has 24:00) or with a zone is an error.
func (t *TimeOfDay) Scan(src any) (err error) {
	switch v := src.(type) {
	case string:
		*t, err = ParseTimeOfDay(v)
		return err
	case []byte:
		*t, err = ParseTimeOfDay(string(v))
		return err
	case time.Time:
		_, offset := v.Zone()
		if v.Year() != 0 || v.YearDay() != 1 || offset != 0 {
			return errors.New("orm: the column holds a day or a zone too; read it into time.Time")
		}
		*t = TimeOfDayOf(v)
		return nil
	case nil:
		return errors.New("orm: NULL in a TimeOfDay; use *TimeOfDay")
	}
	return fmt.Errorf("orm: cannot read %T into a TimeOfDay", src)
}

// digits reads the numbers of s, which must have the shape of layout: d is a
// digit, anything else is itself.
func digits(s, layout string) (n [3]int, ok bool) {
	if len(s) != len(layout) {
		return n, false
	}
	i := 0
	for j := range len(layout) {
		switch {
		case layout[j] != 'd':
			if s[j] != layout[j] {
				return n, false
			}
			i++
		case !isDigit(s[j]):
			return n, false
		default:
			n[i] = n[i]*10 + int(s[j]-'0')
		}
	}
	return n, true
}
