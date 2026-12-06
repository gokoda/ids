package ids

import (
	"database/sql/driver"
	"fmt"
)

// MarshalText implements encoding.TextMarshaler, which encoding/json also
// uses. The zero ID marshals to an empty string.
func (id ID) MarshalText() ([]byte, error) {
	return []byte(id.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler. An empty input gives
// the zero ID.
func (id *ID) UnmarshalText(b []byte) error {
	if len(b) == 0 {
		*id = ID{}
		return nil
	}
	v, err := Parse(string(b))
	if err != nil {
		return err
	}
	*id = v
	return nil
}

// Value implements driver.Valuer. IDs are stored as text in their canonical
// form, and the zero ID is stored as NULL.
func (id ID) Value() (driver.Value, error) {
	if id.IsZero() {
		return nil, nil
	}
	return id.String(), nil
}

// Scan implements sql.Scanner for text columns. NULL scans to the zero ID.
func (id *ID) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*id = ID{}
		return nil
	case string:
		return id.UnmarshalText([]byte(v))
	case []byte:
		return id.UnmarshalText(v)
	default:
		return fmt.Errorf("%w: cannot scan %T into ids.ID", ErrInvalid, src)
	}
}

// Bytes returns the 128-bit value of the ID: 6 bytes of milliseconds and 10
// random bytes, big-endian, without the prefix.
func (id ID) Bytes() [16]byte { return id.b }

// FromBytes builds an ID from a prefix ("" for none) and a 128-bit value,
// joined with an underscore.
func FromBytes(prefix string, b [16]byte) (ID, error) {
	id := ID{prefix: prefix, b: b}
	if prefix != "" {
		if err := validPrefix(prefix); err != nil {
			return ID{}, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		id.sep = Underscore
	}
	if b == ([16]byte{}) {
		return ID{}, fmt.Errorf("%w: the all-zero value is not an id", ErrInvalid)
	}
	return id, nil
}

// MarshalBinary encodes the ID compactly: the prefix and separator as text,
// then the 16 raw bytes (30 bytes for "emp_…" instead of 30 characters of
// text, 16 for an unprefixed ID). The zero ID encodes as no bytes.
func (id ID) MarshalBinary() ([]byte, error) {
	if id.IsZero() {
		return nil, nil
	}
	out := make([]byte, 0, len(id.prefix)+1+16)
	if id.prefix != "" {
		out = append(append(out, id.prefix...), byte(id.sep))
	}
	return append(out, id.b[:]...), nil
}

// UnmarshalBinary decodes what MarshalBinary produced.
func (id *ID) UnmarshalBinary(data []byte) error {
	if len(data) == 0 {
		*id = ID{}
		return nil
	}
	if len(data) < 16 {
		return fmt.Errorf("%w: binary id is %d bytes, want at least 16", ErrInvalid, len(data))
	}
	var v ID
	copy(v.b[:], data[len(data)-16:])
	if head := data[:len(data)-16]; len(head) > 0 {
		if len(head) < 2 || !Separator(head[len(head)-1]).valid() {
			return fmt.Errorf("%w: binary id has a malformed prefix", ErrInvalid)
		}
		v.prefix, v.sep = string(head[:len(head)-1]), Separator(head[len(head)-1])
		if err := validPrefix(v.prefix); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalid, err)
		}
	}
	if v.b == ([16]byte{}) {
		return fmt.Errorf("%w: the all-zero value is not an id", ErrInvalid)
	}
	*id = v
	return nil
}
