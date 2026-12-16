// What the encoder writes for the comment after a mapping entry when the
// next key is a sequence or an alias.

package yaml_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// nodesOf is the kinds, tags and values of a document's nodes, in order,
// without their comments or their style.
func nodesOf(t *testing.T, text string) string {
	t.Helper()

	var document yaml.Node

	if err := yaml.Unmarshal([]byte(text), &document); err != nil {
		t.Fatalf("%q: %v", text, err)
	}

	var (
		b    strings.Builder
		walk func(node *yaml.Node)
	)

	walk = func(node *yaml.Node) {
		b.WriteString(
			strings.Join([]string{"(", string(rune('0' + node.Kind)), node.Tag, node.Value, node.Anchor}, " "),
		)

		for _, child := range node.Content {
			walk(child)
		}

		b.WriteString(")")
	}

	walk(&document)

	return b.String()
}

// TestContractAnEntrysFootIsWrittenBeforeAnyNextKey: the comment after a
// mapping entry, set apart from the next entry by an empty line, is that
// entry's and is written after it whatever the next key is: a sequence in
// either style, an alias, a mapping or a scalar. The text holds the nodes
// the input held and is written the same again.
func TestContractAnEntrysFootIsWrittenBeforeAnyNextKey(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"x: 1\n# c\n\n[a]: c\n":                    "x: 1\n# c\n\n? [a]\n: c\n",
		"x: 1\n# c\n\n? - a\n: c\n":                "x: 1\n# c\n\n? - a\n: c\n",
		"x: 1\n# c\n\n# d\n? [a]\n: c\n":           "x: 1\n# c\n\n# d\n? [a]\n: c\n",
		"x: 1 # l\n# c\n\n[a]: c\n":                "x: 1 # l\n# c\n\n? [a]\n: c\n",
		"x:\n# c\n\n[a]: c\n":                      "x:\n# c\n\n? [a]\n: c\n",
		"x:\n  - 1\n# c\n\n[a]: c\n":               "x:\n  - 1\n# c\n\n? [a]\n: c\n",
		"x:\n  y: 1\n# c\n\n[a]: c\n":              "x:\n  y: 1\n# c\n\n? [a]\n: c\n",
		"- x: 1\n  # c\n\n  [a]: c\n":              "- x: 1\n  # c\n\n  ? [a]\n  : c\n",
		"x: 1\n# c\n\n? - a\n: c\n# e\n\n[b]: d\n": "x: 1\n# c\n\n? - a\n: c\n# e\n\n? [b]\n: d\n",
		"{x: 1,\n# c\n\n[a]: c}\n":                 "{x: 1,\n  # c\n\n  ? [a] : c}\n",
		"k: &a v\nx: 1\n# c\n\n*a : c\n":           "k: &a v\nx: 1\n# c\n\n*a: c\n",
		"k: &a v\nx: 1\n# c\n\n# d\n*a : c\n":      "k: &a v\nx: 1\n# c\n\n# d\n*a: c\n",
		"k: &a v\nm: {x: 1,\n# c\n\n*a : c}\n":     "k: &a v\nm: {x: 1,\n  # c\n\n  *a: c}\n",
		"x: 1\n# c\n\n{a: 1}: c\n":                 "x: 1\n# c\n\n? {a: 1}\n: c\n",
		"x: 1\n# c\n\n? a: 1\n: c\n":               "x: 1\n# c\n\n? a: 1\n: c\n",
		"x: 1\n# c\n\ny: 2\n":                      "x: 1\n# c\n\ny: 2\n",
	} {
		out := written(t, in, asRead)
		if out != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)

			continue
		}

		if nodesOf(t, out) != nodesOf(t, in) {
			t.Errorf("%q was written as %q, which holds other nodes", in, out)
		}

		if again := written(t, out, asRead); again != out {
			t.Errorf("%q was written as %q, and that as %q", in, out, again)
		}
	}
}

// TestContractAnEntrysFootIsWrittenBeforeAZeroKey: a zero node is written
// as null, and as a key it follows the comment of the entry before it as
// any key does.
func TestContractAnEntrysFootIsWrittenBeforeAZeroKey(t *testing.T) {
	t.Parallel()

	text := func(value string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
	}

	first := text("x")
	first.FootComment = "# c"

	document := &yaml.Node{
		Kind:    yaml.MappingNode,
		Tag:     "!!map",
		Content: []*yaml.Node{first, text("y"), {}, text("z")},
	}

	var out bytes.Buffer

	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)

	if err := encoder.Encode(document); err != nil {
		t.Fatal(err)
	}

	if err := encoder.Close(); err != nil {
		t.Fatal(err)
	}

	if want := "x: y\n# c\n\nnull: z\n"; out.String() != want {
		t.Errorf("the mapping was written as %q, want %q", out.String(), want)
	}
}
