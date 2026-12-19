// What the decoder keeps of the empty lines of its input when it retains
// them, and what the encoder writes for them.

package yaml_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// comments is every comment of the documents in the text, in the order of
// the nodes, each as the node's value, which comment it is, and its text.
func comments(t *testing.T, in string, retain bool) []string {
	t.Helper()

	decoder := yaml.NewDecoder(strings.NewReader(in))
	decoder.SetRetainEmptyLines(retain)

	var (
		found []string
		walk  func(node *yaml.Node)
	)

	walk = func(node *yaml.Node) {
		for _, comment := range []struct{ name, text string }{
			{"head", node.HeadComment}, {"line", node.LineComment}, {"foot", node.FootComment},
		} {
			if comment.text != "" {
				found = append(found, fmt.Sprintf("%s %s %q", node.Value, comment.name, comment.text))
			}
		}

		for _, child := range node.Content {
			walk(child)
		}
	}

	for {
		var document yaml.Node

		err := decoder.Decode(&document)
		if errors.Is(err, io.EOF) {
			return found
		}

		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		walk(&document)
	}
}

// TestContractRetainedEmptyLinesAreLinesOfComments: an empty line between
// two tokens is a line of the comment that stands there, or a comment of
// its own, and a line of blanks is an empty line. An empty line of a scalar
// is its content and no comment: inside a quoted or a plain scalar, inside
// a block scalar, and after a block scalar that keeps its trailing lines.
// A decoder that was not asked keeps none.
func TestContractRetainedEmptyLinesAreLinesOfComments(t *testing.T) {
	t.Parallel()

	rows := []struct {
		in   string
		want []string
	}{
		{"a: 1\n\nb: 2\n", []string{`b head "\x00"`}},
		{"a: 1\n\n\n# c\n\nb: 2\n", []string{`b head "\x00\n\x00\n# c\n\x00"`}},
		{"a: 1 # c\n\nb: 2\n", []string{`1 line "# c"`, `b head "\x00"`}},
		{"a: 1\n \t\n  \nb: 2\n", []string{`b head "\x00\n\x00"`}},
		{"a: 1\r\n\r\nb: 2\r\n", []string{`b head "\x00"`}},
		{"a: 1\r\rb: 2\r", []string{`b head "\x00"`}},
		{"\n\na: 1\n", []string{`a head "\x00\n\x00"`}},
		{"a: 1\n\n\n", []string{`a foot "\x00\n\x00"`}},
		{"a:\n\n  - b\n\n  - c\n", []string{`b head "\x00"`, `c head "\x00"`}},
		{"a: [b,\n\n  c]\n", []string{`c head "\x00"`}},
		{"a: 1\n\n---\n\nb: 2\n", []string{` foot "\x00"`, `b head "\x00"`}},
		{"a: |\n  x\n\n\nb: 2\n", []string{`b head "\x00\n\x00"`}},
		{"a: |-\n  x\n\nb: 2\n", []string{`b head "\x00"`}},
		{"a: >\n  x\n\nb: 2\n", []string{`b head "\x00"`}},
		// The line after a bare dash's comment is no line of that comment,
		// which stays on the dash's line: it is one of the comment after it.
		{"a:\n  - # x\n\n# d\nb: 1\n", []string{` line "# x"`, `b head "\x00\n# d"`}},
		// A comment that the line sets apart from the content before it is
		// that content's only at its indent: before the indent it heads
		// what follows at its column or past it, and is the foot of the
		// entry at its own column otherwise, at the end of the text too.
		{"a:\n  b: 1\n\n  # x\n\nc: 1\n", []string{"b foot \"\\x00\\n# x\\n\\x00\""}},
		{"a:\n  b: 1\n\n# c\n\n  d: 2\n", []string{"d head \"\\x00\\n# c\\n\\x00\""}},
		{"a:\n  b:\n    c: 1\n\n  # x\nd: 1\n", []string{"b foot \"\\x00\\n# x\""}},
		{"a:\n  b: 1\n\n# end\n", []string{"a foot \"\\x00\\n# end\""}},
		{"a:\n  b: 1\n\n# end", []string{"a foot \"\\x00\\n# end\""}},
		// Over a collection's anchor or tag line it stays the collection's:
		// the comment after it goes on to the first entry alone.
		{"- x\n\n- &an\n  - y\n", []string{" head \"\\x00\""}},
		{"- x: 1\n\n\n# c\n- !t\n  y: 2\n", []string{" head \"\\x00\\n\\x00\"", "y head \"# c\""}},
		// Lines of a scalar.
		{"a: |+\n  x\n\n\nb: 2\n", nil},
		{"a: |\n  x\n\n  y\nb: 2\n", nil},
		{"a: >\n  x\n\n  y\nb: 2\n", nil},
		{"a: \"x\n\n  y\"\nb: 'x\n\n  y'\nc: x\n\n  y\n", nil},
		{"a: [\"x\n\n  y\", x\n\n  y]\n", nil},
	}

	for _, row := range rows {
		if got := comments(t, row.in, true); !reflect.DeepEqual(got, row.want) {
			t.Errorf("%q: the comments are %q, want %q", row.in, got, row.want)
		}

		for _, comment := range comments(t, row.in, false) {
			if strings.Contains(comment, `\x00`) {
				t.Errorf("%q: not asked, the decoder kept %q", row.in, comment)
			}
		}
	}
}

