// Whose the comment on a sequence's tag or anchor line is when the dashes
// of the sequence stand at the column of its key.

package yaml_test

import (
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// lineCommentsOf is the line comments of a document's nodes, in the order
// of the nodes, each between brackets after the kind of its node, and
// before a node's its properties comment, between parentheses.
func lineCommentsOf(t *testing.T, text string) string {
	t.Helper()

	var document yaml.Node

	if err := yaml.Unmarshal([]byte(text), &document); err != nil {
		t.Fatalf("%q: %v", text, err)
	}

	var (
		b    strings.Builder
		walk func(node *yaml.Node)
	)

	walk = func(node *yaml.Node) {
		if node.PropertiesComment != "" {
			b.WriteString("(" + string(rune('0'+node.Kind)) + " " + node.PropertiesComment + ")")
		}

		if node.LineComment != "" {
			b.WriteString("[" + string(rune('0'+node.Kind)) + " " + node.LineComment + "]")
		}

		for _, child := range node.Content {
			walk(child)
		}
	}

	walk(&document)

	return b.String()
}

// TestContractAPropertiesLineCommentIsTheSequences: the comment on the
// line of a block sequence's tag or anchor is the sequence's properties
// comment whether the dashes are indented under the key or stand at its
// column, and the first item keeps its own.
func TestContractAPropertiesLineCommentIsTheSequences(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"k: !!seq # k\n- a\n":           "(2 # k)",
		"k: !!seq # k\n  - a\n":         "(2 # k)",
		"k: &x # k\n- a\n- b\n":         "(2 # k)",
		"k: &x !!seq # k\n- a\n":        "(2 # k)",
		"k:\n  !!seq # k\n- a\n":        "(2 # k)",
		"k: !!seq # k\n- a # l\n":       "(2 # k)[8 # l]",
		"k: !!seq # k\n- a\n- b # l\n":  "(2 # k)[8 # l]",
		"k: !!seq # k\n- - a # l\n":     "(2 # k)[8 # l]",
		"- k: !!seq # k\n  - a\n":       "(2 # k)",
		"k: !!seq # k\n- [a, b] # l\n":  "(2 # k)[2 # l]",
		"k: !!seq\n- a # l\n":           "[8 # l]",
		"k: # k\n- a\n":                 "[8 # k]",
		"k: # k\n- a # l\n":             "[8 # k][8 # l]",
		"k: !!seq # k\n- a\nj: 1 # v\n": "(2 # k)[8 # v]",
		"k: !!map # k\n  a: 1 # l\n":    "(4 # k)[8 # l]",
		"k: !!seq # k\n  - a # l\n":     "(2 # k)[8 # l]",
		"k: !!seq # k\n-\n- a\n":        "(2 # k)",
		"k: !!seq [a] # k\n":            "[2 # k]",
		"k: !!seq # k\n- a\n---\n- b\n": "(2 # k)",
		// A tag and an anchor on a line each: the first line's, and the
		// second line's under it.
		"k: !!seq # t\n &x # k\n- a\n": "(2 # t\n# k)",
		"k: !!seq # t\n &x\n- a\n":     "(2 # t)",
		"k: !!seq\n &x # k\n- a\n":     "(2 # k)",
	} {
		if got := lineCommentsOf(t, in); got != want {
			t.Errorf("%q: the line comments are %q, want %q", in, got, want)
		}
	}
}

