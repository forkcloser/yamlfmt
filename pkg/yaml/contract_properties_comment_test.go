// What the decoder and the encoder do with the comments between a node's
// properties, its anchor and its tag, and its content, which starts on a
// later line.

package yaml_test

import (
	"bytes"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractACommentAfterANodesPropertiesIsItsPropertiesComment: the
// comment at the end of the line of a node's tag or anchor is the first
// line of the PropertiesComment of the node whose content starts on a
// later line: no head comment, which stands before the properties, no line
// comment, and no part of the comment of the indicator before them. The
// comments on lines of their own between the two are its lines after the
// first, which is empty when the properties' line has no comment, whatever
// the node: a scalar, a flow collection or a block collection, whose first
// entry they do not head.
//
// The comment of the properties' line keeps the empty line under it when
// comments follow that one, as a head does: one break after it.
//
// A node that reads as nothing has no later line: the comment is its line
// comment. With the anchor and the tag on two lines, the comments keep
// their order: the second line's takes a line of its own after those
// before it, and is the first line when there is none.
func TestContractACommentAfterANodesPropertiesIsItsPropertiesComment(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		// A scalar.
		"- !t #c\n  a\n- b\n":         `"a" P="#c"`,
		"- a\n- &x #c\n  b\n":         `"b" P="#c"`,
		"a: &x #c\n  b\nc: d\n":       `"b" P="#c"`,
		"a: !t &x #c\n  b\n":          `"b" P="#c"`,
		"!t #c\na\n":                  `"a" P="#c"`,
		"--- !t #c\na\n":              `"a" P="#c"`,
		"- !t #c\n  |\n  a\n":         `"a\n" P="#c"`,
		"- !t #c\n  \"a\"\n":          `"a" P="#c"`,
		"- !!str #c\n  a\n":           `"a" P="#c"`,
		"k:\n  - &x #c\n    a\n":      `"a" P="#c"`,
		"a: &x #c\n  b #l\n":          `"b" L="#l" P="#c"`,
		"a: &x #c\n  b\n  #f\n\nc: d": `"a" F="#f"; "b" P="#c"`,
		"#h\n- &x #c\n  a\n":          `"a" H="#h" P="#c"`,
		"a:\n  #h\n  &x #c\n  b\n":    `"b" H="#h" P="#c"`,
		"a: &x #c\r\n  b\r\n":         `"b" P="#c"`,
		"a: &x\t#c\n  b\n":            `"b" P="#c"`,
		// An empty line under the properties' line.
		"- !t #c\n\n  #d\n  a\n":                   `"a" P="#c\n\n#d"`,
		"- !t #c\n\n\n  #d\n\n  a\n":               `"a" P="#c\n\n#d"`,
		"- !t #c\n\n  a\n":                         `"a" P="#c"`,
		"- !t\n\n  #d\n  a\n":                      `"a" P="\n#d"`,
		"- !t #c\n\n  #d\n  [a]\n":                 `seq P="#c\n\n#d"`,
		"[!t #c\n\n  #d\n  a]\n":                   `"a" P="#c\n\n#d"`,
		"a: &x #1\n\n  #m\n  !t #2\n\n  #n\n  b\n": `"b" P="#1\n\n#m\n#2\n\n#n"`,
		"- !t #c\n\n  #d\n- b\n":                   `"" L="#c"; "b" H="#d"`,
		"!t #c\n\n#d\na: b\n":                      `map P="#c\n\n#d"`,
		"- &x #c\n\n  #d\n\n  #e\n  - a\n":         `seq P="#c\n\n#d\n\n#e"`,
		"- &x #c\n\n  - a\n":                       `seq P="#c"`,
		// A key, and the value of an explicit key.
		"? !t #c\n  a\n: b\n":            `"a" P="#c"`,
		"? a\n: !t #c\n  b\n":            `"b" P="#c"`,
		"? &x #c\n  a\n: !t #d\n  b\n":   `"a" P="#c"; "b" P="#d"`,
		"? !t #c\n  a #l\n: b\n":         `"a" L="#l" P="#c"`,
		"{? &x #c\n  a : b}\n":           `"a" P="#c"`,
		"- ? !t #c\n    a\n  : b\n":      `"a" P="#c"`,
		"? !t #p\n  a #k\n: #v\n  1\n":   `"a" L="#k" P="#p"; "1" I="#v"`,
		"? !t #k\n  x: 1\n: #c\n  v\n":   `map P="#k"; "v" I="#c"`,
		"? !t #k\n  - x\n: v\n":          `seq P="#k"`,
		"? !t #k\n  x: 1\n: #v\n  - c\n": `map P="#k"; seq I="#v"`,
		// A flow collection, and an entry of one.
		"- !t #c\n  [a]\n":           `seq P="#c"`,
		"a: &x #c\n  {b: c}\n":       `map P="#c"`,
		"a: !t #c\n  [b] #d\n":       `seq L="#d" P="#c"`,
		"- !t #c\n  []\n":            `seq P="#c"`,
		"[a, !t #c\n  b, c]\n":       `"b" P="#c"`,
		"[\n  &x #c\n  b,\n  c\n]\n": `"b" P="#c"`,
		"{a: !t #c\n  b}\n":          `"b" P="#c"`,
		"[!t #c\n  [a], c]\n":        `seq P="#c"`,
		// With the comments on the lines between the two.
		"- !t #c\n  #d\n  a\n":              `"a" P="#c\n#d"`,
		"- !t #c\n     #d\n  a\n":           `"a" P="#c\n#d"`,
		"a: &x #c\n  #d\n  #e\n  [b]\n":     `seq P="#c\n#d\n#e"`,
		"a: &x #c\n  #d\n\n  #e\n  b\n":     `"b" P="#c\n#d\n\n#e"`,
		"a: &x #c\n\n  #d\n  b\n":           `"b" P="#c\n\n#d"`,
		"a: &x #c\n\n  b\n":                 `"b" P="#c"`,
		"#h\n- !t #c\n  #d\n  a\n":          `"a" H="#h" P="#c\n#d"`,
		"? &x #c\n  #d\n  a\n: b\n":         `"a" P="#c\n#d"`,
		"[a, !t #c\n  #d\n  b]\n":           `"b" P="#c\n#d"`,
		"k: &x !!str #k\n  #h\n  #i\n  v\n": `"v" P="#k\n#h\n#i"`,
		// No comment on the properties' line.
		"- !t\n  #c\n  a\n- b\n":            `"a" P="\n#c"`,
		"a: &x\n  #c\n  b\nc: d\n":          `"b" P="\n#c"`,
		"a: &x\n#c\n  b\n":                  `"b" P="\n#c"`,
		"a: &x\n\n  #c\n\n  b\n":            `"b" P="\n#c"`,
		"!t\n#c\na\n":                       `"a" P="\n#c"`,
		"!t\n# m\n\n# n\nv\n":               `"v" P="\n# m\n\n# n"`,
		"- !t\n  #c\n  [a]\n":               `seq P="\n#c"`,
		"[\n  &x\n  #c\n  b,\n  c\n]\n":     `"b" P="\n#c"`,
		"? !t\n  #c\n  a\n: b\n":            `"a" P="\n#c"`,
		"a:\n  #h\n  &x\n  #c\n  b\n":       `"b" H="#h" P="\n#c"`,
		"- !t\n  #c\n  |\n    x\n- b\n":     `"x\n" P="\n#c"`,
		"k: &a\n# m\n\n  # n\n  [v]\n":      `seq P="\n# m\n\n# n"`,
		"- &x\n  #c\n  #d\n\n  #e\n  b\n":   `"b" P="\n#c\n#d\n\n#e"`,
		"a: &x\n  b\n":                      ``,
		"a:\n  #c\n  &x b\n":                `"b" H="#c"`,
		"a:\n  #c\n  &x\n  b\n":             `"b" H="#c"`,
		"a:\n  &x b #l\n":                   `"b" L="#l"`,
		"a: &x b #l\n":                      `"b" L="#l"`,
		"- &x a\n  #f\n\n- b\n":             `"a" F="#f"`,
		"a: &x\n  b\n  #f\n\nc: d\n":        `"a" F="#f"`,
		"- !t\n  a #l\n":                    `"a" L="#l"`,
		"- &x a: 1 #l\n":                    `"1" L="#l"`,
		"- !t {a: b} #l\n":                  `map L="#l"`,
		"- !t\n  {a: b} #l\n":               `map L="#l"`,
		"- &x [ #l\n  a]\n":                 `seq O="#l"`,
		"- &x [\n  #c\n  a]\n":              `seq O="\n#c"`,
		"- !t &x\n  [ #l\n    a] #t\n- b\n": `seq L="#t" O="#l"`,
		// With the comment of the indicator before the properties.
		"- #g\n  !t #k\n  a\n":                       `"a" I="#g" P="#k"`,
		"- #g\n  !t #k\n  #h\n  a\n":                 `"a" I="#g" P="#k\n#h"`,
		"- #g\n  #h\n  !t #k\n  a\n":                 `"a" I="#g\n#h" P="#k"`,
		"-\n  #h\n  !t\n  #k\n  a\n":                 `"a" I="\n#h" P="\n#k"`,
		"? #k\n  #h\n  !!str #p\n  #i\n  a\n: c\n":   `"a" I="#k\n#h" P="#p\n#i"`,
		"? a\n: #g\n  &x #k\n  b\n":                  `"b" I="#g" P="#k"`,
		"- #g\n  !t #k\n  - a\n":                     `seq I="#g" P="#k"`,
		"- #g\n  !t #k\n  #h\n  a: b\n":              `map I="#g" P="#k\n#h"`,
		"#o\n- #g\n  #h\n  !t #k\n  #i\n  a #l\n- b": `"a" H="#o" L="#l" I="#g\n#h" P="#k\n#i"`,
		"-\n  #h\n  !t #k\n  #i\n  - a\n":            `seq I="\n#h" P="#k\n#i"`,
		"- #g\n  #h\n  &x\n  #i\n  a: b\n":           `map I="#g\n#h" P="\n#i"`,
		"? a\n: #g\n  #h\n  !t #k\n  #i\n  - b\n":    `seq I="#g\n#h" P="#k\n#i"`,
		"? #g\n  !t #k\n  #i\n  [a]\n: b\n":          `seq I="#g" P="#k\n#i"`,
		// A block collection.
		"a: !t #c\n  b: c\nd: e\n":         `map P="#c"`,
		"a:\n  !t #c\n  b: c\n":            `map P="#c"`,
		"- !t #c\n  - a\n- b\n":            `seq P="#c"`,
		"- &x #c\n  a: b\n":                `map P="#c"`,
		"&x #c\n- a\n- b\n":                `seq P="#c"`,
		"!t #c\na: b\n":                    `map P="#c"`,
		"--- &x #c\na: b\n":                `map P="#c"`,
		"k: !!seq #c\n- a\n":               `seq P="#c"`,
		"a: !t #c\n  #d\n  b: c\n":         `map P="#c\n#d"`,
		"a: !t #c\n\n  #d\n  b: c\n":       `map P="#c\n\n#d"`,
		"- &x #c\n  #d\n  #e\n  - b\n":     `seq P="#c\n#d\n#e"`,
		"a: !t\n  #c\n  b: c\nd: e\n":      `map P="\n#c"`,
		"- !t\n  #c\n  - a\n":              `seq P="\n#c"`,
		"!t\n#c\n- a\n":                    `seq P="\n#c"`,
		"k: !t #c\n#d\n- a\n":              `seq P="#c\n#d"`,
		"? !t #c\n  #d\n  - a\n: b\n":      `seq P="#c\n#d"`,
		"- !t\n  #c\n\n  - a\n":            `seq P="\n#c"`,
		"- !t\n  #c\n  - #i\n    a\n":      `seq P="\n#c"; "a" I="#i"`,
		"a: !t #c\n  b: c #l\n":            `map P="#c"; "c" L="#l"`,
		"#h\n!t #c\na: 1\n":                `map H="#h" P="#c"`,
		"k:\n  #h\n  !t #c\n  - a\nj: 2\n": `seq H="#h" P="#c"`,
		"k: #k\n  !t #c\n  - a\nj: 2\n":    `"k" L="#k"; seq P="#c"`,
		// A node that reads as nothing has no later line.
		"- !t #c\n":           `"" L="#c"`,
		"- &x #c\n- b\n":      `null L="#c"`,
		"a: !t #c\n":          `"" L="#c"`,
		"a: &x #c\nb: c\n":    `null L="#c"`,
		"[!t #c\n, b]\n":      `"" L="#c"`,
		"- !t #c\n  &x\n":     `"" L="#c"`,
		"? &x #c\n: b\n":      `null L="#c"`,
		"- &x #1\n  !t #2\n":  `"" L="#1 #2"`,
		"- !t\n  #c\n- b\n":   `"b" H="#c"`,
		"a: &x\n  #c\nb: c\n": `"b" H="#c"`,
		// The anchor and the tag on two lines.
		"- &x #1\n  !t #2\n  a\n":                  `"a" P="#1\n#2"`,
		"- &x #1\n  !t\n  a\n":                     `"a" P="#1"`,
		"- &x\n  !t #2\n  a\n":                     `"a" P="#2"`,
		"- &x #1\n  !t a\n":                        `"a" P="#1"`,
		"- &x #1\n  !t a #l\n":                     `"a" L="#l" P="#1"`,
		"- &x\n  #1\n  !t a #l\n":                  `"a" L="#l" P="\n#1"`,
		"- &x\n  #1\n  !t\n  #2\n  a\n":            `"a" P="\n#1\n#2"`,
		"- &x\n  # g\n  !t # k\n  # h\n  v\n":      `"v" P="\n# g\n# k\n# h"`,
		"k: !t #1\n  # g\n  &x #2\n  # h\n  v\n":   `"v" P="#1\n# g\n#2\n# h"`,
		"- - !t\n\n    # g\n    &x # k\n\n    v\n": `"v" P="\n# g\n# k"`,
		"a: !t #c\n  &x\n  [b]\n":                  `seq P="#c"`,
		"a: !t #1\n  &x #2\n  [b]\n":               `seq P="#1\n#2"`,
		"- &x #1\n  !t #2\n  - a\n":                `seq P="#1\n#2"`,
		"!t #x\n&0 #y\n# i\na: 1\n":                `map P="#x\n#y\n# i"`,
		"!t\n&0 #y\na: 1\n":                        `map P="#y"`,
	} {
		if got := placesOf(t, in); got != want {
			t.Errorf("%q: the comments are %s, want %s", in, got, want)
		}
	}
}

