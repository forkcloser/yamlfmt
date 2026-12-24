// What the decoder and the encoder do with a collection that has a line
// comment at its start and one at its end: a flow collection with one on
// its opening line and one on its closing line.

package yaml_test

import (
	"slices"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractACollectionsTwoLineCommentsAreOne: the line comment at the
// start of a collection that holds nothing, and the one at its end, are
// both the collection's, the first before the second. The one on the line
// of the bracket that opens a flow collection with entries heads the first
// of them: it stands before it. The one after the value indicator of a
// block mapping key is none of the key's, and neither is the one on the
// line of the key's tag, its PropertiesComment: the key has no line comment.
func TestContractACollectionsTwoLineCommentsAreOne(t *testing.T) {
	t.Parallel()

	const seq, mapping, scalar = yaml.SequenceNode, yaml.MappingNode, yaml.ScalarNode

	for in, want := range map[string][]commented{
		"[ # l\n  a] # t\n":                      {{seq, "", "", "# t", ""}, {scalar, "a", "# l", "", ""}},
		"{ # l\n  a: 1} # t\n":                   {{mapping, "", "", "# t", ""}, {scalar, "a", "# l", "", ""}},
		"[ # l\n] # t\n":                         {{seq, "", "", "# l # t", ""}},
		"{ # l\n} # t\n":                         {{mapping, "", "", "# l # t", ""}},
		"k: [ # l\n  a] # t\nj: 1\n":             {{seq, "", "", "# t", ""}, {scalar, "a", "# l", "", ""}},
		"- { # l\n  a: 1} # t\n- z\n":            {{mapping, "", "", "# t", ""}, {scalar, "a", "# l", "", ""}},
		"[[ # l\n  a] # t\n, z]\n":               {{seq, "", "", "# t", ""}, {scalar, "a", "# l", "", ""}},
		"{k: [ # l\n  a] # t\n}\n":               {{seq, "", "", "# t", ""}, {scalar, "a", "# l", "", ""}},
		"[ # l\n  a # e\n] # t\n":                {{seq, "", "", "# t", ""}, {scalar, "a", "# l", "# e", ""}},
		"[ # l\n# c\n] # t\n":                    {{seq, "", "", "# l # t", "# c"}},
		"? [ # l\n  a] # t\n: v\n":               {{seq, "", "", "# t", ""}, {scalar, "a", "# l", "", ""}},
		"k: !t [ # l\n  a] # t\n":                {{seq, "", "", "# t", ""}, {scalar, "a", "# l", "", ""}},
		"[ # l\n  a] # t\n# f\n":                 {{seq, "", "", "# t", "# f"}, {scalar, "a", "# l", "", ""}},
		"? !t # k\n  x: 1\n: # v\n  c\n":         nil,
		"- ? !t # k\n    x: 1\n  : # v\n    c\n": nil,
		"? !t # k\n  x: 1\n: # v\n  - c\n":       nil,
		// One alone.
		"[ # l\n  a]\n":           {{scalar, "a", "# l", "", ""}},
		"[a] # t\n":               {{seq, "", "", "# t", ""}},
		"? !t # k\n  x: 1\n: c\n": nil,
	} {
		if got := commentedNodes(t, in); !slices.Equal(got, want) {
			t.Errorf("%q: the comments are %+v, want %+v", in, got, want)
		}
	}
}

// TestContractACollectionsTwoLineCommentsAreWritten: the two line comments
// of a collection are written on one line, where either alone is; the one
// that heads a flow collection's first entry is written over that entry;
// the one after the value indicator of a block mapping key stays after it.
// The text is written the same again.
func TestContractACollectionsTwoLineCommentsAreWritten(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"[ # l\n  a] # t\n":                      "[\n  # l\n  a] # t\n",
		"{ # l\n  a: 1} # t\n":                   "{\n  # l\n  a: 1} # t\n",
		"[ # l\n] # t\n":                         "[] # l # t\n",
		"{ # l\n} # t\n":                         "{} # l # t\n",
		"k: [ # l\n  a] # t\nj: 1\n":             "k: [\n  # l\n  a] # t\nj: 1\n",
		"- { # l\n  a: 1} # t\n- z\n":            "- {\n  # l\n  a: 1} # t\n- z\n",
		"[[ # l\n  a] # t\n, z]\n":               "[[\n    # l\n    a], # t\n  z]\n",
		"{k: [ # l\n  a] # t\n}\n":               "{k: [\n    # l\n    a], # t\n}\n",
		"[ # l\n  a # e\n] # t\n":                "[\n  # l\n  a, # e\n] # t\n",
		"[ # l\n# c\n] # t\n":                    "[] # l # t\n# c\n",
		"? [ # l\n  a] # t\n: v\n":               "? [\n  # l\n  a] # t\n: v\n",
		"k: !t [ # l\n  a] # t\n":                "k: !t [\n  # l\n  a] # t\n",
		"[ # l\n  a] # t\n# f\n":                 "[\n  # l\n  a] # t\n# f\n",
		"? !t # k\n  x: 1\n: # v\n  c\n":         "? !t # k\n  x: 1\n: # v\n  c\n",
		"- ? !t # k\n    x: 1\n  : # v\n    c\n": "- ? !t # k\n    x: 1\n  : # v\n    c\n",
		"? !t # k\n  x: 1\n: # v\n  - c\n":       "? !t # k\n  x: 1\n: # v\n  - c\n",
		// One alone.
		"[ # l\n  a]\n":           "[\n  # l\n  a]\n",
		"[a] # t\n":               "[a] # t\n",
		"? !t # k\n  x: 1\n: c\n": "? !t # k\n  x: 1\n: c\n",
	} {
		out := written(t, in, asRead)
		if out != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)

			continue
		}

		if again := written(t, out, asRead); again != out {
			t.Errorf("%q was written as %q, and that as %q", in, out, again)
		}
	}
}
