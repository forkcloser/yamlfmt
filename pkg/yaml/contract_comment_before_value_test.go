// What the decoder and the encoder do with the comments on lines of their
// own between an explicit key and a value indicator that starts its line.

package yaml_test

import (
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractACommentBeforeAValueIndicatorIsItsValues: the comments
// between a key and a value indicator that starts its line are the value's
// IndicatorHeadComment, B below, whatever the key and the value: a value
// with content, which had them as its head comment with those after the
// indicator, a block collection, which left them to its first entry, and a
// value that reads as nothing, whose key had them as its foot. Those after
// the indicator are no part of them. At a column inside a key that is a
// block collection they are that collection's, as between its entries.
func TestContractACommentBeforeAValueIndicatorIsItsValues(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"? [a]\n#h\n: b\n":                 `"b" B="#h"`,
		"? [a]\n  #h\n: b\n":               `"b" B="#h"`,
		"? |\n  a\n#h\n: b\n":              `"b" B="#h"`,
		"? [a]\n#h\n:\n  - b\n":            `seq B="#h"`,
		"? [a]\n#h\n:\n- b\n":              `seq B="#h"`,
		"? [a]\n#h\n: - b\n":               `seq B="#h"`,
		"? [a]\n#h\n:\n  b: c\n":           `map B="#h"`,
		"? [a]\n#h\n: &x\n  - b\n":         `seq B="#h"`,
		"? [a]\n#h\n:\n  &x\n  - b\n":      `seq B="#h"`,
		"? [a]\n#h\n\n#i\n:\n  - b\n":      `seq B="#h\n\n#i"`,
		"? [a]\n#h\n:\nc: d\n":             `null B="#h"`,
		"? [a]\n#h\n:\n":                   `null B="#h"`,
		"- ? [a]\n  #h\n  :\n    - b\n":    `seq B="#h"`,
		"k:\n  ? [a]\n  #h\n  :\n  c: d\n": `null B="#h"`,
		"? a: b\n#h\n:\n  - c\n":           `seq B="#h"`,
		"? a\n#h\n: b\n":                   `"b" B="#h"`,
		"? [a]\n#h\n:\n  #i\n  b\n":        `"b" B="#h" I="\n#i"`,
		"? [a]\n#h\n: #i\n  #j\n  b\n":     `"b" B="#h" I="#i\n#j"`,
		"{a\n  #h\n  : b}\n":               `"b" B="#h"`,
		"{? [a]\n  #h\n  :\n}\n":           `null B="#h"`,
		"[a,\n  ? b\n  #h\n  : c]\n":       `"c" B="#h"`,
		"[a]:\n  #h\n  b\n":                `"b" H="#h"`,
		"{[a]:\n  #h\n  b}\n":              `"b" H="#h"`,
		"{? [a] :\n  #h\n  b}\n":           `"b" H="#h"`,
		"? a: b\n  #h\n:\n  - c\n":         `"a" F="#h"`,
		"? - a\n  #h\n: b\n":               `"a" F="#h"`,
	} {
		if got := placesOf(t, in); got != want {
			t.Errorf("%q: the comments are %s, want %s", in, got, want)
		}
	}
}

