package orm

import (
	"bytes"
	"crypto/rand"
	"database/sql/driver"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"
)

var (
	errUUID  = errors.New("orm: not a UUID written as 0198c5a2-7b1e-7c3d-9f10-2a4b6c8d0e1f")
	uuidType = reflect.TypeFor[UUID]()
)

// UUID is a key made without asking the database. It is
// "0198c5a2-7b1e-7c3d-9f10-2a4b6c8d0e1f" in JSON and in text, in lower case.
// Values compare with ==. The zero UUID means not set: Insert gives a primary
// key that is not set a new one; elsewhere it is "" in JSON and an error to
// write. Use *UUID for a column that may be NULL.
type UUID [16]byte

// NewUUID returns a random UUID of version 7, which starts with the time, so
// new rows go to the end of the index. Whoever sees one can read when it was
// made; it is no secret, so do not use it as a password or session token.
func NewUUID() UUID {
	var u UUID
	rand.Read(u[:])
	now := time.Now()
	var ms [8]byte
	binary.BigEndian.PutUint64(ms[:], uint64(now.UnixMilli()))
	copy(u[:6], ms[2:])
	fraction := now.Nanosecond() % 1e6 * 4096 / 1e6
	u[6] = 0x70 | byte(fraction>>8)
	u[7] = byte(fraction)
	u[8] = 0x80 | u[8]&0x3f
	return u
}

// ParseUUID reads the 36-character form, of any version, in either case.
func ParseUUID(s string) (UUID, error) {
	var u UUID
	if len(s) != 36 || s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' {
		return UUID{}, errUUID
	}
	if n, err := hex.Decode(u[:], []byte(s[:8]+s[9:13]+s[14:18]+s[19:23]+s[24:])); err != nil || n != 16 {
		return UUID{}, errUUID
	}
	return u, nil
}

// IsZero reports whether u is not set.
func (u UUID) IsZero() bool { return u == UUID{} }

// String returns the 36-character form, or "" for the zero UUID.
func (u UUID) String() string {
	if u.IsZero() {
		return ""
	}
	var b [36]byte
	hex.Encode(b[0:8], u[0:4])
	hex.Encode(b[9:13], u[4:6])
	hex.Encode(b[14:18], u[6:8])
	hex.Encode(b[19:23], u[8:10])
	hex.Encode(b[24:], u[10:])
	b[8], b[13], b[18], b[23] = '-', '-', '-', '-'
	return string(b[:])
}

// Compare returns -1, 0 or 1 in the order of the bytes, which for NewUUID is
// the order of time.
func (u UUID) Compare(v UUID) int { return bytes.Compare(u[:], v[:]) }

// MarshalText writes String.
func (u UUID) MarshalText() ([]byte, error) { return []byte(u.String()), nil }

// UnmarshalText reads what ParseUUID does, and "" as the zero UUID.
func (u *UUID) UnmarshalText(text []byte) (err error) {
	if len(text) == 0 {
		*u = UUID{}
		return nil
	}
	*u, err = ParseUUID(string(text))
	return err
}

// Value is the UUID as the database reads it.
func (u UUID) Value() (driver.Value, error) {
	if u.IsZero() {
		return nil, errors.New("orm: the UUID is not set; use *UUID for NULL")
	}
	return u.String(), nil
}

// Scan reads a UUID or CHAR(36) column.
func (u *UUID) Scan(src any) (err error) {
	switch v := src.(type) {
	case string:
		*u, err = ParseUUID(v)
		return err
	case []byte:
		*u, err = ParseUUID(string(v))
		return err
	case nil:
		return errors.New("orm: NULL in a UUID; use *UUID")
	}
	return fmt.Errorf("orm: cannot read %T into a UUID", src)
}

// isUUID reports whether t is UUID or a type like it from another package.
func isUUID(t reflect.Type) bool {
	return t.Kind() == reflect.Array && t.Len() == 16 && t.Elem().Kind() == reflect.Uint8 && t.Name() == "UUID"
}

func isUUIDKey(t reflect.Type, sqlType string) bool {
	return isUUID(t) || (t.Kind() == reflect.String && strings.EqualFold(sqlType, "uuid"))
}

func setNewUUID(f reflect.Value) {
	u := NewUUID()
	if f.Kind() == reflect.String {
		f.SetString(u.String())
		return
	}
	reflect.Copy(f, reflect.ValueOf(u))
}
