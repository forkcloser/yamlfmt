// What the formatter does with a comment between a key and the value
// indicator of an empty value.

package basic_test

import (
	"bytes"
	"testing"
)

// TestContractACommentBeforeAnEmptyValueIsKept: under every configuration,
// the comment between a key and the value indicator of an empty value is
// written, and the text is written the same again.
func TestContractACommentBeforeAnEmptyValueIsKept(t *testing.T) {
	t.Parallel()

	documents := []string{
		"? a\n# m\n:\n",
		"? a\n# m\n:\nb: 2\n",
		"- ? a\n  # m\n  :\n- b\n",
		"? - x\n# m\n:\n",
		"{a\n# m\n:\n}\n",
		"{a\n# m\n:\n, b: 1}\n",
		"[? a\n# m\n:\n]\n",
		"k:\n  ? a\n  # m\n  :\n",
		"? a\n\n# m\n\n# o\n:\nb: 2\n",
		"{\n\n# m\n\n# o\n:}\n",
	}

	for name, config := range configurations() {
		f := formatter(t, config)

		for _, document := range documents {
			out, err := f.Format([]byte(document))
			if err != nil {
				t.Fatalf("%s: %q: %v", name, document, err)
			}

			if !bytes.Contains(out, []byte("# m")) {
				t.Errorf("%s: %q was written as %q", name, document, out)
			}

			again, err := f.Format(out)
			if err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", name, document, out, again, err)
			}
		}
	}
}
