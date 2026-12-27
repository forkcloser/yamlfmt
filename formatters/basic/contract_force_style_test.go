// What force_quote_style and force_array_style write: the one style asked
// for, on every node that can carry it, and nothing else of the node.

package basic_test

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/forkcloser/yamlfmt/internal/judge"
)

// forced formats each document with the option set and holds the result to
// the text expected and to the reading of the input.
func forced(t *testing.T, option, value string, documents map[string]string) {
	t.Helper()

	forcedBy(t, map[string]any{option: value}, documents)
}

// forcedBy is forced for a whole configuration; it holds a second run to
// change nothing too.
func forcedBy(t *testing.T, config map[string]any, documents map[string]string) {
	t.Helper()

	f := formatter(t, config)

	for input, want := range documents {
		meant, err := judge.Decode([]byte(input))
		if err != nil {
			t.Fatalf("%q: %v", input, err)
		}

		out, err := f.Format([]byte(input))
		if err != nil {
			t.Fatalf("%v: %q: %v", config, input, err)
		}

		if string(out) != want {
			t.Errorf("%v: %q was written as %q, not %q", config, input, out, want)
		}

		read, err := judge.Decode(out)
		if err != nil {
			t.Errorf("%v: %q was written as %q, which does not parse: %v", config, input, out, err)

			continue
		}

		if !reflect.DeepEqual(meant, read) {
			t.Errorf("%v: %q read as %v, and its output %q as %v", config, input, meant, out, read)
		}

		if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
			t.Errorf("%v: %q was written as %q, and that as %q (%v)", config, input, out, again, err)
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

// TestContractForceQuoteStyleReachesTheQuotesTheFormatterAdds: a scalar the
// formatter cannot write as it was read, and quotes itself, gets the quotes
// asked for. One with no quotes: an empty scalar with a tag in a flow
// collection or as a key, and a scalar that force_array_style puts in a
// flow collection, where its text does not stand plain; without the option
// its quotes are single. A block scalar: an empty one, one that is a key
// on its line, one that ends with a space, and one that force_array_style
// puts in a flow collection; without the option its quotes are double, and
// with single they are double still where single quotes cannot hold the
// text. A scalar that can be written as it was read still is.
func TestContractForceQuoteStyleReachesTheQuotesTheFormatterAdds(t *testing.T) {
	t.Parallel()

	forced(t, "force_quote_style", "double", map[string]string{
		"[!t, b]\n":      "[!t \"\", b]\n",
		"[!!str , b]\n":  "[!!str \"\", b]\n",
		"{k: !t}\n":      "{k: !t \"\"}\n",
		"{!t : v}\n":     "{!t \"\": v}\n",
		"!t : v\n":       "!t \"\": v\n",
		"- !t\n":         "- !t\n",
		"a: !t\n":        "a: !t\n",
		"- a, b\n- c]\n": "- a, b\n- c]\n",
	})

	forced(t, "force_quote_style", "single", map[string]string{
		"[!t, b]\n": "[!t '', b]\n",
		"!t : v\n":  "!t '': v\n",
	})

	blocks := map[string][3]string{
		"|":                   {"\"\"\n", "''\n", "\"\"\n"},
		"a: |\nb: >\n":        {"a: \"\"\nb: \"\"\n", "a: ''\nb: ''\n", "a: \"\"\nb: \"\"\n"},
		"a: !t |\n":           {"a: !t \"\"\n", "a: !t ''\n", "a: !t \"\"\n"},
		"? |-\n  x\n: 1\n":    {"\"x\": 1\n", "'x': 1\n", "\"x\": 1\n"},
		"? >-\n  x\n: 1\n":    {"\"x\": 1\n", "'x': 1\n", "\"x\": 1\n"},
		"a: |-\n  x \n":       {"a: \"x \"\n", "a: 'x '\n", "a: \"x \"\n"},
		"a: >-\n  it's \n":    {"a: \"it's \"\n", "a: 'it''s '\n", "a: \"it's \"\n"},
		"a: |-\n  x\n   y \n": {"a: \"x\\n y \"\n", "a: \"x\\n y \"\n", "a: \"x\\n y \"\n"},
		"- |\n  x\n  y \n":    {"- \"x\\ny \\n\"\n", "- \"x\\ny \\n\"\n", "- \"x\\ny \\n\"\n"},
		"a: |\n  x\n? |-\n  y\n  z\n": {
			"a: |\n  x\n? |-\n  y\n  z\n:\n",
			"a: |\n  x\n? |-\n  y\n  z\n:\n",
			"a: |\n  x\n? |-\n  y\n  z\n:\n",
		},
	}

	for at, config := range []map[string]any{nil, {"force_quote_style": "single"}, {"force_quote_style": "double"}} {
		documents := map[string]string{}

		for in, want := range blocks {
			documents[in] = want[at]
		}

		forcedBy(t, config, documents)
	}

	forcedBy(t, map[string]any{"force_quote_style": "double", "force_array_style": "flow"}, map[string]string{
		"- a, b\n":                  "[\"a, b\"]\n",
		"- a: b, c\n":               "[{a: \"b, c\"}]\n",
		"- !t\n":                    "[!t \"\"]\n",
		"x:\n  - '{'\n  - a]\n":     "x: [\"{\", \"a]\"]\n",
		"- - a, b\n  - {c: d}\n":    "[[\"a, b\", {c: d}]]\n",
		"- a\n- b c\n- \"d\"\n":     "[a, b c, \"d\"]\n",
		"- |-\n  a, b\n- >-\n  c\n": "[\"a, b\", \"c\"]\n",
	})

	forcedBy(t, map[string]any{"force_quote_style": "single", "force_array_style": "flow"}, map[string]string{
		"- a, b\n":                  "['a, b']\n",
		"- |-\n  a, b\n- >-\n  c\n": "['a, b', 'c']\n",
		"x:\n  - \"{\"\n  - a]\n":   "x: ['{', 'a]']\n",
	})

	forcedBy(t, map[string]any{"force_array_style": "flow"}, map[string]string{
		"- a, b\n- !t\n": "['a, b', !t '']\n",
		"- |-\n  a, b\n": "[\"a, b\"]\n",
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
