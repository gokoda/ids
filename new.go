package ids

import (
	"crypto/rand"
	"io"
	"sync"
	"time"
)

// New returns a new ID with the given type prefix, such as "emp" or "run",
// or with no prefix if prefix is "". The prefix is joined with an underscore
// unless a separator is given: New("emp", ids.Hyphen) gives "emp-01JF…".
// The separator is ignored when there is no prefix.
//
// New panics if the prefix is not 1 to 16 lowercase letters and digits
// starting with a letter, or if the separator is not Underscore or Hyphen:
// both are constants in code, so a bad one is a programming error.
//
// Use one separator per prefix: "-" sorts before "_", so mixing them breaks
// time ordering between the two forms.
//
// New is safe for concurrent use.
func New(prefix string, sep ...Separator) string {
	return newID(defaultGen, prefix, sep)
}

func newID(g *generator, prefix string, sep []Separator) string {
	s := Underscore
	switch len(sep) {
	case 0:
	case 1:
		s = sep[0]
	default:
		panic("ids.New: at most one separator")
	}
	if !s.valid() {
		panic("ids.New: separator must be ids.Underscore or ids.Hyphen")
	}
	if prefix == "" {
		s = 0
	} else if err := validPrefix(prefix); err != nil {
		panic("ids.New(" + prefix + "): " + err.Error())
	}
	return ID{prefix: prefix, sep: s, b: g.next()}.String()
}

var defaultGen = &generator{now: time.Now}

// Generator makes IDs from its own clock and entropy source, for tests that
// need predictable IDs or a fixed time. Most code uses the package-level New.
type Generator struct{ g *generator }

// GeneratorOption configures a Generator.
type GeneratorOption func(*generator)

// WithClock sets the clock (default time.Now).
func WithClock(now func() time.Time) GeneratorOption { return func(g *generator) { g.now = now } }

// WithEntropy sets the source of the random bits (default crypto/rand). The
// generator panics if the reader fails or runs out.
func WithEntropy(r io.Reader) GeneratorOption { return func(g *generator) { g.entropy = r } }

// NewGenerator returns a generator with its own monotonic state.
func NewGenerator(opts ...GeneratorOption) *Generator {
	g := &generator{now: time.Now}
	for _, o := range opts {
		o(g)
	}
	return &Generator{g: g}
}

// New is like the package-level New, using this generator.
func (g *Generator) New(prefix string, sep ...Separator) string { return newID(g.g, prefix, sep) }

// generator hands out strictly increasing 128-bit values: a 48-bit millisecond
// timestamp and 80 random bits. Within one millisecond, and when the clock
// steps backwards, it reuses the last timestamp and increments the random
// part instead of drawing a new one.
type generator struct {
	now     func() time.Time
	entropy io.Reader // nil means crypto/rand

	mu     sync.Mutex
	lastMs uint64
	rnd    [10]byte
}

func (g *generator) next() [16]byte {
	ms := uint64(g.now().UnixMilli())

	g.mu.Lock()
	if ms > g.lastMs {
		g.lastMs = ms
		if g.entropy == nil {
			rand.Read(g.rnd[:]) // never returns an error; crashes the program if randomness is unavailable
		} else if _, err := io.ReadFull(g.entropy, g.rnd[:]); err != nil {
			g.mu.Unlock()
			panic("ids: entropy source failed: " + err.Error())
		}
	} else if incr(g.rnd[:]) {
		// The 80-bit random part wrapped around: borrow the next millisecond.
		g.lastMs++
	}
	ms = g.lastMs
	var b [16]byte
	copy(b[6:], g.rnd[:])
	g.mu.Unlock()

	for i := 5; i >= 0; i-- {
		b[i] = byte(ms)
		ms >>= 8
	}
	return b
}

// incr adds one to the big-endian number in b and reports whether it
// overflowed to zero.
func incr(b []byte) bool {
	for i := len(b) - 1; i >= 0; i-- {
		b[i]++
		if b[i] != 0 {
			return false
		}
	}
	return true
}
