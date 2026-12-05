package ids

// Crockford base32: digits and uppercase letters without I, L, O and U.
// The alphabet is in ASCII order, so encoded strings sort like the bytes.
const alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// encodedLen is the length of an encoded 128-bit value: 26 × 5 = 130 bits,
// so the first character only carries 3 bits and is always 0–7.
const encodedLen = 26

// decodeTable maps an ASCII byte to its 5-bit value, or 0xFF if invalid.
// Lowercase letters are accepted, and I/L decode as 1 and O as 0, as
// Crockford's spec recommends for human-typed input.
var decodeTable = func() [256]byte {
	var t [256]byte
	for i := range t {
		t[i] = 0xFF
	}
	for i := 0; i < len(alphabet); i++ {
		c := alphabet[i]
		t[c] = byte(i)
		if c >= 'A' && c <= 'Z' {
			t[c+'a'-'A'] = byte(i)
		}
	}
	for _, c := range "Ii" + "Ll" {
		t[c] = 1
	}
	t['O'], t['o'] = 0, 0
	return t
}()

// encode returns b as 26 Crockford base32 characters.
func encode(b [16]byte) string {
	var out [encodedLen]byte
	encodeTo(out[:], b)
	return string(out[:])
}

// encodeTo writes b as Crockford base32 into out, which must hold 26 bytes.
func encodeTo(out []byte, b [16]byte) {
	var hi, lo uint64
	for i := 0; i < 8; i++ {
		hi = hi<<8 | uint64(b[i])
		lo = lo<<8 | uint64(b[i+8])
	}
	for i := encodedLen - 1; i >= 0; i-- {
		out[i] = alphabet[lo&31]
		lo = lo>>5 | hi<<59
		hi >>= 5
	}
}

// decode parses 26 Crockford base32 characters. It reports false if s has
// the wrong length, an invalid character, or a value above 128 bits.
func decode(s string) (b [16]byte, ok bool) {
	if len(s) != encodedLen {
		return b, false
	}
	var hi, lo uint64
	for i := 0; i < encodedLen; i++ {
		v := decodeTable[s[i]]
		if v == 0xFF {
			return b, false
		}
		if i == 0 && v > 7 {
			return b, false // would overflow 128 bits
		}
		hi = hi<<5 | lo>>59
		lo = lo<<5 | uint64(v)
	}
	for i := 7; i >= 0; i-- {
		b[i] = byte(hi)
		b[i+8] = byte(lo)
		hi >>= 8
		lo >>= 8
	}
	return b, true
}
