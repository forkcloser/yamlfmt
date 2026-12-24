// What the decoder and the encoder do with a collection that has a line
// comment at its start and one at its end: a flow collection with one on
// its opening line and one on its closing line.

package yaml_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractACollectionsTwoLineCommentsAreItsOwn: the comment on the
// line of the bracket that opens a flow collection, and the one after the
// bracket that closes it, are both the collection's, with entries or
// without: its OpenComment and its line comment. No entry has the first
// one. The one after the value indicator of a block mapping key is none of
// the key's, and neither is the one on the line of the key's tag, its
// PropertiesComment: the key has no line comment.
func TestContractACollectionsTwoLineCommentsAreItsOwn(t *testing.T) {
	t.Parallel()

	const seq, mapping, scalar = yaml.SequenceNode, yaml.MappingNode, yaml.ScalarNode

	for in, want := range map[string]struct {
		open  string
		nodes []commented
	}{
		"[ # l\n  a] # t\n":                      {"# l", []commented{{seq, "", "", "# t", ""}}},
		"{ # l\n  a: 1} # t\n":                   {"# l", []commented{{mapping, "", "", "# t", ""}}},
		"[ # l\n] # t\n":                         {"# l", []commented{{seq, "", "", "# t", ""}}},
		"{ # l\n} # t\n":                         {"# l", []commented{{mapping, "", "", "# t", ""}}},
		"k: [ # l\n  a] # t\nj: 1\n":             {"# l", []commented{{seq, "", "", "# t", ""}}},
		"- { # l\n  a: 1} # t\n- z\n":            {"# l", []commented{{mapping, "", "", "# t", ""}}},
		"[[ # l\n  a] # t\n, z]\n":               {"# l", []commented{{seq, "", "", "# t", ""}}},
		"{k: [ # l\n  a] # t\n}\n":               {"# l", []commented{{seq, "", "", "# t", ""}}},
		"[ # l\n  a # e\n] # t\n":                {"# l", []commented{{seq, "", "", "# t", ""}, {scalar, "a", "", "# e", ""}}},
		"[ # l\n# c\n] # t\n":                    {"# l\n# c", []commented{{seq, "", "", "# t", ""}}},
		"? [ # l\n  a] # t\n: v\n":               {"# l", []commented{{seq, "", "", "# t", ""}}},
		"k: !t [ # l\n  a] # t\n":                {"# l", []commented{{seq, "", "", "# t", ""}}},
		"[ # l\n  a] # t\n# f\n":                 {"# l", []commented{{seq, "", "", "# t", "# f"}}},
		"? !t # k\n  x: 1\n: # v\n  c\n":         {},
		"- ? !t # k\n    x: 1\n  : # v\n    c\n": {},
		"? !t # k\n  x: 1\n: # v\n  - c\n":       {},
		// One alone.
		"[ # l\n  a]\n":           {"# l", nil},
		"[a] # t\n":               {"", []commented{{seq, "", "", "# t", ""}}},
		"? !t # k\n  x: 1\n: c\n": {},
	} {
		if got := commentedNodes(t, in); !slices.Equal(got, want.nodes) {
			t.Errorf("%q: the comments are %+v, want %+v", in, got, want.nodes)
		}

		if got := openComments(t, in); got != want.open {
			t.Errorf("%q: the open comments are %q, want %q", in, got, want.open)
		}
	}
}

// openComments is the OpenComment of every node of in that has one, in
// document order, one a line.
func openComments(t *testing.T, in string) string {
	t.Helper()

	var document yaml.Node

	if err := yaml.Unmarshal([]byte(in), &document); err != nil {
		t.Fatalf("%q: %v", in, err)
	}

	var (
		found []string
		walk  func(node *yaml.Node)
	)

	walk = func(node *yaml.Node) {
		if node.OpenComment != "" {
			found = append(found, node.OpenComment)
		}

		for _, child := range node.Content {
			walk(child)
		}
	}

	walk(&document)

	return strings.Join(found, "\n")
}

// TestContractACollectionsTwoLineCommentsAreWritten: the two comments of
// a flow collection are written where they were read, the first at the
// end of the line of its opening bracket and the other after its closing
// one, which takes a line of its own in a collection that holds nothing;
// the one after the value indicator of a block mapping key stays after it.
// The text is written the same again.
func TestContractACollectionsTwoLineCommentsAreWritten(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"[ # l\n  a] # t\n":                      "[ # l\n  a] # t\n",
		"{ # l\n  a: 1} # t\n":                   "{ # l\n  a: 1} # t\n",
		"[ # l\n] # t\n":                         "[ # l\n] # t\n",
		"{ # l\n} # t\n":                         "{ # l\n} # t\n",
		"k: [ # l\n  a] # t\nj: 1\n":             "k: [ # l\n  a] # t\nj: 1\n",
		"- { # l\n  a: 1} # t\n- z\n":            "- { # l\n  a: 1} # t\n- z\n",
		"[[ # l\n  a] # t\n, z]\n":               "[[ # l\n    a], # t\n  z]\n",
		"{k: [ # l\n  a] # t\n}\n":               "{k: [ # l\n    a], # t\n}\n",
		"[ # l\n  a # e\n] # t\n":                "[ # l\n  a, # e\n] # t\n",
		"[ # l\n# c\n] # t\n":                    "[ # l\n  # c\n] # t\n",
		"? [ # l\n  a] # t\n: v\n":               "? [ # l\n  a] # t\n: v\n",
		"k: !t [ # l\n  a] # t\n":                "k: !t [ # l\n  a] # t\n",
		"[ # l\n  a] # t\n# f\n":                 "[ # l\n  a] # t\n# f\n",
		"? !t # k\n  x: 1\n: # v\n  c\n":         "? !t # k\n  x: 1\n: # v\n  c\n",
		"- ? !t # k\n    x: 1\n  : # v\n    c\n": "- ? !t # k\n    x: 1\n  : # v\n    c\n",
		"? !t # k\n  x: 1\n: # v\n  - c\n":       "? !t # k\n  x: 1\n: # v\n  - c\n",
		// One alone.
		"[ # l\n  a]\n":           "[ # l\n  a]\n",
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
