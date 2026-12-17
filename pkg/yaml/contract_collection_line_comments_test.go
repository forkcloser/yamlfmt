// What the decoder and the encoder do with a collection that has a line
// comment at its start and one at its end: a flow collection with one on
// its opening line and one on its closing line, a block mapping key with
// one on its properties line and one after its value indicator.

package yaml_test

import (
	"slices"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractACollectionsTwoLineCommentsAreOne: the line comment at a
// collection's start and the one at its end are both the collection's, the
// first before the second, and either alone is read as it is.
func TestContractACollectionsTwoLineCommentsAreOne(t *testing.T) {
	t.Parallel()

	const seq, mapping, scalar = yaml.SequenceNode, yaml.MappingNode, yaml.ScalarNode

	for in, want := range map[string][]commented{
		"[ # l\n  a] # t\n":                      {{seq, "", "", "# l # t", ""}},
		"{ # l\n  a: 1} # t\n":                   {{mapping, "", "", "# l # t", ""}},
		"[ # l\n] # t\n":                         {{seq, "", "", "# l # t", ""}},
		"{ # l\n} # t\n":                         {{mapping, "", "", "# l # t", ""}},
		"k: [ # l\n  a] # t\nj: 1\n":             {{seq, "", "", "# l # t", ""}},
		"- { # l\n  a: 1} # t\n- z\n":            {{mapping, "", "", "# l # t", ""}},
		"[[ # l\n  a] # t\n, z]\n":               {{seq, "", "", "# l # t", ""}},
		"{k: [ # l\n  a] # t\n}\n":               {{seq, "", "", "# l # t", ""}},
		"[ # l\n  a # e\n] # t\n":                {{seq, "", "", "# l # t", ""}, {scalar, "a", "", "# e", ""}},
		"[ # l\n# c\n] # t\n":                    {{seq, "", "", "# l # t", "# c"}},
		"? [ # l\n  a] # t\n: v\n":               {{seq, "", "", "# l # t", ""}},
		"k: !t [ # l\n  a] # t\n":                {{seq, "", "", "# l # t", ""}},
		"[ # l\n  a] # t\n# f\n":                 {{seq, "", "", "# l # t", "# f"}},
		"? !t # k\n  x: 1\n: # v\n  c\n":         {{mapping, "", "", "# k # v", ""}},
		"- ? !t # k\n    x: 1\n  : # v\n    c\n": {{mapping, "", "", "# k # v", ""}},
		"? !t # k\n  x: 1\n: # v\n  - c\n":       {{mapping, "", "", "# k # v", ""}},
		// One alone.
		"[ # l\n  a]\n":           {{seq, "", "", "# l", ""}},
		"[a] # t\n":               {{seq, "", "", "# t", ""}},
		"? !t # k\n  x: 1\n: c\n": {{mapping, "", "", "# k", ""}},
	} {
		if got := commentedNodes(t, in); !slices.Equal(got, want) {
			t.Errorf("%q: the comments are %+v, want %+v", in, got, want)
		}
	}
}

// TestContractACollectionsTwoLineCommentsAreWritten: the two line comments
// of a collection are written on one line, where either alone is, and the
// text is written the same again.
func TestContractACollectionsTwoLineCommentsAreWritten(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"[ # l\n  a] # t\n":                      "[a] # l # t\n",
		"{ # l\n  a: 1} # t\n":                   "{a: 1} # l # t\n",
		"[ # l\n] # t\n":                         "[] # l # t\n",
		"{ # l\n} # t\n":                         "{} # l # t\n",
		"k: [ # l\n  a] # t\nj: 1\n":             "k: [a] # l # t\nj: 1\n",
		"- { # l\n  a: 1} # t\n- z\n":            "- {a: 1} # l # t\n- z\n",
		"[[ # l\n  a] # t\n, z]\n":               "[[a], # l # t\n  z]\n",
		"{k: [ # l\n  a] # t\n}\n":               "{k: [a], # l # t\n}\n",
		"[ # l\n  a # e\n] # t\n":                "[a, # e\n] # l # t\n",
		"[ # l\n# c\n] # t\n":                    "[] # l # t\n# c\n",
		"? [ # l\n  a] # t\n: v\n":               "? [a]\n: v # l # t\n",
		"k: !t [ # l\n  a] # t\n":                "k: !t [a] # l # t\n",
		"[ # l\n  a] # t\n# f\n":                 "[a] # l # t\n# f\n",
		"? !t # k\n  x: 1\n: # v\n  c\n":         "? !t\n  x: 1\n: c # k # v\n",
		"- ? !t # k\n    x: 1\n  : # v\n    c\n": "- ? !t\n    x: 1\n  : c # k # v\n",
		"? !t # k\n  x: 1\n: # v\n  - c\n":       "? !t\n  x: 1 # k # v\n: - c\n",
		// One alone.
		"[ # l\n  a]\n":           "[a] # l\n",
		"[a] # t\n":               "[a] # t\n",
		"? !t # k\n  x: 1\n: c\n": "? !t\n  x: 1\n: c # k\n",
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