// TestContractAPropertiesCommentIsReadWithItsColumn: the column of the
// comment at the end of the properties' line is read with it, for a
// scalar and for a collection, and is none when that line has no comment.
func TestContractAPropertiesCommentIsReadWithItsColumn(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]int{
		"k: &x     # c\n  v\n":     10,
		"k: &x     # c\n  - v\n":   10,
		"k: &x     # c\n  [v]\n":   10,
		"k: &x     # c\n  a: v\n":  10,
		"- !t # c\n  # d\n  v\n":   5,
		"k: &x\n       # c\n  v\n": 0,
		"- &x\n  !t   # c\n  v\n":  7,
	} {
		var document yaml.Node

		if err := yaml.Unmarshal([]byte(in), &document); err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		node := document.Content[0]
		node = node.Content[len(node.Content)-1]

		if node.PropertiesComment == "" || node.PropertiesCommentColumn != want {
			t.Errorf("%q: the comment %q is read at column %d, want %d",
				in, node.PropertiesComment, node.PropertiesCommentColumn, want)
		}
	}
}

// TestContractANodeWithAPropertiesCommentIsWrittenUnderItsProperties: a
// node that has a PropertiesComment is written as its anchor and its tag,
// the first line of the comment at the end of their line, nothing there
// when it is empty, its lines after the first under it at the node's
// indent, then its content on the next line at that indent. A key that
// has one is written after a question mark. A block collection starts
// its own lines: the lines after the first are written before its first
// entry, and before that entry's head comment, which is read back as one
// more of them. A node written
// as nothing has no later line: the comment ends its line. A key that
// reads as nothing and has more than one line is not written as nothing:
// its content, a null as the word and any other value in quotes, follows
// the lines. A node written
// with no anchor and no tag has the lines of the comment on lines of
// their own before it, after its head comment. An empty line is written
// where one is read back, under the comment of the properties' line, and
// between two comments on lines of their own. What is read from the text
// is written the same.
func TestContractANodeWithAPropertiesCommentIsWrittenUnderItsProperties(t *testing.T) {
	t.Parallel()

	scalar := func(value string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Value: value}
	}

	sequence := func(content ...*yaml.Node) *yaml.Node {
		return &yaml.Node{Kind: yaml.SequenceNode, Content: content}
	}

	mapping := func(content ...*yaml.Node) *yaml.Node {
		return &yaml.Node{Kind: yaml.MappingNode, Content: content}
	}

	flow := func(node *yaml.Node) *yaml.Node {
		node.Style |= yaml.FlowStyle

		return node
	}

	anchored := func(node *yaml.Node, comment string) *yaml.Node {
		node.Anchor, node.PropertiesComment = "x", comment

		return node
	}

	tagged := func(node *yaml.Node, comment string) *yaml.Node {
		node.Tag, node.PropertiesComment = "!t", comment

		return node
	}

	// with gives a node its other comments: head, line, indicator.
	with := func(node *yaml.Node, head, line, indicator string) *yaml.Node {
		node.HeadComment, node.LineComment, node.IndicatorComment = head, line, indicator

		return node
	}

	literal := scalar("a\n")
	literal.Style = yaml.LiteralStyle

	quoted := scalar("")
	quoted.Style = yaml.SingleQuotedStyle

	bare := scalar("a")
	bare.PropertiesComment = "#c\n#d"

	alias := &yaml.Node{Kind: yaml.AliasNode, Value: "x", PropertiesComment: "#c"}

	for _, row := range []struct {
		name string
		node *yaml.Node
		want string
	}{
		{"scalar entry", sequence(anchored(scalar("a"), "#c"), scalar("b")), "- &x #c\n  a\n- b\n"},
		{"tagged entry", sequence(tagged(scalar("a"), "#c")), "- !t #c\n  a\n"},
		{"later entry", sequence(scalar("a"), anchored(scalar("b"), "#c")), "- a\n- &x #c\n  b\n"},
		{"nested entry", sequence(sequence(anchored(scalar("a"), "#c"))), "- - &x #c\n    a\n"},
		{"root", anchored(scalar("a"), "#c"), "&x #c\na\n"},
		{"root, none on the line", anchored(scalar("a"), "\n#c"), "&x\n#c\na\n"},
		{"root, two lines", anchored(scalar("a"), "#c\n#d"), "&x #c\n#d\na\n"},
		{"value", mapping(scalar("k"), anchored(scalar("v"), "#c")), "k: &x #c\n  v\n"},
		{
			"value of a nested key",
			mapping(scalar("k"), mapping(scalar("j"), anchored(scalar("v"), "#c"))),
			"k:\n  j: &x #c\n    v\n",
		},
		{
			"value with a line comment",
			mapping(scalar("k"), with(anchored(scalar("v"), "#c"), "", "#l", "")),
			"k: &x #c\n  v #l\n",
		},
		{
			"value with a head",
			mapping(scalar("k"), with(anchored(scalar("v"), "#c"), "#h", "", "")),
			"k:\n  #h\n  &x #c\n  v\n",
		},
		{
			"value of a key with a line comment",
			mapping(with(scalar("k"), "", "#k", ""), anchored(scalar("v"), "#c")),
			"k: #k\n  &x #c\n  v\n",
		},
		{"key", mapping(anchored(scalar("k"), "#c"), scalar("v")), "? &x #c\n  k\n: v\n"},
		{
			"key and value",
			mapping(anchored(scalar("k"), "#c"), tagged(scalar("v"), "#d")),
			"? &x #c\n  k\n: !t #d\n  v\n",
		},
		{
			"key with a line comment",
			mapping(with(anchored(scalar("k"), "#c"), "", "#l", ""), scalar("v")),
			"? &x #c\n  k #l\n: v\n",
		},
		{"literal", sequence(anchored(literal, "#c")), "- &x #c\n  |\n  a\n"},
		{"empty string", sequence(anchored(quoted, "#c")), "- &x #c\n  ''\n"},
		{"two lines", sequence(anchored(scalar("a"), "#c\n#d")), "- &x #c\n  #d\n  a\n"},
		{"none on the line", sequence(anchored(scalar("a"), "\n#c")), "- &x\n  #c\n  a\n"},
		{
			"none on the line, two blocks",
			mapping(scalar("k"), anchored(scalar("v"), "\n#c\n\n#d")),
			"k: &x\n  #c\n\n  #d\n  v\n",
		},
		{
			"flow sequence entry",
			sequence(anchored(flow(sequence(scalar("a"))), "#c")),
			"- &x #c\n  [a]\n",
		},
		{
			"flow mapping value",
			mapping(scalar("k"), tagged(flow(mapping(scalar("a"), scalar("b"))), "\n#c")),
			"k: !t\n  #c\n  {a: b}\n",
		},
		{"empty sequence value", mapping(scalar("k"), anchored(sequence(), "#c")), "k: &x #c\n  []\n"},
		{
			"entry of a flow sequence",
			flow(sequence(scalar("a"), anchored(scalar("b"), "#c"), scalar("c"))),
			"[a, &x #c\n  b, c]\n",
		},
		{
			"entry of a flow sequence, two lines",
			flow(sequence(anchored(scalar("a"), "#c\n#d"), scalar("b"))),
			"[&x #c\n  #d\n  a, b]\n",
		},
		{
			"value in a flow mapping",
			flow(mapping(scalar("k"), anchored(scalar("v"), "#c"))),
			"{k: &x #c\n  v}\n",
		},
		{
			"key in a flow mapping",
			flow(mapping(anchored(scalar("k"), "#c"), scalar("v"))),
			"{? &x #c\n  k : v}\n",
		},
		{
			"flow sequence in a flow sequence",
			flow(sequence(anchored(sequence(scalar("a")), "#c"), scalar("b"))),
			"[&x #c\n  [a], b]\n",
		},
		{
			"with an indicator comment",
			sequence(with(anchored(scalar("a"), "#k"), "", "", "#g")),
			"- #g\n  &x #k\n  a\n",
		},
		{
			"with an indicator comment, lines under each",
			sequence(with(tagged(scalar("a"), "#k\n#i"), "#o", "#l", "#g\n#h")),
			"#o\n- #g\n  #h\n  !t #k\n  #i\n  a #l\n",
		},
		{
			"entry of a flow sequence, none on the line",
			flow(sequence(scalar("a"), anchored(scalar("b"), "\n#c"))),
			"[a, &x\n  #c\n  b]\n",
		},
		{
			"value in a flow mapping, none on the line",
			flow(mapping(scalar("k"), anchored(scalar("v"), "\n#c"))),
			"{k: &x\n  #c\n  v}\n",
		},
		{"key, none on the line", mapping(anchored(scalar("k"), "\n#c"), scalar("v")), "? &x\n  #c\n  k\n: v\n"},
		{
			"empty sequence value, none on the line",
			mapping(scalar("k"), anchored(sequence(), "\n#c")),
			"k: &x\n  #c\n  []\n",
		},
		{
			"after an entry that ended deeper",
			sequence(mapping(scalar("k"), sequence(scalar("a"))), tagged(scalar("v"), "#c\n#d")),
			"- k:\n    - a\n- !t #c\n  #d\n  v\n",
		},
		// A block collection.
		{
			"mapping entry after an entry that ended deeper, lines under",
			sequence(mapping(scalar("k"), sequence(scalar("a"))), tagged(mapping(scalar("k"), scalar("v")), "#c\n#d")),
			"- k:\n    - a\n- !t #c\n  #d\n  k: v\n",
		},
		{
			"sequence value",
			mapping(scalar("k"), anchored(sequence(scalar("a")), "#c")),
			"k: &x #c\n  - a\n",
		},
		{
			"mapping entry",
			sequence(tagged(mapping(scalar("a"), scalar("b")), "#c")),
			"- !t #c\n  a: b\n",
		},
		{"root sequence", anchored(sequence(scalar("a")), "#c"), "&x #c\n- a\n"},
		{
			"sequence value, lines under",
			mapping(scalar("k"), anchored(sequence(scalar("a")), "#c\n#d")),
			"k: &x #c\n  #d\n  - a\n",
		},
		{
			"sequence value, none on the line",
			mapping(scalar("k"), anchored(sequence(scalar("a")), "\n#d")),
			"k: &x\n  #d\n  - a\n",
		},
		{
			"sequence value, lines under and the entry's head",
			mapping(scalar("k"), anchored(sequence(with(scalar("a"), "#h", "", "")), "#c\n#d")),
			"k: &x #c\n  #d\n  #h\n  - a\n",
		},
		{
			"sequence value with a head",
			mapping(scalar("k"), with(anchored(sequence(scalar("a")), "#c"), "#h", "", "")),
			"k:\n  #h\n  &x #c\n  - a\n",
		},
		{
			"sequence key",
			mapping(anchored(sequence(scalar("a")), "#c"), scalar("v")),
			"? &x #c\n  - a\n: v\n",
		},
		{
			"mapping key with a line comment",
			mapping(with(tagged(mapping(scalar("a"), scalar("1")), "#c"), "", "#l", ""), scalar("v")),
			"? !t #c\n  a: 1\n  #l\n: v\n",
		},
		// An empty line under the comment of the properties' line.
		{"lines set apart", sequence(tagged(scalar("a"), "#c\n\n#d")), "- !t #c\n\n  #d\n  a\n"},
		{
			"lines set apart in a flow sequence",
			flow(sequence(tagged(scalar("a"), "#c\n\n#d"), scalar("b"))),
			"[!t #c\n\n  #d\n  a, b]\n",
		},
		{
			"lines of their own set apart",
			mapping(scalar("k"), tagged(scalar("v"), "\n#c\n\n#d")),
			"k: !t\n  #c\n\n  #d\n  v\n",
		},
		{"breaks read back nowhere", sequence(tagged(scalar("a"), "\n\n#c\n\n")), "- !t\n  #c\n  a\n"},
		{"a break alone after the line's", sequence(tagged(scalar("a"), "#c\n")), "- !t #c\n  a\n"},
		{
			"sequence value, lines set apart",
			mapping(scalar("k"), anchored(sequence(scalar("a")), "#c\n\n#d")),
			"k: &x #c\n\n  #d\n  - a\n",
		},
		{
			"sequence entry, a break alone after the line's and the entry's head",
			sequence(tagged(sequence(with(scalar("a"), "#h", "", "")), "#c\n")),
			"- !t #c\n  #h\n  - a\n",
		},
		{
			"mapping after a deeper entry, lines set apart",
			sequence(
				mapping(scalar("k"), sequence(scalar("a"))),
				tagged(mapping(scalar("j"), scalar("v")), "#c\n\n#d"),
			),
			"- k:\n    - a\n- !t #c\n\n  #d\n  j: v\n",
		},
		{"root sequence, a break and no head", tagged(sequence(scalar("a")), "#c\n"), "!t #c\n- a\n"},
		// Written as nothing, and with no property.
		{"null key", mapping(tagged(scalar(""), "#c"), scalar("v")), "!t '': #c\n  v\n"},
		{
			"null key, two lines, before an empty sequence",
			mapping(tagged(scalar(""), "#c\n#d"), sequence()),
			"? !t #c\n  #d\n  ''\n: []\n",
		},
		{
			"null key, two lines, before a scalar",
			mapping(tagged(scalar(""), "#c\n\n#d"), scalar("v")),
			"? !t #c\n\n  #d\n  ''\n: v\n",
		},
		{
			"anchored null key, two lines, before a block sequence",
			mapping(anchored(scalar(""), "#c\n#d"), sequence(scalar("a"))),
			"? &x #c\n  #d\n  null\n: - a\n",
		},
		{
			"null entry, lines and a line comment",
			sequence(with(tagged(scalar(""), "#c\n\n#d"), "", "#l", ""), scalar("b")),
			"- !t #c #l\n#d\n\n- b\n",
		},
		{"null entry", sequence(anchored(scalar(""), "#c"), scalar("b")), "- &x #c\n- b\n"},
		{"null entry, none on the line", sequence(tagged(scalar(""), "\n#c"), scalar("b")), "- !t #c\n- b\n"},
		{"null value", mapping(scalar("k"), tagged(scalar(""), "#c")), "k: !t #c\n"},
		{
			"null value with a line comment",
			mapping(scalar("k"), with(tagged(scalar(""), "#c"), "", "#l", "")),
			"k: !t #c #l\n",
		},
		{"no property", sequence(bare, scalar("b")), "#c\n#d\n- a\n- b\n"},
		{"alias", sequence(anchored(scalar("b"), ""), alias), "- &x b\n#c\n- *x\n"},
	} {
		encodedTwice(t, row.name, row.node, row.want)
	}
}

