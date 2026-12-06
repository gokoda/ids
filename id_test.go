package ids

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const sample = "emp_01JF8Z3K6V0M2T7QW9XB4N5C8D"

func TestParseRoundTrip(t *testing.T) {
	for _, s := range []string{sample, "emp-01JF8Z3K6V0M2T7QW9XB4N5C8D", "01JF8Z3K6V0M2T7QW9XB4N5C8D", "a1b2_7ZZZZZZZZZZZZZZZZZZZZZZZZZ"} {
		id, err := Parse(s)
		if err != nil {
			t.Fatalf("Parse(%s): %v", s, err)
		}
		if id.String() != s {
			t.Errorf("Parse(%s).String() = %s", s, id.String())
		}
	}
}

func TestParseNormalisesCase(t *testing.T) {
	id, err := Parse("emp_01jf8z3k6v0m2t7qw9xb4n5c8d")
	if err != nil {
		t.Fatal(err)
	}
	if id.String() != sample {
		t.Errorf("String() = %s, want %s", id, sample)
	}
}

func TestParseRejects(t *testing.T) {
	for _, s := range []string{
		"",
		"emp_",
		"_01JF8Z3K6V0M2T7QW9XB4N5C8D",
		"Emp_01JF8Z3K6V0M2T7QW9XB4N5C8D",
		"1mp_01JF8Z3K6V0M2T7QW9XB4N5C8D",
		"e-p_01JF8Z3K6V0M2T7QW9XB4N5C8D",
		"abcdefghijklmnopq_01JF8Z3K6V0M2T7QW9XB4N5C8D",
		"emp_01JF8Z3K6V0M2T7QW9XB4N5C8",
		"emp_01JF8Z3K6V0M2T7QW9XB4N5C8DD",
		"emp_81JF8Z3K6V0M2T7QW9XB4N5C8D",
		"emp_x_01JF8Z3K6V0M2T7QW9XB4N5C8D",
		"emp+01JF8Z3K6V0M2T7QW9XB4N5C8D",
		"emp-_01JF8Z3K6V0M2T7QW9XB4N5C8D",
		"00000000000000000000000000",
		"emp_00000000000000000000000000",
	} {
		if _, err := Parse(s); !errors.Is(err, ErrInvalid) {
			t.Errorf("Parse(%q) err = %v, want ErrInvalid", s, err)
		}
	}
}

func TestCheck(t *testing.T) {
	if err := Check(sample, "emp"); err != nil {
		t.Errorf("Check(sample, emp) = %v", err)
	}
	if err := Check(sample, "run"); !errors.Is(err, ErrInvalid) {
		t.Errorf("Check with wrong prefix = %v, want ErrInvalid", err)
	}
	if err := Check(sample, ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("Check with empty prefix on prefixed id = %v, want ErrInvalid", err)
	}
	if err := Check("01JF8Z3K6V0M2T7QW9XB4N5C8D", ""); err != nil {
		t.Errorf("Check(unprefixed, \"\") = %v", err)
	}
	if err := Check("emp-01JF8Z3K6V0M2T7QW9XB4N5C8D", "emp"); err != nil {
		t.Errorf("Check(hyphenated, emp) = %v", err)
	}
	if err := Check("nope", "emp"); !errors.Is(err, ErrInvalid) {
		t.Errorf("Check(garbage) = %v, want ErrInvalid", err)
	}
}

func TestTime(t *testing.T) {
	at := time.Date(2026, 12, 5, 10, 30, 0, 123_000_000, time.UTC)
	var b [16]byte
	ms := at.UnixMilli()
	for i := 5; i >= 0; i-- {
		b[i] = byte(ms)
		ms >>= 8
	}
	s := "run_" + encode(b)
	got, err := Time(s)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(at) || got.Location() != time.UTC {
		t.Errorf("Time = %v, want %v", got, at)
	}
	if _, err := Time("bad"); !errors.Is(err, ErrInvalid) {
		t.Errorf("Time(bad) err = %v", err)
	}
}

func TestZeroID(t *testing.T) {
	var id ID
	if !id.IsZero() || id.String() != "" || id.Prefix() != "" {
		t.Errorf("zero ID = %q, IsZero %v", id.String(), id.IsZero())
	}
	if MustParse(sample).IsZero() {
		t.Error("parsed ID reports IsZero")
	}
}

func TestMustParsePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("MustParse did not panic")
		}
	}()
	MustParse("bad")
}

func TestIDIsComparable(t *testing.T) {
	m := map[ID]bool{MustParse(sample): true}
	if !m[MustParse(strings.ToLower(sample))] {
		t.Error("IDs that differ only in case should be equal map keys")
	}
}

func TestSeparatorIsPartOfIdentity(t *testing.T) {
	u := MustParse(sample)
	h := MustParse("emp-01JF8Z3K6V0M2T7QW9XB4N5C8D")
	if u == h {
		t.Error("IDs with different separators should not be equal")
	}
	if u.Prefix() != "emp" || h.Prefix() != "emp" || !u.Time().Equal(h.Time()) {
		t.Error("prefix and time should not depend on the separator")
	}
}
