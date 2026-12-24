// What the encoder writes before the head comment of a document that is not
// the first of its stream.

package yaml_test

import (
	"bytes"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractALaterDocumentsHeadCommentStaysIts: a comment between two
// documents is the second one's when the first one's end is marked, and the
// first one's foot when it is not. The end marker is written, where the
// comment followed the content and the next pass read it as that foot.
func TestContractALaterDocumentsHeadCommentStaysIts(t *testing.T) {
	t.Parallel()

	for _, in := range []string{
		"a: 1\n...\n# c\n---\nb: 1\n",
		"- a\n...\n# c\n---\n- b\n",
		"a: 1\n...\n# c\n# d\n---\nb\n",
		"a: 1\n...\n# c\n---\nb: 1\n...\n# d\n---\nc: 1\n",
		"a: |+\n    t\n\n...\n# c\n---\nb: 1\n",
		// A comment of the first document's last key, and of the document,
		// before the end marker.
		"a: 1\n# f\n...\n# c\n---\nb: 1\n",
		"a: 1\n\n# f\n...\n# c\n---\nb: 1\n",
		// What comes before an empty line in a comment that starts right
		// after the end marker is the first document's foot too: an
		// empty line after the marker keeps the comment whole.
		"a: 1\n...\n\n# c\n\n# d\n---\nb: 1\n",
		"a: 1\n# f\n...\n\n# c\n\n# d\n---\nb: 1\n",
		// A directive ends the first document, and stands before the
		// comment: no second end marker.
		"a: 1\n...\n%YAML 1.2\n# c\n---\nb: 1\n",
		"a: 1\n...\n# b\n%YAML 1.2\n# c\n---\nb: 1\n",
		"- a\n...\n%TAG !e! tag:e,1:\n# c\n---\n!e!x b\n",
		"a: |+\n    t\n\n...\n# b\n%YAML 1.2\n# c\n---\nb: 1\n",
		// The first document's foot, and no comment: no end marker.
		"a: 1\n\n# c\n---\nb: 1\n",
		"a: 1\n---\nb: 1\n",
		"# c\n\na: 1\n",
	} {
		if got := rewritten(t, in); got != in {
			t.Errorf("%q was written as %q", in, got)
		}
	}

	// An empty line before or after a comment with none in it is not kept.
	for in, want := range map[string]string{
		"a: 1\n...\n\n# c\n---\nb: 1\n": "a: 1\n...\n# c\n---\nb: 1\n",
		// Nor is the one between the last key's comment and the marker.
		"a: 1\n# f\n\n...\n# c\n---\nb: 1\n": "a: 1\n# f\n...\n# c\n---\nb: 1\n",
		"a: 1\n...\n\n# c\n\n---\nb: 1\n":    "a: 1\n...\n# c\n---\nb: 1\n",
	} {
		if got := rewritten(t, in); got != want {
			t.Errorf("%q was written as %q, want %q", in, got, want)
		}
	}
}

// TestContractALaterDocumentsHeadCommentKeepsItsNode: read again, the
// comment is on the document it was on.
func TestContractALaterDocumentsHeadCommentKeepsItsNode(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a: 1\n...\n# c\n---\nb: 1\n":            "# c",
		"a: 1\n...\n\n# c\n\n# d\n---\nb: 1\n":   "# c\n\n# d",
		"a: 1\n# f\n\n...\n# c\n# d\n---\n- b\n": "# c\n# d",
	} {
		read := nodes(t, rewritten(t, in))
		if len(read) != 2 {
			t.Fatalf("%q: %d documents were read", in, len(read))
		}

		if read[0].FootComment != "" || read[1].HeadComment != want {
			t.Errorf("%q: the first document's foot is %q, the second one's head %q",
				in, read[0].FootComment, read[1].HeadComment)
		}
	}
}

// TestContractALaterDocumentsHeadCommentInATreeMadeByHand: the same for
// documents no parser made.
func TestContractALaterDocumentsHeadCommentInATreeMadeByHand(t *testing.T) {
	t.Parallel()

	document := func(head, value string) *yaml.Node {
		return &yaml.Node{
			Kind:        yaml.DocumentNode,
			HeadComment: head,
			Content:     []*yaml.Node{{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}},
		}
	}

	var (
		out     bytes.Buffer
		encoder = yaml.NewEncoder(&out)
	)

	for _, node := range []*yaml.Node{
		document("# a", "x"), document("", "y"), document("# b", "z"), document("# c\n\n# d", "t"),
	} {
		if err := encoder.Encode(node); err != nil {
			t.Fatal(err)
		}
	}

	if err := encoder.Close(); err != nil {
		t.Fatal(err)
	}

	if want := "# a\n\nx\n---\ny\n...\n# b\n---\nz\n...\n\n# c\n\n# d\n---\nt\n"; out.String() != want {
		t.Errorf("written as %q, want %q", out.String(), want)
	}
}
