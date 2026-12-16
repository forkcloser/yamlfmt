// What the encoder writes after a block scalar with keep chomping, whose
// content takes every empty line that follows it.

package yaml_test

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// streamWritten is the documents of in as one encoder writes them.
func streamWritten(t *testing.T, in string) string {
	t.Helper()

	var out bytes.Buffer

	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)

	decoder := yaml.NewDecoder(strings.NewReader(in))

	for {
		var document yaml.Node

		err := decoder.Decode(&document)
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		if err = encoder.Encode(&document); err != nil {
			t.Fatalf("%q: %v", in, err)
		}
	}

	if err := encoder.Close(); err != nil {
		t.Fatalf("%q: %v", in, err)
	}

	return out.String()
}

// TestContractAKeptBlockScalarKeepsItsValueBeforeACommentedEntry: before
// the comment over an entry that follows a nested block the encoder writes
// an empty line, which keeps the comment from the block. After a block
// scalar with keep chomping that line would be the scalar's content, one
// line break more on every pass: none is written, the scalar ends with an
// empty line of its own, and the text holds what the input held and is
// written the same again. After any other node the empty line is written:
// an alias or an empty collection that follows the scalar, a scalar that
// is clipped.
func TestContractAKeptBlockScalarKeepsItsValueBeforeACommentedEntry(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a:\n  k: |+\n    x\n\n# c\nb: 1\n":                 "a:\n  k: |+\n    x\n\n# c\nb: 1\n",
		"a:\n  k: >+\n    x\n\n# c\nb: 1\n":                 "a:\n  k: >+\n    x\n\n# c\nb: 1\n",
		"a:\n  - |+\n    x\n\n# c\nb: 1\n":                  "a:\n  - |+\n    x\n\n# c\nb: 1\n",
		"- k: |+\n    x\n\n# c\n- v\n":                      "- k: |+\n    x\n\n# c\n- v\n",
		"- - |+\n    x\n\n# c\n- v\n":                       "- - |+\n    x\n\n# c\n- v\n",
		"a:\n  k: |+\n    x\n\n\n# c\n\n# d\nb: 1\n":        "a:\n  k: |+\n    x\n\n\n# c\n\n# d\nb: 1\n",
		"a:\n  k: |+\n    x\n\n  j: w\n# c\nb: 1\n":         "a:\n  k: |+\n    x\n\n  j: w\n\n# c\nb: 1\n",
		"a:\n  k: |\n    x\n# c\nb: 1\n":                    "a:\n  k: |\n    x\n\n# c\nb: 1\n",
		"r: &r v\na:\n  - |+\n    x\n\n  - *r\n# c\nb: 1\n": "r: &r v\na:\n  - |+\n    x\n\n  - *r\n\n# c\nb: 1\n",
		"a:\n  - |+\n    x\n\n  - []\n# c\nb: 1\n":          "a:\n  - |+\n    x\n\n  - []\n\n# c\nb: 1\n",
		"a:\n  - |+\n    x\n\n  - {}\n# c\nb: 1\n":          "a:\n  - |+\n    x\n\n  - {}\n\n# c\nb: 1\n",
	} {
		got := written(t, in, asRead)
		if got != want {
			t.Errorf("%q was written as %q, want %q", in, got, want)

			continue
		}

		sameAndStable(t, in, got, asRead)
	}
}

// TestContractACommentAfterTheDocumentIsSetApartAfterANodeThatFollowsAKeptBlockScalar:
// a comment after the document is written an empty line under a nested
// node, and next to a block scalar with keep chomping, whose content the
// line would be. The node that counts is the last one written: an alias
// or an empty collection that follows such a scalar has the line, and the
// text is written the same again.
func TestContractACommentAfterTheDocumentIsSetApartAfterANodeThatFollowsAKeptBlockScalar(t *testing.T) {
	t.Parallel()

	for _, in := range []string{
		"a:\n  - |+\n    x\n\n  - []\n\n# f\n",
		"a:\n  - |+\n    x\n\n  - {}\n\n# f\n",
		"r: &r v\na:\n  - |+\n    x\n\n  - *r\n\n# f\n",
		"- - |+\n    x\n\n  - []\n\n# f\n",
		"a:\n  - |+\n    x\n\n# f\n",
	} {
		got := written(t, in, asRead)
		if got != in {
			t.Errorf("%q was written as %q", in, got)

			continue
		}

		sameAndStable(t, in, got, asRead)
	}
}

// TestContractACommentOverTheNextDocumentIsSetApartAfterAKeptBlockScalarToo:
// the comment over a document's root is written an empty line under the
// document's marker. The marker ends a block scalar with keep chomping
// that closes the document before, so the line is written there as after
// any other node, and the stream is written the same again.
func TestContractACommentOverTheNextDocumentIsSetApartAfterAKeptBlockScalarToo(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"- |+\n  x\n\n---\n# c\nv\n":          "- |+\n  x\n\n---\n\n# c\nv\n",
		"- |+\n  x\n\n---\n# c\n[v]\n":        "- |+\n  x\n\n---\n\n# c\n[v]\n",
		"a:\n  k: |+\n    x\n\n---\n# c\nv\n": "a:\n  k: |+\n    x\n\n---\n\n# c\nv\n",
		"- |-\n  x\n---\n# c\nv\n":            "- |-\n  x\n---\n\n# c\nv\n",
	} {
		got := streamWritten(t, in)
		if got != want {
			t.Errorf("%q was written as %q, want %q", in, got, want)

			continue
		}

		if again := streamWritten(t, got); again != got {
			t.Errorf("%q was written as %q, and that as %q", in, got, again)
		}
	}
}
