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
// indent whatever the indent is, over 9 too; one under 1 is no
// array_indent set; and one the column of a sequence under a mapping
// cannot be counted with, at the end of an int's range, is an error and
// no text, where it wrote the items at column 0.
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

	// The column of the first item under the mapping at column 4.
	for array, column := range map[int]int{1: 5, 2: 6, 3: 6, 4: 8, 5: 5, 9: 9, 10: 10, 12: 12, 81: 81} {
		out := format(map[string]any{"indent": 2, "array_indent": array})
		if item := "    d:\n" + strings.Repeat(" ", column) + "- e\n"; !strings.Contains(out, item) {
			t.Errorf("array_indent %d: %q, want the first item at column %d", array, out, column)
		}

		if again := format2(t, map[string]any{"indent": 2, "array_indent": array}, out); again != out {
			t.Errorf("array_indent %d: %q read back and written is %q", array, out, again)
		}
	}

	for _, array := range []int{0, -1, -100000, math.MinInt64} {
		if out := format(map[string]any{"indent": 2, "array_indent": array}); out != two {
			t.Errorf("array_indent %d: %q, and %q with none", array, out, two)
		}

		four := format(map[string]any{"indent": 4})
		if out := format(map[string]any{"indent": 4, "array_indent": array}); out != four {
			t.Errorf("indent 4, array_indent %d: %q, and %q with none", array, out, four)
		}
	}

	// The mapping is at column 4: the last value the sum holds is 4 under
	// the end of the range.
	for _, array := range []int{math.MaxInt64, math.MaxInt64 - 1, math.MaxInt64 - 3} {
		out, err := formatter(t, map[string]any{"indent": 2, "array_indent": array}).Format([]byte(input))
		if err == nil || !strings.Contains(err.Error(), "array indent") || len(out) != 0 {
			t.Errorf("array_indent %d: got %q and the error %v, want no text and an error naming the array indent",
				array, out, err)
		}
	}
}

// format2 is text as the formatter of the configuration writes it.
func format2(t *testing.T, config map[string]any, text string) string {
	t.Helper()

	out, err := formatter(t, config).Format([]byte(text))
	if err != nil {
		t.Fatalf("%v: %q: %v", config, text, err)
	}

	return string(out)
}
