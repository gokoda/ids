// Package ids generates sortable, URL-safe identifiers with an optional type
// prefix, such as "emp_01JF8Z3K6V0M2T7QW9XB4N5C8D".
//
// An ID is 128 bits: a 48-bit Unix millisecond timestamp followed by 80
// random bits from crypto/rand, written as 26 Crockford base32 characters.
// IDs sort by creation time as plain strings, and IDs made by one process are
// strictly increasing, even within the same millisecond.
//
// New returns a string because that is what domain types, JSON, SQL and
// protobuf all carry. Use Parse when you need to look inside an ID, or the
// ID type as a struct field if you want parsing done for you by
// encoding/json and database/sql.
package ids

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrInvalid is wrapped by every error from Parse, Check and Time.
var ErrInvalid = errors.New("ids: invalid id")

// Separator joins a prefix to the encoded value.
type Separator byte

const (
	// Underscore is the default separator ("emp_01JF…"). It keeps the whole
	// ID selectable with a double-click.
	Underscore Separator = '_'
	// Hyphen gives "emp-01JF…".
	Hyphen Separator = '-'
)

func (s Separator) valid() bool { return s == Underscore || s == Hyphen }

// maxPrefixLen bounds prefixes to keep IDs short.
const maxPrefixLen = 16

// ID is a parsed identifier. It is comparable and can be used as a map key.
// It remembers its separator, so "emp_X" and "emp-X" are different IDs.
// The zero value means "no ID".
type ID struct {
	prefix string
	sep    Separator
	b      [16]byte
}

// Parse parses s, which must be an optional prefix and separator ("_" or
// "-") followed by 26 base32 characters. Input is case-insensitive in the
// base32 part.
func Parse(s string) (ID, error) {
	var id ID
	body := s
	if i := strings.IndexAny(s, "_-"); i >= 0 {
		id.prefix, id.sep, body = s[:i], Separator(s[i]), s[i+1:]
		if err := validPrefix(id.prefix); err != nil {
			return ID{}, fmt.Errorf("%w %q: %v", ErrInvalid, s, err)
		}
	}
	b, ok := decode(body)
	if !ok {
		return ID{}, fmt.Errorf("%w %q: want %d base32 characters after the prefix", ErrInvalid, s, encodedLen)
	}
	if b == ([16]byte{}) {
		return ID{}, fmt.Errorf("%w %q: the all-zero value is not an id", ErrInvalid, s)
	}
	id.b = b
	return id, nil
}

// MustParse is like Parse but panics on error. Use it in tests and for
// constants.
func MustParse(s string) ID {
	id, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return id
}

// Check reports whether s is a valid ID with exactly the given prefix. Pass
// "" to require an ID without a prefix. Use it to validate IDs that arrive
// from outside the service.
func Check(s, prefix string) error {
	id, err := Parse(s)
	if err != nil {
		return err
	}
	if id.prefix != prefix {
		return fmt.Errorf("%w %q: want prefix %q", ErrInvalid, s, prefix)
	}
	return nil
}

// Time returns the creation time encoded in s.
func Time(s string) (time.Time, error) {
	id, err := Parse(s)
	if err != nil {
		return time.Time{}, err
	}
	return id.Time(), nil
}

// String returns the canonical form: prefix, separator and 26 uppercase
// base32 characters. It returns "" for the zero ID.
func (id ID) String() string {
	if id.IsZero() {
		return ""
	}
	if id.prefix == "" {
		return encode(id.b)
	}
	n := len(id.prefix)
	out := make([]byte, n+1+encodedLen)
	copy(out, id.prefix)
	out[n] = byte(id.sep)
	encodeTo(out[n+1:], id.b)
	return string(out)
}

// Prefix returns the type prefix, or "" if the ID has none.
func (id ID) Prefix() string { return id.prefix }

// Time returns the millisecond creation time, in UTC.
func (id ID) Time() time.Time {
	var ms int64
	for _, c := range id.b[:6] {
		ms = ms<<8 | int64(c)
	}
	return time.UnixMilli(ms).UTC()
}

// IsZero reports whether id is the zero ID.
func (id ID) IsZero() bool { return id == ID{} }

// validPrefix allows 1 to 16 lowercase ASCII letters and digits, starting
// with a letter.
func validPrefix(p string) error {
	if p == "" || len(p) > maxPrefixLen {
		return fmt.Errorf("prefix must be 1 to %d characters", maxPrefixLen)
	}
	for i := 0; i < len(p); i++ {
		c := p[i]
		switch {
		case c >= 'a' && c <= 'z':
		case c >= '0' && c <= '9' && i > 0:
		default:
			return errors.New("prefix must be lowercase letters and digits, starting with a letter")
		}
	}
	return nil
}
