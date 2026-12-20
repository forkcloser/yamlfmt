// What the encoder does, when it indents a root sequence, with the head
// comment of the sequence's first item that holds an empty line.

package yaml_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// indentedAtRoot is in as the encoder writes it with a root sequence
// indented.
func indentedAtRoot(t *testing.T, in string) string {
	t.Helper()

	return indentedAtRootAs(t, in, func(*yaml.Node) {})
}

// headedAtRoot is in as the encoder writes it with a root sequence
// indented, the comments read on lines of their own between a dash and its
// node made that node's head comment: what a caller may build, and no
// reading gives.
func headedAtRoot(t *testing.T, in string) string {
	t.Helper()

	var head func(node *yaml.Node)

	head = func(node *yaml.Node) {
		if under, found := strings.CutPrefix(node.IndicatorComment, "\n"); found {
			node.HeadComment, node.IndicatorComment = under, ""
		}

		for _, child := range node.Content {
			head(child)
		}
	}

	return indentedAtRootAs(t, in, head)
}

// indentedAtRootAs is in as the encoder writes it with a root sequence
// indented, each document changed by change before it is written.
func indentedAtRootAs(t *testing.T, in string, change func(document *yaml.Node)) string {
	t.Helper()

	var out bytes.Buffer

	decoder := yaml.NewDecoder(bytes.NewReader([]byte(in)))
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	encoder.SetIndentRootArray(true)

	for {
		var document yaml.Node

		if err := decoder.Decode(&document); err != nil {
			break
		}

		change(&document)

		if err := encoder.Encode(&document); err != nil {
			t.Fatalf("%q: %v", in, err)
		}
	}

	if err := encoder.Close(); err != nil {
		t.Fatalf("%q: %v", in, err)
	}

	return out.String()
}

// TestContractAnIndentedRootSequencesFirstHeadIsWrittenOnce: with a root
// sequence indented, the blocks of its first item's head comment that an
// empty line sets apart from the last are written at no indent, where the
// start of a document has them read as the document's head; the last block
// is written at the item's. The text is written the same again. After a
// marker, an anchor or a tag, and before a later item, every block is
// written at the item's indent. Such a head comment is a caller's: read
// under a dash, the comments before a node are no head comment.
func TestContractAnIndentedRootSequencesFirstHeadIsWrittenOnce(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"-\n\n  # a\n\n  # b\n  v\n":          "# a\n\n  # b\n  - v\n",
		"# d\n\n-\n\n  # a\n\n  # b\n  v\n":   "# d\n\n# a\n\n  # b\n  - v\n",
		"-\n\n  # a\n\n  # b\n\n  # c\n  v\n": "# a\n\n# b\n\n  # c\n  - v\n",
		"-\n\n  # a\n\n  # b\n\n  v\n":        "# a\n\n  # b\n  - v\n",
		"-\n\n  # a\n  # a2\n\n  # b\n  v\n":  "# a\n# a2\n\n  # b\n  - v\n",
		"-\n\n  # a\n\n  # b\n  [v]\n":        "# a\n\n  # b\n  - [v]\n",
		"-\n\n  # a\n\n  # b\n  !t v\n":       "# a\n\n  # b\n  - !t v\n",
		"-\n\n  # a\n\n  # b\n  v\n- w\n":     "# a\n\n  # b\n  - v\n  - w\n",
		// One block, a first item that is a block collection, a later item.
		"-\n  # a\n  v\n":                 "  # a\n  - v\n",
		"-\n\n  # a\n\n  v\n":             "  # a\n  - v\n",
		"-\n\n  # a\n\n  # b\n  x: 1\n":   "# a\n\n  # b\n  - x: 1\n",
		"- x\n-\n\n  # a\n\n  # b\n  v\n": "  - x\n  # a\n\n  # b\n  - v\n",
		// A marker, a tag or an anchor before the first item.
		"k: 1\n---\n-\n\n  # a\n\n  # b\n  v\n": "k: 1\n---\n  # a\n\n  # b\n  - v\n",
		"!t\n-\n\n  # a\n\n  # b\n  v\n":        "  !t\n  # a\n\n  # b\n  - v\n",
		"&x\n-\n\n  # a\n\n  # b\n  v\n":        "  &x\n  # a\n\n  # b\n  - v\n",
		"!t # c\n-\n\n  # a\n\n  # b\n  v\n":    "  !t # c\n  # a\n\n  # b\n  - v\n",
	} {
		out := headedAtRoot(t, in)
		if out != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)

			continue
		}

		if again := indentedAtRoot(t, out); again != out {
			t.Errorf("%q was written as %q, and that as %q", in, out, again)
		}
	}
}

// TestContractAnIndentedRootSequencesFirstHeadEndingInAnEmptyLine: a head
// comment that ends in an empty line, which no reading gives a node, is
// written whole at no indent, the text that is written the same again.
func TestContractAnIndentedRootSequencesFirstHeadEndingInAnEmptyLine(t *testing.T) {
	t.Parallel()

	for head, want := range map[string]string{
		"# a\n\n":        "# a\n\n  - v\n",
		"# a\n\n# b\n\n": "# a\n\n# b\n\n  - v\n",
	} {
		var out bytes.Buffer

		encoder := yaml.NewEncoder(&out)
		encoder.SetIndent(2)
		encoder.SetIndentRootArray(true)

		err := encoder.Encode(&yaml.Node{
			Kind: yaml.DocumentNode,
			Content: []*yaml.Node{{
				Kind:    yaml.SequenceNode,
				Content: []*yaml.Node{{Kind: yaml.ScalarNode, Value: "v", HeadComment: head}},
			}},
		})
		if err != nil {
			t.Fatalf("%q: %v", head, err)
		}

		if err = encoder.Close(); err != nil {
			t.Fatalf("%q: %v", head, err)
		}

		if out.String() != want {
			t.Errorf("%q was written as %q, want %q", head, out.String(), want)

			continue
		}

		if again := indentedAtRoot(t, want); again != want {
			t.Errorf("%q was written as %q, and that as %q", head, want, again)
		}
	}
}
