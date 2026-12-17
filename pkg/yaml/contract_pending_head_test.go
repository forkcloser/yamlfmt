// What the encoder writes for a comment that has no line of its own yet
// when the next node brings a comment over it.

package yaml_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// keptInOrder reports, as test errors, a comment that out does not hold
// once, or holds ahead of one given before it.
func keptInOrder(t *testing.T, in, out string, comments ...string) {
	t.Helper()

	last := -1

	for _, comment := range comments {
		at := strings.Index(out, comment+"\n")

		switch {
		case at < 0:
			t.Errorf("%q was written as %q, which has lost %q", in, out, comment)
		case strings.Count(out, comment+"\n") != 1:
			t.Errorf("%q was written as %q, which holds %q more than once", in, out, comment)
		case at < last:
			t.Errorf("%q was written as %q, with %q ahead of the comment before it", in, out, comment)
		}

		last = max(last, at)
	}
}

// TestContractACommentWithNoLineYetIsKeptBeforeTheNextNodesComment: the
// comment over a value written on its key's line, and the comment over a
// flow collection that is a value, have no line of their own when the
// node is written. Each is kept when the next node has a comment over it,
// ahead of that one as the text had them, in a text that holds what the
// input held and is written the same again.
func TestContractACommentWithNoLineYetIsKeptBeforeTheNextNodesComment(t *testing.T) {
	t.Parallel()

	for in, comments := range map[string][]string{
		"{a:\n# m\nv,\n# n\nb: 1}\n":                             {"# m", "# n"},
		"{a:\n#\nv,\n# n\nb: 1}\n":                               {"#", "# n"},
		"{a:\n# m\n[v],\n# n\nb: 1}\n":                           {"# m", "# n"},
		"{a:\n# m\n&x v,\n# n\nb: 1}\n":                          {"# m", "# n"},
		"{a:\n# m\n\"v\",\n# n\nb: 1}\n":                         {"# m", "# n"},
		"{a:\n# m\n# o\nv,\n# n\nb: 1}\n":                        {"# m", "# o", "# n"},
		"{? a\n:\n# m\nv,\n# n\nb: 1}\n":                         {"# m", "# n"},
		"{a:\n# m\nv,\n# n\nb:\n# p\nw,\n# q\nc: 1}\n":           {"# m", "# n", "# p", "# q"},
		"k: {a:\n  # m\n  v,\n  # n\n  b: 1}\n":                  {"# m", "# n"},
		"- {a:\n  # m\n  v,\n  # n\n  b: 1}\n":                   {"# m", "# n"},
		"m:\n  # h\n  [\n    # i\n    v\n  ]\n":                  {"# h", "# i"},
		"m:\n  # h\n  {\n    # i\n    a: 1}\n":                   {"# h", "# i"},
		"m:\n  # h\n  [\n    # i\n    v\n  ]\nz: 1\n":            {"# h", "# i"},
		"- m:\n    # h\n    [\n      # i\n      v\n    ]\n- z\n": {"# h", "# i"},
		"a:\n  # m\n  v\n# n\nb: 1\n":                            {"# m", "# n"},
		"a: !t\n  # m\n  v\n# n\nb: 1\n":                         {"# m", "# n"},
		"? a\n:\n  # m\n  v\n# n\nb: 1\n":                        {"# m", "# n"},
	} {
		for _, marked := range []int{asRead, outermost, every} {
			got := written(t, in, marked)

			keptInOrder(t, in, got, comments...)
			sameAndStable(t, in, got, marked)
		}
	}
}

// TestContractACommentOverANullMadeByHandIsKeptBeforeTheNextKeysComment: a
// null written as nothing has no text to stand under the comment a tree
// made by hand gives it. The comment is kept when the next key has one,
// ahead of it, in block style and in flow style.
func TestContractACommentOverANullMadeByHandIsKeptBeforeTheNextKeysComment(t *testing.T) {
	t.Parallel()

	scalar := func(value, head string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value, HeadComment: head}
	}

	for _, style := range []yaml.Style{0, yaml.FlowStyle} {
		for _, value := range []*yaml.Node{
			{Kind: yaml.ScalarNode, Tag: "!!null", HeadComment: "# m"},
			{Kind: yaml.SequenceNode, Style: yaml.FlowStyle, HeadComment: "# m"},
			{Kind: yaml.MappingNode, Style: yaml.FlowStyle, HeadComment: "# m"},
		} {
			tree := &yaml.Node{
				Kind:  yaml.MappingNode,
				Style: style,
				Content: []*yaml.Node{
					scalar("a", ""), value,
					scalar("b", "# n"), scalar("c", ""),
				},
			}

			var out bytes.Buffer

			encoder := yaml.NewEncoder(&out)
			encoder.SetIndent(2)

			if err := encoder.Encode(tree); err != nil {
				t.Fatal(err)
			}

			if err := encoder.Close(); err != nil {
				t.Fatal(err)
			}

			keptInOrder(t, "a tree made by hand", out.String(), "# m", "# n")

			var held map[string]any

			if err := yaml.Unmarshal(out.Bytes(), &held); err != nil {
				t.Errorf("a tree made by hand was written as %q, which does not parse: %v", out.String(), err)

				continue
			}

			if len(held) != 2 || held["b"] != "c" {
				t.Errorf("a tree made by hand was written as %q, which holds %v", out.String(), held)
			}
		}
	}
}
