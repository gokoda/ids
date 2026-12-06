package ids

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"testing"
)

var (
	_ sql.Scanner   = (*ID)(nil)
	_ driver.Valuer = ID{}
)

func TestJSON(t *testing.T) {
	type employee struct {
		ID      ID  `json:"id"`
		Manager *ID `json:"manager,omitempty"`
	}
	in := employee{ID: MustParse(sample)}
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"id":"` + sample + `"}`; string(b) != want {
		t.Fatalf("Marshal = %s, want %s", b, want)
	}
	var out employee
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if out.ID != in.ID {
		t.Errorf("round trip = %v, want %v", out.ID, in.ID)
	}
	if err := json.Unmarshal([]byte(`{"id":"nope"}`), &out); !errors.Is(err, ErrInvalid) {
		t.Errorf("Unmarshal(bad) err = %v, want ErrInvalid", err)
	}
	if err := json.Unmarshal([]byte(`{"id":""}`), &out); err != nil || !out.ID.IsZero() {
		t.Errorf("Unmarshal(empty) = %v, %v; want zero ID", out.ID, err)
	}
}

func TestValue(t *testing.T) {
	v, err := MustParse(sample).Value()
	if err != nil || v != sample {
		t.Errorf("Value = %v, %v", v, err)
	}
	v, err = ID{}.Value()
	if err != nil || v != nil {
		t.Errorf("zero Value = %v, %v; want nil", v, err)
	}
}

func TestScan(t *testing.T) {
	want := MustParse(sample)
	for _, src := range []any{sample, []byte(sample)} {
		var id ID
		if err := id.Scan(src); err != nil || id != want {
			t.Errorf("Scan(%T) = %v, %v", src, id, err)
		}
	}
	id := want
	if err := id.Scan(nil); err != nil || !id.IsZero() {
		t.Errorf("Scan(nil) = %v, %v; want zero", id, err)
	}
	for _, src := range []any{42, "bad"} {
		if err := id.Scan(src); !errors.Is(err, ErrInvalid) {
			t.Errorf("Scan(%v) err = %v, want ErrInvalid", src, err)
		}
	}
}

func FuzzParse(f *testing.F) {
	f.Add(sample)
	f.Add("01JF8Z3K6V0M2T7QW9XB4N5C8D")
	f.Add("a_oooooooooooooooooooooooooo")
	f.Add("emp-01JF8Z3K6V0M2T7QW9XB4N5C8D")
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		id, err := Parse(s)
		if err != nil {
			return
		}
		again, err := Parse(id.String())
		if err != nil {
			t.Fatalf("Parse(%q) ok but its String %q does not parse: %v", s, id.String(), err)
		}
		if again != id {
			t.Fatalf("round trip changed %q to %q", s, again.String())
		}
	})
}
