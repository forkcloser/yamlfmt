// What is read of a comment over the line of a block collection's tag or
// anchor.

package yaml_test

import (
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractACommentOverAPropertiesLineIsTheCollections: the comment over
// the line a block collection's tag or anchor stands on is the collection's
// head comment; it is not the first entry's, which is written under that
// line. Under a dash or a question mark that stands alone on its line it
// is no head comment, which is written before that indicator.
func TestContractACommentOverAPropertiesLineIsTheCollections(t *testing.T) {
	t.Parallel()

	for _, in := range []string{
		"# h\n!t\na: 1\n",
		"# h\n&x\n- a\n",
		"# h\n&x !t # l\n- a\n",
		"k:\n  # h\n  !t\n  a: 1\n",
		"k:\n  # h\n  !t\n- a\n",
	} {
		var document yaml.Node

		if err := yaml.Unmarshal([]byte(in), &document); err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		collection := withProperties(&document)
		if collection == nil {
			t.Fatalf("%q: no collection with a tag or an anchor was read", in)
		}

		if entry := collection.Content[0]; collection.HeadComment != "# h" || entry.HeadComment != "" {
			t.Errorf("%q: the collection is headed by %q and its first entry by %q, want %q and none",
				in, collection.HeadComment, entry.HeadComment, "# h")
		}
	}
}

// withProperties is the first collection under node with the tag or the
// anchor of the rows above.
func withProperties(node *yaml.Node) *yaml.Node {
	if node.Kind != yaml.ScalarNode && (node.Tag == "!t" || node.Anchor == "x") {
		return node
	}

	for _, c := range node.Content {
		if found := withProperties(c); found != nil {
			return found
		}
	}

	return nil
}
