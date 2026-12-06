package ids_test

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gokoda/ids"
)

func ExampleNew() {
	id := ids.New("emp")

	fmt.Println(strings.HasPrefix(id, "emp_"), len(id))
	// Output: true 30
}

func ExampleNew_hyphen() {
	id := ids.New("emp", ids.Hyphen)

	fmt.Println(strings.HasPrefix(id, "emp-"), len(id))
	// Output: true 30
}

func ExampleCheck() {
	// Validate an ID that came from a request before using it.
	err := ids.Check("run_01JF8Z3K6V0M2T7QW9XB4N5C8D", "emp")

	fmt.Println(err)
	// Output: ids: invalid id "run_01JF8Z3K6V0M2T7QW9XB4N5C8D": want prefix "emp"
}

func ExampleParse() {
	id, err := ids.Parse("emp_01jf8z3k6v0m2t7qw9xb4n5c8d")
	if err != nil {
		panic(err)
	}

	fmt.Println(id.Prefix())
	fmt.Println(id)
	fmt.Println(id.Time().Format("2006-01-02"))
	// Output:
	// emp
	// emp_01JF8Z3K6V0M2T7QW9XB4N5C8D
	// 2024-12-17
}

func ExampleID_json() {
	type Payrun struct {
		ID ids.ID `json:"id"`
	}

	var p Payrun
	err := json.Unmarshal([]byte(`{"id":"run_01JF8Z3K6V0M2T7QW9XB4N5C8D"}`), &p)

	fmt.Println(p.ID.Prefix(), err)
	// Output: run <nil>
}