// TestContractACommentBeforeAValueIndicatorStaysThere: such a comment is
// written where it stands, before the indicator, at its column, and its key
// keeps its question mark, whatever the key and the value: the form
// without one has no such place. A comment after the indicator stays after
// it, one under the line of a key written without a question mark too,
// when the key takes one. The text is written the same again.
func TestContractACommentBeforeAValueIndicatorStaysThere(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"? [a]\n#h\n: b\nc: d\n":           "? [a]\n#h\n: b\nc: d\n",
		"? [a]\n  #h\n: b\n":               "? [a]\n#h\n: b\n",
		"? |\n  a\n#h\n: b\n":              "? |\n  a\n#h\n: b\n",
		"? |\n  a\n#h\n: &x\n  - v\n":      "? |\n  a\n#h\n: &x\n  - v\n",
		"? [a, b]\n#h\n: |\n  c\nd: e\n":   "? [a, b]\n#h\n: |\n  c\nd: e\n",
		"? a: b\n#h\n: c\nd: e\n":          "? a: b\n#h\n: c\nd: e\n",
		"? [a]\n#h\n:\n  - b\n":            "? [a]\n#h\n: - b\n",
		"? [a]\n#h\n:\n  b: c\n":           "? [a]\n#h\n: b: c\n",
		"? [a]\n#h\n:\nc: d\n":             "? [a]\n#h\n:\nc: d\n",
		"? [a]\n#h\n:\n":                   "? [a]\n#h\n:\n",
		"? [a]\n#h\n\n#i\n: b\n":           "? [a]\n#h\n\n#i\n: b\n",
		"? [a]\n#h\n: #c\n  b\n":           "? [a]\n#h\n: #c\n  b\n",
		"- ? [a]\n  #h\n  : b\n- c\n":      "- ? [a]\n  #h\n  : b\n- c\n",
		"k:\n  ? [a]\n  #h\n  : b\nc: d\n": "k:\n  ? [a]\n  #h\n  : b\nc: d\n",
		"k:\n  ? [a]\n  #h\n  :\nc: d\n":   "k:\n  ? [a]\n  #h\n  :\nc: d\n",
		"? a\n#h\n: b\n":                   "? a\n#h\n: b\n",
		"? a\n#h\n:\n  - b\n":              "? a\n#h\n: - b\n",
		"? a\n#h\n:\nc: d\n":               "? a\n#h\n:\nc: d\n",
		"? a\n#h\n: b: c\n":                "? a\n#h\n: b: c\n",
		"? a\n#h\n:\n? b\n":                "? a\n#h\n:\nb:\n",
		"? a\n#h\n:\n":                     "? a\n#h\n:\n",
		"? a #k\n#h\n: - b\n":              "? a #k\n#h\n: - b\n",
		"? a\n#h\n: &x\n  - b\n":           "? a\n#h\n: &x\n  - b\n",
		"? [a]\n#h\n:\n  #i\n  b\n":        "? [a]\n#h\n:\n  #i\n  b\n",
		"? [a]\n:\n  #i\n  b\n":            "? [a]\n:\n  #i\n  b\n",
		"[a]:\n  #i\n  b\n":                "? [a]\n:\n  #i\n  b\n",
		"[a]: #k\n  #i\n  b\n":             "? [a] #k\n:\n  #i\n  b\n",
		"[a]:\n  #i\n  - b\n":              "? [a]\n:\n  #i\n  - b\n",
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

// TestContractACommentBeforeAFlowValueIndicatorStaysThere: so in a flow
// mapping. Such a comment is written before the indicator, at the column
// of the mapping's entries, after the key's line comment, its key after a
// question mark, and the value follows the indicator on its line. One
// after an indicator that starts its line, and one on the line of the
// indicator of a key written with a question mark, is the value's
// indicator comment, written after it, the indicator on a line of its
// own; so is the indicator after a key's line comment, which ends the
// key's line. One on a line of its own after an indicator on its key's
// line is the value's head comment, and the indicator stays on that line.
func TestContractACommentBeforeAFlowValueIndicatorStaysThere(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"{? [a] #k\n#h\n: b}\n":          "{? [a] #k\n  #h\n  : b}\n",
		"{? [a] #k\n#h\n:\n  null}\n":    "{? [a] #k\n  #h\n  : null}\n",
		"{? [a]\n#h\n: b, c: d}\n":       "{? [a]\n  #h\n  : b, c: d}\n",
		"{? [a]\n#h\n\n#i\n: b}\n":       "{? [a]\n  #h\n\n  #i\n  : b}\n",
		"[{? [a] #k\n  #h\n  : b}, c]\n": "[{? [a] #k\n    #h\n    : b}, c]\n",
		"{? [a]\n#h\n:\n  #i\n  b}\n":    "{? [a]\n  #h\n  :\n  #i\n  b}\n",
		"{? [a] :\n  #i\n  b}\n":         "{? [a] :\n  #i\n  b}\n",
		"{? [a] : #i\n  b}\n":            "{? [a]\n  : #i\n  b}\n",
		"{? &x #p\n  k #l\n  : v}\n":     "{? &x #p\n  k #l\n  : v}\n",
		"{a\n  #h\n  : b}\n":             "{? a\n  #h\n  : b}\n",
		"{a\n  #h\n  :\n}\n":             "{? a\n  #h\n  : null}\n",
		"{[a] :\n  #i\n  b}\n":           "{? [a] :\n  #i\n  b}\n",
		"{? [a]\n  :\n  #i\n  b}\n":      "{? [a]\n  :\n  #i\n  b}\n",
	} {
		if got := placesOf(t, in); got != placesOf(t, want) {
			t.Errorf("%q: the comments are %s, written they are %s", in, got, placesOf(t, want))
		}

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

// TestContractACommentBeforeAValueIndicatorInATreeMadeByHand: the
// IndicatorHeadComment of a value built by hand is written before the value
// indicator, its key after a question mark, whatever the key and the value;
// its head comment is written after the indicator, as a first entry's is,
// where it is read as the indicator's comment.
func TestContractACommentBeforeAValueIndicatorInATreeMadeByHand(t *testing.T) {
	t.Parallel()

	var (
		scalar  = func(value string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Value: value} }
		before  = func(node *yaml.Node, text string) *yaml.Node { node.IndicatorHeadComment = text; return node }
		headed  = func(node *yaml.Node, head string) *yaml.Node { node.HeadComment = head; return node }
		flowKey = func() *yaml.Node {
			return &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle, Content: []*yaml.Node{scalar("k")}}
		}
		sequence = func(content ...*yaml.Node) *yaml.Node {
			return &yaml.Node{Kind: yaml.SequenceNode, Content: content}
		}
		mapping = func(content ...*yaml.Node) *yaml.Node {
			return &yaml.Node{Kind: yaml.MappingNode, Content: content}
		}
		null = func() *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"} }
	)

	encodedTwice(t, "a scalar", mapping(flowKey(), before(scalar("v"), "#b")), "? [k]\n#b\n: v\n")
	encodedTwice(t, "a block sequence", mapping(flowKey(), before(sequence(scalar("v")), "#b")), "? [k]\n#b\n: - v\n")
	encodedTwice(t, "nothing", mapping(flowKey(), before(null(), "#b"), scalar("y"), scalar("z")),
		"? [k]\n#b\n:\ny: z\n")
	encodedTwice(t, "under a dash",
		sequence(mapping(flowKey(), before(scalar("v"), "#b")), scalar("z")), "- ? [k]\n  #b\n  : v\n- z\n")

	flow := mapping(flowKey(), before(scalar("v"), "#b"))
	flow.Style = yaml.FlowStyle
	encodedTwice(t, "in a flow mapping", flow, "{? [k]\n  #b\n  : v}\n")
	encodedTwice(t, "a key that takes no question mark without it",
		mapping(scalar("k"), before(scalar("v"), "#b")), "? k\n#b\n: v\n")
	encodedTwice(t, "with a head comment",
		mapping(flowKey(), headed(before(scalar("v"), "#b"), "#h")), "? [k]\n#b\n:\n  #h\n  v\n")

	// The head comment alone.
	encodedTwice(t, "a scalar's head", mapping(flowKey(), headed(scalar("v"), "#h")), "? [k]\n:\n  #h\n  v\n")
	encodedTwice(t, "a block sequence's head",
		mapping(flowKey(), headed(sequence(scalar("v")), "#h")), "? [k]\n:\n  #h\n  - v\n")
	encodedTwice(t, "a first entry's head",
		mapping(flowKey(), sequence(headed(scalar("v"), "#h"))), "? [k]\n:\n  #h\n  - v\n")

	flow = mapping(flowKey(), headed(scalar("v"), "#h"))
	flow.Style = yaml.FlowStyle
	encodedTwice(t, "a head in a flow mapping", flow, "{? [k] :\n  #h\n  v}\n")
	encodedTwice(t, "a head after a key written without a question mark",
		mapping(scalar("k"), headed(scalar("v"), "#h")), "k:\n  #h\n  v\n")
}