// tagged is the first node under node, itself included, that has the tag
// "!t".
func tagged(node *yaml.Node) *yaml.Node {
	if node.Tag == "!t" {
		return node
	}

	for _, child := range node.Content {
		if found := tagged(child); found != nil {
			return found
		}
	}

	return nil
}

// TestContractAPropertiesCommentIsReadBackAsWritten: a node written with a
// PropertiesComment reads back with that comment, whatever its kind and
// its style: a block collection as a flow one, so that the lines keep
// their place when the style of a collection changes.
func TestContractAPropertiesCommentIsReadBackAsWritten(t *testing.T) {
	t.Parallel()

	scalar := func(value string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Value: value}
	}

	kinds := map[string]func() *yaml.Node{
		"scalar": func() *yaml.Node { return scalar("a") },
		"block sequence": func() *yaml.Node {
			return &yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{scalar("a"), scalar("b")}}
		},
		"flow sequence": func() *yaml.Node {
			return &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle, Content: []*yaml.Node{scalar("a")}}
		},
		"block mapping": func() *yaml.Node {
			return &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{scalar("a"), scalar("b")}}
		},
		"flow mapping": func() *yaml.Node {
			return &yaml.Node{
				Kind:    yaml.MappingNode,
				Style:   yaml.FlowStyle,
				Content: []*yaml.Node{scalar("a"), scalar("b")},
			}
		},
		"empty sequence": func() *yaml.Node { return &yaml.Node{Kind: yaml.SequenceNode} },
	}

	places := map[string]func(*yaml.Node) *yaml.Node{
		"root": func(node *yaml.Node) *yaml.Node { return node },
		"entry": func(node *yaml.Node) *yaml.Node {
			return &yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{node}}
		},
		"value": func(node *yaml.Node) *yaml.Node {
			return &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{scalar("k"), node}}
		},
		"key": func(node *yaml.Node) *yaml.Node {
			return &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{node, scalar("v")}}
		},
	}

	for kind, build := range kinds {
		for place, put := range places {
			for _, comment := range []string{"#c", "\n#c", "#c\n#d", "\n#c\n#d", "#c\n\n#d", "\n#c\n\n#d"} {
				node := build()
				node.Tag, node.PropertiesComment = "!t", comment

				var (
					out  bytes.Buffer
					back yaml.Node
				)

				encoder := yaml.NewEncoder(&out)
				encoder.SetIndent(2)

				if err := encoder.Encode(put(node)); err != nil {
					t.Fatalf("%s, %s, %q: %v", kind, place, comment, err)
				}

				if err := yaml.Unmarshal(out.Bytes(), &back); err != nil {
					t.Fatalf("%s, %s, %q: written as %q: %v", kind, place, comment, out.String(), err)
				}

				read := tagged(&back)
				if read == nil {
					t.Fatalf(
						"%s, %s, %q: written as %q, read back with no tagged node",
						kind,
						place,
						comment,
						out.String(),
					)
				}

				if read.PropertiesComment != comment {
					t.Errorf("%s, %s: the comment %q was written as %q and read back as %q",
						kind, place, comment, out.String(), read.PropertiesComment)
				}

				if len(read.Content) > 0 && read.Content[0].HeadComment != "" {
					t.Errorf("%s, %s: the comment %q was written as %q and heads the first entry, %q",
						kind, place, comment, out.String(), read.Content[0].HeadComment)
				}
			}
		}
	}
}

