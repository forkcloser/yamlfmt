// What the encoder does with comments that two trees hold on different
// nodes and that are written at one place: the two are written the same,
// and what is read from that text is written the same again.

package yaml_test

import (
	"bytes"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractAPlaceIsWrittenTheSameWhicheverNodeHeldItsComment: the line
// comment of a key that is a block collection is written under the key's
// last line, at the column of its entries, as the foot of its last entry
// is, and no comment crosses the value indicator: the value's
// IndicatorHeadComment stands before it, its IndicatorComment and its head
// comment after it. The lines between an
// indicator and the first entry of a block collection hold the lines of
// the collection's IndicatorComment past the first, then the head comment
// of that entry, at the column the entry takes: the key's when the dashes
// of a sequence are written there. The head comment of the root, a block
// collection with no anchor nor tag, is written as its first entry's. The
// lines under the line of a value written as nothing, those of its
// PropertiesComment past the first, are written as its key's foot comment
// is. The head comment of a value written as nothing that has a comment
// on its indicator's line is written before that indicator, with its
// empty lines.
func TestContractAPlaceIsWrittenTheSameWhicheverNodeHeldItsComment(t *testing.T) {
	t.Parallel()

	const (
		indentless = "indentless"
		indented   = "indented root"
	)

	scalar := func(value string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Value: value}
	}

	null := func() *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"}
	}

	sequence := func(content ...*yaml.Node) *yaml.Node {
		return &yaml.Node{Kind: yaml.SequenceNode, Content: content}
	}

	mapping := func(content ...*yaml.Node) *yaml.Node {
		return &yaml.Node{Kind: yaml.MappingNode, Content: content}
	}

	anchored := func(node *yaml.Node) *yaml.Node {
		node.Anchor = "x"

		return node
	}

	// with gives a node its comments: head, line, indicator, properties.
	with := func(node *yaml.Node, head, line, indicator, properties string) *yaml.Node {
		node.HeadComment, node.LineComment = head, line
		node.IndicatorComment, node.PropertiesComment = indicator, properties

		return node
	}

	footed := func(node *yaml.Node, foot string) *yaml.Node {
		node.FootComment = foot

		return node
	}

	// before gives a value the comments before its value indicator.
	before := func(node *yaml.Node, text string) *yaml.Node {
		node.IndicatorHeadComment = text

		return node
	}

	encode := func(name, option string, node *yaml.Node) string {
		var out bytes.Buffer

		encoder := yaml.NewEncoder(&out)
		encoder.SetIndent(2)
		encoder.SetIndentlessBlockSequence(option == indentless)
		encoder.SetIndentRootArray(option == indented)

		if err := encoder.Encode(node); err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		if err := encoder.Close(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		return out.String()
	}

	for _, row := range []struct {
		name, option string
		nodes        []*yaml.Node
		want         string
	}{
		{
			"a key's line comment", "",
			[]*yaml.Node{
				mapping(with(sequence(scalar("a")), "", "#c", "", ""), scalar("b")),
				mapping(sequence(footed(scalar("a"), "#c")), scalar("b")),
			},
			"? - a\n  #c\n: b\n",
		},
		{
			"a key's line comment and the value's own", "",
			[]*yaml.Node{
				mapping(with(sequence(scalar("a")), "", "#c", "", ""), with(scalar("b"), "", "", "#d\n#e", "")),
				mapping(sequence(footed(scalar("a"), "#c")), with(scalar("b"), "", "", "#d\n#e", "")),
			},
			"? - a\n  #c\n: #d\n  #e\n  b\n",
		},
		{
			"a key's line comment and the value's head", "",
			[]*yaml.Node{
				mapping(with(sequence(scalar("a")), "", "#c", "", ""), with(scalar("b"), "#h", "", "", "")),
				mapping(sequence(footed(scalar("a"), "#c")), with(scalar("b"), "#h", "", "", "")),
			},
			"? - a\n  #c\n:\n  #h\n  b\n",
		},
		{
			"a key's line comment and the comments before the value indicator", "",
			[]*yaml.Node{
				mapping(with(sequence(scalar("a")), "", "#c", "", ""), before(scalar("b"), "#h")),
				mapping(sequence(footed(scalar("a"), "#c")), before(scalar("b"), "#h")),
			},
			"? - a\n  #c\n#h\n: b\n",
		},
		{
			"a key's line comment before a sequence", "",
			[]*yaml.Node{
				mapping(with(sequence(scalar("a")), "", "#c", "", ""), sequence(scalar("b"))),
				mapping(sequence(footed(scalar("a"), "#c")), sequence(scalar("b"))),
			},
			"? - a\n  #c\n: - b\n",
		},
		{
			"a key's line comment before nothing", "",
			[]*yaml.Node{
				mapping(with(sequence(scalar("a")), "", "#c", "", ""), null()),
				mapping(sequence(footed(scalar("a"), "#c")), null()),
			},
			"? - a\n  #c\n:\n",
		},
		{
			"over a sequence's first dash", "",
			[]*yaml.Node{
				mapping(scalar("a"), with(sequence(scalar("b")), "", "", "#c\n#d", "")),
				mapping(scalar("a"), with(sequence(with(scalar("b"), "#d", "", "", "")), "", "", "#c", "")),
			},
			"? a\n: #c\n  #d\n  - b\n",
		},
		{
			"over a dash at the key's column", indentless,
			[]*yaml.Node{
				mapping(scalar("a"), with(sequence(scalar("b")), "", "", "#c\n#d", "")),
				mapping(scalar("a"), with(sequence(with(scalar("b"), "#d", "", "", "")), "", "", "#c", "")),
			},
			"? a\n: #c\n#d\n- b\n",
		},
		{
			"over a dash at the key's column, none on the indicator's line", indentless,
			[]*yaml.Node{mapping(scalar("a"), with(sequence(scalar("b")), "", "", "\n#c", ""))},
			"? a\n:\n#c\n- b\n",
		},
		{
			"over a dash at the key's column, after an empty line", indentless,
			[]*yaml.Node{mapping(scalar("a"), with(sequence(scalar("b")), "", "", "#c\n\n#d", ""))},
			"? a\n: #c\n\n#d\n- b\n",
		},
		{
			"over an anchor's line, the dash at the key's column", indentless,
			[]*yaml.Node{mapping(scalar("a"), with(anchored(sequence(scalar("b"))), "", "", "#c\n#d", ""))},
			"? a\n: #c\n  #d\n  &x\n- b\n",
		},
		{
			"under a dash at the key's column", indentless,
			[]*yaml.Node{mapping(scalar("k"), sequence(with(sequence(scalar("b")), "", "", "#c\n#d", "")))},
			"k:\n- #c\n  #d\n  - b\n",
		},
		{
			"over an indented root sequence", indented,
			[]*yaml.Node{
				with(sequence(scalar("b")), "#h", "", "", ""),
				sequence(with(scalar("b"), "#h", "", "", "")),
			},
			"  #h\n  - b\n",
		},
		{
			"over a root mapping", "",
			[]*yaml.Node{
				with(mapping(scalar("a"), scalar("b")), "#h", "", "", ""),
				mapping(with(scalar("a"), "#h", "", "", ""), scalar("b")),
			},
			"#h\na: b\n",
		},
		{
			"under the line of a last value written as nothing", "",
			[]*yaml.Node{
				mapping(scalar("q"), with(anchored(null()), "", "", "", "#p\n#q")),
				mapping(footed(scalar("q"), "#q"), with(anchored(null()), "", "", "", "#p")),
			},
			"q: &x #p\n\n#q\n",
		},
		{
			"under the line of a value written as nothing", "",
			[]*yaml.Node{
				mapping(scalar("q"), with(anchored(null()), "", "", "", "#p\n#q"), scalar("r"), scalar("s")),
				mapping(footed(scalar("q"), "#q"), with(anchored(null()), "", "", "", "#p"), scalar("r"), scalar("s")),
			},
			"q: &x #p\n#q\n\nr: s\n",
		},
		{
			"before the indicator of a value written as nothing, a line comment", "",
			[]*yaml.Node{mapping(scalar("k"), before(with(null(), "", "#L", "", ""), "#c\n\n#d"), scalar("y"), scalar("z"))},
			"? k\n#c\n\n#d\n: #L\ny: z\n",
		},
		{
			"before the indicator of a value written as nothing, an indicator comment", "",
			[]*yaml.Node{mapping(scalar("k"), before(with(null(), "", "", "#I", ""), "#c\n\n#d"), scalar("y"), scalar("z"))},
			"? k\n#c\n\n#d\n: #I\ny: z\n",
		},
	} {
		for _, node := range row.nodes {
			out := encode(row.name, row.option, node)
			if out != row.want {
				t.Errorf("%s: written as %q, want %q", row.name, out, row.want)

				continue
			}

			var again yaml.Node

			if err := yaml.Unmarshal([]byte(out), &again); err != nil {
				t.Fatalf("%s: %q: %v", row.name, out, err)
			}

			if back := encode(row.name, row.option, &again); back != row.want {
				t.Errorf("%s: %q was written again as %q", row.name, row.want, back)
			}
		}
	}
}
