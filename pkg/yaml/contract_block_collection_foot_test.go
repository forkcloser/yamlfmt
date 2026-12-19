// What the encoder does with the foot comment of a block collection that
// is an item or a value of another: a tree made by hand, or one read from
// flow collections and given the block style.

package yaml_test

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// blockStyle gives every sequence under node the block style, and every
// mapping when mappings is set.
func blockStyle(node *yaml.Node, mappings bool) {
	if node.Kind == yaml.SequenceNode || (mappings && node.Kind == yaml.MappingNode) {
		node.Style &^= yaml.FlowStyle
	}

	for _, child := range node.Content {
		blockStyle(child, mappings)
	}
}

// encodedAsBlocks is text as the encoder writes it once every sequence
// read from it has the block style, and every mapping when mappings is
// set.
func encodedAsBlocks(t *testing.T, text string, mappings bool) string {
	t.Helper()

	var node yaml.Node

	if err := yaml.Unmarshal([]byte(text), &node); err != nil {
		t.Fatalf("%q: %v", text, err)
	}

	blockStyle(&node, mappings)

	return encoded(t, &node)
}

// encoded is node as the encoder writes it.
func encoded(t *testing.T, node *yaml.Node) string {
	t.Helper()

	var out bytes.Buffer

	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)

	if err := encoder.Encode(node); err != nil {
		t.Fatal(err)
	}

	if err := encoder.Close(); err != nil {
		t.Fatal(err)
	}

	return out.String()
}

// TestContractABlockCollectionsFootCommentStaysBeforeTheNextEntry: the
// comment read as the foot of a flow collection is written, once the
// collection has the block style, after the collection's last entry and
// at the indent of the collection around it, where it was read, before
// that collection's next entry and with an empty line after it; what is
// written holds the same value and is written the same again. It was
// written after the next dash of the enclosing sequence, where the output
// was not YAML, or after the next item, or at the indent of the last line
// before it, inside a collection it was not read in.
func TestContractABlockCollectionsFootCommentStaysBeforeTheNextEntry(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"- [w]\n# c\n\n- {}\n":              "- - w\n# c\n\n- {}\n",
		"- [w]\n# c\n\n- [x]\n":             "- - w\n# c\n\n- - x\n",
		"- [w]\n# c\n\n- b\n":               "- - w\n# c\n\n- b\n",
		"- [w]\n# c\n\n- {a: 1}\n":          "- - w\n# c\n\n- a: 1\n",
		"k:\n  - [w]\n  # c\n\n  - {}\n":    "k:\n  - - w\n  # c\n\n  - {}\n",
		"- {a: [w]}\n# c\n\n- b\n":          "- a:\n    - w\n# c\n\n- b\n",
		"- {a: 1}\n# c\n\n- b\n":            "- a: 1\n# c\n\n- b\n",
		"- [[w]]\n# c\n\n- b\n":             "- - - w\n# c\n\n- b\n",
		"- [w, [x]]\n# c\n\n- b\n":          "- - w\n  - - x\n# c\n\n- b\n",
		"- [[w], x]\n# c\n\n- b\n":          "- - - w\n  - x\n# c\n\n- b\n",
		"- [w, []]\n# c\n\n- b\n":           "- - w\n  - []\n# c\n\n- b\n",
		"- {a: {b: [w]}}\n# c\n\n- b\n":     "- a:\n    b:\n      - w\n# c\n\n- b\n",
		"- [w]\n# c\n\n- [x]\n# d\n\n- b\n": "- - w\n# c\n\n- - x\n# d\n\n- b\n",
		"- [0\n  # c\n\n  # d\n  ]\n- b\n":  "- - 0\n  # c\n\n  # d\n- b\n",
		"- {a: [w], b: 1}\n# c\n\n- z\n":    "- a:\n    - w\n  b: 1\n# c\n\n- z\n",
		// With no entry after it the comment stays under the collection.
		"- [w]\n# c\n":                   "- - w\n# c\n",
		"- - [w]\n  # c\n\n  - b\n- z\n": "- - - w\n  # c\n\n  - b\n- z\n",
	} {
		out := encodedAsBlocks(t, in, true)
		if out != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)
		}

		var before, after any

		if err := yaml.Unmarshal([]byte(in), &before); err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		if err := yaml.Unmarshal([]byte(out), &after); err != nil {
			t.Errorf("%q was written as %q, which does not read: %v", in, out, err)

			continue
		}

		if !reflect.DeepEqual(before, after) {
			t.Errorf("%q reads as %v, and written as %q, as %v", in, before, out, after)
		}

		if again := encodedAsBlocks(t, out, true); again != out {
			t.Errorf("%q was written as %q, and that as %q", in, out, again)
		}
	}
}

