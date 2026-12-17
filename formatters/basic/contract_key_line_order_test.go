// What the formatter does with a comment on the line of a `?` and one
// under it.

package basic_test

import (
	"bytes"
	"testing"
)

// TestContractCommentsAtAnExplicitKeyKeepTheirOrder: under every
// configuration, the comment on the line of a `?` and the comment on the
// line under it are written in that order, and the text is written the
// same again.
func TestContractCommentsAtAnExplicitKeyKeepTheirOrder(t *testing.T) {
	t.Parallel()

	documents := []string{
		"? # k\n  # h\n  - a\n: c\n",
		"x: 1\n? # k\n  # h\n  a: 1\n: c\n",
		"# c\n? # k\n  # h\n  - a\n: c\n",
		"? # k\n  # h\n  a\n: c\n",
	}

	for name, config := range configurations() {
		f := formatter(t, config)

		for _, document := range documents {
			out, err := f.Format([]byte(document))
			if err != nil {
				t.Fatalf("%s: %q: %v", name, document, err)
			}

			first, second := bytes.Index(out, []byte("# k")), bytes.Index(out, []byte("# h"))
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
