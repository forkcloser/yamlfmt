// What the encoder writes for the foot comment of a flow collection that
// stands inside another collection.

package yaml_test

import (
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractANestedFlowCollectionKeepsItsFoot: the foot comment of a flow
// collection that is an item or a value of another flow collection is
// written after the comma that follows it, before an empty line when more
// follows; one that is an item reads back as that collection's foot. In a
// block sequence no comma is written. Each text is written the same again.
func TestContractANestedFlowCollectionKeepsItsFoot(t *testing.T) {
	t.Parallel()

	scalar := func(value string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Value: value}
	}

	footed := func() *yaml.Node {
		return &yaml.Node{
			Kind:        yaml.MappingNode,
			Style:       yaml.FlowStyle,
			FootComment: "#y",
			Content:     []*yaml.Node{scalar("b"), scalar("0")},
		}
	}

	collection := func(kind yaml.Kind, style yaml.Style, content ...*yaml.Node) *yaml.Node {
		return &yaml.Node{Kind: kind, Style: style, Content: content}
	}

	for name, test := range map[string]struct {
		document *yaml.Node
		want     string
		item     bool
	}{
		"an item, with more after": {
			document: collection(yaml.SequenceNode, yaml.FlowStyle, footed(), scalar("1")),
			want:     "[{b: 0},\n    #y\n\n    1]\n",
			item:     true,
		},
		"the last item": {
			document: collection(yaml.SequenceNode, yaml.FlowStyle, footed()),
			want:     "[{b: 0},\n    #y\n]\n",
			item:     true,
		},
		"a value, with more after": {
			document: collection(yaml.MappingNode, yaml.FlowStyle, scalar("a"), footed(), scalar("c"), scalar("1")),
			want:     "{a: {b: 0},\n    #y\n\n    c: 1}\n",
		},
		"the last value": {
			document: collection(yaml.MappingNode, yaml.FlowStyle, scalar("a"), footed()),
			want:     "{a: {b: 0},\n    #y\n}\n",
		},
		"an item of a block sequence": {
			document: collection(yaml.SequenceNode, 0, footed(), scalar("1")),
			want:     "- {b: 0}\n#y\n\n- 1\n",
			item:     true,
		},
	} {
		out, err := yaml.Marshal(test.document)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		if string(out) != test.want {
			t.Errorf("%s: written as %q, want %q", name, out, test.want)

			continue
		}

		var back yaml.Node

		if err = yaml.Unmarshal(out, &back); err != nil {
			t.Errorf("%s: %q does not parse: %v", name, out, err)

			continue
		}

		if test.item && back.Content[0].Content[0].FootComment != "#y" {
			t.Errorf("%s: %q reads back with the foot %q on the collection",
				name, out, back.Content[0].Content[0].FootComment)
		}

		again, err := yaml.Marshal(&back)
		if err != nil || string(again) != test.want {
			t.Errorf("%s: %q was written again as %q (%v)", name, out, again, err)
		}
	}
}