// TestContractAPropertiesCommentIsWrittenWhereItStands: the comments
// between a node's properties and its content are written where they were
// read, at the end of the properties' line and on lines of their own under
// it, and the same again. With the anchor and the tag on two lines, the
// two are written on one, the comments under it in their order.
func TestContractAPropertiesCommentIsWrittenWhereItStands(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"- !t #c\n  a\n- b\n":                       "- !t #c\n  a\n- b\n",
		"- !t\n  #c\n  a\n- b\n":                    "- !t\n  #c\n  a\n- b\n",
		"- !t\n    #c\n  a\n":                       "- !t\n  #c\n  a\n",
		"a: &x #c\n  b\nc: d\n":                     "a: &x #c\n  b\nc: d\n",
		"a: &x\n  #c\n  b\nc: d\n":                  "a: &x\n  #c\n  b\nc: d\n",
		"a: &x\n#c\n  b\n":                          "a: &x\n  #c\n  b\n",
		"a: &x #c\n  #d\n\n  #e\n  b\n":             "a: &x #c\n  #d\n\n  #e\n  b\n",
		"a: &x #c\n\n  b\n":                         "a: &x #c\n  b\n",
		"a: &x #c\n  b #l\n":                        "a: &x #c\n  b #l\n",
		"a:\n  #h\n  &x #c\n  b\n":                  "a:\n  #h\n  &x #c\n  b\n",
		"a: #k\n  &x #c\n  b\n":                     "a: #k\n  &x #c\n  b\n",
		"a:\n  b: &x #c\n    c\n  d: e\n":           "a:\n  b: &x #c\n    c\n  d: e\n",
		"!t #c\na\n":                                "!t #c\na\n",
		"!t\n#c\na\n":                               "!t\n#c\na\n",
		"- !t #c\n\n  #d\n  a\n":                    "- !t #c\n\n  #d\n  a\n",
		"- !t #c\n\n\n  #d\n\n  a\n":                "- !t #c\n\n  #d\n  a\n",
		"- !t\n\n  #d\n  a\n":                       "- !t\n  #d\n  a\n",
		"k: &x #c\n\n  #d\n  [a]\n":                 "k: &x #c\n\n  #d\n  [a]\n",
		"[!t #c\n\n  #d\n  a, b]\n":                 "[!t #c\n\n  #d\n  a, b]\n",
		"- !t #c\n\n  #d\n  - a\n":                  "- !t #c\n\n  #d\n  - a\n",
		"!t #c\n\n#d\na: b\n":                       "!t #c\n\n#d\na: b\n",
		"- k:\n    - a\n- !t #c\n\n  #d\n  j: v\n":  "- k:\n    - a\n- !t #c\n\n  #d\n  j: v\n",
		"a: &x #1\n\n  #m\n  !t #2\n\n  #n\n  b\n":  "a: &x !t #1\n\n  #m\n  #2\n\n  #n\n  b\n",
		"--- !t #c\na\n":                            "!t #c\na\n",
		"- !t #c\n  |\n  a\n":                       "- !t #c\n  |\n  a\n",
		"a: !t #c\n  b\n  c\n":                      "a: !t #c\n  b c\n",
		"- !t #c\n  \"a\"\n":                        "- !t #c\n  \"a\"\n",
		"k:\n- !t #c\n  a\n":                        "k:\n  - !t #c\n    a\n",
		"? !t #c\n  a\n: b\n":                       "? !t #c\n  a\n: b\n",
		"? a\n: !t #c\n  b\n":                       "a: !t #c\n  b\n",
		"? &x #c\n  a\n: !t #d\n  b\n":              "? &x #c\n  a\n: !t #d\n  b\n",
		"? !t # p\n  a # k\n: # v\n  1\n":           "? !t # p\n  a # k\n: # v\n  1\n",
		"- !t #c\n  [a]\n":                          "- !t #c\n  [a]\n",
		"a: !t #c\n  [b] #d\n":                      "a: !t #c\n  [b] #d\n",
		"a: &x #c\n  {}\n":                          "a: &x #c\n  {}\n",
		"[a, !t #c\n  b, c]\n":                      "[a, !t #c\n  b, c]\n",
		"[\n  &x #c\n  b,\n  c\n]\n":                "[&x #c\n  b, c]\n",
		"[\n  &x\n  #c\n  b,\n  c\n]\n":             "[&x\n  #c\n  b, c]\n",
		"{a: !t #c\n  b}\n":                         "{a: !t #c\n  b}\n",
		"{? &x #c\n a : b}\n":                       "{? &x #c\n  a : b}\n",
		"a: [!t #c\n  b]\n":                         "a: [!t #c\n  b]\n",
		"- #g\n  !t #k\n  a\n":                      "- #g\n  !t #k\n  a\n",
		"- #g\n  #h\n  !t #k\n  #i\n  a\n":          "- #g\n  #h\n  !t #k\n  #i\n  a\n",
		"? # k\n  # h\n  !t # p\n  # i\n  a\n: c\n": "? # k\n  # h\n  !t # p\n  # i\n  a\n: c\n",
		// After an entry that ended deeper, and before what follows.
		"- k:\n    - a\n- !t #c\n  #d\n  v\n":                  "- k:\n    - a\n- !t #c\n  #d\n  v\n",
		"- k:\n    - a\n- !t #c\n  #d\n  k: v\n":               "- k:\n    - a\n- !t #c\n  #d\n  k: v\n",
		"- k:\n    - a\n- !t\n  #c\n  - a\n":                   "- k:\n    - a\n- !t\n  #c\n  - a\n",
		"- - - a\n- &x #c\n  |\n  z\n- !t #d\n  y\n# f\n":      "- - - a\n- &x #c\n  |\n  z\n- !t #d\n  y\n# f\n",
		"a:\n  b: |\n    z\nk: &x #c\n  #d\n  v\n#f\n\nj: 1\n": "a:\n  b: |\n    z\nk: &x #c\n  #d\n  v\n#f\n\nj: 1\n",
		// A block collection.
		"a: !t #c\n  b: c\nd: e\n":    "a: !t #c\n  b: c\nd: e\n",
		"a:\n  !t #c\n  b: c\n":       "a: !t #c\n  b: c\n",
		"a: !t #c\n  # d\n  b: c\n":   "a: !t #c\n  # d\n  b: c\n",
		"- &x #c\n  - a\n- b\n":       "- &x #c\n  - a\n- b\n",
		"&x #c\n- a\n- b\n":           "&x #c\n- a\n- b\n",
		"? !t #c\n  - a\n: b\n":       "? !t #c\n  - a\n: b\n",
		"- #g\n  !t #k\n  - a\n":      "- #g\n  !t #k\n  - a\n",
		"a: #k\n  &x #c\n  - b\n":     "a: #k\n  &x #c\n  - b\n",
		"a: !t\n  #c\n  b: c\nd: e\n": "a: !t\n  #c\n  b: c\nd: e\n",
		// A node that reads as nothing.
		"- !t #c\n":          "- !t #c\n",
		"a: !t #c\nb: c\n":   "a: !t #c\nb: c\n",
		"- !t #c\n  &x\n":    "- &x !t #c\n",
		"- !t\n  #c\n- b\n":  "- !t\n#c\n- b\n",
		"- &x #1\n  !t #2\n": "- &x !t #1 #2\n",
		"[!t #c\n, b]\n":     "[!t '', #c\n  b]\n",
		// The anchor and the tag on two lines.
		"- &x #1\n  !t #2\n  a\n":                "- &x !t #1\n  #2\n  a\n",
		"- &x #1\n  !t a\n":                      "- &x !t #1\n  a\n",
		"- &x\n  #1\n  !t a #2\n":                "- &x !t\n  #1\n  a #2\n",
		"- &x\n  #1\n  !t\n  #2\n  a\n":          "- &x !t\n  #1\n  #2\n  a\n",
		"- &x\n  !t #2\n  a\n":                   "- &x !t #2\n  a\n",
		"a: !t #1\n  # g\n  &x #2\n  # h\n  b\n": "a: &x !t #1\n  # g\n  #2\n  # h\n  b\n",
		"a: !t #1\n  &x #2\n  [b]\n":             "a: &x !t #1\n  #2\n  [b]\n",
		"- &x #1\n  !t #2\n  - a\n":              "- &x !t #1\n  #2\n  - a\n",
	} {
		out := written(t, in, asRead)
		if out != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)

			continue
		}

		if again := written(t, out, asRead); again != out {
			t.Errorf("%q was written as %q, and that as %q", in, out, again)
		}
	}
}

