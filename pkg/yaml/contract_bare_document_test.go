// A document with no start marker after a document end marker, on the
// nodes the decoder makes.

package yaml_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractABareDocumentIsReadAfterAnEndMarker: each document of a
// stream is read, with or without a start marker after an end marker, and
// a marker that ends nothing makes no document; the comments over a marker
// at the start of the stream head the first document, and so does the
// marker, as read, when a comment stands on its line.
func TestContractABareDocumentIsReadAfterAnEndMarker(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in    string
		roots []string
		head  string
	}{
		{"a\n...\nb\n", []string{"a", "b"}, ""},
		{"a\n...\n...\nb\n...\nc\n", []string{"a", "b", "c"}, ""},
		{"a\n...\nb\n---\nc\n...\nd\n", []string{"a", "b", "c", "d"}, ""},
		{"...\na\n", []string{"a"}, ""},
		{"# c\n\n... # x\n# d\n\n# e\na\n", []string{"a"}, "# c\n\n\x00... # x\n# d"},
		{"... # x\na\n", []string{"a"}, "\x00... # x"},
		{"...   # x\na\n", []string{"a"}, "\x00...   # x"},
		{"# c\n\n... # x\n# d\na\n", []string{"a"}, "# c\n\n\x00... # x"},
		{"...\n", nil, ""},
		{"...\n# c\n...\n", nil, ""},
	}

	for _, c := range cases {
		decoder := yaml.NewDecoder(strings.NewReader(c.in))

		for i, root := range c.roots {
			var document yaml.Node

			if err := decoder.Decode(&document); err != nil {
				t.Fatalf("%q: document %d: %v", c.in, i, err)
			}

			if len(document.Content) != 1 || document.Content[0].Value != root {
				t.Errorf("%q: document %d is not the scalar %q", c.in, i, root)
			}

			if i == 0 && document.HeadComment != c.head {
				t.Errorf("%q: document 0 has the head %q, want %q", c.in, document.HeadComment, c.head)
			}
		}

		var document yaml.Node

		if err := decoder.Decode(&document); !errors.Is(err, io.EOF) {
			t.Errorf("%q: after its %d documents: %v, want the end of the stream", c.in, len(c.roots), err)
		}
	}
}
