package ids

import (
	"bytes"
	"crypto/rand"
	"sort"
	"strings"
	"testing"
)

func TestEncodeKnownValues(t *testing.T) {
	var zero, max [16]byte
	for i := range max {
		max[i] = 0xFF
	}
	var one [16]byte
	one[15] = 1

	tests := []struct {
		in   [16]byte
		want string
	}{
		{zero, "00000000000000000000000000"},
		{one, "00000000000000000000000001"},
		{max, "7ZZZZZZZZZZZZZZZZZZZZZZZZZ"},
	}
	for _, tt := range tests {
		if got := encode(tt.in); got != tt.want {
			t.Errorf("encode(%x) = %s, want %s", tt.in, got, tt.want)
		}
	}
}

func TestDecodeRoundTrip(t *testing.T) {
	for range 1000 {
		var b [16]byte
		rand.Read(b[:])
		s := encode(b)
		if len(s) != encodedLen {
			t.Fatalf("len(encode) = %d", len(s))
		}
		got, ok := decode(s)
		if !ok || got != b {
			t.Fatalf("decode(encode(%x)) = %x, %v", b, got, ok)
		}
		got, ok = decode(strings.ToLower(s))
		if !ok || got != b {
			t.Fatalf("decode is not case-insensitive for %s", s)
		}
	}
}

func TestDecodeAliases(t *testing.T) {
	want, _ := decode("01010000000000000000000000")
	for _, s := range []string{"0I0L0000000000000000000000", "Oi0l0000000000000000000000"} {
		got, ok := decode(s)
		if !ok || got != want {
			t.Errorf("decode(%s) = %x, %v; want %x", s, got, ok, want)
		}
	}
}

func TestDecodeRejects(t *testing.T) {
	for _, s := range []string{
		"",
		"0000000000000000000000000",   // 25 chars
		"000000000000000000000000000", // 27 chars
		"80000000000000000000000000",  // overflows 128 bits
		"0000000000000000000000000U",  // U is not in the alphabet
		"0000000000000000000000000-",
		"0000000000000000000000000é"[:26],
	} {
		if _, ok := decode(s); ok {
			t.Errorf("decode(%q) succeeded, want failure", s)
		}
	}
}

func TestEncodingPreservesOrder(t *testing.T) {
	bs := make([][16]byte, 500)
	strs := make([]string, len(bs))
	for i := range bs {
		rand.Read(bs[i][:])
		bs[i][0] &= 0x0F // force some leading zeros to catch padding bugs
		bs[i][1] &= byte(i)
	}
	sort.Slice(bs, func(i, j int) bool { return bytes.Compare(bs[i][:], bs[j][:]) < 0 })
	for i := range bs {
		strs[i] = encode(bs[i])
	}
	if !sort.StringsAreSorted(strs) {
		t.Fatal("encoded strings do not sort in byte order")
	}
}
