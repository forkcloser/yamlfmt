// What the decoder and the encoder do with the comments between an
// indicator whose line holds nothing else, a dash, the question mark of an
// explicit key, the value indicator of an explicit key's value, and the
// node that starts on a later line.

package yaml_test

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// placesOf is the comments of a document's nodes, in the order of the
// nodes: each node that has one as its value, or its kind for a
// collection, with its head (H), line (L), indicator (I), properties (P),
// open (O), foot (F) and comma (C) comments.
func placesOf(t *testing.T, in string) string {
	t.Helper()

	var document yaml.Node

	if err := yaml.Unmarshal([]byte(in), &document); err != nil {
		t.Fatalf("%q: %v", in, err)
	}

	var (
		found []string
		walk  func(node *yaml.Node)
	)

	walk = func(node *yaml.Node) {
		name := strconv.Quote(node.Value)

		switch {
		case node.Kind == yaml.DocumentNode:
			name = "doc"
		case node.Kind == yaml.SequenceNode:
			name = "seq"
		case node.Kind == yaml.MappingNode:
			name = "map"
		case node.Tag == "!!null":
			name = "null"
		}

		places := []string{name}

		for _, comment := range []struct{ place, text string }{
			{"B", node.IndicatorHeadComment},
			{"H", node.HeadComment},
			{"L", node.LineComment},
			{"I", node.IndicatorComment},
			{"P", node.PropertiesComment},
			{"O", node.OpenComment},
			{"F", node.FootComment},
			{"C", node.CommaComment},
		} {
			if comment.text != "" {
				places = append(places, comment.place+"="+strconv.Quote(comment.text))
			}
		}

		if len(places) > 1 {
			found = append(found, strings.Join(places, " "))
		}

		for _, child := range node.Content {
			walk(child)
		}
	}

	walk(&document)

	return strings.Join(found, "; ")
}

