// What the decoder and the encoder do with the comments between the
// bracket that opens a flow collection and what follows it, the first
// entry or the closing bracket, and with the comments before a pair that
// stands in a flow sequence without braces.

package yaml_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractACommentAfterAnOpeningBracketIsTheCollectionsOpenComment:
// the comment at the end of the line of the bracket that opens a flow
// collection is the first line of the collection's OpenComment, and the
// comments on lines of their own between that bracket and what follows
// it are its lines after the first, which is empty when the bracket's
// line has no comment. They are the collection's whether it has entries
// or not: no head comment of its first entry, no line comment and no foot
// of the collection. The collection the bracket opens has it, not the one
// around it.
//
// An empty line between two of the comments is one more line break; the
// ones before the first comment and after the last are none. The comment
// after the closing bracket is the collection's line comment, and the
// comments after an entry are that entry's, as before.
func TestContractACommentAfterAnOpeningBracketIsTheCollectionsOpenComment(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		// With entries.
		"a: [ #c\n  b ]\n":           `seq O="#c"`,
		"a: [\n  #c\n  b]\n":         `seq O="\n#c"`,
		"a: [ #c\n  #d\n  b]\n":      `seq O="#c\n#d"`,
		"a: { #c\n  b: 1}\n":         `map O="#c"`,
		"{\n  #c\n  a: 1}\n":         `map O="\n#c"`,
		"a: [\n#c\n      #d\n  b]\n": `seq O="\n#c\n#d"`,
		"[ #c\r\n  a]\r\n":           `seq O="#c"`,
		"[\t#c\n  a]\n":              `seq O="#c"`,
		"--- [ #c\n  a]\n":           `seq O="#c"`,
		"[ #c\n  &x a, *x]\n":        `seq O="#c"`,
		"[ #c\n  !t a]\n":            `seq O="#c"`,
		"[ #c\n  'a']\n":             `seq O="#c"`,
		"[ #c\n  a: b]\n":            `seq O="#c"`,
		"[ #c\n  ? a\n  : b]\n":      `seq O="#c"`,
		"[\n  #c\n  : b]\n":          `seq O="\n#c"`,
		"{\n  #c\n  : b}\n":          `map O="\n#c"`,
		// With none.
		"a: [\n  #c\n]\n":          `seq O="\n#c"`,
		"a: [ #c\n  #d\n]\n":       `seq O="#c\n#d"`,
		"{ #c\n}\n":                `map O="#c"`,
		"- [ #c\n  ]\n- z\n":       `seq O="#c"`,
		"- { #c\n  }\n- z\n":       `map O="#c"`,
		"? [ #c\n  ]\n: v\n":       `seq O="#c"`,
		"{[ #c\n  ]: b}\n":         `seq O="#c"`,
		"[\n  [\n    #c\n  ]\n]\n": `seq O="\n#c"`,
		// The collection the bracket opens.
		"[[ #c\n  a]]\n":                  `seq O="#c"`,
		"[ #c\n  [ #d\n    a]]\n":         `seq O="#c"; seq O="#d"`,
		"{a: [ #c\n  b]}\n":               `seq O="#c"`,
		"? [ #c\n  a]\n: v\n":             `seq O="#c"`,
		"- k:\n    - a\n- [ #c\n    b]\n": `seq O="#c"`,
		// Next to the collection's other comments.
		"[ #c\n] #e\n":                   `seq L="#e" O="#c"`,
		"#h\n[ #c\n  a]\n#f\n":           `seq H="#h" O="#c" F="#f"`,
		"k: [ #c\n  a] #l\n#f\n\nj: 1\n": `"k" F="#f"; seq L="#l" O="#c"`,
		"a: !t [ #c\n  b]\n":             `seq O="#c"`,
		"a: !t #p\n  [ #c\n    b]\n":     `seq P="#p" O="#c"`,
		"- #i\n  [ #c\n    b]\n":         `seq I="#i" O="#c"`,
		"[ #c\n  a, #l\n  #h\n  b]\n":    `seq O="#c"; "a" L="#l"; "b" H="#h"`,
		// Empty lines.
		"[ #c\n\n  #d\n  a]\n":     `seq O="#c\n\n#d"`,
		"[ #c\n\n\n  #d\n\n  a]\n": `seq O="#c\n\n#d"`,
		"[\n\n  #c\n  a]\n":        `seq O="\n#c"`,
		"[ #c\n\n  a]\n":           `seq O="#c"`,
		// No comment after the bracket.
		"[a, #l\n  b]\n": `"a" L="#l"`,
		"[a\n  #f\n]\n":  `"a" F="#f"`,
		"[\n  a\n]\n":    ``,
	} {
		if got := placesOf(t, in); got != want {
			t.Errorf("%q: the comments are %s, want %s", in, got, want)
		}
	}
}

