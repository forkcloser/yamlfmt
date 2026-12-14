// What the formatter writes between a comment that ends a document and
// the marker of an empty document after it.

package basic_test

import (
	"testing"
)

// TestContractAKeysFootBeforeAnEmptyDocumentsMarker: the marker of an
// empty document is the formatter's to write, and after a comment that is
// the last key's it follows an empty line, as the encoder's own does:
// right after the comment it made it the document's, written after an
// empty line on the next pass.
func TestContractAKeysFootBeforeAnEmptyDocumentsMarker(t *testing.T) {
	t.Parallel()

	for _, config := range []map[string]any{{}, {"retain_line_breaks": true}} {
		f := formatter(t, config)

		for _, in := range []string{
			"a: 1\n# c\n\n---\n",
			"a: 1\n# c\n\n---\n---\nb: 1\n",
			"a: 1\n# c\n\n---\n---\n",
			"a: 1\n# c\n\n--- # d\n",
			"a: 1\n# c\n\n# d\n---\n",
			"a: 1\n# c\n\n---\nb: 1\n# d\n\n---\n",
			// The document's foot, and no comment: as they were written.
			"a: 1\n\n# c\n---\n",
			"a: 1\n---\n",
		} {
			out, err := f.Format([]byte(in))
			if err != nil {
				t.Fatalf("%v: %q: %v", config, in, err)
			}

			if string(out) != in {
				t.Errorf("%v: %q was written as %q", config, in, out)
			}
		}
	}
}
