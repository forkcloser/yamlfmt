// The order in which the comment on the line of a `?`, or of a scalar's tag
// or anchor, is read with the comments on the lines under it.

package yaml_test

import (
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// headsOf is the head comments of a document's nodes, in the order of the
// nodes, each between brackets.
func headsOf(t *testing.T, text string) string {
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
		if node.HeadComment != "" {
			b.WriteString("[" + node.HeadComment + "]")
		}

		for _, child := range node.Content {
			walk(child)
		}
	}

	walk(&document)

	return b.String()
}

// TestContractACommentOnAKeysLineIsReadInItsPlace: the comment on the line
// of a `?`, or of the tag or the anchor of a scalar, heads the node that
// starts on a later line, with the comments on the lines between the two.
// It is read where it stands: after the comments above its line and before
// those under it.
func TestContractACommentOnAKeysLineIsReadInItsPlace(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"? # k\n  # h\n  - a\n: c\n":                   "[# k\n# h]",
		"? # k\n  # h\n  a: 1\n: c\n":                  "[# k\n# h]",
		"? # k\n  # h\n  a\n: c\n":                     "[# k\n# h]",
		"? # k\n  # h\n  [a]\n: c\n":                   "[# k\n# h]",
		"? # k\n  # h\n  # i\n  - a\n: c\n":            "[# k\n# h\n# i]",
		"x: 1\n? # k\n  # h\n  - a\n: c\n":             "[# k\n# h]",
		"- ? # k\n    # h\n    - a\n  : c\n":           "[# k\n# h]",
		"# c\n? # k\n  # h\n  a\n: c\n":                "[# c\n# k\n# h]",
		"# c\n# d\n? # k\n  # h\n  [a]\n: c\n":         "[# c\n# d\n# k\n# h]",
		"# c\n? # k\n  # h\n  - a\n: c\n":              "[# c][# k\n# h]",
		"# c\n? # k\n- a\n: c\n":                       "[# c][# k]",
		"# c\n? # k\n  a\n: c\n":                       "[# c\n# k]",
		"? # k\n  a\n: c\n":                            "[# k]",
		"?\n  # h\n  a\n: c\n":                         "[# h]",
		"k: !!str # k\n  # h\n  v\n":                   "[# k\n# h]",
		"k: &x # k\n  # h\n  v\n":                      "[# k\n# h]",
		"k: &x !!str # k\n  # h\n  # i\n  v\n":         "[# k\n# h\n# i]",
		"k:\n  # g\n  !!str # k\n  # h\n  v\n":         "[# g\n# k\n# h]",
		"k:\n  # g\n  !!str # k\n  v\n":                "[# g\n# k]",
		"- !!str # k\n  # h\n  v\n":                    "[# k\n# h]",
		"- # g\n  !!str # k\n  # h\n  v\n":             "[# g\n# k\n# h]",
		"? # k\n  # h\n  !!str # p\n  # i\n  a\n: c\n": "[# k\n# h\n# p\n# i]",
		// A tag and an anchor on two lines: the comments between the two
		// stand before the comment on the second line.
		"k: !t\n  # g\n  &x # k\n  # h\n  v\n":            "[# g\n# k\n# h]",
		"- &x\n  # g\n  !t # k\n  # h\n  v\n":             "[# g\n# k\n# h]",
		"- - !t\n\n    # g\n    &x # k\n\n    v\n":        "[# g\n# k]",
		"# c\n? # k\n  # h\n  !!str # p\n  # i\n  a\n: c": "[# c\n# k\n# h\n# p\n# i]",
	} {
		if got := headsOf(t, in); got != want {
			t.Errorf("%q: the head comments are %q, want %q", in, got, want)
		}
	}
}

// TestContractACommentOnAKeysLineIsWrittenInItsPlace: such a key is written
// with its comments in the order they had, and the same again.
func TestContractACommentOnAKeysLineIsWrittenInItsPlace(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"? # k\n  # h\n  - a\n: c\n":                   "? # k\n  # h\n  - a\n: c\n",
		"? # k\n  # h\n  a: 1\n: c\n":                  "? # k\n  # h\n  a: 1\n: c\n",
		"x: 1\n? # k\n  # h\n  # i\n  - a\n: c\n":      "x: 1\n? # k\n  # h\n  # i\n  - a\n: c\n",
		"- ? # k\n    # h\n    - a\n  : c\n":           "- ? # k\n    # h\n    - a\n  : c\n",
		"# c\n? # k\n  # h\n  - a\n: c\n":              "# c\n? # k\n  # h\n  - a\n: c\n",
		"? # k\n  # h\n  a\n: c\n":                     "# k\n# h\na: c\n",
		"? # k\n  # h\n  [a]\n: c\n":                   "# k\n# h\n? [a]\n: c\n",
		"# c\n? # k\n  # h\n  a\n: c\n":                "# c\n# k\n# h\na: c\n",
		"- !!str # k\n  # h\n  v\n":                    "# k\n# h\n- !!str v\n",
		"- # g\n  !!str # k\n  # h\n  v\n":             "# g\n# k\n# h\n- !!str v\n",
		"- &x\n  # g\n  !t # k\n  # h\n  v\n":          "# g\n# k\n# h\n- &x !t v\n",
		"? # k\n  # h\n  !!str # p\n  # i\n  a\n: c\n": "# k\n# h\n# p\n# i\n!!str a: c\n",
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
