// What the decoder and the encoder do with the comment on the line of a
// question mark in a flow collection, and with the empty line after the
// comment of an indicator's line there.

package yaml_test

import (
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractACommentOnAFlowQuestionMarksLineIsTheKeysUnderIt: in a flow
// collection the comment at the end of the line of a question mark is the
// IndicatorComment of the key that follows it, as in a block mapping, with
// the comments between the two after it; a key that has properties on the
// indicator's line has it as its PropertiesComment. A key that reads as
// nothing has no later line, and has it as its LineComment. A key on the
// indicator's line has its own line comment.
func TestContractACommentOnAFlowQuestionMarksLineIsTheKeysUnderIt(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"{? #c\n  a\n  : b}\n":              `"a" I="#c"`,
		"{? #c\n  #d\n  a\n  : b}\n":        `"a" I="#c\n#d"`,
		"{x: 1, ? #c\n  a\n  : b}\n":        `"a" I="#c"`,
		"{? #c\n  a #d\n  : b}\n":           `"a" L="#d" I="#c"`,
		"{? #c\n  a\n}\n":                   `"a" I="#c"`,
		"{? #c\n  [x]\n  : b}\n":            `seq I="#c"`,
		"{? #c\n  {x: y}\n  : b}\n":         `map I="#c"`,
		"{? #c\n  &x a\n  : b}\n":           `"a" I="#c"`,
		"{&x x: 1, ? #c\n  *x\n  : b}\n":    `"x" I="#c"`,
		"[? #c\n  a\n  : b]\n":              `"a" I="#c"`,
		"[? #c\n  a]\n":                     `"a" I="#c"`,
		"[ ? #c\n    a #d\n]\n":             `"a" L="#d" I="#c"`,
		"[x, ? #c\n  a\n  : b]\n":           `"a" I="#c"`,
		"- {? #c\n   a\n   : b}\n":          `"a" I="#c"`,
		"k: {? #c\n  a\n  : b}\n":           `"a" I="#c"`,
		"{? !t #c\n  a\n  : b}\n":           `"a" P="#c"`,
		"{? #c\n  : b}\n":                   `null L="#c"`,
		"{? #c\n  }\n":                      `null L="#c"`,
		"[? #c\n  ]\n":                      `null L="#c"`,
		"{? #c\n  , b: c}\n":                `null L="#c"`,
		"{? #c\n\n  #d\n  : b}\n":           `null L="#c"; "b" B="#d"`,
		"{? a #c\n  : b}\n":                 `"a" L="#c"`,
		"{\n  ? #k\n  : #v\n  , #y\n}\n":    `null L="#k"; null L="#v" C="#y"`,
		"{\n  #h\n  ? #c\n  a\n  : b\n}\n":  `map O="\n#h"; "a" I="#c"`,
		"{x: 1,\n  #h\n  ? #c\n  a: b\n}\n": `"a" H="#h" I="#c"`,
	} {
		if got := placesOf(t, in); got != want {
			t.Errorf("%q: the comments are %s, want %s", in, got, want)
		}
	}
}

// TestContractAnEmptyLineAfterAFlowIndicatorsCommentIsKept: in a flow
// collection the empty lines between the comment on the line of a question
// mark, or of a value indicator that starts its line, and the comments
// under it are one empty line of the IndicatorComment, as in a block
// mapping; with retained lines it is the line itself.
func TestContractAnEmptyLineAfterAFlowIndicatorsCommentIsKept(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"{? #c\n\n  #d\n  a\n  : b}\n":             `"a" I="#c\n\n#d"`,
		"{? #c\n\n\n  #d\n  a\n  : b}\n":           `"a" I="#c\n\n#d"`,
		"{? #c\n  #d\n\n  #e\n  a\n  : b}\n":       `"a" I="#c\n#d\n\n#e"`,
		"{? a\n  : #c\n\n  #d\n  b}\n":             `"b" I="#c\n\n#d"`,
		"{? a\n  : #c\n  #d\n  b}\n":               `"b" I="#c\n#d"`,
		"[? a\n  : #c\n\n  #d\n  b]\n":             `"b" I="#c\n\n#d"`,
		"? #c\n\n  #d\n  a\n: b\n":                 `"a" I="#c\n\n#d"`,
		"? a\n: #c\n\n  #d\n  b\n":                 `"b" I="#c\n\n#d"`,
		"- {? a #l\n   : #c\n\n   #d\n   b}\n":     `"a" L="#l"; "b" I="#c\n\n#d"`,
		"- ? a #l\n  : #c\n\n    #d\n    b\n":      `"a" L="#l"; "b" I="#c\n\n#d"`,
		"{? [x] : #c\n\n  #d\n  b}\n":              `"b" I="#c\n\n#d"`,
		"{? #c\n\n  #d\n  a\n  : #e\n\n  #f\n  b}": `"a" I="#c\n\n#d"; "b" I="#e\n\n#f"`,
	} {
		if got := placesOf(t, in); got != want {
			t.Errorf("%q: the comments are %s, want %s", in, got, want)
		}
	}
}