// TestContractNoInputHoldsTheEmptyLineCharacter: the character that stands
// for an empty line in a comment is one no input holds, so no comment and
// no scalar of an input is taken for an empty line.
func TestContractNoInputHoldsTheEmptyLineCharacter(t *testing.T) {
	t.Parallel()

	for _, in := range []string{
		"# " + yaml.EmptyLine + "\na: 1\n",
		"#" + yaml.EmptyLine + "\n",
		yaml.EmptyLine + "\na: 1\n",
		"a: 1 # c" + yaml.EmptyLine + "\n",
		"a: \"" + yaml.EmptyLine + "\"\n",
		"a: |\n  " + yaml.EmptyLine + "\n",
	} {
		for _, retain := range []bool{false, true} {
			decoder := yaml.NewDecoder(strings.NewReader(in))
			decoder.SetRetainEmptyLines(retain)

			var document yaml.Node

			if err := decoder.Decode(&document); err == nil || errors.Is(err, io.EOF) {
				t.Errorf("%q, retain %v: read with no error (%v)", in, retain, err)
			}
		}
	}
}

// retained is what an encoder that retains empty lines writes for the parts,
// each a document or lines written outside the encoder's own documents.
func retained(t *testing.T, single bool, parts ...any) string {
	t.Helper()

	var out bytes.Buffer

	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	encoder.SetRetainEmptyLines(true, single)

	for _, part := range parts {
		var err error

		if lines, outside := part.(string); outside {
			err = encoder.WriteOutside(lines)
		} else {
			err = encoder.Encode(part)
		}

		if err != nil {
			t.Fatal(err)
		}
	}

	if err := encoder.Close(); err != nil {
		t.Fatal(err)
	}

	return out.String()
}

