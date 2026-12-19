// Where the comment after an empty node of a flow collection is read.

package yaml_test

import (
	"slices"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// commented is a node that has comments: its kind, its value, and its head,
// line and foot comments.
type commented struct {
	kind                    yaml.Kind
	value, head, line, foot string
}

// commentedNodes are the nodes of in that have comments, in document order.
func commentedNodes(t *testing.T, in string) []commented {
	t.Helper()

	var document yaml.Node

	if err := yaml.Unmarshal([]byte(in), &document); err != nil {
		t.Fatalf("%q: %v", in, err)
	}

	var (
		nodes []commented
		walk  func(node *yaml.Node)
	)

	walk = func(node *yaml.Node) {
		if node.HeadComment != "" || node.LineComment != "" || node.FootComment != "" {
			nodes = append(
				nodes,
				commented{node.Kind, node.Value, node.HeadComment, node.LineComment, node.FootComment},
			)
		}

		for _, child := range node.Content {
			walk(child)
		}
	}

	walk(&document)

	return nodes
}

// TestContractAnEmptyFlowNodeHasTheCommentAfterIt: in a flow collection, the
// comments on the lines after an empty node are read as they are after a
// scalar in the node's place. Before the closing bracket they are the
// node's foot, all of them: of the node itself when it is a sequence entry
// or a key, of its key when it is a value. Before another entry they head
// that entry, all of them. An empty line among them changes neither. The
// node is empty with a tag or an anchor alone, or with nothing after its
// value or key indicator.
func TestContractAnEmptyFlowNodeHasTheCommentAfterIt(t *testing.T) {
	t.Parallel()

	const scalar = yaml.ScalarNode

	for in, want := range map[string][]commented{
		// Before another entry: after a sequence entry, a value, a key.
		"[!t,\n# m\n\n# n\nb]\n":          {{scalar, "b", "# m\n\n# n", "", ""}},
		"[&x,\n# m\n\n# n\nb]\n":          {{scalar, "b", "# m\n\n# n", "", ""}},
		"[!t,\n# m\n\nb]\n":               {{scalar, "b", "# m\n", "", ""}},
		"[!t, # l\n# m\n\n# n\nb]\n":      {{scalar, "", "", "# l", ""}, {scalar, "b", "# m\n\n# n", "", ""}},
		"{k: ,\n# m\n\n# n\nj: w}\n":      {{scalar, "j", "# m\n\n# n", "", ""}},
		"{k: !t,\n# m\n\n# n\nj: w}\n":    {{scalar, "j", "# m\n\n# n", "", ""}},
		"{? ,\n# m\n\n# n\nj: w}\n":       {{scalar, "j", "# m\n\n# n", "", ""}},
		"{!t ,\n# m\n\n# n\nj: w}\n":      {{scalar, "j", "# m\n\n# n", "", ""}},
		"{: ,\n# m\n\n# n\nj: w}\n":       {{scalar, "j", "# m\n\n# n", "", ""}},
		"[k: ,\n# m\n\n# n\nb]\n":         {{scalar, "b", "# m\n\n# n", "", ""}},
		"[? ,\n# m\n\n# n\nb]\n":          {{scalar, "b", "# m\n\n# n", "", ""}},
		"x: [!t,\n  # m\n\n  # n\n  b]\n": {{scalar, "b", "# m\n\n# n", "", ""}},
		"[!t,\n# m\nb]\n":                 {{scalar, "b", "# m", "", ""}},
		"{k: ,\n# m\nj: w}\n":             {{scalar, "j", "# m", "", ""}},
		// Each run heads the entry after it.
		"[!s,\n# x\n\n!t,\n# m\n\n# n\nb]\n": {{scalar, "", "# x\n", "", ""}, {scalar, "b", "# m\n\n# n", "", ""}},
		// Before a closing bracket.
		"[!t\n# m\n]\n":          {{scalar, "", "", "", "# m"}},
		"[!t,\n# m\n]\n":         {{scalar, "", "", "", "# m"}},
		"[!t\n\n# n\n]\n":        {{scalar, "", "", "", "# n"}},
		"{k:\n# m\n}\n":          {{scalar, "k", "", "", "# m"}},
		"{k: !t\n# m\n}\n":       {{scalar, "k", "", "", "# m"}},
		"{? \n# m\n}\n":          {{scalar, "", "", "", "# m"}},
		"[k:\n# m\n]\n":          {{scalar, "k", "", "", "# m"}},
		"[? \n# m\n]\n":          {{scalar, "", "", "", "# m"}},
		"[!t\n# m\n\n# n\n]\n":   {{scalar, "", "", "", "# m\n\n# n"}},
		"[!t,\n# m\n\n# n\n]\n":  {{scalar, "", "", "", "# m\n\n# n"}},
		"{k: ,\n# m\n\n# n\n}\n": {{scalar, "k", "", "", "# m\n\n# n"}},
		// A block collection's entry is not a flow collection's: at its
		// key's column, the comment is the key's.
		"a:\n- !t\n# m\n\nb: 1\n": {{scalar, "a", "", "", "# m"}},
	} {
		if got := commentedNodes(t, in); !slices.Equal(got, want) {
			t.Errorf("%q has the comments %+v, want %+v", in, got, want)
		}
	}
}

// TestContractAnEmptyFlowNodeHasItsCommentsAsAScalar: the comments around an
// empty node of a flow collection are read where they are read around a
// scalar in its place.
func TestContractAnEmptyFlowNodeHasItsCommentsAsAScalar(t *testing.T) {
	t.Parallel()

	// places are the comments of in, each with the place of its node among
	// the document's, values left out.
	places := func(in string) []commented {
		nodes := commentedNodes(t, in)
		for i := range nodes {
			nodes[i].value = ""
		}

		return nodes
	}

	for empty, full := range map[string]string{
		"[!t,\n# m\n\n# n\nb]\n":               "[a,\n# m\n\n# n\nb]\n",
		"[&x, # l\n# m\n\n# n\nb]\n":           "[a, # l\n# m\n\n# n\nb]\n",
		"[\n# h\n!t,\n# m\n\n# n\nb]\n":        "[\n# h\na,\n# m\n\n# n\nb]\n",
		"{k: ,\n# m\n\n# n\nj: w}\n":           "{k: v,\n# m\n\n# n\nj: w}\n",
		"{k: !t,\n# m\n\n# n\nj: w}\n":         "{k: v,\n# m\n\n# n\nj: w}\n",
		"{? ,\n# m\n\n# n\nj: w}\n":            "{? k,\n# m\n\n# n\nj: w}\n",
		"[k: ,\n# m\n\n# n\nb]\n":              "[k: v,\n# m\n\n# n\nb]\n",
		"[? ,\n# m\n\n# n\nb]\n":               "[? k,\n# m\n\n# n\nb]\n",
		"[!t\n# m\n\n# n\n\n# o\n]\n":          "[a\n# m\n\n# n\n\n# o\n]\n",
		"{k:\n# m\n\n# n\n}\n":                 "{k: v\n# m\n\n# n\n}\n",
		"{? \n# m\n\n# n\n}\n":                 "{? k\n# m\n\n# n\n}\n",
		"[!t\n,\n# m\n\n# n\nb]\n":             "[a\n,\n# m\n\n# n\nb]\n",
		"[!t,\r\n# m\r\n\r\n# n\r\nb]\r\n":     "[a,\r\n# m\r\n\r\n# n\r\nb]\r\n",
		"[[!t,\n# m\n\n# n\nb], c]\n":          "[[a,\n# m\n\n# n\nb], c]\n",
		"{a: [!t\n# m\n], b: !u\n# n\n}\n":     "{a: [x\n# m\n], b: y\n# n\n}\n",
		"[!t ,\n# m\n\n# n\n!u ,\n# o\n\nb]\n": "[a ,\n# m\n\n# n\nc ,\n# o\n\nb]\n",
	} {
		got, want := places(empty), places(full)
		if !slices.Equal(got, want) {
			t.Errorf("%q has the comments %+v, and %q has %+v", empty, got, full, want)
		}
	}
}
