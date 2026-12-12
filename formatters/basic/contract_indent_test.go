// What an indent outside what the encoder writes is written as.

package basic_test

import (
	"math"
	"strings"
	"testing"
)

// TestContractIndentIsBounded: an indent of 2 to 9 is written as asked, and
// an indent of 1, over 9 or under 0 as 2, mappings and sequences alike: a
// document formatted under one is byte for byte what it is under 2, so
// that no indent makes a level of nesting cost more than nine columns, or
// overflows into none. An array_indent that is set is the sequences'
// indent whatever the indent is.
func TestContractIndentIsBounded(t *testing.T) {
	t.Parallel()

	const input = "a:\n  b:\n    c: 1\n    d:\n      - e\n      - - f\n        - g: 2\n"

	const nested = "a:\n  b:\n    c: 1\n"

	for _, indent := range []int{2, 4, 9} {
		out, err := formatter(t, map[string]any{"indent": indent}).Format([]byte(nested))
		if err != nil {
			t.Fatalf("indent %d: %v", indent, err)
		}

		pad := strings.Repeat(" ", indent)
		if expect := "a:\n" + pad + "b:\n" + pad + pad + "c: 1\n"; string(out) != expect {
			t.Errorf("indent %d: %q, want it indented by %d: %q", indent, out, indent, expect)
		}
	}

	format := func(config map[string]any) string {
		out, err := formatter(t, config).Format([]byte(input))
		if err != nil {
			t.Fatalf("%v: %v", config, err)
		}

		return string(out)
	}

	two := format(map[string]any{"indent": 2})
	if two != "a:\n  b:\n    c: 1\n    d:\n      - e\n      - - f\n        - g: 2\n" {
		t.Fatalf("indent 2: %q", two)
	}

	for _, indent := range []int{1, 10, 100, 100000, 2000000000, math.MaxInt64, -1} {
		if out := format(map[string]any{"indent": indent}); out != two {
			t.Errorf("indent %d: %q, and %q under an indent of 2", indent, out, two)
		}
	}

	set := format(map[string]any{"indent": 2, "array_indent": 4})
	if set == two {
		t.Fatalf("array_indent 4 writes what no array_indent does: %q", set)
	}

	for _, indent := range []int{1, 10, 100, -1} {
		if out := format(map[string]any{"indent": indent, "array_indent": 4}); out != set {
			t.Errorf("indent %d, array_indent 4: %q, and %q under an indent of 2", indent, out, set)
		}
	}
}
