// What the encoder writes between a comment that ends a document and the
// marker of the next one.

package yaml_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// nodes is the documents of a stream, as nodes.
func nodes(t *testing.T, in string) []*yaml.Node {
	t.Helper()

	var (
		decoder = yaml.NewDecoder(strings.NewReader(in))
		read    = []*yaml.Node{}
	)

	for {
		var document yaml.Node

		err := decoder.Decode(&document)
		if errors.Is(err, io.EOF) {
			return read
		}

		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		read = append(read, &document)
	}
}

// TestContractAKeysFootBeforeAMarkerStaysTheKeys: a comment right under
// the last entry of a root mapping is that entry's, with or without an
// empty line between it and the next document's marker, and is written
// right under the entry, the marker on the next line; one that an empty
// line sets apart from the entry is the document's, and stays apart.
func TestContractAKeysFootBeforeAMarkerStaysTheKeys(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a: 1\n# c\n\n---\nb:\n":                      "a: 1\n# c\n---\nb:\n",
		"a: 1\n# c\n---\nb: 2\n":                      "a: 1\n# c\n---\nb: 2\n",
		"a: [x]\n# c\n\n---\nb:\n":                    "a: [x]\n# c\n---\nb:\n",
		"a:\n    - x\n# c\n---\nb:\n":                 "a:\n    - x\n# c\n---\nb:\n",
		"a:\n    b: 1\n# c\n\n---\nb:\n":              "a:\n    b: 1\n# c\n---\nb:\n",
		"a: 1\n# c\n---\nb: 1\n# d\n---\nc: 1\n# e\n": "a: 1\n# c\n---\nb: 1\n# d\n---\nc: 1\n# e\n",
		// The document's foot, a nested key's, and a root that is no
		// mapping: as they were written.
		"a: 1\n\n# c\n---\nb:\n":           "a: 1\n\n# c\n---\nb:\n",
		"a: 1\n# c\n\n# d\n---\nb:\n":      "a: 1\n# c\n\n# d\n---\nb:\n",
		"a:\n    b: 1\n    # c\n---\nb:\n": "a:\n    b: 1\n    # c\n---\nb:\n",
		"- a\n# c\n---\n- b\n":             "- a\n# c\n---\n- b\n",
		// The stream's end.
		"a: 1\n# c\n":            "a: 1\n# c\n",
		"a: 1\n---\nb: 1\n# c\n": "a: 1\n---\nb: 1\n# c\n",
	} {
		got := rewritten(t, in)
		if got != want {
			t.Errorf("%q was written as %q, want %q", in, got, want)
		}

		if again := rewritten(t, got); again != got {
			t.Errorf("%q was written as %q, and that as %q", in, got, again)
		}
	}
}
