// What the encoder writes between a comment that ends a document and the
// marker of the next one.

package yaml_test

import (
	"bytes"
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

// TestContractAKeysFootBeforeAMarkerStaysTheKeys: a comment at no indent
// right after the last entry of a root mapping is that entry's when an
// empty line stands between it and the next document's marker, and the
// document's when none does. The empty line is written, where the marker
// followed the comment and the next pass wrote the comment as the
// document's, after an empty line.
func TestContractAKeysFootBeforeAMarkerStaysTheKeys(t *testing.T) {
	t.Parallel()

	for _, in := range []string{
		"a: 1\n# c\n\n---\nb:\n",
		"a: 1\n# c\n\n---\nb: 2\n",
		"a: [x]\n# c\n\n---\nb:\n",
		"a:\n    - x\n# c\n\n---\nb:\n",
		"a:\n    b: 1\n# c\n\n---\nb:\n",
		"a: 1\n# c\n\n---\nb: 1\n# d\n\n---\nc: 1\n# e\n",
		// The document's foot, a nested key's, and a root that is no
		// mapping: as they were written.
		"a: 1\n\n# c\n---\nb:\n",
		"a: 1\n# c\n\n# d\n---\nb:\n",
		"a:\n    b: 1\n    # c\n---\nb:\n",
		"- a\n# c\n---\n- b\n",
		// No empty line ends the stream.
		"a: 1\n# c\n",
		"a: 1\n---\nb: 1\n# c\n",
	} {
		if got := rewritten(t, in); got != in {
			t.Errorf("%q was written as %q", in, got)
		}
	}
}

// TestContractAMarkerWrittenOutsideTheEncoder: the encoder says whether a
// marker its caller writes next needs an empty line before it, once, and
// then writes none before its own.
func TestContractAMarkerWrittenOutsideTheEncoder(t *testing.T) {
	t.Parallel()

	var (
		out     bytes.Buffer
		encoder = yaml.NewEncoder(&out)
		read    = nodes(t, "a: 1\n# c\n\n---\nb: 1\n---\nc: 1\n# d\n")
	)

	if len(read) != 3 {
		t.Fatalf("%d documents were read", len(read))
	}

	if encoder.OutsideMarker() {
		t.Error("an empty line before a marker that opens the stream")
	}

	if err := encoder.Encode(read[0]); err != nil {
		t.Fatal(err)
	}

	if !encoder.OutsideMarker() {
		t.Error("no empty line between a key's comment and a marker")
	}

	if encoder.OutsideMarker() {
		t.Error("an empty line before a second marker")
	}

	if err := encoder.Encode(read[1]); err != nil {
		t.Fatal(err)
	}

	if encoder.OutsideMarker() {
		t.Error("an empty line between a value and a marker")
	}

	if err := encoder.Encode(read[2]); err != nil {
		t.Fatal(err)
	}

	if err := encoder.Close(); err != nil {
		t.Fatal(err)
	}

	if want := "a: 1\n# c\n---\nb: 1\n---\nc: 1\n# d\n"; out.String() != want {
		t.Errorf("written as %q, want %q", out.String(), want)
	}
}
