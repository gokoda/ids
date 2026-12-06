package ids

import (
	"bytes"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestNewFormat(t *testing.T) {
	s := New("emp")
	if !strings.HasPrefix(s, "emp_") || len(s) != len("emp_")+encodedLen {
		t.Fatalf("New(emp) = %s", s)
	}
	if err := Check(s, "emp"); err != nil {
		t.Fatal(err)
	}
	if s := New(""); len(s) != encodedLen || strings.Contains(s, "_") {
		t.Fatalf("New(\"\") = %s", s)
	}
}

func TestNewWithSeparator(t *testing.T) {
	for _, tt := range []struct {
		sep  []Separator
		want string
	}{
		{nil, "emp_"},
		{[]Separator{Underscore}, "emp_"},
		{[]Separator{Hyphen}, "emp-"},
	} {
		s := New("emp", tt.sep...)
		if !strings.HasPrefix(s, tt.want) || len(s) != len(tt.want)+encodedLen {
			t.Errorf("New(emp, %q) = %s", tt.sep, s)
		}
		if id := MustParse(s); id.String() != s {
			t.Errorf("Parse(%s).String() = %s", s, id)
		}
	}
	if s := New("", Hyphen); len(s) != encodedLen {
		t.Errorf("New(\"\", Hyphen) = %s, want no separator", s)
	}
}

func TestNewPanicsOnBadSeparator(t *testing.T) {
	for _, sep := range [][]Separator{{Separator('.')}, {0}, {Hyphen, Underscore}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("New(emp, %q) did not panic", sep)
				}
			}()
			New("emp", sep...)
		}()
	}
}

func TestNewTimeIsNow(t *testing.T) {
	before := time.Now().Truncate(time.Millisecond)
	got, err := Time(New("run"))
	after := time.Now()
	if err != nil {
		t.Fatal(err)
	}
	if got.Before(before) || got.After(after) {
		t.Errorf("Time = %v, want between %v and %v", got, before, after)
	}
}

func TestNewPanicsOnBadPrefix(t *testing.T) {
	for _, p := range []string{"Emp", "e_p", "1ab", "abcdefghijklmnopq", " "} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("New(%q) did not panic", p)
				}
			}()
			New(p)
		}()
	}
}

func TestNewIsSortedAndUnique(t *testing.T) {
	const n = 10_000
	got := make([]string, n)
	for i := range got {
		got[i] = New("emp")
	}
	if !sort.StringsAreSorted(got) {
		t.Fatal("IDs from one goroutine are not in increasing order")
	}
	seen := make(map[string]bool, n)
	for _, s := range got {
		if seen[s] {
			t.Fatalf("duplicate ID %s", s)
		}
		seen[s] = true
	}
}

func TestNewConcurrent(t *testing.T) {
	const workers, each = 8, 2000
	var mu sync.Mutex
	seen := make(map[string]bool, workers*each)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			local := make([]string, each)
			for i := range local {
				local[i] = New("")
			}
			if !sort.StringsAreSorted(local) {
				t.Error("IDs within a goroutine are not increasing")
			}
			mu.Lock()
			defer mu.Unlock()
			for _, s := range local {
				if seen[s] {
					t.Errorf("duplicate ID %s", s)
				}
				seen[s] = true
			}
		}()
	}
	wg.Wait()
}

func fixedClock(t time.Time) func() time.Time { return func() time.Time { return t } }

func TestMonotonicWithinMillisecond(t *testing.T) {
	at := time.UnixMilli(1_700_000_000_000)
	g := &generator{now: fixedClock(at)}
	prev := g.next()
	for range 1000 {
		cur := g.next()
		if bytes.Compare(cur[:], prev[:]) <= 0 {
			t.Fatalf("%x is not greater than %x", cur, prev)
		}
		if !(ID{b: cur}).Time().Equal(at) {
			t.Fatalf("timestamp changed within the same millisecond")
		}
		prev = cur
	}
}

func TestMonotonicWhenClockGoesBack(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_000)
	g := &generator{now: func() time.Time { return now }}
	first := g.next()
	now = now.Add(-time.Second)
	second := g.next()
	if bytes.Compare(second[:], first[:]) <= 0 {
		t.Fatalf("ID after clock step-back %x is not greater than %x", second, first)
	}
}

func TestRandomOverflowBorrowsNextMillisecond(t *testing.T) {
	at := time.UnixMilli(1_700_000_000_000)
	g := &generator{now: fixedClock(at)}
	first := g.next()
	for i := range g.rnd {
		g.rnd[i] = 0xFF
	}
	next := g.next()
	if bytes.Compare(next[:], first[:]) <= 0 {
		t.Fatal("ID after overflow is not greater")
	}
	if got := (ID{b: next}).Time(); !got.Equal(at.Add(time.Millisecond)) {
		t.Errorf("Time after overflow = %v, want %v", got, at.Add(time.Millisecond))
	}
}

func TestNewTicksReseed(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_000)
	g := &generator{now: func() time.Time { return now }}
	a := g.next()
	now = now.Add(time.Millisecond)
	b := g.next()
	// With a fresh random draw, the low 80 bits should not be a +1 of the last.
	if bytes.Equal(a[6:], b[6:]) {
		t.Error("random part was not redrawn on a new millisecond")
	}
}

func BenchmarkNew(b *testing.B) {
	for b.Loop() {
		New("emp")
	}
}

func BenchmarkParse(b *testing.B) {
	s := New("emp")
	for b.Loop() {
		Parse(s)
	}
}

func TestGeneratorWithClockAndEntropy(t *testing.T) {
	at := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	entropy := bytes.NewReader(bytes.Repeat([]byte{0xAB}, 20))
	g := NewGenerator(WithClock(func() time.Time { return at }), WithEntropy(entropy))
	a, b := g.New("emp"), g.New("emp", Hyphen)
	if tm, _ := Time(a); !tm.Equal(at) {
		t.Errorf("Time = %v", tm)
	}
	if a[len(a)-16:] == b[len(b)-16:] || !strings.HasPrefix(b, "emp-") {
		t.Errorf("a = %s, b = %s", a, b)
	}
	g2 := NewGenerator(WithClock(func() time.Time { return at }), WithEntropy(bytes.NewReader(bytes.Repeat([]byte{0xAB}, 10))))
	if c := g2.New("emp"); c != a {
		t.Errorf("same clock and entropy should give the same first ID: %s vs %s", c, a)
	}
	defer func() {
		if recover() == nil {
			t.Error("an exhausted entropy source should panic")
		}
	}()
	g3 := NewGenerator(WithEntropy(bytes.NewReader(nil)))
	g3.New("emp")
}