// TestContractAPropertiesCommentKeepsItsColumn: an encoder that preserves
// comment indents writes the comment of the properties' line at the
// column it was read at, for a scalar and for a collection, and pads it
// as a line comment otherwise.
func TestContractAPropertiesCommentKeepsItsColumn(t *testing.T) {
	t.Parallel()

	keepsItsColumn(t, map[string]string{
		"k: &x     # c\n  v\nj: 1 # d\n":      "k: &x # c\n  v\nj: 1 # d\n",
		"k: &x     # c\n  - v\nj: 1 # d\n":    "k: &x # c\n  - v\nj: 1 # d\n",
		"k: !t     # c\n  [v]\nj: 1 # d\n":    "k: !t # c\n  [v]\nj: 1 # d\n",
		"- !t      # c\n  a: v\n- b    # d\n": "- !t # c\n  a: v\n- b # d\n",
		"k: &x     # c\n  # e\n  v\n":         "k: &x # c\n  # e\n  v\n",
	})
}

// keepsItsColumn holds that an encoder that preserves comment indents
// writes each document of rows as it is, and that one that does not writes
// it as the row has it.
func keepsItsColumn(t *testing.T, rows map[string]string) {
	t.Helper()

	encoded := func(in string, preserve bool) string {
		var (
			document yaml.Node
			out      bytes.Buffer
		)

		if err := yaml.Unmarshal([]byte(in), &document); err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		encoder := yaml.NewEncoder(&out)
		encoder.SetIndent(2)
		encoder.SetPadLineComments(1)
		encoder.SetPreserveCommentIndents(preserve)

		if err := encoder.Encode(&document); err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		if err := encoder.Close(); err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		return out.String()
	}

	for in, padded := range rows {
		if got := encoded(in, true); got != in {
			t.Errorf("%q was written as %q with its comment indents preserved", in, got)
		}

		if got := encoded(in, false); got != padded {
			t.Errorf("%q was written as %q, want %q", in, got, padded)
		}
	}
}