// TestContractACommentOnAnIndicatorsLineIsTheNodesUnderIt: the comment at
// the end of the line of a dash, of the question mark of an explicit key,
// or of a value indicator that starts its line, is the first line of the
// IndicatorComment of the node that starts on a later line: no head
// comment, which stands before the indicator, and no line comment of the
// node or of a neighbour. The comments on lines of their own between the
// two are its lines after the first, which is empty when the indicator's
// line has no comment, whatever the node: a scalar, an alias, a flow
// collection, or a block collection, with a tag or an anchor on a line of
// its own or with none, whose first entry they do not head. That entry is
// headed by the comments past the collection's first token, and by those
// before a collection whose indicator does not stand alone on its line.
// The node the indicator introduces has it, not the one of an indicator
// around it.
//
// A node that reads as nothing has no later line: the comment is its line
// comment, and the comments before its value indicator, the entry's foot
// with no comment on that indicator's line, are then its head comment,
// which stands before its line comment. The comment of a value indicator
// that starts its line and has no value is the value's, whatever the key.
// The comment after a key and its value indicator is the key's line
// comment, and the ones under that line head the value.
func TestContractACommentOnAnIndicatorsLineIsTheNodesUnderIt(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		// A dash.
		"- #c\n  a\n- b\n":        `"a" I="#c"`,
		"- a\n- #c\n  b\n":        `"b" I="#c"`,
		"- #c\n  a: b\n":          `map I="#c"`,
		"- #c\n  - a\n":           `seq I="#c"`,
		"- #c\n  [a]\n":           `seq I="#c"`,
		"- #c\n  |\n  a\n":        `"a\n" I="#c"`,
		"- #c\n  \"a\"\n":         `"a" I="#c"`,
		"- #c\n  !t\n  - a\n":     `seq I="#c"`,
		"- #c\n  &x\n  a\n":       `"a" I="#c"`,
		"- - #c\n    a\n":         `"a" I="#c"`,
		"k:\n  - #c\n    a\n":     `"a" I="#c"`,
		"k:\n- #c\n  a\n":         `"a" I="#c"`,
		"---\n- #c\n  a\n":        `"a" I="#c"`,
		"- #c\n  a #l\n":          `"a" L="#l" I="#c"`,
		"- #c\n  a: b #l\n":       `map I="#c"; "b" L="#l"`,
		"- #c\n  a\n  #f\n- b\n":  `"a" I="#c"; "b" H="#f"`,
		"#h\n- #c\n  a\n":         `"a" H="#h" I="#c"`,
		"- a\n#h\n- #c\n  b\n":    `"b" H="#h" I="#c"`,
		"- #c\n  a\n- #d\n  b\n":  `"a" I="#c"; "b" I="#d"`,
		"- #c\n  - #d\n    a\n":   `seq I="#c"; "a" I="#d"`,
		"- #c\n  ? #d\n    a\n":   `map I="#c"; "a" I="#d"`,
		"- &x b\n- #c\n  *x\n":    `"x" I="#c"`,
		"- #c\n  a:\n":            `map I="#c"`,
		"- #c\n  {}\n":            `map I="#c"`,
		"- #c\n  ''\n":            `"" I="#c"`,
		"- #c\n  !!str\n":         `"" I="#c"`,
		"-\t#c\n  a\n":            `"a" I="#c"`,
		"-          #c\n  a\n":    `"a" I="#c"`,
		"- #c\r\n  a\r\n":         `"a" I="#c"`,
		"- #c\n  a\n...\n":        `"a" I="#c"`,
		"- #c\n  a: b\n  c: d\n":  `map I="#c"`,
		"- #c\n  - a\n  - b\n":    `seq I="#c"`,
		"-   #c\n    a: b\n":      `map I="#c"`,
		"-   #c\n    - a\n":       `seq I="#c"`,
		"- #c\n       a\n":        `"a" I="#c"`,
		"- #c\n  a\n  b\n":        `"a b" I="#c"`,
		"- #c\n  >\n  a\n":        `"a\n" I="#c"`,
		"- #c\n  'a'\n":           `"a" I="#c"`,
		"- #c\n  ? a\n":           `map I="#c"`,
		"- #c\n  ? a\n  : b\n":    `map I="#c"`,
		"- #c\n  [\n    a\n  ]\n": `seq I="#c"`,
		// The question mark of an explicit key.
		"? #c\n  a\n: b\n":         `"a" I="#c"`,
		"? #c\n  a\n":              `"a" I="#c"`,
		"? #c\n  - a\n: b\n":       `seq I="#c"`,
		"? #c\n- a\n: b\n":         `seq I="#c"`,
		"? #c\n  a: 1\n: b\n":      `map I="#c"`,
		"? #c\n  [a]\n: b\n":       `seq I="#c"`,
		"? #c\n  |\n  a\n: b\n":    `"a\n" I="#c"`,
		"x: 1\n? #c\n  a\n: b\n":   `"a" I="#c"`,
		"k:\n  ? #c\n    a\n  : b": `"a" I="#c"`,
		"- ? #c\n    a\n  : b\n":   `"a" I="#c"`,
		"#h\n? #c\n  a\n: b\n":     `"a" H="#h" I="#c"`,
		"? #c\n  a #l\n: b\n":      `"a" L="#l" I="#c"`,
		// The value indicator of an explicit key's value.
		"? a\n: #c\n  b\n":             `"b" I="#c"`,
		"? - a\n: #c\n  b\n":           `"b" I="#c"`,
		"? - a\n: #c\n  - b\n":         `seq I="#c"`,
		"? - a\n: #c\n  b: c\n":        `map I="#c"`,
		"? a #k\n: #c\n  b\n":          `"a" L="#k"; "b" I="#c"`,
		"? !t #k\n  x: 1\n: #c\n  v\n": `map P="#k"; "v" I="#c"`,
		"? #c\n  a\n: #d\n  b\n":       `"a" I="#c"; "b" I="#d"`,
		"- ? a\n  : #c\n    b\n":       `"b" I="#c"`,
		"? a\n: #c\n  b #l\n":          `"b" L="#l" I="#c"`,
		// With the comments before the value indicator: the value's head.
		"? a\n#h\n: #c\n  b\n":            `"b" B="#h" I="#c"`,
		"? a\n#h\n: #c\n  b: c\n":         `map B="#h" I="#c"`,
		"? a\n#h\n: #c\n  - b\n":          `seq B="#h" I="#c"`,
		"? a\n#h\n\n: #c\n  #d\n  b: c\n": `map B="#h\n" I="#c\n#d"`,
		"? - a\n#h\n: #c\n  b: c\n":       `map B="#h" I="#c"`,
		"? a\n#h\n:\n  b: c\n":            `map B="#h"`,
		// With the comments on the lines between the two.
		"- #c\n  #d\n  a\n":           `"a" I="#c\n#d"`,
		"- #c\n  #d\n  #e\n  [a]\n":   `seq I="#c\n#d\n#e"`,
		"- #c\n#d\n  a\n":             `"a" I="#c\n#d"`,
		"#h\n- #c\n  #d\n  a\n":       `"a" H="#h" I="#c\n#d"`,
		"- #c\n  #d\n  a: b\n":        `map I="#c\n#d"`,
		"- #c\n  #d\n  - a\n":         `seq I="#c\n#d"`,
		"- #c\n\n  #d\n  a: b\n":      `map I="#c\n\n#d"`,
		"- #c\n\n\n  #d\n  a: b\n":    `map I="#c\n\n#d"`,
		"- #c\n\n  #d\n  a\n":         `"a" I="#c\n\n#d"`,
		"- #c\n\n  a\n":               `"a" I="#c"`,
		"- #c\n\n  a: b\n":            `map I="#c"`,
		"? #c\n  #d\n  a\n: b\n":      `"a" I="#c\n#d"`,
		"? #c\n  #d\n  - a\n: b\n":    `seq I="#c\n#d"`,
		"? #c\n\n  #d\n  a: 1\n: b\n": `map I="#c\n\n#d"`,
		"? a\n: #c\n  #d\n  b\n":      `"b" I="#c\n#d"`,
		"? a\n: #c\n\n  #d\n  b\n":    `"b" I="#c\n\n#d"`,
		"? a\n: #c\n\n  #d\n  - b\n":  `seq I="#c\n\n#d"`,
		// An empty line under a value indicator's line is none after the
		// comment of another indicator.
		"? #c\n  a\n:\n\n  #d\n  b\n": `"a" I="#c"; "b" I="\n#d"`,
		// A node that reads as nothing has no later line.
		"- #c\n":                     `null L="#c"`,
		"- #c\n- b\n":                `null L="#c"`,
		"- a\n- #c\n":                `null L="#c"`,
		"k:\n  - #c\nj: 1\n":         `null L="#c"`,
		"? #c\n: b\n":                `null L="#c"`,
		"? #c\n":                     `null L="#c"`,
		"? |\n  a\n: #c\n":           `null L="#c"`,
		"? [a]\n: #c\n":              `null L="#c"`,
		"? #k\n  a\n: #c\n":          `"a" I="#k"; null L="#c"`,
		"? a\n: #c\nd: e\n":          `null L="#c"`,
		"? a\n: #c\n":                `null L="#c"`,
		"? a #k\n: #c\n":             `"a" L="#k"; null L="#c"`,
		"? []\n: #c\n":               `null L="#c"`,
		"? &x a\n: #c\n? *x\n: #d\n": `null L="#c"; null L="#d"`,
		// With a comment before its value indicator too, which heads it.
		"? a\n#h\n: #c\n":       `null B="#h" L="#c"`,
		"? a\n#h\n: #c\nb: c\n": `null B="#h" L="#c"`,
		"? - a\n#h\n: #c\n":     `null B="#h" L="#c"`,
		"? a\n#h\n#i\n: #c\n":   `null B="#h\n#i" L="#c"`,
		"- ? a\n  #h\n  : #c\n": `null B="#h" L="#c"`,
		"? a\n#h\n:\n":          `null B="#h"`,
		"? - a\n: #c\nd: e\n":   `null L="#c"`,
		// A key and its value indicator.
		"a: #c\n  b\n":   `"a" L="#c"`,
		"a: #c\n  - b\n": `"a" L="#c"`,
		"? a #c\n: b\n":  `"a" L="#c"`,
		// No comment on the indicator's line.
		"-\n  #c\n  a\n":                    `"a" I="\n#c"`,
		"-\n#c\n  a\n":                      `"a" I="\n#c"`,
		"-\n\n  #c\n  a\n":                  `"a" I="\n#c"`,
		"-\n\n  #c\n\n  a\n":                `"a" I="\n#c"`,
		"-\n  #c\n  [a]\n":                  `seq I="\n#c"`,
		"- a\n-\n  #c\n  #d\n\n  #e\n  b\n": `"b" I="\n#c\n#d\n\n#e"`,
		"#h\n-\n  #c\n  a\n":                `"a" H="#h" I="\n#c"`,
		"?\n  #c\n  a\n: b\n":               `"a" I="\n#c"`,
		"? a\n:\n  #c\n  b\n":               `"b" I="\n#c"`,
		"? - a\n:\n  #c\n  b\n":             `"b" I="\n#c"`,
		"? a\n#x\n:\n  #y\n  b\n":           `"b" B="#x" I="\n#y"`,
		"? a #k\n:\n  #c\n  b\n":            `"a" L="#k"; "b" I="\n#c"`,
		"-\n  #c\n  a: b\n":                 `map I="\n#c"`,
		"- a\n-\n  #c\n  b: c\n":            `map I="\n#c"`,
		"-\n  #c\n  - a\n":                  `seq I="\n#c"`,
		"-\n  #c\n  #d\n  a: b\n":           `map I="\n#c\n#d"`,
		"?\n  #c\n  - a\n: b\n":             `seq I="\n#c"`,
		"? a\n:\n  #c\n  - b\n":             `seq I="\n#c"`,
		"a:\n  #c\n  b\n":                   `"b" H="#c"`,
		// A block collection has them as any node does, and its first entry
		// those past its first token, or with no indicator alone on a line.
		"- #c\n  #d\n  &x\n  - b\n":      `seq I="#c\n#d"`,
		"? a\n: #c\n  #d\n  &x\n  - b\n": `seq I="#c\n#d"`,
		"-\n  #c\n  !t\n  a: b\n":        `map I="\n#c"`,
		"?\n  #c\n  !t\n  - a\n: v\n":    `seq I="\n#c"`,
		"- #c\n  #d\n  &x a\n":           `"a" I="#c\n#d"`,
		"- #c\n  &x\n  #e\n  - b\n":      `seq I="#c" P="\n#e"`,
		"# s\n?\n  #c\n  - a\n: b\n":     `seq H="# s" I="\n#c"`,
		"# s\n- #k\n  #c\n  a: b\n":      `map H="# s" I="#k\n#c"`,
		"? a\n#h\n:\n  #c\n  - b\n":      `seq B="#h" I="\n#c"`,
		"k:\n  #c\n  - a\n":              `"a" H="#c"`,
		"k:\n  #c\n  &x\n  - a\n":        `seq H="#c"`,
		"#c\n- a\n":                      `"a" H="#c"`,
		"? a\n#h\n:\n  - b\n":            `seq B="#h"`,
		"-\n  #c\n- b\n":                 `"b" H="#c"`,
		// Two indicators in a row.
		"-\n  - #c\n    a\n":                          `"a" I="#c"`,
		"- - #c\n    a\n- b\n":                        `"a" I="#c"`,
		"-\n  -\n    #c\n    a\n":                     `"a" I="\n#c"`,
		"- #c\n  -\n    #d\n    a\n":                  `seq I="#c"; "a" I="\n#d"`,
		"- #c\n  - #d\n    #e\n    a\n":               `seq I="#c"; "a" I="#d\n#e"`,
		"-\n  #x\n  - #c\n    a\n":                    `seq I="\n#x"; "a" I="#c"`,
		"-\n  ? #c\n    a\n  : b\n":                   `"a" I="#c"`,
		"?\n  ? #c\n    a\n  : b\n: c\n":              `"a" I="#c"`,
		"?\n  ?\n    #c\n    a\n  :\n    b\n:\n  c\n": `"a" I="\n#c"`,
		"? - #c\n    a\n: b\n":                        `"a" I="#c"`,
		"? a\n: - #c\n    b\n":                        `"b" I="#c"`,
		"? a\n:\n  - #c\n    b\n":                     `"b" I="#c"`,
		"k:\n  -\n    - #c\n      a\n":                `"a" I="#c"`,
	} {
		if got := placesOf(t, in); got != want {
			t.Errorf("%q: the comments are %s, want %s", in, got, want)
		}
	}
}