// TestContractAnOpenCommentHoldsTheEmptyLinesThatAreRetained: a decoder
// that retains empty lines reads each one between an opening bracket and
// what follows it as a line of the OpenComment, when there is a comment
// among them.
func TestContractAnOpenCommentHoldsTheEmptyLinesThatAreRetained(t *testing.T) {
	t.Parallel()

	const empty = yaml.EmptyLine

	for in, want := range map[string]string{
		"[ #c\n\n  #d\n\n  a]\n": "#c\n" + empty + "\n#d\n" + empty,
		"[\n\n  #c\n  a]\n":      "\n" + empty + "\n#c",
		"[ #c\n\n]\n":            "#c\n" + empty,
		"[ #c\n  a]\n":           "#c",
		"[\n\n  a]\n":            "",
	} {
		var document yaml.Node

		decoder := yaml.NewDecoder(bytes.NewReader([]byte(in)))
		decoder.SetRetainEmptyLines(true)

		if err := decoder.Decode(&document); err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		if got := document.Content[0].OpenComment; got != want {
			t.Errorf("%q: the open comment is %q, want %q", in, got, want)
		}
	}
}

// TestContractAnOpenCommentIsReadWithItsColumn: the column of the comment
// at the end of the opening bracket's line is read with it, for a
// collection with entries and for one with none, and is none when that
// line has no comment.
func TestContractAnOpenCommentIsReadWithItsColumn(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]int{
		"k: [     # c\n  v]\n":     9,
		"k: [     # c\n]\n":        9,
		"k: {     # c\n  a: v}\n":  9,
		"k: [ # c\n  # d\n  v]\n":  5,
		"k: [\n       # c\n  v]\n": 0,
	} {
		var document yaml.Node

		if err := yaml.Unmarshal([]byte(in), &document); err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		node := document.Content[0].Content[1]

		if node.OpenComment == "" || node.OpenCommentColumn != want {
			t.Errorf("%q: the comment %q is read at column %d, want %d",
				in, node.OpenComment, node.OpenCommentColumn, want)
		}
	}
}