// TestContractACommentBeforeAValueIndicatorWhereNoneIsWritten: a node that
// is no mapping's value has no value indicator before it. Its
// IndicatorHeadComment is written on lines of their own before it, before
// its head comment, whatever the node: at the root of a document, on an
// entry of a block or a flow sequence, and on a key. So is that of a value
// read from a text and put at another place.
func TestContractACommentBeforeAValueIndicatorWhereNoneIsWritten(t *testing.T) {
	t.Parallel()

	var (
		scalar = func(value string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Value: value} }
		node   = func(kind yaml.Kind, style yaml.Style, content ...*yaml.Node) *yaml.Node {
			return &yaml.Node{Kind: kind, Style: style, Content: content}
		}
		before = func(node *yaml.Node, comments ...string) *yaml.Node {
			node.IndicatorHeadComment = comments[0]

			if len(comments) > 1 {
				node.HeadComment, node.IndicatorComment = comments[1], comments[2]
			}

			return node
		}
		entries = func() []*yaml.Node {
			return []*yaml.Node{
				scalar("v"),
				node(yaml.SequenceNode, 0, scalar("v")),
				node(yaml.MappingNode, 0, scalar("v"), scalar("w")),
				node(yaml.SequenceNode, yaml.FlowStyle, scalar("v")),
			}
		}
	)

	for index, want := range []string{"#b\nv\n", "#b\n- v\n", "#b\nv: w\n", "#b\n[v]\n"} {
		encodedTwice(t, "the root", before(entries()[index], "#b"), want)
	}

	for index, want := range []string{
		"- x\n#b\n- v\n", "- x\n#b\n- - v\n", "- x\n#b\n- v: w\n", "- x\n#b\n- [v]\n",
	} {
		encodedTwice(t, "an entry of a block sequence",
			node(yaml.SequenceNode, 0, scalar("x"), before(entries()[index], "#b")), want)
	}

	for index, want := range []string{
		"[x,\n  #b\n  v]\n", "[x,\n  #b\n  [v]]\n", "[x,\n  #b\n  {v: w}]\n", "[x,\n  #b\n  [v]]\n",
	} {
		encodedTwice(t, "an entry of a flow sequence",
			node(yaml.SequenceNode, yaml.FlowStyle, scalar("x"), before(entries()[index], "#b")), want)
	}

	for index, want := range []string{
		"x: y\n#b\nv: z\n", "x: y\n#b\n? - v\n: z\n", "x: y\n#b\n? v: w\n: z\n", "x: y\n#b\n? [v]\n: z\n",
	} {
		encodedTwice(t, "a key of a block mapping",
			node(yaml.MappingNode, 0, scalar("x"), scalar("y"), before(entries()[index], "#b"), scalar("z")), want)
	}

	encodedTwice(t, "a key of a flow mapping",
		node(yaml.MappingNode, yaml.FlowStyle, scalar("x"), scalar("y"), before(scalar("v"), "#b"), scalar("z")),
		"{x: y,\n  #b\n  v: z}\n")

	// Before the head comment, and the indicator's after its indicator.
	encodedTwice(t, "with the others on an entry",
		node(yaml.SequenceNode, 0, scalar("x"), before(scalar("v"), "#b\n\n#c", "#h", "#i\n#j")),
		"- x\n#b\n\n#c\n#h\n- #i\n  #j\n  v\n")
	encodedTwice(t, "with the others at the root", before(scalar("v"), "#b", "#h", "\n#i"), "#b\n#h\n#i\nv\n")

	for in, want := range map[string]string{
		"? k\n#b\n: v\n":      "- x\n#b\n- v\n",
		"{k\n  #b\n  : v}\n":  "- x\n#b\n- v\n",
		"? k\n#b\n:\n  - v\n": "- x\n#b\n- - v\n",
	} {
		var document yaml.Node
		if err := yaml.Unmarshal([]byte(in), &document); err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		value := document.Content[0].Content[1]
		if got := encoded(t, node(yaml.SequenceNode, 0, scalar("x"), value)); got != want {
			t.Errorf("%q: its value as an entry is written %q, want %q", in, got, want)
		}
	}
}

