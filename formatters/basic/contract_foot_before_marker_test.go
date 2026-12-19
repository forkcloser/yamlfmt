// What the formatter writes between a comment that ends a document and
// the marker of an empty document after it.

package basic_test

import (
	"testing"
)

// TestContractAKeysFootBeforeAnEmptyDocumentsMarker: the marker of an
// empty document is the formatter's to write, and after a comment that is
// the last key's it stands on the next line, as the encoder's own does:
// the comment stays the key's. An empty line between the two is kept when
// lines are retained, and not otherwise.
func TestContractAKeysFootBeforeAnEmptyDocumentsMarker(t *testing.T) {
	t.Parallel()

	for _, config := range []map[string]any{{}, {"retain_line_breaks": true}} {
		f := formatter(t, config)

		for _, in := range []string{
			"a: 1\n# c\n---\n",
			"a: 1\n# c\n---\n---\nb: 1\n",
			"a: 1\n# c\n---\n---\n",
			"a: 1\n# c\n--- # d\n",
			"a: 1\n# c\n\n# d\n---\n",
			"a: 1\n# c\n---\nb: 1\n# d\n---\n",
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

	for config, want := range map[string]string{
		"":                   "a: 1\n# c\n---\n",
		"retain_line_breaks": "a: 1\n# c\n\n---\n",
	} {
		options := map[string]any{}
		if config != "" {
			options[config] = true
		}

		out, err := formatter(t, options).Format([]byte("a: 1\n# c\n\n---\n"))
		if err != nil || string(out) != want {
			t.Errorf("%q: written as %q (%v), want %q", config, out, err, want)
		}
	}
}