// TestContractACollectionWithAnOpenCommentIsWrittenUnderItsBracket: a
// collection written in flow style that has an OpenComment is written as
// its opening bracket, the first line of the comment at the end of the
// bracket's line, nothing there when it is empty, its lines after the
// first under it at the indent of the entries, then its entries from the
// next line, or with no entry its closing bracket on that line. A key
// that has one is written after a question mark. A collection with no
// entry and no OpenComment is written on one line.
//
// A collection written in block style has no bracket: the lines of the
// comment are written before its first entry, each on a line of its own,
// after the comments of the collection's indicator and of its properties
// and before that entry's head comment. Those of a node that is no
// collection are written on lines of their own before it, after its head
// comment. No line ends on a space, every comment is written once, and
// what is read from the text is written the same.
func TestContractACollectionWithAnOpenCommentIsWrittenUnderItsBracket(t *testing.T) {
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

	open := func(node *yaml.Node, comment string) *yaml.Node {
		node.OpenComment = comment

		return node
	}

	// with gives a node its other comments: head, line, foot.
	with := func(node *yaml.Node, head, line, foot string) *yaml.Node {
		node.HeadComment, node.LineComment, node.FootComment = head, line, foot

		return node
	}

	tagged := func(node *yaml.Node, comment string) *yaml.Node {
		node.Tag, node.PropertiesComment = "!t", comment

		return node
	}

	indicated := func(node *yaml.Node, comment string) *yaml.Node {
		node.IndicatorComment = comment

		return node
	}

	anchored := scalar("b")
	anchored.Anchor = "x"

	alias := &yaml.Node{Kind: yaml.AliasNode, Value: "x", OpenComment: "#c\n#d"}
	null := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", OpenComment: "#c"}
	document := &yaml.Node{
		Kind:        yaml.DocumentNode,
		Content:     []*yaml.Node{mapping(scalar("a"), scalar("b"))},
		HeadComment: "#h",
		OpenComment: "#c\n#d",
	}

	for _, row := range []struct {
		name string
		node *yaml.Node
		want string
	}{
		// A flow collection with entries.
		{"sequence value", mapping(scalar("a"), open(flow(sequence(scalar("b"))), "#c")), "a: [ #c\n  b]\n"},
		{
			"sequence value, none on the line",
			mapping(scalar("a"), open(flow(sequence(scalar("b"))), "\n#c")),
			"a: [\n  #c\n  b]\n",
		},
		{
			"sequence value, two lines",
			mapping(scalar("a"), open(flow(sequence(scalar("b"), scalar("e"))), "#c\n#d")),
			"a: [ #c\n  #d\n  b, e]\n",
		},
		{
			"sequence value, an empty line",
			mapping(scalar("a"), open(flow(sequence(scalar("b"))), "#c\n\n#d")),
			"a: [ #c\n\n  #d\n  b]\n",
		},
		{
			"mapping value",
			mapping(scalar("a"), open(flow(mapping(scalar("b"), scalar("c"))), "#c\n#d")),
			"a: { #c\n  #d\n  b: c}\n",
		},
		{"root", open(flow(sequence(scalar("b"))), "#c"), "[ #c\n  b]\n"},
		{"entry", sequence(open(flow(sequence(scalar("b"))), "#c"), scalar("z")), "- [ #c\n  b]\n- z\n"},
		{
			"sequence key",
			mapping(open(flow(sequence(scalar("k"))), "#c\n#d"), scalar("v")),
			"? [ #c\n  #d\n  k]\n: v\n",
		},
		{
			"mapping key",
			mapping(open(flow(mapping(scalar("k"), scalar("j"))), "\n#c"), scalar("v")),
			"? {\n  #c\n  k: j}\n: v\n",
		},
		{
			"inside another",
			mapping(scalar("a"), open(flow(sequence(open(flow(sequence(scalar("b"))), "#c\n#d"))), "#c\n#d")),
			"a: [ #c\n  #d\n  [ #c\n    #d\n    b]]\n",
		},
		{
			"flow for standing in one",
			flow(mapping(scalar("a"), open(sequence(scalar("b")), "#c\n#d"), scalar("d"), open(mapping(), "\n#c"))),
			"{a: [ #c\n    #d\n    b], d: {\n    #c\n  }}\n",
		},
		{
			"after an entry that ended deeper",
			sequence(
				mapping(scalar("k"), sequence(scalar("a"))),
				open(flow(sequence(scalar("b"))), "#c\n#d"),
				open(sequence(), "\n#c"),
			),
			"- k:\n    - a\n- [ #c\n  #d\n  b]\n- [\n  #c\n  ]\n",
		},
		{
			"with its other comments",
			mapping(scalar("a"), with(open(flow(sequence(with(scalar("b"), "#h", "", ""))), "#c\n#d"), "#H", "#L", "#F")),
			"a:\n  #H\n  [ #c\n  #d\n  #h\n  b] #L\n#F\n",
		},
		{
			"under its properties' comment",
			mapping(scalar("a"), tagged(open(flow(sequence(scalar("b"))), "#c\n#d"), "#p\n#q")),
			"a: !t #p\n  #q\n  [ #c\n  #d\n  b]\n",
		},
		{
			"under its indicator's comment",
			sequence(indicated(open(flow(sequence(scalar("b"))), "#c\n#d"), "#i\n#j"), scalar("z")),
			"- #i\n  #j\n  [ #c\n  #d\n  b]\n- z\n",
		},
		{
			"a pair of a flow sequence",
			flow(sequence(scalar("b"), with(open(flow(mapping(scalar("c"), scalar("d"))), "#c\n#d"), "#h", "", ""))),
			"[b,\n  #h\n  { #c\n    #d\n    c: d}]\n",
		},
		// A collection with no entry.
		{"empty sequence value", mapping(scalar("a"), open(sequence(), "#c"), scalar("z"), scalar("1")), "a: [ #c\n  ]\nz: 1\n"},
		{
			"empty sequence value, none on the line",
			mapping(scalar("a"), open(sequence(), "\n#c"), scalar("z"), scalar("1")),
			"a: [\n  #c\n  ]\nz: 1\n",
		},
		{
			"empty mapping value, two lines",
			mapping(scalar("a"), open(mapping(), "#c\n#d"), scalar("z"), scalar("1")),
			"a: { #c\n  #d\n  }\nz: 1\n",
		},
		{"empty sequence root", open(sequence(), "#c\n#d"), "[ #c\n  #d\n]\n"},
		{"empty mapping root", open(mapping(), "\n#c"), "{\n  #c\n}\n"},
		{"empty sequence entry", sequence(open(sequence(), "#c"), scalar("z")), "- [ #c\n  ]\n- z\n"},
		{"empty sequence key", mapping(open(sequence(), "#c"), scalar("v")), "? [ #c\n  ]\n: v\n"},
		{"empty inside another", mapping(scalar("a"), flow(sequence(open(sequence(), "#c\n#d")))), "a: [[ #c\n    #d\n  ]]\n"},
		{
			"empty, under its indicator's comment",
			sequence(indicated(open(sequence(), "#c\n#d"), "#i"), scalar("z")),
			"- #i\n  [ #c\n  #d\n  ]\n- z\n",
		},
		{"empty, with none", mapping(scalar("a"), sequence(), scalar("b"), mapping()), "a: []\nb: {}\n"},
		{"empty, line breaks alone", mapping(open(sequence(), "\n"), scalar("v")), "[]: v\n"},
		// Lines that are not read back are not written.
		{"a break after the last", mapping(scalar("a"), open(flow(sequence(scalar("b"))), "#c\n")), "a: [ #c\n  b]\n"},
		{"two breaks before the first", mapping(scalar("a"), open(flow(sequence(scalar("b"))), "\n\n#c")), "a: [\n  #c\n  b]\n"},
		// A collection written in block style.
		{"block sequence value", mapping(scalar("a"), open(sequence(scalar("b"), scalar("c")), "#c\n#d")), "a:\n  #c\n  #d\n  - b\n  - c\n"},
		{"block sequence value, none on the line", mapping(scalar("a"), open(sequence(scalar("b")), "\n#c")), "a:\n  #c\n  - b\n"},
		{"block sequence root", open(sequence(scalar("b"), scalar("c")), "#c\n#d"), "#c\n#d\n- b\n- c\n"},
		{"block sequence entry", sequence(open(sequence(scalar("b")), "#c\n#d"), scalar("z")), "-\n  #c\n  #d\n  - b\n- z\n"},
		{"block sequence key", mapping(open(sequence(scalar("b")), "#c"), scalar("v")), "?\n  #c\n  - b\n: v\n"},
		{"block mapping value", mapping(scalar("a"), open(mapping(scalar("b"), scalar("c")), "#c\n#d")), "a:\n  #c\n  #d\n  b: c\n"},
		{"block mapping root", open(mapping(scalar("b"), scalar("c")), "#c"), "#c\nb: c\n"},
		{"block mapping entry", sequence(open(mapping(scalar("b"), scalar("c")), "\n#c"), scalar("z")), "-\n  #c\n  b: c\n- z\n"},
		{"block mapping key", mapping(open(mapping(scalar("b"), scalar("c")), "#c"), scalar("v")), "?\n  #c\n  b: c\n: v\n"},
		{
			"block, with its other comments",
			mapping(scalar("a"), with(open(sequence(with(scalar("b"), "#h", "", "")), "#c\n#d"), "#H", "#L", "#F")),
			"a:\n  #H\n  #c\n  #d\n  #h\n  - b\n#L\n#F\n",
		},
		{
			"block, under its properties' comment",
			mapping(scalar("a"), tagged(open(sequence(scalar("b")), "#c\n#d"), "#p\n#q")),
			"a: !t #p\n  #q\n  #c\n  #d\n  - b\n",
		},
		{
			"block, under its indicator's comment",
			sequence(indicated(open(sequence(scalar("b")), "#c\n#d"), "#i\n#j"), scalar("z")),
			"- #i\n  #j\n  #c\n  #d\n  - b\n- z\n",
		},
		// A node that is no collection.
		{"scalar value", mapping(scalar("a"), open(scalar("b"), "#c\n#d")), "a:\n  #c\n  #d\n  b\n"},
		{"scalar key", mapping(open(scalar("a"), "#c"), scalar("b")), "#c\na: b\n"},
		{"scalar entry", sequence(scalar("a"), open(scalar("b"), "\n#c")), "- a\n#c\n- b\n"},
		{"scalar root", open(scalar("b"), "#c\n#d"), "#c\n#d\nb\n"},
		{"scalar with a head comment", sequence(with(open(scalar("b"), "#c"), "#h", "", "")), "#h\n#c\n- b\n"},
		{"scalar in a flow sequence", flow(sequence(scalar("a"), open(scalar("b"), "#c\n#d"))), "[a,\n  #c\n  #d\n  b]\n"},
		{"first scalar of a flow sequence", flow(sequence(open(scalar("b"), "#c"))), "[\n  #c\n  b]\n"},
		{"null value", mapping(scalar("a"), null), "a:\n\n#c\n"},
		{"alias", sequence(anchored, alias), "- &x b\n#c\n#d\n- *x\n"},
		{"document", document, "#h\n#c\n#d\n\na: b\n"},
	} {
		encodedTwice(t, row.name, row.node, row.want)

		if strings.Contains(row.want, " \n") {
			t.Errorf("%s: %q has a line that ends on a space", row.name, row.want)
		}
	}
}

