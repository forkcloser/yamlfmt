// What the formatter does with the comment blocks before the closing
// bracket of a flow collection, one that holds nothing else first.

package basic_test

import (
	"bytes"
	"strings"
	"testing"
)

// TestContractCommentBlocksBeforeAClosingBracketAreKept: under every
// configuration, each comment block before a flow collection's closing
// bracket is written, and the text is written the same again.
func TestContractCommentBlocksBeforeAClosingBracketAreKept(t *testing.T) {
	t.Parallel()

	documents := []string{
		"[\n  # c1\n]\n",
		"{\n  # c1\n}\n",
		"k: [\n  # c1\n]\n",
		"[a, [\n  # c1\n]]\n",
		"- [\n    # c1\n  ]\n- b\n",
		"{ # c1\n  # c2\n}\n",
		"[\n  # c1\n\n  # c2\n]\n",
		"[[\n\n# c1\n\n# c2\n\n# c3\n]]\n",
		"k: [{\n\n# c1\n\n# c2\n\n# c3\n}]\n",
		"- [\n\n# c1\n\n# c2\n\n# c3\n]\n- z\n",
		"[a\n\n# c1\n\n# c2\n\n# c3\n]\n",
		"{k: 1,\n  # c1\n\n  # c2\n\n  # c3\n}\n",
		"[[a\n\n# c1\n\n# c2\n\n# c3\n], z]\n",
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