// TestContractTheEncoderWritesTheEmptyLinesOfComments: an EmptyLine line of
// a comment is written as an empty line, where the comment is written, and
// one for a run of them when one is asked for, the run being lines of one
// comment or of several. None is written on the line after a block scalar
// that keeps its trailing lines, where it would be read as one more line of
// the scalar. Lines written outside the encoder's documents are held to the
// same, and are the lines its next document follows.
func TestContractTheEncoderWritesTheEmptyLinesOfComments(t *testing.T) {
	t.Parallel()

	const e = yaml.EmptyLine

	text := func(value string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
	}
	block := func(value string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value, Style: yaml.LiteralStyle}
	}
	keyed := func(content ...*yaml.Node) *yaml.Node {
		return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: content}
	}
	with := func(node *yaml.Node, head, foot string) *yaml.Node {
		node.HeadComment, node.FootComment = head, foot

		return node
	}

	rows := []struct {
		name     string
		parts    func() []any
		all, one string
	}{
		{
			"a head",
			func() []any {
				return []any{keyed(text("a"), text("x"), with(text("b"), e, ""), text("y"))}
			},
			"a: x\n\nb: y\n",
			"a: x\n\nb: y\n",
		},
		{
			"a run in one comment",
			func() []any {
				return []any{keyed(text("a"), text("x"), with(text("b"), e+"\n"+e+"\n# c\n"+e+"\n"+e, ""), text("y"))}
			},
			"a: x\n\n\n# c\n\n\nb: y\n",
			"a: x\n\n# c\n\nb: y\n",
		},
		{
			"a run in two comments",
			func() []any {
				return []any{
					keyed(with(text("a"), "", "# f\n"+e), text("x"), with(text("b"), e+"\n# c", ""), text("y")),
				}
			},
			"a: x\n# f\n\n\n# c\nb: y\n",
			"a: x\n# f\n\n# c\nb: y\n",
		},
		{
			"after a scalar that keeps its lines",
			func() []any {
				return []any{keyed(text("a"), block("x\n\n"), with(text("b"), e+"\n"+e+"\n# c\n"+e, ""), text("y"))}
			},
			"a: |+\n  x\n\n# c\n\nb: y\n",
			"a: |+\n  x\n\n# c\n\nb: y\n",
		},
		{
			"after a scalar that keeps none",
			func() []any {
				return []any{keyed(text("a"), block("x\n"), with(text("b"), e+"\n"+e, ""), text("y"))}
			},
			"a: |\n  x\n\n\nb: y\n",
			"a: |\n  x\n\nb: y\n",
		},
		{
			"a comment under an empty line, in a mapping",
			func() []any {
				inner := keyed(with(text("b"), e+"\n# c\n"+e+"\n# d", ""), text("y"))

				return []any{keyed(text("a"), inner)}
			},
			"a:\n\n  # c\n\n  # d\n  b: y\n",
			"a:\n\n  # c\n\n  # d\n  b: y\n",
		},
		{
			"outside, before a document that is a scalar",
			func() []any {
				return []any{"# o", text("x"), "# p\n" + e, text("y")}
			},
			"# o\nx\n# p\n\n---\ny\n",
			"# o\nx\n# p\n\n---\ny\n",
		},
		{
			"outside the documents",
			func() []any {
				return []any{
					e + "\n# o\n" + e,
					with(keyed(text("a"), text("x")), e, ""),
					e,
					keyed(text("b"), block("x\n\n")),
					e + "\n# end\n" + e + "\n" + e,
				}
			},
			"\n# o\n\n\na: x\n\n---\nb: |+\n  x\n\n# end\n\n\n",
			"\n# o\n\na: x\n\n---\nb: |+\n  x\n\n# end\n\n",
		},
	}

	for _, row := range rows {
		if got := retained(t, false, row.parts()...); got != row.all {
			t.Errorf("%s: %q, want %q", row.name, got, row.all)
		}

		if got := retained(t, true, row.parts()...); got != row.one {
			t.Errorf("%s, one for a run: %q, want %q", row.name, got, row.one)
		}
	}
}

// TestContractAnEncoderWritesAnEmptyLineItWasNotAskedToRetain: an encoder
// that writes empty lines of its own still writes an EmptyLine line as one
// empty line.
func TestContractAnEncoderWritesAnEmptyLineItWasNotAskedToRetain(t *testing.T) {
	t.Parallel()

	const e = yaml.EmptyLine

	text := func(value string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
	}

	second := text("b")
	second.HeadComment = e + "\n# c\n" + e + "\n# d"

	document := &yaml.Node{
		Kind:    yaml.MappingNode,
		Tag:     "!!map",
		Content: []*yaml.Node{text("a"), text("x"), second, text("y")},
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

	if want := "a: x\n\n# c\n\n# d\nb: y\n"; out.String() != want {
		t.Errorf("%q, want %q", out.String(), want)
	}
}