// TestContractTheLinesAfterABracketAreWrittenTheSameWhicheverNodeHeldThem:
// the lines between the opening bracket of a flow collection and its
// first entry hold the lines of the collection's OpenComment past the
// first, then what that entry has before it: its head comment, its
// IndicatorComment, for which no indicator is written there, its
// PropertiesComment when it has no property, its OpenComment when it is
// no collection. A collection that has all of them in its OpenComment is
// written the same, and that is how the text is read. Where the collection
// is written in block style, with no bracket, the lines of its OpenComment
// stand between the lines under its indicator or its properties and its
// first entry's head comment, and a tree that has them there is written
// the same. What is read from each text is written the same again.
func TestContractTheLinesAfterABracketAreWrittenTheSameWhicheverNodeHeldThem(t *testing.T) {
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

	// with gives a node its comments: head, indicator, properties, open.
	with := func(node *yaml.Node, head, indicator, properties, open string) *yaml.Node {
		node.HeadComment, node.IndicatorComment = head, indicator
		node.PropertiesComment, node.OpenComment = properties, open

		return node
	}

	tagged := func(node *yaml.Node) *yaml.Node {
		node.Tag = "!t"

		return node
	}

	for _, row := range []struct {
		name  string
		nodes []*yaml.Node
		want  string
	}{
		{
			"the first entry's head comment",
			[]*yaml.Node{
				flow(sequence(with(scalar("b"), "#h", "", "", ""))),
				with(flow(sequence(scalar("b"))), "", "", "", "\n#h"),
			},
			"[\n  #h\n  b]\n",
		},
		{
			"the collection's own and the first entry's head comment",
			[]*yaml.Node{
				with(flow(sequence(with(scalar("b"), "#h", "", "", ""))), "", "", "", "#c\n#d"),
				with(flow(sequence(scalar("b"))), "", "", "", "#c\n#d\n#h"),
			},
			"[ #c\n  #d\n  #h\n  b]\n",
		},
		{
			"the first entry's indicator comment",
			[]*yaml.Node{
				mapping(scalar("a"), with(flow(sequence(with(scalar("b"), "#h", "#i\n#j", "", ""))), "", "", "", "#c")),
				mapping(scalar("a"), with(flow(sequence(scalar("b"))), "", "", "", "#c\n#h\n#i\n#j")),
			},
			"a: [ #c\n  #h\n  #i\n  #j\n  b]\n",
		},
		{
			"the first entry's properties comment, with no property",
			[]*yaml.Node{
				flow(sequence(with(scalar("b"), "", "", "#p\n#q", ""))),
				with(flow(sequence(scalar("b"))), "", "", "", "\n#p\n#q"),
			},
			"[\n  #p\n  #q\n  b]\n",
		},
		{
			"the first entry's open comment, a scalar",
			[]*yaml.Node{
				with(flow(sequence(with(scalar("b"), "", "", "", "#o"))), "", "", "", "#c"),
				with(flow(sequence(scalar("b"))), "", "", "", "#c\n#o"),
			},
			"[ #c\n  #o\n  b]\n",
		},
		{
			"the head comment of a first entry that is a flow sequence",
			[]*yaml.Node{
				flow(sequence(with(flow(sequence(scalar("x"))), "#h", "", "", "#o"))),
				with(flow(sequence(with(flow(sequence(scalar("x"))), "", "", "", "#o"))), "", "", "", "\n#h"),
			},
			"[\n  #h\n  [ #o\n    x]]\n",
		},
		{
			"the head comment of a first key",
			[]*yaml.Node{
				mapping(scalar("a"), with(flow(mapping(with(scalar("b"), "#h", "", "", ""), scalar("c"))), "", "", "", "#c")),
				mapping(scalar("a"), with(flow(mapping(scalar("b"), scalar("c"))), "", "", "", "#c\n#h")),
			},
			"a: { #c\n  #h\n  b: c}\n",
		},
		{
			"the head comment of a first entry that is a pair",
			[]*yaml.Node{
				flow(sequence(with(flow(mapping(scalar("c"), scalar("d"))), "#h", "", "", ""), scalar("e"))),
				with(flow(sequence(flow(mapping(scalar("c"), scalar("d"))), scalar("e"))), "", "", "", "\n#h"),
			},
			"[\n  #h\n  {c: d}, e]\n",
		},
		{
			"a block sequence's open comment",
			[]*yaml.Node{
				mapping(scalar("a"), with(sequence(with(scalar("b"), "#h", "", "", "")), "", "", "", "#c\n#d")),
				mapping(scalar("a"), sequence(with(scalar("b"), "#c\n#d\n#h", "", "", ""))),
			},
			"a:\n  #c\n  #d\n  #h\n  - b\n",
		},
		{
			"a block sequence's open comment, under its indicator's",
			[]*yaml.Node{
				sequence(with(sequence(with(scalar("b"), "#h", "", "", "")), "", "#i\n#j", "", "#c")),
				sequence(with(sequence(with(scalar("b"), "#c\n#h", "", "", "")), "", "#i\n#j", "", "")),
				sequence(with(sequence(scalar("b")), "", "#i\n#j\n#c\n#h", "", "")),
			},
			"- #i\n  #j\n  #c\n  #h\n  - b\n",
		},
		{
			"a block mapping's open comment, under its properties'",
			[]*yaml.Node{
				mapping(scalar("a"), with(tagged(mapping(with(scalar("b"), "#h", "", "", ""), scalar("c"))), "", "", "#p\n#q", "#c")),
				mapping(scalar("a"), with(tagged(mapping(scalar("b"), scalar("c"))), "", "", "#p\n#q\n#c\n#h", "")),
			},
			"a: !t #p\n  #q\n  #c\n  #h\n  b: c\n",
		},
		{
			"a root block sequence's open comment, under its head comment",
			[]*yaml.Node{
				with(sequence(with(scalar("b"), "#e", "", "", "")), "#h", "", "", "#c\n#d"),
				sequence(with(scalar("b"), "#h\n#c\n#d\n#e", "", "", "")),
			},
			"#h\n#c\n#d\n#e\n- b\n",
		},
	} {
		for _, node := range row.nodes {
			encodedTwice(t, row.name, node, row.want)
		}
	}
}