// TestContractAKeysLineCommentCrossesNoIndicator: the line comment of a key
// that is a block collection, whose last line is its last entry's, is
// written on a line of its own under that line, at the column of the
// key's entries, where it is read as the foot of that entry, the key's
// side; then the comments before the value indicator; then the indicator
// and its comment. A key with nothing in it is written in brackets, with
// its line comment after them, on its line.
func TestContractAKeysLineCommentCrossesNoIndicator(t *testing.T) {
	t.Parallel()

	var (
		scalar   = func(value string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Value: value} }
		sequence = func(line string, content ...*yaml.Node) *yaml.Node {
			return &yaml.Node{Kind: yaml.SequenceNode, LineComment: line, Content: content}
		}
		mapping = func(line string, content ...*yaml.Node) *yaml.Node {
			return &yaml.Node{Kind: yaml.MappingNode, LineComment: line, Content: content}
		}
		value = func(before, indicator string) *yaml.Node {
			node := scalar("v")
			node.IndicatorHeadComment, node.IndicatorComment = before, indicator

			return node
		}
		null = func(before string) *yaml.Node {
			return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", IndicatorHeadComment: before}
		}
	)

	encodedTwice(t, "a sequence", mapping("", sequence("#k", scalar("a")), value("", "")), "? - a\n  #k\n: v\n")
	encodedTwice(t, "a mapping", mapping("", mapping("#k", scalar("a"), scalar("b")), value("", "")),
		"? a: b\n  #k\n: v\n")
	encodedTwice(t, "with a comment before the indicator and one on its line",
		mapping("", sequence("#k", scalar("a")), value("#h", "#i")), "? - a\n  #k\n#h\n: #i\n  v\n")
	encodedTwice(t, "before nothing", mapping("", sequence("#k", scalar("a")), null("#h"), scalar("y"), scalar("z")),
		"? - a\n  #k\n#h\n:\ny: z\n")
	encodedTwice(t, "under a dash",
		sequence("", mapping("", sequence("#k", scalar("a"), scalar("b")), value("#h", "")), scalar("z")),
		"- ? - a\n    - b\n    #k\n  #h\n  : v\n- z\n")
	encodedTwice(t, "with nothing in it", mapping("", sequence("#k"), value("", "#i")), "? [] #k\n: #i\n  v\n")
}