// TestContractAPropertiesLineCommentStaysOnItsLine: as a mapping's value,
// such a sequence is written with the comment on the line of its tag or
// anchor, and the same again.
func TestContractAPropertiesLineCommentStaysOnItsLine(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"k: !!seq # k\n- a\n":       "k: !!seq # k\n  - a\n",
		"k: &x # k\n- a\n- b\n":     "k: &x # k\n  - a\n  - b\n",
		"k: &x !!seq # k\n- a\n":    "k: &x !!seq # k\n  - a\n",
		"k:\n  !!seq # k\n- a\n":    "k: !!seq # k\n  - a\n",
		"k: !!seq # k\n- a # l\n":   "k: !!seq # k\n  - a # l\n",
		"k: !!seq # k\n# h\n- a\n":  "k: !!seq # k\n  # h\n  - a\n",
		"- k: !!seq # k\n  - a\n":   "- k: !!seq # k\n    - a\n",
		"k: !!seq # k\n- a\nj: 1\n": "k: !!seq # k\n  - a\nj: 1\n",
		"k: !!seq # k\n-\n- a\n":    "k: !!seq # k\n  -\n  - a\n",
		"k: !!seq # k\n- - a\n":     "k: !!seq # k\n  - - a\n",
		// The item's own comment, on a flow collection, used to replace it.
		"k: !!seq # k\n- [a, b] # l\n": "k: !!seq # k\n  - [a, b] # l\n",
		"k: !!seq # k\n  - a\n":        "k: !!seq # k\n  - a\n",
		"k: !!seq\n- a # l\n":          "k: !!seq\n  - a # l\n",
		"k: # k\n- a\n":                "k: # k\n  - a\n",
		// A tag and an anchor on a line each are written on one, with the
		// first line's comment; the second line's heads the first item.
		"k: !!seq # t\n &x # k\n- a\n":          "k: &x !!seq # t\n  # k\n  - a\n",
		"k: !!seq # t\n &x\n- a\n":              "k: &x !!seq # t\n  - a\n",
		"k: !!seq\n &x # k\n- a\n":              "k: &x !!seq # k\n  - a\n",
		"k:\n # h\n !!seq # t\n &x # k\n- a\n":  "k:\n  # h\n  &x !!seq # t\n  # k\n  - a\n",
		"k: !!seq # t\n &x # k\n# i\n- a # l\n": "k: &x !!seq # t\n  # k\n  # i\n  - a # l\n",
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

// TestContractASequenceAtItsKeysColumnIsWrittenAsAnIndentedOne: a sequence
// with a tag or an anchor is written the same whether its dashes stand at
// the column of its key or are indented under it, comments and all.
func TestContractASequenceAtItsKeysColumnIsWrittenAsAnIndentedOne(t *testing.T) {
	t.Parallel()

	for _, head := range []string{
		"k: !!seq # k\n",
		"k: &x # k\n",
		"k: &x !!seq # k\n",
		"k:\n !!seq # k\n",
		"k: # c\n !!seq # k\n",
		"k: !!seq # t\n &x # k\n",
		"k: !!seq # t\n &x\n",
		"k: !!seq\n &x # k\n",
		"k:\n # h\n !!seq # t\n &x # k\n",
	} {
		for _, items := range [][]string{
			{"- a\n"},
			{"- a # l\n"},
			{"# i\n", "- a\n"},
			{"- a\n", "- b # m\n"},
			{"- x: 1\n"},
		} {
			column := head + strings.Join(items, "") + "z: 1\n"
			indented := head + "  " + strings.Join(items, "  ") + "z: 1\n"

			if a, b := written(t, column, asRead), written(t, indented, asRead); a != b {
				t.Errorf("%q was written as %q, and %q as %q", column, a, indented, b)
			}
		}
	}
}

// TestContractAKeySequenceAtItsColumnSettles: a sequence that is a key,
// its dashes at the column of the `?`, is not read that way: the comment
// on a key's properties line is written on the line of the value, and
// taken by this sequence it moved again on a second write.
func TestContractAKeySequenceAtItsColumnSettles(t *testing.T) {
	t.Parallel()

	for _, in := range []string{
		"? !!seq # k\n- a\nz: 1\n",
		"? !!seq # k\n- a\n",
		"? !!seq # k\n- a\n:\n",
		"? &x # k\n- a # l\nz: 1\n",
		"? !!seq # k\n# h\n- a\n",
		"- ? !!seq # k\n  - a\n  z: 1\n",
	} {
		out := written(t, in, asRead)
		if !strings.Contains(out, "# k") {
			t.Errorf("%q was written as %q: the comment is lost", in, out)
		}

		if again := written(t, out, asRead); again != out {
			t.Errorf("%q was written as %q, and that as %q", in, out, again)
		}
	}
}
