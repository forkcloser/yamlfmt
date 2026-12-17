// What the formatter does with the comment on the tag or anchor line of a
// sequence that is a mapping's value.

package basic_test

import (
	"bytes"
	"strings"
	"testing"
)

// TestContractAPropertiesLineCommentStaysOnTheKeysLine: under every
// configuration, indentless_arrays among them, the comment on the line of
// a sequence's tag or anchor is written on that line, the key's, and the
// text is written the same again.
func TestContractAPropertiesLineCommentStaysOnTheKeysLine(t *testing.T) {
	t.Parallel()

	documents := []string{
		"k: !!seq # k\n  - a\n",
		"k: !!seq # k\n- a\n",
		"x: 1\nk: &x # k\n- a\n- b\ny: 2\n",
		"- k: !!seq # k\n  - a\n",
	}

	for name, config := range configurations() {
		f := formatter(t, config)

		for _, document := range documents {
			out, err := f.Format([]byte(document))
			if err != nil {
				t.Fatalf("%s: %q: %v", name, document, err)
			}

			kept := false

			for line := range strings.SplitSeq(string(out), "\n") {
				if strings.Contains(line, "# k") {
					kept = strings.Contains(line, "k:")
				}
			}

			if !kept {
				t.Errorf("%s: %q was written as %q", name, document, out)
			}

			again, err := f.Format(out)
			if err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", name, document, out, again, err)
			}
		}
	}
}
