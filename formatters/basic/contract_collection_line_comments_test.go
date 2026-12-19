// What the formatter does with a collection that has a line comment at its
// start and one at its end.

package basic_test

import (
	"bytes"
	"strings"
	"testing"
)

// TestContractACollectionsTwoLineCommentsAreKept: under every
// configuration, the comment on a flow collection's opening line and the
// one on its closing line are both written, as are the one on a block
// mapping key's properties line and the one after its value indicator, and
// the text is written the same again.
func TestContractACollectionsTwoLineCommentsAreKept(t *testing.T) {
	t.Parallel()

	documents := []string{
		"[ # c1\n  a] # c2\n",
		"{ # c1\n  a: 1} # c2\n",
		"[ # c1\n] # c2\n",
		"{ # c1\n} # c2\n",
		"k: [ # c1\n  a] # c2\nj: 1\n",
		"- { # c1\n  a: 1} # c2\n- z\n",
		"[[ # c1\n  a] # c2\n, z]\n",
		"{k: [ # c1\n  a] # c2\n}\n",
		"[ # c1\n  a # c3\n] # c2\n",
		"[ # c1\n# c3\n] # c2\n",
		"? [ # c1\n  a] # c2\n: v\n",
		"k: !t [ # c1\n  a] # c2\n",
		"? !t # c1\n  x: 1\n: # c2\n  c\n",
	}

	for name, config := range configurations() {
		f := formatter(t, config)

		for _, document := range documents {
			out, err := f.Format([]byte(document))
			if err != nil {
				t.Fatalf("%s: %q: %v", name, document, err)
			}

			for _, comment := range []string{"# c1", "# c2", "# c3"} {
				if bytes.Count(out, []byte(comment)) != strings.Count(document, comment) {
					t.Errorf("%s: %q was written as %q", name, document, out)
				}
			}

			again, err := f.Format(out)
			if err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", name, document, out, again, err)
			}
		}
	}
}

// TestContractACollectionsTwoLineCommentsKeepTheFirstsColumn: with
// preserve_comment_indents, the two line comments of a collection that
// holds nothing are written at the column the first was read at, and one
// alone at its own. The comment on the opening line of a collection that
// has entries is written over the first of them, at its indent.
func TestContractACollectionsTwoLineCommentsKeepTheFirstsColumn(t *testing.T) {
	t.Parallel()

	f := formatter(t, map[string]any{"preserve_comment_indents": true})

	for in, want := range map[string]string{
		"[        # l\n] # t\n":         "[]       # l # t\n",
		"[ # l\n]        # t\n":         "[] # l # t\n",
		"k: [        # l\n]   # t\n":    "k: []       # l # t\n",
		"{         # l\n}     # t\n":    "{}        # l # t\n",
		"[        # l\n]\n":             "[]       # l\n",
		"[        # l\n  a] # t\n":      "[\n  # l\n  a] # t\n",
		"k: [        # l\n  a]   # t\n": "k: [\n  # l\n  a]   # t\n",
		"[\n  a]        # t\n":          "[a]         # t\n",
	} {
		out, err := f.Format([]byte(in))
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		if string(out) != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)
		}

		again, err := f.Format(out)
		if err != nil || !bytes.Equal(again, out) {
			t.Errorf("%q was written as %q, and that as %q (%v)", in, out, again, err)
		}
	}
}
