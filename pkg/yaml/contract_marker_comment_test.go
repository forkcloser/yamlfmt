// What is read of the comment on the line of a document's start marker.

package yaml_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractACommentOnAStartMarkersLineIsTheDocuments: the comment on the
// line of a start marker is the document's line comment, for the first
// document and a later one, under a directive, and for a document that
// holds nothing; it heads no node, and ends with a line break when an empty
// line follows it. After content on that line the comment is the
// content's.
func TestContractACommentOnAStartMarkersLineIsTheDocuments(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		in         string
		document   int
		line, root string
	}{
		{"--- # m\na: 1\n", 0, "# m", ""},
		{"--- # m\n# h\na: 1\n", 0, "# m", ""},
		{"--- # m\n\n# h\na: 1\n", 0, "# m\n", ""},
		{"a: 1\n--- # m\n\nb: 2\n", 1, "# m\n", ""},
		{"a: 1\n--- # m\nb: 2\n", 1, "# m", ""},
		{"a: 1\n--- # m\n- b\n", 1, "# m", ""},
		{"%YAML 1.2\n--- # m\na\n", 0, "# m", ""},
		{"--- # m\n", 0, "# m", ""},
		{"a: 1\n--- # m\n...\n", 1, "# m", ""},
		{"a: 1\n--- b # l\n", 1, "", "# l"},
	} {
		decoder := yaml.NewDecoder(bytes.NewReader([]byte(row.in)))

		var document yaml.Node

		for i := 0; i <= row.document; i++ {
			document = yaml.Node{}

			if err := decoder.Decode(&document); err != nil && !errors.Is(err, io.EOF) {
				t.Fatalf("%q: %v", row.in, err)
			}
		}

		if len(document.Content) != 1 {
			t.Fatalf("%q: document %d was not read", row.in, row.document)
		}

		root := document.Content[0]
		if document.LineComment != row.line || root.LineComment != row.root {
			t.Errorf("%q: document %d has the line comment %q and its root %q, want %q and %q",
				row.in, row.document, document.LineComment, root.LineComment, row.line, row.root)
		}

		for _, node := range append([]*yaml.Node{root}, root.Content...) {
			if node.HeadComment == row.line && row.line != "" {
				t.Errorf("%q: the marker's comment heads a node of document %d", row.in, row.document)
			}
		}
	}
}

// TestContractADocumentsLineCommentIsWrittenOnItsMarker: an encoder writes
// a document's line comment on the line of its start marker, and on a line
// of its own before the content of a first document, which has no marker;
// the line break it ends with is an empty line after it.
func TestContractADocumentsLineCommentIsWrittenOnItsMarker(t *testing.T) {
	t.Parallel()

	document := func(comment, value string) *yaml.Node {
		return &yaml.Node{
			Kind:        yaml.DocumentNode,
			LineComment: comment,
			Content:     []*yaml.Node{{Kind: yaml.ScalarNode, Value: value, HeadComment: "# h"}},
		}
	}

	for _, row := range []struct{ comment, want string }{
		{"# m", "# m\n# h\na\n--- # m\n# h\nb\n"},
		{"# m\n", "# m\n\n# h\na\n--- # m\n\n# h\nb\n"},
	} {
		var out bytes.Buffer

		encoder := yaml.NewEncoder(&out)

		for _, value := range []string{"a", "b"} {
			if err := encoder.Encode(document(row.comment, value)); err != nil {
				t.Fatal(err)
			}
		}

		if err := encoder.Close(); err != nil {
			t.Fatal(err)
		}

		if out.String() != row.want {
			t.Errorf("two documents with the line comment %q were written as %q, want %q",
				row.comment, out.String(), row.want)
		}
	}
}
