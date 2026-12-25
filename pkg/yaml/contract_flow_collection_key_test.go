// What the decoder reads of a flow collection that is a key written
// without a question mark.

package yaml_test

import (
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractAFlowCollectionIsAKeyWhateverItOpensWith: a flow collection
// followed by a value indicator on its line is a key, whatever its first
// token: an entry, nothing, or an indicator, the value indicator of a pair
// with no key or the question mark of one. Opening with an indicator it
// was read as a node of its own, the root, refused with what follows, or
// the value of the key on the line before, the pair after it given a key
// that reads as nothing.
func TestContractAFlowCollectionIsAKeyWhateverItOpensWith(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"[a]: x\n":         "map(seq(a) x)",
		"[]: x\n":          "map(seq() x)",
		"[:]: x\n":         "map(seq(map( )) x)",
		"[: b]: x\n":       "map(seq(map( b)) x)",
		"[? a]: x\n":       "map(seq(map(a )) x)",
		"[? a: b]: x\n":    "map(seq(map(a b)) x)",
		"{:}: x\n":         "map(map( ) x)",
		"{: b}: x\n":       "map(map( b) x)",
		"{? a}: x\n":       "map(map(a ) x)",
		"[:] : x\n":        "map(seq(map( )) x)",
		"[:]:\n":           "map(seq(map( )) )",
		"- [:]: x\n":       "seq(map(seq(map( )) x))",
		"k:\n  [:]: x\n":   "map(k map(seq(map( )) x))",
		"k:\n[:]: x\n":     "map(k  seq(map( )) x)",
		"k: v\n[:]: x\n":   "map(k v seq(map( )) x)",
		"k:\n{? a}: x\n":   "map(k  map(a ) x)",
		"{[:]: x}\n":       "map(seq(map( )) x)",
		"[[:]: x]\n":       "seq(map(seq(map( )) x))",
		"[:]\n":            "seq(map( ))",
		"k: [:]\n":         "map(k seq(map( )))",
		"k:\n  [:]\n":      "map(k seq(map( )))",
		"? [:]\n: x\n":     "map(seq(map( )) x)",
		"[[:]]: x\n":       "map(seq(seq(map( ))) x)",
		"[a, [:]]: x\n":    "map(seq(a seq(map( ))) x)",
		"[:]: [:]\n":       "map(seq(map( )) seq(map( )))",
		"[:]: x\n{:}: y\n": "map(seq(map( )) x map( ) y)",
	} {
		var document yaml.Node
		if err := yaml.Unmarshal([]byte(in), &document); err != nil {
			t.Errorf("%q: %v", in, err)

			continue
		}

		if got := shapeOf(document.Content[0]); got != want {
			t.Errorf("%q is read as %s, want %s", in, got, want)
		}
	}
}

// shapeOf is a scalar's value, and for a sequence or a mapping its kind and
// the shapes of its entries in order.
func shapeOf(node *yaml.Node) string {
	if node.Kind == yaml.ScalarNode {
		return node.Value
	}

	shapes := make([]string, 0, len(node.Content))
	for _, child := range node.Content {
		shapes = append(shapes, shapeOf(child))
	}

	kind := "map"
	if node.Kind == yaml.SequenceNode {
		kind = "seq"
	}

	return kind + "(" + strings.Join(shapes, " ") + ")"
}
