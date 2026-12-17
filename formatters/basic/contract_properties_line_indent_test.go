// What the formatter writes when a block collection's tag or anchor takes
// a line of its own under the collection's key.

package basic_test

import (
	"bytes"
	"testing"
)

// TestContractAPropertiesLineUnderAKeyIsWrittenAsYAML: under every
// configuration, indentless_arrays among them, a collection whose key's
// line and whose tag or anchor line both end with a comment is written as
// text the formatter reads again, with both comments.
func TestContractAPropertiesLineUnderAKeyIsWrittenAsYAML(t *testing.T) {
	t.Parallel()

	documents := []string{
		"k: # c\n !!seq # k\n  - a\n",
		"k: # c\n &x # k\n  - a\n  - b\nz: 1\n",
		"- k: # c\n   !!seq # k\n    - a\n",
		"m:\n  k: # c\n   !!seq # k\n    - a\n",
		"k: # c\n !!map # k\n  a: 1\n",
	}

	for name, config := range configurations() {
		f := formatter(t, config)

		for _, document := range documents {
			out, err := f.Format([]byte(document))
			if err != nil {
				t.Fatalf("%s: %q: %v", name, document, err)
			}

			if !bytes.Contains(out, []byte("# c")) || !bytes.Contains(out, []byte("# k")) {
				t.Errorf("%s: %q was written as %q", name, document, out)
			}

			if _, err := f.Format(out); err != nil {
				t.Errorf("%s: %q was written as %q, which is refused: %v", name, document, out, err)
			}
		}
	}
}