// TestContractAFootCommentStaysAtItsCollectionsIndent: the comment is
// written at the indent of the collection its item is in, whatever the
// line before it, an alias's or a flow collection's as a scalar's, after
// a foot comment written deeper, and before the foot of the next item;
// with mappings left in the flow style too.
func TestContractAFootCommentStaysAtItsCollectionsIndent(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in       string
		mappings bool
		want     string
	}{
		{"- &x a\n- [[w], *x]\n# c\n\n- b\n", true, "- &x a\n- - - w\n  - *x\n# c\n\n- b\n"},
		{"- [[w], []]\n# c\n\n- b\n", true, "- - - w\n  - []\n# c\n\n- b\n"},
		{"- [[w], {}]\n# c\n\n- b\n", true, "- - - w\n  - {}\n# c\n\n- b\n"},
		{"- [[w], {a: 1}]\n# c\n\n- b\n", false, "- - - w\n  - {a: 1}\n# c\n\n- b\n"},
		{"- [w]\n# c\n\n- b\n# d\n\n- z\n", true, "- - w\n# c\n\n- b\n# d\n\n- z\n"},
		{"- [[w]\n  # c\n\n  ]\n# d\n\n- b\n", true, "- - - w\n  # c\n# d\n\n- b\n"},
	} {
		out := encodedAsBlocks(t, tc.in, tc.mappings)
		if out != tc.want {
			t.Errorf("%q was written as %q, want %q", tc.in, out, tc.want)
		}

		if again := encodedAsBlocks(t, out, tc.mappings); again != out {
			t.Errorf("%q was written as %q, and that as %q", tc.in, out, again)
		}
	}
}

// TestContractAFootCommentInATreeMadeByHand: a block collection's foot
// comment in a tree that no text was read into is written before the next
// entry of the mapping or the sequence around it, at that one's indent,
// and reads back there; with no entry after it, it ends that collection,
// before the root's own, which is the document's foot.
func TestContractAFootCommentInATreeMadeByHand(t *testing.T) {
	t.Parallel()

	scalar := func(value string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Value: value}
	}
	sequence := func(foot string, items ...*yaml.Node) *yaml.Node {
		return &yaml.Node{Kind: yaml.SequenceNode, Content: items, FootComment: foot}
	}
	mapping := func(foot string, entries ...*yaml.Node) *yaml.Node {
		return &yaml.Node{Kind: yaml.MappingNode, Content: entries, FootComment: foot}
	}

	for _, tc := range []struct {
		name string
		node *yaml.Node
		want string
	}{
		{
			"a value sequence's, then a key",
			mapping("", scalar("a"), sequence("# c", scalar("w")), scalar("b"), scalar("1")),
			"a:\n  - w\n# c\n\nb: 1\n",
		},
		{
			"a value mapping's, then a key",
			mapping("", scalar("a"), mapping("# c", scalar("k"), scalar("w")), scalar("b"), scalar("1")),
			"a:\n  k: w\n# c\n\nb: 1\n",
		},
		{
			"an item mapping's, then an item",
			sequence("", mapping("# c", scalar("k"), scalar("w")), scalar("b")),
			"- k: w\n# c\n\n- b\n",
		},
		{
			"two nested sequences', then an item",
			sequence("", sequence("# d", sequence("# c", scalar("w"))), scalar("b")),
			"- - - w\n  # c\n# d\n\n- b\n",
		},
		{
			"an item's and the root's",
			sequence("# r", sequence("# c", scalar("w"))),
			"- - w\n# c\n\n# r\n",
		},
	} {
		out := encoded(t, tc.node)
		if out != tc.want {
			t.Errorf("%s: written as %q, want %q", tc.name, out, tc.want)
		}

		var again yaml.Node

		if err := yaml.Unmarshal([]byte(out), &again); err != nil {
			t.Errorf("%s: written as %q, which does not read: %v", tc.name, out, err)

			continue
		}

		if second := encoded(t, &again); second != out {
			t.Errorf("%s: written as %q, and that as %q", tc.name, out, second)
		}
	}
}
