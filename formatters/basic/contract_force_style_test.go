// What force_quote_style and force_array_style write: the one style asked
// for, on every node that can carry it, and nothing else of the node.

package basic_test

import (
	"reflect"
	"testing"
)

// forced formats each document with the option set and holds the result to
// the text expected and to the reading of the input.
func forced(t *testing.T, option, value string, documents map[string]string) {
	t.Helper()

	f := formatter(t, map[string]any{option: value})

	for input, want := range documents {
		meant, err := decode([]byte(input))
		if err != nil {
			t.Fatalf("%q: %v", input, err)
		}

		out, err := f.Format([]byte(input))
		if err != nil {
			t.Fatalf("%s %s: %q: %v", option, value, input, err)
		}

		if string(out) != want {
			t.Errorf("%s %s: %q was written as %q, not %q", option, value, input, out, want)
		}

		read, err := decode(out)
		if err != nil {
			t.Errorf("%s %s: %q was written as %q, which does not parse: %v", option, value, input, out, err)

			continue
		}

		if !reflect.DeepEqual(meant, read) {
			t.Errorf("%s %s: %q read as %v, and its output %q as %v", option, value, input, meant, out, read)
		}
	}
}

// TestContractForceQuoteStyleReachesTaggedScalars: a quoted scalar written
// with its tag is quoted the way asked as any other is, and keeps its tag.
func TestContractForceQuoteStyleReachesTaggedScalars(t *testing.T) {
	t.Parallel()

	forced(t, "force_quote_style", "single", map[string]string{
		"a: !!str \"x\"\nb: \"y\"\n": "a: !!str 'x'\nb: 'y'\n",
		"a: !!int \"42\"\n":          "a: !!int '42'\n",
		"a: !mine \"x\"\n":           "a: !mine 'x'\n",
		"- !!str \"x\"\n- \"y\"\n":   "- !!str 'x'\n- 'y'\n",
		"!!str \"k\": 1\n":           "!!str 'k': 1\n",
		"a: !!str 'x'\nb: !!str x\n": "a: !!str 'x'\nb: !!str x\n",
		// A character single quotes cannot hold stays in double ones.
		"a: !!str \"x\\a\"\nb: \"y\"\n": "a: !!str \"x\\a\"\nb: 'y'\n",
	})

	forced(t, "force_quote_style", "double", map[string]string{
		"a: !!str 'x'\nb: 'y'\n":       "a: !!str \"x\"\nb: \"y\"\n",
		"a: !mine 'x'\n":               "a: !mine \"x\"\n",
		"a: !!str \"x\"\nb: !!str x\n": "a: !!str \"x\"\nb: !!str x\n",
	})
}

// TestContractForceArrayStyleBlockReachesFlowMappings: whatever is inside a
// flow mapping is written in flow style, so a sequence there is written in
// block style with the mappings around it. A mapping that holds no sequence
// with an item stays as written.
func TestContractForceArrayStyleBlockReachesFlowMappings(t *testing.T) {
	t.Parallel()

	forced(t, "force_array_style", "block", map[string]string{
		"a: {b: [1, 2]}\n":              "a:\n  b:\n    - 1\n    - 2\n",
		"a: {b: 1, c: {d: [1]}}\n":      "a:\n  b: 1\n  c:\n    d:\n      - 1\n",
		"- {a: [1], b: 2}\n":            "- a:\n    - 1\n  b: 2\n",
		"a: [{b: [1]}, {c: 2}]\n":       "a:\n  - b:\n      - 1\n  - {c: 2}\n",
		"{a: [1]}\n":                    "a:\n  - 1\n",
		"a: {b: 1}\nc: [1]\n":           "a: {b: 1}\nc:\n  - 1\n",
		"a: {b: []}\nc: {d: {e: []}}\n": "a: {b: []}\nc: {d: {e: []}}\n",
		"a: &x [1]\nb: {c: *x}\n":       "a: &x\n  - 1\nb: {c: *x}\n",
	})
}

// TestContractForceArrayStyleKeepsTheTag: the option is the sequence's
// style, and a sequence written with its tag keeps it.
func TestContractForceArrayStyleKeepsTheTag(t *testing.T) {
	t.Parallel()

	forced(t, "force_array_style", "block", map[string]string{
		"a: !!seq [1, 2]\n": "a: !!seq\n  - 1\n  - 2\n",
		"a: !mine [1, 2]\n": "a: !mine\n  - 1\n  - 2\n",
	})

	forced(t, "force_array_style", "flow", map[string]string{
		"a: !!seq\n  - 1\n  - 2\n": "a: !!seq [1, 2]\n",
		"a: !mine\n  - 1\n  - 2\n": "a: !mine [1, 2]\n",
		"a: !!seq [1, 2]\n":        "a: !!seq [1, 2]\n",
	})
}