// TestContractAnOpenCommentIsWrittenWhereItStands: the comments between
// the opening bracket of a flow collection and what follows it are
// written where they were read, at the end of the bracket's line and on
// lines of their own under it, in a collection with entries and in one
// with none, and the same again; what is read from the text written has
// the comments the first reading had.
func TestContractAnOpenCommentIsWrittenWhereItStands(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a: [ #c\n  b ]\n":           "a: [ #c\n  b]\n",
		"a: [\n  #c\n  b]\n":         "a: [\n  #c\n  b]\n",
		"a: [ #c\n  #d\n  b]\n":      "a: [ #c\n  #d\n  b]\n",
		"a: { #c\n  b: 1}\n":         "a: { #c\n  b: 1}\n",
		"{\n  #c\n  a: 1}\n":         "{\n  #c\n  a: 1}\n",
		"a: [\n#c\n      #d\n  b]\n": "a: [\n  #c\n  #d\n  b]\n",
		"[ #c\r\n  a]\r\n":           "[ #c\n  a]\n",
		"--- [ #c\n  a]\n":           "[ #c\n  a]\n",
		"[ #c\n  &x a, *x]\n":        "[ #c\n  &x a, *x]\n",
		"[ #c\n  !t a]\n":            "[ #c\n  !t a]\n",
		"[ #c\n  a: b]\n":            "[ #c\n  {a: b}]\n",
		"[ #c\n  ? a\n  : b]\n":      "[ #c\n  {a: b}]\n",
		"[\n  #c\n  : b]\n":          "[\n  #c\n  {null: b}]\n",
		"{\n  #c\n  : b}\n":          "{\n  #c\n  null: b}\n",
		// A collection with no entry.
		"a: [\n  #c\n]\n":          "a: [\n  #c\n  ]\n",
		"a: [ #c\n  #d\n]\n":       "a: [ #c\n  #d\n  ]\n",
		"{ #c\n}\n":                "{ #c\n}\n",
		"- [ #c\n  ]\n- z\n":       "- [ #c\n  ]\n- z\n",
		"- { #c\n  }\n- z\n":       "- { #c\n  }\n- z\n",
		"? [ #c\n  ]\n: v\n":       "? [ #c\n  ]\n: v\n",
		"{[ #c\n  ]: b}\n":         "{? [ #c\n  ] : b}\n",
		"[\n  [\n    #c\n  ]\n]\n": "[[\n    #c\n  ]]\n",
		"a: []\nb: {}\n":           "a: []\nb: {}\n",
		// The collection the bracket opens.
		"[[ #c\n  a]]\n":                         "[[ #c\n    a]]\n",
		"[ #c\n  [ #d\n    a]]\n":                "[ #c\n  [ #d\n    a]]\n",
		"{a: [ #c\n  b]}\n":                      "{a: [ #c\n    b]}\n",
		"? [ #c\n  a]\n: v\n":                    "? [ #c\n  a]\n: v\n",
		"- k:\n    - a\n- [ #c\n    b]\n":        "- k:\n    - a\n- [ #c\n  b]\n",
		"- k:\n    - a\n- [\n    #c\n  ]\n- z\n": "- k:\n    - a\n- [\n  #c\n  ]\n- z\n",
		// Next to the collection's other comments.
		"[ #c\n] #e\n":                   "[ #c\n] #e\n",
		"#h\n[ #c\n  a]\n#f\n":           "#h\n[ #c\n  a]\n#f\n",
		"k: [ #c\n  a] #l\n#f\n\nj: 1\n": "k: [ #c\n  a] #l\n#f\n\nj: 1\n",
		"a: !t [ #c\n  b]\n":             "a: !t [ #c\n  b]\n",
		"a: !t #p\n  [ #c\n    b]\n":     "a: !t #p\n  [ #c\n  b]\n",
		"- #i\n  [ #c\n    b]\n":         "- #i\n  [ #c\n  b]\n",
		"[ #c\n  a, #l\n  #h\n  b]\n":    "[ #c\n  a, #l\n  #h\n  b]\n",
		// Empty lines.
		"[ #c\n\n  #d\n  a]\n":     "[ #c\n\n  #d\n  a]\n",
		"[ #c\n\n\n  #d\n\n  a]\n": "[ #c\n\n  #d\n  a]\n",
		"[\n\n  #c\n  a]\n":        "[\n  #c\n  a]\n",
		"[ #c\n\n  a]\n":           "[ #c\n  a]\n",
	} {
		out := written(t, in, asRead)
		if out != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)

			continue
		}

		if again := written(t, out, asRead); again != out {
			t.Errorf("%q was written as %q, and that as %q", in, out, again)
		}

		if before, after := placesOf(t, in), placesOf(t, out); after != before {
			t.Errorf("%q has the comments %s, and %q, written from it, %s", in, before, out, after)
		}
	}
}