// encodedTwice holds that a tree is written as wanted at an indent of two,
// and that what is read from that is written the same.
func encodedTwice(t *testing.T, name string, document *yaml.Node, want string) {
	t.Helper()

	encode := func(node *yaml.Node) string {
		var out bytes.Buffer

		encoder := yaml.NewEncoder(&out)
		encoder.SetIndent(2)

		if err := encoder.Encode(node); err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		if err := encoder.Close(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		return out.String()
	}

	out := encode(document)
	if out != want {
		t.Errorf("%s: written as %q, want %q", name, out, want)

		return
	}

	var again yaml.Node

	if err := yaml.Unmarshal([]byte(out), &again); err != nil {
		t.Fatalf("%s: %q: %v", name, out, err)
	}

	if back := encode(&again); back != want {
		t.Errorf("%s: %q was written again as %q", name, want, back)
	}
}

// TestContractANodeWithAnIndicatorCommentIsWrittenUnderItsIndicator: a
// node that has an IndicatorComment is written on the line after its
// indicator's, at its indent, the first line of the comment at the end of
// the indicator's line, nothing there when it is empty, and its lines
// after the first between the two, at the node's indent. A key that has
// one is written after a question mark; so is a key whose value has one,
// under the line of its value indicator, and a key whose value, written
// as nothing, has a line comment, on the line of its value indicator,
// with its head comment before that indicator. A node written as nothing
// has no later line: the first line of the comment ends its line, with no
// space when it is empty, and the others follow. No empty line is written
// between the indicator's line and the comments under it, whatever the
// entry before. Where no indicator's line is written for the
// node, the root of a document or an entry of a flow collection, the
// lines of the comment take lines of their own before the node, after the
// node's head comment. What is read from the text is written the same.
func TestContractANodeWithAnIndicatorCommentIsWrittenUnderItsIndicator(t *testing.T) {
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

	// with gives a node its comments: head, line, indicator.
	with := func(node *yaml.Node, head, line, indicator string) *yaml.Node {
		node.HeadComment, node.LineComment, node.IndicatorComment = head, line, indicator

		return node
	}

	indicated := func(node *yaml.Node, comment string) *yaml.Node {
		return with(node, "", "", comment)
	}

	for _, row := range []struct {
		name string
		node *yaml.Node
		want string
	}{
		{"scalar entry", sequence(indicated(scalar("a"), "#c"), scalar("b")), "- #c\n  a\n- b\n"},
		{"later entry", sequence(scalar("a"), indicated(scalar("b"), "#c")), "- a\n- #c\n  b\n"},
		{"mapping entry", sequence(indicated(mapping(scalar("a"), scalar("b")), "#c")), "- #c\n  a: b\n"},
		{"sequence entry", sequence(indicated(sequence(scalar("a")), "#c")), "- #c\n  - a\n"},
		{"flow sequence entry", sequence(indicated(flow(sequence(scalar("a"))), "#c")), "- #c\n  [a]\n"},
		{"empty sequence entry", sequence(indicated(sequence(), "#c")), "- #c\n  []\n"},
		{"nested entry", sequence(sequence(indicated(scalar("a"), "#c"))), "- - #c\n    a\n"},
		{
			"entry of a value",
			mapping(scalar("k"), sequence(indicated(scalar("a"), "#c"))),
			"k:\n  - #c\n    a\n",
		},
		{"scalar key", mapping(indicated(scalar("a"), "#c"), scalar("b")), "? #c\n  a\n: b\n"},
		{
			"sequence key",
			mapping(indicated(sequence(scalar("a")), "#c"), scalar("b")),
			"? #c\n  - a\n: b\n",
		},
		{
			"mapping key",
			mapping(indicated(mapping(scalar("a"), scalar("1")), "#c"), scalar("b")),
			"? #c\n  a: 1\n: b\n",
		},
		{"value of a scalar key", mapping(scalar("a"), indicated(scalar("b"), "#c")), "? a\n: #c\n  b\n"},
		{
			"literal value of a scalar key",
			mapping(scalar("a"), indicated(&yaml.Node{Kind: yaml.ScalarNode, Value: "xa\n", Style: yaml.LiteralStyle}, "#c")),
			"? a\n: #c\n  |\n  xa\n",
		},
		{
			"value of a scalar key, then a key with a head",
			mapping(scalar("a"), indicated(scalar("b"), "#c"), with(scalar("c"), "#f", "", ""), scalar("d")),
			"? a\n: #c\n  b\n#f\nc: d\n",
		},
		{"value of an empty sequence key", mapping(flow(sequence()), indicated(scalar("b"), "#c")), "? []\n: #c\n  b\n"},
		{
			"value of an alias key",
			sequence(
				&yaml.Node{Kind: yaml.ScalarNode, Value: "a", Anchor: "x"},
				mapping(&yaml.Node{Kind: yaml.AliasNode, Value: "x"}, indicated(scalar("b"), "#c")),
			),
			"- &x a\n- ? *x\n  : #c\n    b\n",
		},
		{
			"nothing with a head and a line as a value",
			mapping(scalar("a"), with(&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"}, "#h", "#c", "")),
			"? a\n: #c\n\n#h\n",
		},
		{
			"nothing with a head and an indicator's as a value",
			mapping(scalar("a"), with(&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"}, "#h", "", "#c"), scalar("b"), scalar("c")),
			"? a\n: #c\n#h\nb: c\n",
		},
		{
			"nothing as a value",
			mapping(scalar("a"), indicated(&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"}, "#c")),
			"? a\n: #c\n",
		},
		{
			"nothing with a line comment as a value",
			mapping(scalar("a"), with(&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"}, "", "#c", ""), scalar("d"), scalar("e")),
			"? a\n: #c\nd: e\n",
		},
		{
			"nothing as the value of a key with a line comment",
			mapping(with(scalar("a"), "", "#k", ""), with(&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"}, "", "#c", "")),
			"? a #k\n: #c\n",
		},
		{
			"nothing after a key with a line comment",
			mapping(with(scalar("a"), "", "#k", ""), &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"}),
			"a: #k\n",
		},
		{
			"value of a sequence key",
			mapping(sequence(scalar("a")), indicated(scalar("b"), "#c")),
			"? - a\n: #c\n  b\n",
		},
		{
			"sequence value of a sequence key",
			mapping(sequence(scalar("a")), indicated(sequence(scalar("b")), "#c")),
			"? - a\n: #c\n  - b\n",
		},
		{
			"key with a line comment, value",
			mapping(with(scalar("a"), "", "#k", ""), indicated(scalar("b"), "#c")),
			"? a #k\n: #c\n  b\n",
		},
		{
			"key and value",
			mapping(indicated(scalar("a"), "#c"), indicated(scalar("b"), "#d")),
			"? #c\n  a\n: #d\n  b\n",
		},
		{
			"value with a head",
			mapping(scalar("a"), with(scalar("b"), "#h", "", "#c")),
			"? a\n: #c\n  #h\n  b\n",
		},
		{
			"mapping value with a head",
			mapping(scalar("a"), with(mapping(scalar("b"), scalar("c")), "#h", "", "#c")),
			"? a\n: #c\n  #h\n  b: c\n",
		},
		{
			"value with a head, sequence key",
			mapping(sequence(scalar("a")), with(scalar("b"), "#h", "", "#c")),
			"? - a\n: #c\n  #h\n  b\n",
		},
		{"two lines", sequence(indicated(scalar("a"), "#c\n#d")), "- #c\n  #d\n  a\n"},
		{"none on the dash's line", sequence(indicated(scalar("a"), "\n#c")), "-\n  #c\n  a\n"},
		{"none on the dash's line, two", sequence(indicated(scalar("a"), "\n#c\n\n#d")), "-\n  #c\n\n  #d\n  a\n"},
		{
			"none on the dash's line, flow sequence",
			sequence(indicated(flow(sequence(scalar("a"))), "\n#c")),
			"-\n  #c\n  [a]\n",
		},
		{
			"none on the dash's line, mapping",
			sequence(indicated(mapping(scalar("a"), scalar("b")), "\n#c")),
			"-\n  #c\n  a: b\n",
		},
		{
			"none on the question mark's line",
			mapping(indicated(scalar("a"), "\n#c"), scalar("b")),
			"?\n  #c\n  a\n: b\n",
		},
		{
			"none on the value indicator's line",
			mapping(scalar("a"), indicated(scalar("b"), "\n#c")),
			"? a\n:\n  #c\n  b\n",
		},
		{
			"none on the value indicator's line, a head",
			mapping(scalar("a"), with(scalar("b"), "#h", "", "\n#c")),
			"? a\n:\n  #c\n  #h\n  b\n",
		},
		{
			"none on the value indicator's line, sequence key",
			mapping(sequence(scalar("a")), indicated(scalar("b"), "\n#c")),
			"? - a\n:\n  #c\n  b\n",
		},
		{
			"key with a line comment, none on the value indicator's line",
			mapping(with(scalar("a"), "", "#k", ""), indicated(scalar("b"), "\n#c")),
			"? a #k\n:\n  #c\n  b\n",
		},
		{"head, none on the dash's line", sequence(with(scalar("a"), "#h", "", "\n#c")), "#h\n-\n  #c\n  a\n"},
		{
			"two dashes",
			sequence(indicated(sequence(indicated(scalar("a"), "#d")), "#c")),
			"- #c\n  - #d\n    a\n",
		},
		{
			"two dashes, none on the second's line",
			sequence(sequence(indicated(scalar("a"), "\n#c"))),
			"- -\n    #c\n    a\n",
		},
		{"root, none on a line", indicated(scalar("a"), "\n#c"), "#c\na\n"},
		{"flow entry, none on a line", flow(sequence(with(scalar("a"), "#h", "", "\n#c"))), "[\n  #h\n  #c\n  a]\n"},
		{"two lines apart", sequence(indicated(scalar("a"), "#c\n\n#d")), "- #c\n\n  #d\n  a\n"},
		{
			"two lines apart over a mapping",
			sequence(indicated(mapping(scalar("a"), scalar("b")), "#c\n\n#d")),
			"- #c\n\n  #d\n  a: b\n",
		},
		{
			"two lines over a sequence",
			sequence(indicated(sequence(scalar("a")), "#c\n#d")),
			"- #c\n  #d\n  - a\n",
		},
		{
			"none on the dash's line over a mapping",
			sequence(indicated(mapping(scalar("a"), scalar("b")), "\n#c")),
			"-\n  #c\n  a: b\n",
		},
		{
			"the first entry's head under a dash",
			sequence(mapping(with(scalar("a"), "#c", "", ""), scalar("b"))),
			"-\n  #c\n  a: b\n",
		},
		{
			"none on the dash's line and the first entry's head",
			sequence(indicated(sequence(with(scalar("a"), "#d", "", "")), "\n#c")),
			"-\n  #c\n  #d\n  - a\n",
		},
		{
			"sequence value, none on the value indicator's line",
			mapping(scalar("k"), indicated(sequence(scalar("xa")), "\n#c"), scalar("j"), scalar("v")),
			"? k\n:\n  #c\n  - xa\nj: v\n",
		},
		{
			"mapping value, none on the value indicator's line",
			mapping(scalar("k"), indicated(mapping(scalar("a"), scalar("b")), "\n#c")),
			"? k\n:\n  #c\n  a: b\n",
		},
		{
			"anchored sequence entry",
			sequence(indicated(&yaml.Node{Kind: yaml.SequenceNode, Anchor: "x", Content: []*yaml.Node{scalar("b")}}, "#c\n#d")),
			"- #c\n  #d\n  &x\n  - b\n",
		},
		{
			"anchored sequence value",
			mapping(
				scalar("a"),
				indicated(&yaml.Node{Kind: yaml.SequenceNode, Anchor: "x", Content: []*yaml.Node{scalar("b")}}, "#c\n#d"),
			),
			"? a\n: #c\n  #d\n  &x\n  - b\n",
		},
		{
			"tagged mapping entry, none on the dash's line",
			sequence(indicated(&yaml.Node{
				Kind: yaml.MappingNode, Tag: "!t", Content: []*yaml.Node{scalar("a"), scalar("b")},
			}, "\n#c")),
			"-\n  #c\n  !t\n  a: b\n",
		},
		{
			"over the first entry's head",
			sequence(indicated(mapping(with(scalar("a"), "#d", "", ""), scalar("b")), "#c")),
			"- #c\n  #d\n  a: b\n",
		},
		{"no number sign", sequence(indicated(scalar("a"), "c")), "- # c\n  a\n"},
		{"head and indicator", sequence(with(scalar("a"), "#h", "", "#c")), "#h\n- #c\n  a\n"},
		{"indicator and line", sequence(with(scalar("a"), "", "#l", "#c")), "- #c\n  a #l\n"},
		{
			"nothing",
			sequence(indicated(&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"}, "#c"), scalar("b")),
			"- #c\n- b\n",
		},
		{
			"nothing, none on the dash's line",
			sequence(indicated(&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"}, "\n#c")),
			"-\n#c\n",
		},
		{
			"nothing, none on the dash's line, before an entry",
			sequence(indicated(&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"}, "\n#c"), scalar("b")),
			"-\n#c\n- b\n",
		},
		{
			"nothing, two lines",
			sequence(indicated(&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"}, "#c\n#d"), scalar("b")),
			"- #c\n#d\n- b\n",
		},
		{
			"nothing as a value, two lines",
			mapping(scalar("a"), indicated(&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"}, "#c\n#d")),
			"? a\n: #c\n\n#d\n",
		},
		{
			"nothing with a head as a value, none on the indicator's line",
			mapping(scalar("a"), with(&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"}, "#h", "", "\n#c")),
			"a:\n\n#h\n#c\n",
		},
		{
			"an empty line under the comment of a value indicator",
			mapping(scalar("a"), indicated(scalar("b"), "#c\n\n#d"), scalar("d"), scalar("e")),
			"? a\n: #c\n\n  #d\n  b\nd: e\n",
		},
		{
			"an empty line under the comment of a value indicator, a sequence",
			mapping(scalar("a"), indicated(sequence(scalar("b")), "#c\n\n#d")),
			"? a\n: #c\n\n  #d\n  - b\n",
		},
		{
			"after an entry that ended deeper",
			sequence(
				mapping(scalar("k"), sequence(scalar("a"))),
				indicated(mapping(with(scalar("k"), "#d", "", ""), scalar("v")), "#c"),
			),
			"- k:\n    - a\n- #c\n  #d\n  k: v\n",
		},
		{
			"after an entry that ended deeper, none on the dash's line",
			sequence(
				sequence(sequence(scalar("a"))),
				sequence(with(scalar("v"), "#d", "", "")),
			),
			"- - - a\n-\n  #d\n  - v\n",
		},
		{"root", indicated(scalar("a"), "#c"), "#c\na\n"},
		{"root with a head", with(scalar("a"), "#h", "", "#c"), "#h\n#c\na\n"},
		{"flow entry", flow(sequence(indicated(scalar("a"), "#c"), scalar("b"))), "[\n  #c\n  a, b]\n"},
		{
			"later flow entry",
			flow(sequence(scalar("a"), with(scalar("b"), "#h", "", "#c"))),
			"[a,\n  #h\n  #c\n  b]\n",
		},
	} {
		encodedTwice(t, row.name, row.node, row.want)
	}
}

// TestContractACommentOnAnIndicatorsLineIsWrittenOnIt: the text of a
// comment at the end of an indicator's line is written with the comment
// on that line and the node under it, and the same again; a comment on a
// line of its own under a dash or a question mark stays on a line of its
// own under it, before the node, and so does one under a value indicator
// that starts its line, whose key keeps its question mark.
func TestContractACommentOnAnIndicatorsLineIsWrittenOnIt(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"- #c\n  a\n- b\n":               "- #c\n  a\n- b\n",
		"- #c\n  a: b\n- c\n":            "- #c\n  a: b\n- c\n",
		"- #c\n  - a\n":                  "- #c\n  - a\n",
		"- #c\n  [a]\n":                  "- #c\n  [a]\n",
		"- #c\n  |\n  a\n":               "- #c\n  |\n  a\n",
		"- #c\n  !t\n  - a\n":            "- #c\n  !t\n  - a\n",
		"- #c\n  !t\n  a\n":              "- #c\n  !t a\n",
		"-          #c\n  a\n":           "- #c\n  a\n",
		"- #c\n       a\n":               "- #c\n  a\n",
		"k:\n- #c\n  a\n":                "k:\n  - #c\n    a\n",
		"- #c\n  a\n- #d\n  b\n":         "- #c\n  a\n- #d\n  b\n",
		"- #c\n  a\n  #f\n- b\n":         "- #c\n  a\n#f\n- b\n",
		"? #c\n  a\n: b\n":               "? #c\n  a\n: b\n",
		"? #c\n  a\n":                    "? #c\n  a\n:\n",
		"? #c\n  - a\n: b\n":             "? #c\n  - a\n: b\n",
		"? #c\n- a\n: b\n":               "? #c\n  - a\n: b\n",
		"? #c\n  a: 1\n: b\n":            "? #c\n  a: 1\n: b\n",
		"? #c\n  a #l\n: b\n":            "? #c\n  a #l\n: b\n",
		"? a\n: #c\n  b\n":               "? a\n: #c\n  b\n",
		"? a\n: #c\n  |\n  xa\n":         "? a\n: #c\n  |\n  xa\n",
		"? a\n: #c\n  b\n  #f\nc: d\n":   "? a\n: #c\n  b\n#f\nc: d\n",
		"? []\n: #c\n  b\n":              "? []\n: #c\n  b\n",
		"a: #c\n  b\n":                   "a: #c\n  b\n",
		"? - a\n: #c\n  b\n":             "? - a\n: #c\n  b\n",
		"? - a\n: #c\n  - b\n":           "? - a\n: #c\n  - b\n",
		"? a #k\n: #c\n  b\n":            "? a #k\n: #c\n  b\n",
		"? #c\n  a\n: #d\n  b\n":         "? #c\n  a\n: #d\n  b\n",
		"? a\n#h\n: #c\n  b\n":           "? a\n#h\n: #c\n  b\n",
		"? a\n#h\n: #c\n  b: c\n":        "? a\n#h\n: #c\n  b: c\n",
		"? a\n  #h\n: #c\n  #d\n  - b\n": "? a\n#h\n: #c\n  #d\n  - b\n",
		"? - a\n#h\n: #c\n  b\n":         "? - a\n#h\n: #c\n  b\n",
		"? a #k\n#h\n: #c\n  b\n":        "? a #k\n#h\n: #c\n  b\n",
		"? []\n#h\n: #c\n  b\n":          "? []\n#h\n: #c\n  b\n",
		// A block collection with its anchor or tag on a line of its own.
		"- #c\n  #d\n  &x\n  - b\n":      "- #c\n  #d\n  &x\n  - b\n",
		"? a\n: #c\n  #d\n  &x\n  - b\n": "? a\n: #c\n  #d\n  &x\n  - b\n",
		"- #c\n  #d\n  !t\n  a: b\n":     "- #c\n  #d\n  !t\n  a: b\n",
		"-\n  #c\n  &x\n  - b\n":         "-\n  #c\n  &x\n  - b\n",
		"?\n  #c\n  !t\n  - a\n: v\n":    "?\n  #c\n  !t\n  - a\n: v\n",
		"- #c\n  &x\n  #e\n  - b\n":      "- #c\n  &x\n  #e\n  - b\n",
		"? a\n:\n  #c\n  - b\n":          "? a\n:\n  #c\n  - b\n",
		"? a\n#h\n:\n  #c\n  - b\n":      "? a\n#h\n:\n  #c\n  - b\n",
		"# s\n?\n  #c\n  - a\n: b\n":     "# s\n?\n  #c\n  - a\n: b\n",
		// After an entry that ended two levels deeper.
		"- k:\n    - a\n- #c\n  #d\n  k: v\n": "- k:\n    - a\n- #c\n  #d\n  k: v\n",
		"- k:\n    - a\n- #c\n#d\n  k: v\n":   "- k:\n    - a\n- #c\n  #d\n  k: v\n",
		"- - - a\n- #c\n  #d\n  k: v\n":       "- - - a\n- #c\n  #d\n  k: v\n",
		"- - - a\n- #c\n  #d\n  - v\n":        "- - - a\n- #c\n  #d\n  - v\n",
		"- k:\n    - a\n-\n  #d\n  k: v\n":    "- k:\n    - a\n-\n  #d\n  k: v\n",
		"- - - a\n-\n  #d\n  - v\n":           "- - - a\n-\n  #d\n  - v\n",
		"? - - a\n:\n  #d\n  k: v\n":          "? - - a\n:\n  #d\n  k: v\n",
		"- #c\n  #d\n  a\n":                   "- #c\n  #d\n  a\n",
		"- #c\n#d\n  a\n":                     "- #c\n  #d\n  a\n",
		"- #c\n  #d\n  a: b\n":                "- #c\n  #d\n  a: b\n",
		"- #c\n\n  #d\n  a: b\n":              "- #c\n\n  #d\n  a: b\n",
		"- #c\n\n  #d\n  a\n":                 "- #c\n\n  #d\n  a\n",
		"- #c\n\n  a\n":                       "- #c\n  a\n",
		"? #c\n\n  #d\n  a: 1\n: b\n":         "? #c\n\n  #d\n  a: 1\n: b\n",
		"#h\n- #c\n  #d\n  a\n":               "#h\n- #c\n  #d\n  a\n",
		// A node that reads as nothing.
		"- #c\n- b\n":       "- #c\n- b\n",
		"? a\n: #c\nd: e\n": "? a\n: #c\nd: e\n",
		"? a\n: #c\n":       "? a\n: #c\n",
		"? a #k\n: #c\n":    "? a #k\n: #c\n",
		"a: #c\nd: e\n":     "a: #c\nd: e\n",
		// After a key that has no other form.
		"? |\n  a\n: #c\nd: e\n":  "? |\n  a\n: #c\nd: e\n",
		"? [a]\n: #c\nd: e\n":     "? [a]\n: #c\nd: e\n",
		"? #k\n  a\n: #c\nd: e\n": "? #k\n  a\n: #c\nd: e\n",
		// An empty line under the comment of a value indicator.
		"? a\n: #c\n\n  #d\n  b\nd: e\n": "? a\n: #c\n\n  #d\n  b\nd: e\n",
		"? a\n: #c\n\n  #d\n  - b\n":     "? a\n: #c\n\n  #d\n  - b\n",
		// One with a comment before its value indicator and one on its line.
		"? a\n#h\n: #c\n":            "? a\n#h\n: #c\n",
		"? a\n#h\n: #c\nb: c\n":      "? a\n#h\n: #c\nb: c\n",
		"? a\n#h\n\n: #c\n":          "? a\n#h\n: #c\n",
		"? - a\n#h\n: #c\n":          "? - a\n#h\n: #c\n",
		"? a #k\n#h\n: #c\n":         "? a #k\n#h\n: #c\n",
		"- ? a\n  #h\n  : #c\n- b\n": "- ? a\n  #h\n  : #c\n- b\n",
		"? a\n#h\n:\n":               "? a\n#h\n:\n",
		// A comment on a line of its own under the indicator.
		"-\n  #c\n  a\n":                    "-\n  #c\n  a\n",
		"-\n#c\n  a\n":                      "-\n  #c\n  a\n",
		"-\n\n  #c\n\n  a\n":                "-\n  #c\n  a\n",
		"-\n  #c\n  [a]\n":                  "-\n  #c\n  [a]\n",
		"- a\n-\n  #c\n  #d\n\n  #e\n  b\n": "- a\n-\n  #c\n  #d\n\n  #e\n  b\n",
		"#h\n-\n  #c\n  a\n":                "#h\n-\n  #c\n  a\n",
		"?\n  #c\n  a\n: b\n":               "?\n  #c\n  a\n: b\n",
		"? a\n:\n  #c\n  b\n":               "? a\n:\n  #c\n  b\n",
		"? - a\n:\n  #c\n  b\n":             "? - a\n:\n  #c\n  b\n",
		"? a\n#x\n:\n  #y\n  b\n":           "? a\n#x\n:\n  #y\n  b\n",
		"? a #k\n:\n  #c\n  b\n":            "? a #k\n:\n  #c\n  b\n",
		// Two indicators in a row.
		"-\n  - #c\n    a\n":                          "- - #c\n    a\n",
		"-\n  -\n    #c\n    a\n":                     "- -\n    #c\n    a\n",
		"- #c\n  -\n    #d\n    a\n":                  "- #c\n  -\n    #d\n    a\n",
		"- #c\n  - #d\n    #e\n    a\n":               "- #c\n  - #d\n    #e\n    a\n",
		"-\n  #x\n  - #c\n    a\n":                    "-\n  #x\n  - #c\n    a\n",
		"?\n  ? #c\n    a\n  : b\n: c\n":              "? ? #c\n    a\n  : b\n: c\n",
		"?\n  ?\n    #c\n    a\n  :\n    b\n:\n  c\n": "? ?\n    #c\n    a\n  : b\n: c\n",
		"? - #c\n    a\n: b\n":                        "? - #c\n    a\n: b\n",
		"? a\n: - #c\n    b\n":                        "a:\n  - #c\n    b\n",
		"-\n  #c\n  a: b\n":                           "-\n  #c\n  a: b\n",
		"-\n#c\n  a: b\n":                             "-\n  #c\n  a: b\n",
		"- a\n-\n  #c\n  b: c\n":                      "- a\n-\n  #c\n  b: c\n",
		"-\n  #c\n  - a\n":                            "-\n  #c\n  - a\n",
		"?\n  #c\n  - a\n: b\n":                       "?\n  #c\n  - a\n: b\n",
		"?\n  #c\n  a: 1\n: b\n":                      "?\n  #c\n  a: 1\n: b\n",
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

// TestContractTheCommentOfAValueIndicatorsLineStaysWhateverItsKey: the
// comment on the line of a value indicator that starts its line and has
// no value is the value's line comment, after the comments before that
// indicator, its IndicatorHeadComment, and is written on that line, the key
// after its question mark. So it is whatever the key: one that could be written
// without a question mark or not, at any length, with an anchor, a tag, a
// tag handle of the document, quotes or a line break. What is written is
// read and written the same.
func TestContractTheCommentOfAValueIndicatorsLineStaysWhateverItsKey(t *testing.T) {
	t.Parallel()

	keys := []string{
		"a", "'a'", `"a: b"`, `"#x"`, `""`, "*y", "[]", "{}", "[a]", "{a: b}", "&x []",
		"|\n  a", ">-\n  a b", "\"a\n  b\"", `"a\nb"`, "- a", "a: b", "!t a", "!e!t a",
	}

	for _, n := range []int{126, 127, 128, 129, 130, 1022, 1023, 1024, 1025, 1026} {
		k := strings.Repeat("k", n)
		keys = append(keys, k, "'"+k+"'", `"`+k+`"`, "&x "+k, "!t "+k, "&x !t "+k, "!e!t "+k)
	}

	encode := func(node *yaml.Node) string {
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

	for _, key := range keys {
		for _, head := range []string{"", "#h"} {
			for _, rest := range []string{"", "d: e\n"} {
				in := "%TAG !e! tag:example.com,2000:\n---\nw: &y z\n? " + key + "\n"
				lines := ": #c\n"

				if head != "" {
					lines = head + "\n" + lines
				}

				in += lines + rest

				var document yaml.Node

				if err := yaml.Unmarshal([]byte(in), &document); err != nil {
					t.Fatalf("%q: %v", in, err)
				}

				pairs := document.Content[0].Content
				if k, v := pairs[2], pairs[3]; k.LineComment != "" || v.IndicatorHeadComment != head ||
					v.LineComment != "#c" {
					t.Errorf(
						"%q: the key has %q on its line, the value %q before it and %q on its line, want none, %q and %q",
						in,
						k.LineComment,
						v.IndicatorHeadComment,
						v.LineComment,
						head,
						"#c",
					)

					continue
				}

				out := encode(&document)
				if !strings.Contains(out, "\n? ") || !strings.HasSuffix(out, "\n"+lines+rest) {
					t.Errorf(
						"%q was written as %q, want the key after a question mark and %q after it",
						in,
						out,
						lines+rest,
					)

					continue
				}

				var again yaml.Node

				if err := yaml.Unmarshal([]byte(out), &again); err != nil {
					t.Fatalf("%q: %q: %v", in, out, err)
				}

				if back := encode(&again); back != out {
					t.Errorf("%q was written as %q, and that as %q", in, out, back)
				}
			}
		}
	}
}
