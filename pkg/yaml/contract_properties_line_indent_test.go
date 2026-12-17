// Where the encoder writes a block collection's tag and anchor when they
// take a line of their own under the collection's key.

package yaml_test

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractAPropertiesLineIsWrittenPastItsKey: with sequences written
// at the column of their key, a sequence's tag or anchor on a line of its
// own is still written past that column, where a mapping's is, and what is
// written reads as the same value. At the key's column the output was not
// YAML.
func TestContractAPropertiesLineIsWrittenPastItsKey(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in     string
		indent int
		want   string
	}{
		{"k: # c\n !!seq # k\n  - a\n", 2, "k: # c\n  !!seq # k\n- a\n"},
		{"k: # c\n &x # k\n  - a\n  - b\n", 2, "k: # c\n  &x # k\n- a\n- b\n"},
		{"k: # c\n &x !!seq # k\n  - a\n", 2, "k: # c\n  &x !!seq # k\n- a\n"},
		{"- k: # c\n   !!seq # k\n    - a\n", 2, "- k: # c\n    !!seq # k\n  - a\n"},
		{"m:\n  k: # c\n   !!seq # k\n    - a\n", 2, "m:\n  k: # c\n    !!seq # k\n  - a\n"},
		{"k: # c\n !!seq # k\n  - a\n", 4, "k: # c\n    !!seq # k\n- a\n"},
		{"m:\n  k: # c\n   !!seq # k\n    - a\n", 4, "m:\n    k: # c\n        !!seq # k\n    - a\n"},
		// A mapping's entries are indented, and so is its properties line.
		{"k: # c\n !!map # k\n  a: 1\n", 2, "k: # c\n  !!map # k\n  a: 1\n"},
	} {
		var node yaml.Node

		if err := yaml.Unmarshal([]byte(tc.in), &node); err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}

		var out bytes.Buffer

		encoder := yaml.NewEncoder(&out)
		encoder.SetIndent(tc.indent)
		encoder.SetIndentlessBlockSequence(true)

		if err := encoder.Encode(&node); err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}

		if err := encoder.Close(); err != nil {
			t.Fatal(err)
		}

		if out.String() != tc.want {
			t.Errorf("%q was written as %q, want %q", tc.in, out.String(), tc.want)
		}

		var before, after any

		if err := yaml.Unmarshal([]byte(tc.in), &before); err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}

		if err := yaml.Unmarshal(out.Bytes(), &after); err != nil {
			t.Errorf("%q was written as %q, which does not read: %v", tc.in, out.String(), err)

			continue
		}

		if !reflect.DeepEqual(before, after) {
			t.Errorf("%q reads as %v, and written as %q, as %v", tc.in, before, out.String(), after)
		}
	}
}
