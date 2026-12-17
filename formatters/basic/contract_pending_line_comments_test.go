// What the formatter does with the comment on the line of a key after a ?
// and the one on the line of its value indicator.

package basic_test

import (
	"bytes"
	"strings"
	"testing"
)

// TestContractAKeysAndItsIndicatorsLineCommentsAreKept: under every
// configuration, the comment on an explicit key's line and the one on its
// value indicator's line are both written, and the text is written the
// same again.
func TestContractAKeysAndItsIndicatorsLineCommentsAreKept(t *testing.T) {
	t.Parallel()

	documents := []string{
		"? a # c1\n: # c2\n  1\n",
		"? a # c1\n: # c2\n  - 1\n",
		"? a # c1\n: # c2\n  x: 1\n",
		"? a # c1\n: # c2\n  [x]\n",
		"? a # c1\n: # c2\n  1\n# c3\n\nb: 2\n",
		"? a # c1\n: # c2\n  1\nb: 2\n",
		"- ? a # c1\n  : # c2\n    1\n  # c3\n",
		"- ? a # c1\n  : # c2\n    - 1\n  # c3\n- z\n",
		"top:\n  ? a # c1\n  : # c2\n    1\n",
		"{? # c1\n} # c2\n",
		"{? # c1\n: # c3\n} # c2\n",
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
