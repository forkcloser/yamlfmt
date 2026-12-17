// What the formatter does with a comment between a key and its value
// indicator when another follows the value.

package basic_test

import (
	"bytes"
	"strings"
	"testing"
)

// TestContractCommentsAroundAValueIndicatorKeepTheirOrder: under every
// configuration, the comment between a key and its value indicator and
// the comment after the value are both written, in that order, and the
// text is written the same again.
func TestContractCommentsAroundAValueIndicatorKeepTheirOrder(t *testing.T) {
	t.Parallel()

	documents := []string{
		"? a\n# m\n\n: 1\n# n\n",
		"? a\n# m\n\n: 1\n# n\n\nb: 2\n",
		"? a\n# m\n\n:\n# n\n\nb: 2\n",
		"? a\n# m\n\n:\n  - x\n# n\n\nb: 2\n",
		"- ? a\n  # m\n\n  :\n  # n\n\n  b: 2\n",
	}

	// retain_line_breaks reads the empty line as a comment line: the
	// first comment is then not the key's foot but pending for the value,
	// which is another text than these hold.
	keysFoot := []string{
		"? a\n# m\n\n:\n# n\n",
		"{a\n# m\n\n: 1\n# n\n}\n",
		"{a\n# m\n\n:\n# n\n}\n",
		"[{a\n# m\n\n:\n# n\n} ]",
	}

	for name, config := range configurations() {
		f := formatter(t, config)

		texts := documents
		if !strings.HasPrefix(name, "retain_line_breaks") {
			texts = append(append([]string(nil), documents...), keysFoot...)
		}

		for _, document := range texts {
			out, err := f.Format([]byte(document))
			if err != nil {
				t.Fatalf("%s: %q: %v", name, document, err)
			}

			first, second := bytes.Index(out, []byte("# m")), bytes.Index(out, []byte("# n"))
			if first < 0 || second < first {
				t.Errorf("%s: %q was written as %q", name, document, out)
			}

			again, err := f.Format(out)
			if err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", name, document, out, again, err)
			}
		}
	}
}