// TestContractAFlowKeyWithAnIndicatorCommentKeepsItsQuestionMark: a key of
// a flow mapping that has an IndicatorComment is written after a question
// mark, the first line of the comment at the end of the indicator's line,
// its lines after the first under it, and the key on the line under them;
// its value indicator follows the key on its line, or starts the next one
// when a comment stands between the two. What is written reads back and is
// written the same.
func TestContractAFlowKeyWithAnIndicatorCommentKeepsItsQuestionMark(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"{? #c\n  a\n  : b}\n":                       "{? #c\n  a : b}\n",
		"{? #c\n  #d\n  a\n  : b}\n":                 "{? #c\n  #d\n  a : b}\n",
		"{? #c\n\n  #d\n  a\n  : b}\n":               "{? #c\n\n  #d\n  a : b}\n",
		"{x: 1, ? #c\n  a\n  : b}\n":                 "{x: 1, ? #c\n  a : b}\n",
		"{? #c\n  a #d\n  : b}\n":                    "{? #c\n  a #d\n  : b}\n",
		"{? #c\n  a #d\n  : #e\n  b}\n":              "{? #c\n  a #d\n  : #e\n  b}\n",
		"{? #c\n  a\n  : #e\n  b}\n":                 "{? #c\n  a\n  : #e\n  b}\n",
		"{? #c\n  a\n}\n":                            "{? #c\n  a : null}\n",
		"{? #c\n  [x]\n  : b}\n":                     "{? #c\n  [x] : b}\n",
		"{? #c\n  {x: y}\n  : b}\n":                  "{? #c\n  {x: y} : b}\n",
		"{? #c\n  &x a\n  : b}\n":                    "{? #c\n  &x a : b}\n",
		"[? #c\n  a\n  : b]\n":                       "[{? #c\n    a : b}]\n",
		"[ ? #c\n    a #d\n]\n":                      "[{? #c\n    a #d\n    : null}]\n",
		"- {? #c\n   a\n   : b}\n":                   "- {? #c\n  a : b}\n",
		"k: {? #c\n  a\n  : b}\n":                    "k: {? #c\n  a : b}\n",
		"{\n  #h\n  ? #c\n  a\n  : b\n}\n":           "{\n  #h\n  ? #c\n  a : b}\n",
		"{x: 1,\n  #h\n  ? #c\n  a: b\n}\n":          "{x: 1,\n  #h\n  ? #c\n  a : b}\n",
		"{? a #l\n  : #c\n\n  #d\n  b}\n":            "{? a #l\n  : #c\n\n  #d\n  b}\n",
		"{? #c\n\n  #d\n  a\n  : #e\n\n  #f\n  b}\n": "{? #c\n\n  #d\n  a\n  : #e\n\n  #f\n  b}\n",
	} {
		out := reencode(t, in)
		if out != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)

			continue
		}

		if again := reencode(t, out); again != want {
			t.Errorf("%q was written as %q, and that as %q", in, out, again)
		}
	}
}

// TestContractAHandBuiltFlowKeysIndicatorCommentIsWrittenOnce: the
// IndicatorComment of a key of a flow mapping built by hand is written
// after the key's question mark. A comment with no first line needs no
// indicator: its lines are written before the key, on lines of their own.
func TestContractAHandBuiltFlowKeysIndicatorCommentIsWrittenOnce(t *testing.T) {
	t.Parallel()

	scalar := func(value string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Value: value}
	}

	null := func() *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"}
	}

	flow := func(content ...*yaml.Node) *yaml.Node {
		return &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle, Content: content}
	}

	indicated := func(node *yaml.Node, comment string) *yaml.Node {
		node.IndicatorComment = comment

		return node
	}

	lined := func(node *yaml.Node, comment string) *yaml.Node {
		node.LineComment = comment

		return node
	}

	for _, row := range []struct {
		name string
		node *yaml.Node
		want string
	}{
		{"key", flow(indicated(scalar("a"), "#c"), scalar("b")), "{? #c\n  a : b}\n"},
		{"lines under", flow(indicated(scalar("a"), "#c\n#d"), scalar("b")), "{? #c\n  #d\n  a : b}\n"},
		{"later key", flow(scalar("x"), scalar("y"), indicated(scalar("a"), "#c"), scalar("b")), "{x: y, ? #c\n  a : b}\n"},
		{
			"key with a line comment",
			flow(lined(indicated(scalar("a"), "#c"), "#l"), scalar("b")),
			"{? #c\n  a #l\n  : b}\n",
		},
		{
			"key and value",
			flow(indicated(scalar("a"), "#c"), indicated(scalar("b"), "#d")),
			"{? #c\n  a\n  : #d\n  b}\n",
		},
		{"none on the line", flow(indicated(scalar("a"), "\n#c"), scalar("b")), "{\n  #c\n  a: b}\n"},
		{"null key", flow(indicated(null(), "#c"), scalar("b")), "{? #c\n  null : b}\n"},
	} {
		encodedTwice(t, row.name, row.node, row.want)
	}
}