// TestContractAnOpenCommentKeepsItsColumn: an encoder that preserves
// comment indents writes the comment of the opening bracket's line at the
// column it was read at, for a collection with entries and for one with
// none, and pads it as a line comment otherwise.
func TestContractAnOpenCommentKeepsItsColumn(t *testing.T) {
	t.Parallel()

	keepsItsColumn(t, map[string]string{
		"k: [      # c\n  v]\nj: 1 # d\n":      "k: [ # c\n  v]\nj: 1 # d\n",
		"k: [      # c\n  ]\nj: 1   # d\n":     "k: [ # c\n  ]\nj: 1 # d\n",
		"k: {      # c\n  a: v}\n":             "k: { # c\n  a: v}\n",
		"k: [      # c\n  # e\n  v] # t\n":     "k: [ # c\n  # e\n  v] # t\n",
		"- [       # c\n  v]\n- b       # d\n": "- [ # c\n  v]\n- b # d\n",
	})
}

// TestContractACommentBeforeAPairOfAFlowSequenceIsThePairs: the comments
// on lines of their own before a pair that stands in a flow sequence
// without braces, written with a question mark or as a key and its value,
// are the head comment of the pair, as they are of one written in braces,
// and none of its key's. They are written before the brace the pair is
// written with, after the entry before it, and the same again.
func TestContractACommentBeforeAPairOfAFlowSequenceIsThePairs(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]struct{ places, written string }{
		"[b,\n  #c\n  c: d]\n":            {`map H="#c"`, "[b,\n  #c\n  {c: d}]\n"},
		"[b,\n  #c\n  ? c\n  : d]\n":      {`map H="#c"`, "[b,\n  #c\n  {c: d}]\n"},
		"[b,\n  #c\n  : d]\n":             {`map H="#c"`, "[b,\n  #c\n  {null: d}]\n"},
		"[b,\n  #c\n  ? c, e]\n":          {`map H="#c"`, "[b,\n  #c\n  {c: null}, e]\n"},
		"[b,\n  #c\n  {c: d}]\n":          {`map H="#c"`, "[b,\n  #c\n  {c: d}]\n"},
		"[b,\n  #c\n\n  #d\n  c: d]\n":    {`map H="#c\n\n#d"`, "[b,\n  #c\n\n  #d\n  {c: d}]\n"},
		"k: [b, e,\n  #c\n  c: d, f]\n":   {`map H="#c"`, "k: [b, e,\n  #c\n  {c: d}, f]\n"},
		"- [b,\n    #c\n    c: d]\n- z\n": {`map H="#c"`, "- [b,\n  #c\n  {c: d}]\n- z\n"},
	} {
		if got := placesOf(t, in); got != want.places {
			t.Errorf("%q: the comments are %s, want %s", in, got, want.places)
		}

		out := written(t, in, asRead)
		if out != want.written {
			t.Errorf("%q was written as %q, want %q", in, out, want.written)

			continue
		}

		if again := written(t, out, asRead); again != out {
			t.Errorf("%q was written as %q, and that as %q", in, out, again)
		}

		if after := placesOf(t, out); after != want.places {
			t.Errorf("%q, written from %q, has the comments %s, want %s", out, in, after, want.places)
		}
	}
}
