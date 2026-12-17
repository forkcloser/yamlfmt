// What the formatter does with a comment between a collection key or an
// empty key and its value indicator when the value is a flow collection.

package basic_test

import (
	"bytes"
	"testing"
)

// TestContractACommentBeforeAFlowValuesIndicatorIsKept: under every
// configuration, the comment between a key that is empty or a block
// collection and its value indicator is written when the value is a flow
// collection, and the text is written the same again.
func TestContractACommentBeforeAFlowValuesIndicatorIsKept(t *testing.T) {
	t.Parallel()

	documents := []string{
		"? - w\n# c\n\n: [x]\n",
		"? - w\n# c\n\n: {a: 1}\n",
		"? - w\n# c\n\n: []\n",
		"? x: 1\n# c\n\n: [x]\n",
		"?\n# c\n\n: [x]\n",
		"- ? - w\n  # c\n\n  : [x]\n",
	}

	for name, config := range configurations() {
		f := formatter(t, config)

		for _, document := range documents {
			out, err := f.Format([]byte(document))
			if err != nil {
				t.Fatalf("%s: %q: %v", name, document, err)
			}

			if !bytes.Contains(out, []byte("# c")) {
				t.Errorf("%s: %q was written as %q", name, document, out)
			}

			again, err := f.Format(out)
			if err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", name, document, out, again, err)
			}
		}
	}
}
