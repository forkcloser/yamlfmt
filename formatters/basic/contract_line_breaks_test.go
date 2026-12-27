// What retaining line breaks keeps of the empty lines of a file, and what
// it leaves alone.

package basic_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/internal/judge"
	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractRetainLineBreaksKeepsItsOwnMarkAsText: no text of a document
// stands for an empty line. A document that holds the comment empty lines
// were once marked with, as a comment or in a scalar, keeps it, and its
// empty lines are retained.
func TestContractRetainLineBreaksKeepsItsOwnMarkAsText(t *testing.T) {
	t.Parallel()

	const mark = "#magic___^_^___line"

	documents := []string{
		"a: 1\n" + mark + " is the user's own comment\nb: 2\n",
		"a: 1\n\n" + mark + "\n\nb: 2\n",
		"a: |\n  " + mark + "\n  x\n\nb: 2\n",
		"a: 1 " + mark + "\n\nb: 2\n",
		// The text with more after it, the way a longer mark would be made.
		mark + "_\n\n" + mark + "__ x\n\n" + mark + "\na: 1\n",
	}

	for _, option := range []string{"retain_line_breaks", "retain_line_breaks_single"} {
		f := formatter(t, map[string]any{option: true})

		for _, document := range documents {
			out, err := f.Format([]byte(document))
			if err != nil {
				t.Fatalf("%s: %q: %v", option, document, err)
			}

			if string(out) != document {
				t.Errorf("%s: %q was written as %q", option, document, out)
			}
		}
	}
}

// TestContractRetainLineBreaksKeepsTheFinalLineBreak: a file that ends with
// a line break is read as one that does, whichever line ending it has and
// whichever is configured, and one that does not as one that does not: a
// block scalar that ends the file keeps its final line break, or its lack
// of one, and reads back as it read before.
func TestContractRetainLineBreaksKeepsTheFinalLineBreak(t *testing.T) {
	t.Parallel()

	documents := []string{
		"a: |\n  text\n",
		"a: |-\n  text\n",
		"a: |+\n  text\n\n",
		"a: >\n  folded\n",
		"- >-\n  folded\n",
		"a: |-\n  text",
		"a: 1\n\nb: |\n  text\n",
	}

	for _, option := range []string{"retain_line_breaks", "retain_line_breaks_single"} {
		for _, ending := range []string{"lf", "crlf"} {
			f := formatter(t, map[string]any{option: true, "line_ending": ending})

			for _, document := range documents {
				for _, input := range []string{document, strings.ReplaceAll(document, "\n", "\r\n")} {
					meant, err := judge.Decode([]byte(input))
					if err != nil {
						t.Fatalf("%q: %v", input, err)
					}

					out, err := f.Format([]byte(input))
					if err != nil {
						t.Fatalf("%s, %s: %q: %v", option, ending, input, err)
					}

					if read, err := judge.Decode(out); err != nil || !reflect.DeepEqual(read, meant) {
						t.Errorf("%s, %s: %q was written as %q, which reads back as %#v (%v), want %#v",
							option, ending, input, out, read, err, meant)
					}
				}
			}
		}
	}

	out, err := formatter(
		t,
		map[string]any{"retain_line_breaks": true, "line_ending": "crlf"},
	).Format([]byte("a: |\n  text\n"))
	if err != nil || string(out) != "a: |\r\n  text\r\n" {
		t.Errorf("a file with LF endings under crlf: %q (%v)", out, err)
	}
}

// TestContractRetainLineBreaksSingleKeepsOneEmptyLineOfAGroup: empty lines
// that a comment, a dash or a key parts in the input are next to each
// other in the output where the formatter writes that comment or that
// value somewhere else. With retain_line_breaks_single they are one group
// there, written as one empty line, in a document that holds what it
// held. Empty lines that stay apart are each kept, and those of a block
// scalar's content are kept as they are; with retain_line_breaks alone
// every empty line is kept.
func TestContractRetainLineBreaksSingleKeepsOneEmptyLineOfAGroup(t *testing.T) {
	t.Parallel()

	single := formatter(t, map[string]any{"retain_line_breaks_single": true})

	for _, document := range []string{
		"- a\n\n-\n\n  # c\n  b\n",
		"x: 1\n\n?\n    \n  # c1\n  y\n:\n",
		"x: 1\n\n? # c1\n\n  # c2\n  y # c3\n",
		"[!!str # c1\n\n  &y # c2\n\n\n  v\n]\n",
	} {
		meant, err := judge.Decode([]byte(document))
		if err != nil {
			t.Fatalf("%q: %v", document, err)
		}

		out, err := single.Format([]byte(document))
		if err != nil {
			t.Fatalf("%q: %v", document, err)
		}

		if strings.Contains(string(out), "\n\n\n") {
			t.Errorf("%q was written as %q, with two empty lines in a row", document, out)
		}

		if read, err := judge.Decode(out); err != nil || !reflect.DeepEqual(read, meant) {
			t.Errorf("%q was written as %q, which reads back as %#v (%v), want %#v", document, out, read, err, meant)
		}
	}

	for document, want := range map[string]string{
		"a: 1\n\nb: 2\n\nc: 3\n":           "a: 1\n\nb: 2\n\nc: 3\n",
		"a: 1\n\n\n\nb: 2\n":               "a: 1\n\nb: 2\n",
		"a: |\n  x\n\n\n  y\n\n\nb: 1\n":   "a: |\n  x\n\n\n  y\n\nb: 1\n",
		"a: 1\n\n# c\n\n\nb: 2\n\n\n# d\n": "a: 1\n\n# c\n\nb: 2\n\n# d\n",
	} {
		out, err := single.Format([]byte(document))
		if err != nil {
			t.Fatalf("%q: %v", document, err)
		}

		if string(out) != want {
			t.Errorf("%q was written as %q, want %q", document, out, want)
		}
	}

	every := formatter(t, map[string]any{"retain_line_breaks": true})

	for _, document := range []string{
		"a: 1\n\n\nb: 2\n",
		"a: 1\n\n# c\n\n\nb: 2\n",
	} {
		out, err := every.Format([]byte(document))
		if err != nil {
			t.Fatalf("%q: %v", document, err)
		}

		if string(out) != document {
			t.Errorf("retain_line_breaks: %q was written as %q", document, out)
		}
	}
}

// TestContractRetainLineBreaksKeepsTheEmptyLineBetweenAKeyAndItsValue: the
// empty line between a key and a value written on the key's line goes
// through the formatter as the value's comment, which has no line of its
// own there. It is kept when another empty line follows the value: both
// are written with retain_line_breaks, and not two in a row with
// retain_line_breaks_single, in a text that is written the same again.
func TestContractRetainLineBreaksKeepsTheEmptyLineBetweenAKeyAndItsValue(t *testing.T) {
	t.Parallel()

	for _, document := range []string{
		"a:\n\n  v\n\nb: 1\n",
		"a:\n\n  [v]\n\nb: 1\n",
		"- a:\n\n    v\n\n  b: 1\n",
	} {
		for _, option := range []string{"retain_line_breaks", "retain_line_breaks_single"} {
			f := formatter(t, map[string]any{option: true})

			out, err := f.Format([]byte(document))
			if err != nil {
				t.Fatalf("%s: %q: %v", option, document, err)
			}

			empty := 0

			for line := range strings.SplitSeq(strings.TrimSuffix(string(out), "\n"), "\n") {
				if line == "" {
					empty++
				}
			}

			switch {
			case option == "retain_line_breaks" && empty != 2:
				t.Errorf("%s: %q was written as %q, with %d empty lines, want 2", option, document, out, empty)
			case option == "retain_line_breaks_single" && (empty == 0 || strings.Contains(string(out), "\n\n\n")):
				t.Errorf("%s: %q was written as %q", option, document, out)
			}

			if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", option, document, out, again, err)
			}
		}
	}
}

// TestContractRetainLineBreaksKeepsTheEmptyLinesBetweenTokens: an empty
// line that no scalar holds comes back where it was, whatever stands around
// it: keys, items, comments, markers, the lines of a flow collection, the
// start and the end of the file, and a file with no document. A line of
// blanks is an empty line, whichever break ends it. With one line kept for
// a run, a run comes back as one line.
func TestContractRetainLineBreaksKeepsTheEmptyLinesBetweenTokens(t *testing.T) {
	t.Parallel()

	rows := []struct{ in, all, single string }{
		{
			"\n\n# top\n\n\na: 1\n\n\n# over b\nb:\n\n  c: 2\n\n\n  d:\n\n    - x\n\n\n    - y\n\n# foot\n\n",
			"\n\n# top\n\n\na: 1\n\n\n# over b\nb:\n\n  c: 2\n\n\n  d:\n\n    - x\n\n\n    - y\n\n# foot\n\n",
			"\n# top\n\na: 1\n\n# over b\nb:\n\n  c: 2\n\n  d:\n\n    - x\n\n    - y\n\n# foot\n\n",
		},
		{"a: 1 # line\n\n\nb: 2\n", "a: 1 # line\n\n\nb: 2\n", "a: 1 # line\n\nb: 2\n"},
		{"a:\n\n\n  b: 1\n", "a:\n\n\n  b: 1\n", "a:\n\n  b: 1\n"},
		// Around a comment that is indented, which stays at its indent.
		{"a:\n\n  # c\n\n  b: 1\n", "a:\n\n  # c\n\n  b: 1\n", "a:\n\n  # c\n\n  b: 1\n"},
		{"a:\n  b: 1\n  # foot\nc: 2\n", "a:\n  b: 1\n  # foot\nc: 2\n", "a:\n  b: 1\n  # foot\nc: 2\n"},
		{"a:\n  b: 1\n\n  # foot\n\nc: 2\n", "a:\n  b: 1\n\n  # foot\n\nc: 2\n", "a:\n  b: 1\n\n  # foot\n\nc: 2\n"},
		{
			"a:\n  - b\n  # foot\n\n# head\nc: 1\n",
			"a:\n  - b\n  # foot\n\n# head\nc: 1\n",
			"a:\n  - b\n  # foot\n\n# head\nc: 1\n",
		},
		{"a:\n  - 1\n\n\n  - 2\n\nb: 3\n", "a:\n  - 1\n\n\n  - 2\n\nb: 3\n", "a:\n  - 1\n\n  - 2\n\nb: 3\n"},
		{"-\n\n  a: 1\n", "-\n\n  a: 1\n", "-\n\n  a: 1\n"},
		{"a: [1,\n\n\n  2]\n\nb: 3\n", "a: [1,\n\n\n  2]\n\nb: 3\n", "a: [1,\n\n  2]\n\nb: 3\n"},
		{"a: {x: 1,\n\n  y: 2}\n\nb: 3\n", "a: {x: 1,\n\n  y: 2}\n\nb: 3\n", "a: {x: 1,\n\n  y: 2}\n\nb: 3\n"},
		{"a: [\n\n  x]\nb: 1\n", "a: [\n\n  x]\nb: 1\n", "a: [\n\n  x]\nb: 1\n"},
		{"a: {\n\n\n  x: 1}\nb: 1\n", "a: {\n\n\n  x: 1}\nb: 1\n", "a: {\n\n  x: 1}\nb: 1\n"},
		{"a: 'x'\n\n\nb: \"y\"\n\n\nc: z\n", "a: 'x'\n\n\nb: \"y\"\n\n\nc: z\n", "a: 'x'\n\nb: \"y\"\n\nc: z\n"},
		// After a block scalar that does not keep them, the lines are not
		// the scalar's.
		{"a: |\n  x\n\n\nb: 2\n", "a: |\n  x\n\n\nb: 2\n", "a: |\n  x\n\nb: 2\n"},
		{"a: |-\n  x\n\n\nb: 2\n", "a: |-\n  x\n\n\nb: 2\n", "a: |-\n  x\n\nb: 2\n"},
		{"a: >\n  x\n\n\nb: 2\n", "a: >\n  x\n\n\nb: 2\n", "a: >\n  x\n\nb: 2\n"},
		// Around markers.
		{"a: 1\n\n\n---\n\n\nb: 2\n", "a: 1\n\n\n---\n\n\nb: 2\n", "a: 1\n\n---\n\nb: 2\n"},
		{"a: 1\n---\n\n---\nb: 2\n", "a: 1\n---\n\n---\nb: 2\n", "a: 1\n---\n\n---\nb: 2\n"},
		{"---\n\n\n---\n\n\nb: 1\n", "---\n\n\n---\n\n\nb: 1\n", "---\n\n---\n\nb: 1\n"},
		{"a: 1\n\n...\n\n---\nb: 2\n", "a: 1\n\n...\n\n---\nb: 2\n", "a: 1\n\n...\n\n---\nb: 2\n"},
		{"---\n\n---\n\n", "---\n\n---\n\n", "---\n\n---\n\n"},
		{"--- # c\n\n\na: 1\n", "--- # c\n\n\na: 1\n", "--- # c\n\na: 1\n"},
		{"a: 1\n--- # c\n\nb: 2\n", "a: 1\n--- # c\n\nb: 2\n", "a: 1\n--- # c\n\nb: 2\n"},
		{"a: 1\n\n---\n\n", "a: 1\n\n---\n\n", "a: 1\n\n---\n\n"},
		// A line of blanks, and the other breaks.
		{"a: 1\n  \n \t\nb: 2\n", "a: 1\n\n\nb: 2\n", "a: 1\n\nb: 2\n"},
		{"a: 1\r\n\r\n\r\nb: 2\r\n", "a: 1\n\n\nb: 2\n", "a: 1\n\nb: 2\n"},
		{"a: 1\r\r\rb: 2\r", "a: 1\n\n\nb: 2\n", "a: 1\n\nb: 2\n"},
		// The start and the end of the file.
		{"\n\n\na: 1", "\n\n\na: 1\n", "\na: 1\n"},
		{"a: 1\n\n\n", "a: 1\n\n\n", "a: 1\n\n"},
		// No document.
		{"", "", ""},
		{"\n", "\n", "\n"},
		{"\n\n", "\n\n", "\n"},
		{"   \n\t\n", "\n\n", "\n"},
		{"# c\n\n\n# d\n\n", "# c\n\n\n# d\n\n", "# c\n\n# d\n\n"},
	}

	for _, row := range rows {
		for option, want := range map[string]string{"retain_line_breaks": row.all, "retain_line_breaks_single": row.single} {
			f := formatter(t, map[string]any{option: true})

			out, err := f.Format([]byte(row.in))
			if err != nil {
				t.Errorf("%s: %q: %v", option, row.in, err)

				continue
			}

			if string(out) != want {
				t.Errorf("%s: %q was written as %q, want %q", option, row.in, out, want)
			}

			if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", option, row.in, out, again, err)
			}
		}
	}

	out, err := formatter(
		t,
		map[string]any{"retain_line_breaks": true, "line_ending": "crlf"},
	).Format([]byte("---\n\n\n---\n\n# c\na: 1\n\n\nb: 2\n\n"))
	if want := "---\r\n\r\n\r\n---\r\n\r\n# c\r\na: 1\r\n\r\n\r\nb: 2\r\n\r\n"; err != nil || string(out) != want {
		t.Errorf("under crlf: %q (%v), want %q", out, err, want)
	}
}

// TestContractRetainLineBreaksLeavesTheLinesOfAScalar: an empty line inside
// a scalar is its content, in whichever style and wherever the scalar
// stands, and so are the lines a block scalar keeps after its text, and a
// line of it that holds white space YAML does not count as such. The
// document reads back as it read, and a second pass writes the same.
func TestContractRetainLineBreaksLeavesTheLinesOfAScalar(t *testing.T) {
	t.Parallel()

	rows := []struct{ in, want string }{
		{"a: [\"x\n\n  y\"]\n", "a: [\"x\\ny\"]\n"},
		{"a: {b: 1, c: 'x\n\n  y'}\n", "a: {b: 1, c: 'x\n\n    y'}\n"},
		{"key:\n  >\n  one\n\n  two\n", "key: >\n  one\n\n  two\n"},
		{"\"a #b\": >\n  one\n\n  two\n", "\"a #b\": >\n  one\n\n  two\n"},
		{"a: >\t# note\n  one\n\n  two\n", "a: > # note\n  one\n\n  two\n"},
		{"? \"a\n\nb\"\n: 1\n", "? \"a\\nb\"\n: 1\n"},
		{"a: >\r  one\n\n  two\n", "a: >\n  one\n\n  two\n"},
		{"a: |-\n  x\n   \nb: 1\n", "a: \"x\\n \"\nb: 1\n"},
		{"a: |\n  x\n  \u3000\nb: 1\n", "a: |\n  x\n  \u3000\nb: 1\n"},
		{"a: |\n  x\n  \u00a0\nb: 1\n", "a: |\n  x\n  \u00a0\nb: 1\n"},
		{"\"a #b\": |+\n  one\n\nnext: 1\n", "\"a #b\": |+\n  one\n\nnext: 1\n"},
		{"key:\n  |+\n  one\n\nnext: 1\n", "key: |+\n  one\n\nnext: 1\n"},
		{"a: |+\n  x\n\n\nb: 2\n", "a: |+\n  x\n\n\nb: 2\n"},
		{"a: |\r  x\r", "a: |\n  x\n"},
		{"a: [x\n\n  y]\n", "a: [\"x\\ny\"]\n"},
		{"key: # c\n  value\n\n  more\nnext: 1\n", "key: # c\n  |-\n    value\n    more\nnext: 1\n"},
		{"foo\n\nbar\n", "|-\n  foo\n  bar\n"},
		// An empty line right after a scalar that keeps its lines would be
		// one more of them: none is written there.
		{"- |+\n  x\n\n-\n\n  b\n", "- |+\n  x\n\n- b\n"},
		// After the end marker of that scalar's document it is no line of
		// the scalar: it is written.
		{"a: |+\n  x\n\n...\n\n---\nb: 1\n", "a: |+\n  x\n\n...\n\n---\nb: 1\n"},
		{"a: |+\n  x\n\n...\n\n---\n", "a: |+\n  x\n\n...\n\n---\n"},
	}

	// An empty line the encoder writes inside a scalar is the scalar's.
	quoted := []string{
		"a: [\"x\\ny\"]\n",
		"a: \"x\\n\\ny\"\n\n\nb: 1\n",
		"a: \"x\\n\\x23magic___^_^___line y\"\n",
	}

	for _, option := range []string{"retain_line_breaks", "retain_line_breaks_single"} {
		f := formatter(t, map[string]any{option: true})

		for _, row := range rows {
			out, err := f.Format([]byte(row.in))
			if err != nil {
				t.Errorf("%s: %q: %v", option, row.in, err)

				continue
			}

			if string(out) != row.want {
				t.Errorf("%s: %q was written as %q, want %q", option, row.in, out, row.want)
			}

			sameDocuments(t, option, row.in, out)

			if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", option, row.in, out, again, err)
			}
		}

		f = formatter(t, map[string]any{option: true, "force_quote_style": "single"})

		for _, in := range quoted {
			out, err := f.Format([]byte(in))
			if err != nil {
				t.Errorf("%s, single quotes: %q: %v", option, in, err)

				continue
			}

			sameDocuments(t, option+", single quotes", in, out)

			if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s, single quotes: %q was written as %q, and that as %q (%v)", option, in, out, again, err)
			}
		}
	}
}

// sameDocuments reports, as a test error, an out that does not read as in
// reads: to the oracle, where it reads in, and to the formatter's own
// decoder, which reads what the oracle refuses.
func sameDocuments(t *testing.T, name, in string, out []byte) {
	t.Helper()

	if before, after := nodes(t, []byte(in)), nodes(t, out); before != after {
		t.Errorf("%s: %q was written as %q, which reads back as\n%s\nwant\n%s", name, in, out, after, before)
	}

	meant, err := judge.Decode([]byte(in))
	if err != nil {
		return
	}

	if read, err := judge.Decode(out); err != nil || !reflect.DeepEqual(read, meant) {
		t.Errorf("%s: %q was written as %q, which reads back as %#v (%v), want %#v", name, in, out, read, err, meant)
	}
}

// nodes is what the documents of the text hold, as the formatter's own
// decoder reads them: each node's kind, tag, anchor and value, and nothing
// of its comments, its style or its place.
func nodes(t *testing.T, text []byte) string {
	t.Helper()

	var (
		held strings.Builder
		walk func(node *yaml.Node, depth int)
	)

	walk = func(node *yaml.Node, depth int) {
		fmt.Fprintf(&held, "%*s%d %s &%s %q\n", depth, "", node.Kind, node.Tag, node.Anchor, node.Value)

		for _, child := range node.Content {
			walk(child, depth+1)
		}
	}

	decoder := yaml.NewDecoder(bytes.NewReader(text))

	for {
		var document yaml.Node

		err := decoder.Decode(&document)
		if errors.Is(err, io.EOF) {
			return held.String()
		}

		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}

		walk(&document, 0)
	}
}

// emptyLines is the number of lines of the text that hold nothing but
// blanks, whichever break ends them.
func emptyLines(text string) int {
	lines := strings.Split(strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(text), "\n")
	count := 0

	for _, line := range lines[:len(lines)-1] {
		if strings.Trim(line, " \t") == "" {
			count++
		}
	}

	return count
}

// TestContractRetainLineBreaksWritesNoEmptyLineOfItsOwn: with empty lines
// put between any two lines of a file, one, two, or one everywhere, the
// documents read back as they read, a second pass writes the same, no
// empty line is written that the file did not hold, and nothing of how the
// lines are kept shows in the output.
func TestContractRetainLineBreaksWritesNoEmptyLineOfItsOwn(t *testing.T) {
	t.Parallel()

	var inputs []string

	for _, document := range judge.Shapes() {
		lines := strings.SplitAfter(document, "\n")
		inputs = append(inputs, document, strings.Join(lines, "\n"))

		for at := range lines {
			for _, empty := range []string{"\n", "\n\n", " \n\t\n"} {
				inputs = append(inputs, strings.Join(lines[:at], "")+empty+strings.Join(lines[at:], ""))
			}
		}
	}

	for _, option := range []string{"retain_line_breaks", "retain_line_breaks_single"} {
		f := formatter(t, map[string]any{option: true})

		for _, in := range inputs {
			out, err := f.Format([]byte(in))
			if err != nil {
				// A line of tabs among the lines of a block scalar, or
				// right after them, is no YAML: the oracle refuses it too.
				if _, refused := judge.Decode([]byte(in)); refused == nil {
					t.Errorf("%s: %q: %v", option, in, err)
				}

				continue
			}

			sameDocuments(t, option, in, out)

			if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", option, in, out, again, err)
			}

			if before, after := emptyLines(in), emptyLines(string(out)); after > before {
				t.Errorf("%s: %q holds %d empty lines and was written with %d: %q", option, in, before, after, out)
			}

			if strings.Contains(string(out), yaml.EmptyLine) {
				t.Errorf("%s: %q was written as %q", option, in, out)
			}
		}
	}
}

// TestContractRetainLineBreaksLeavesACommentSetApartAtItsColumn: a comment
// that an empty line sets apart from the content before it, and that
// stands before that content's indent, is not written under it: it is
// written at the column of what follows when it stands there or before it,
// and at its own column otherwise, as at the end of the file, with or
// without a final line break. At the content's indent or past it, it is
// written under it.
func TestContractRetainLineBreaksLeavesACommentSetApartAtItsColumn(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a:\n  b:\n    c: 1\n\n# x\n\n  d:\n    e: 1\n": "a:\n  b:\n    c: 1\n\n  # x\n\n  d:\n    e: 1\n",
		"a:\n  - b: 1\n\n# x\n\n  - c\n":                "a:\n  - b: 1\n\n  # x\n\n  - c\n",
		"a:\n  b:\n    c: 1\n\n  # x\nd: 1\n":           "a:\n  b:\n    c: 1\n\n  # x\nd: 1\n",
		"a:\n  b:\n    c: 1\n\n  # x\n  # y\n\nd: 1\n":  "a:\n  b:\n    c: 1\n\n  # x\n  # y\n\nd: 1\n",
		"a:\n  b:\n    c: 1\n\n    # x\n\n  d: 1\n":     "a:\n  b:\n    c: 1\n\n    # x\n\n  d: 1\n",
		"a:\n  b: 1\n\n    # x\n\nc: 1\n":               "a:\n  b: 1\n\n  # x\n\nc: 1\n",
		"a:\n  - b: 1\n\n      # x\n\nc: 1\n":           "a:\n  - b: 1\n\n    # x\n\nc: 1\n",
		"a:\n  b: 1\n\n# x\n":                           "a:\n  b: 1\n\n# x\n",
		"a:\n  b: 1\n\n# x":                             "a:\n  b: 1\n\n# x\n",
		"a:\n  b:\n    c: 1\n\n  # x":                   "a:\n  b:\n    c: 1\n\n  # x\n",
		"a:\n  b: 1\n\n # x":                            "a:\n  b: 1\n\n# x\n",
	} {
		for _, option := range []string{"retain_line_breaks", "retain_line_breaks_single"} {
			f := formatter(t, map[string]any{option: true})

			out, err := f.Format([]byte(in))
			if err != nil {
				t.Fatalf("%s: %q: %v", option, in, err)
			}

			if string(out) != want {
				t.Errorf("%s: %q was written as %q, want %q", option, in, out, want)
			}

			if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", option, in, out, again, err)
			}
		}
	}
}

// TestContractRetainLineBreaksMovesNoCommentWhereNoLineIsEmpty: a document
// with no empty line is written as it is without the options, less the
// empty line that sets a comment apart from a nested block there: retaining
// lines moves no comment that no empty line sets apart, and writes no empty
// line that was not read.
func TestContractRetainLineBreaksMovesNoCommentWhereNoLineIsEmpty(t *testing.T) {
	t.Parallel()

	plain := formatter(t, nil)

	for _, in := range []string{
		"a:\n  b: 1\n# x",
		"a:\n  b:\n    c: 1\n# x",
		"a:\n  b:\n    c: 1\n  # x\n",
		"a:\n  b:\n    c: 1\n# x\n  d: 1\n",
		"a:\n  b:\n    c: 1\n # x\n  d: 1\n",
		"a:\n  b:\n    c: 1\n  # x\nd: 1\n",
		"a:\n  - b: 1\n# x\n  - c\n",
	} {
		want, err := plain.Format([]byte(in))
		if err != nil {
			t.Fatalf("%q was written as %q (%v)", in, want, err)
		}

		want = bytes.ReplaceAll(want, []byte("\n\n"), []byte("\n"))

		for _, option := range []string{"retain_line_breaks", "retain_line_breaks_single"} {
			out, err := formatter(t, map[string]any{option: true}).Format([]byte(in))
			if err != nil || !bytes.Equal(out, want) {
				t.Errorf("%s: %q was written as %q (%v), want %q", option, in, out, err, want)
			}
		}
	}
}

// TestContractRetainLineBreaksKeepsTheEmptyLineOverAnAnchorLine: an empty
// line over a block collection whose anchor or tag stands alone on its
// line, after a dash or at the start, is written over that line, not
// under it, and so is a comment over that line. One between the dash or the question mark and that line is
// written over them too, as it is before a scalar.
func TestContractRetainLineBreaksKeepsTheEmptyLineOverAnAnchorLine(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a:\n  - x: 1\n\n  - &an\n    y: 2\n":        "a:\n  - x: 1\n\n  - &an\n    y: 2\n",
		"- x\n\n- !t\n  - y\n":                       "- x\n\n- !t\n  - y\n",
		"k:\n- x\n\n- &an !t\n  y: 2\n":              "k:\n  - x\n\n  - &an !t\n    y: 2\n",
		"\n&an\ny: 2\n":                              "\n&an\ny: 2\n",
		"a:\n  - x: 1\n\n  # c\n  - &an\n    y: 2\n": "a:\n  - x: 1\n\n  # c\n  - &an\n    y: 2\n",
		"- x: 1\n\n- &an\n\n  y: 2\n":                "- x: 1\n\n- &an\n\n  y: 2\n",
		"- x\n\n- &an # c\n  !t # d\n  - y\n":        "- x\n\n- &an !t # c\n  # d\n  - y\n",
		"- x\n\n# h\n- &an # c\n  !t # d\n  - y\n":   "- x\n\n# h\n- &an !t # c\n  # d\n  - y\n",
		"- x\n-\n\n  &a\n\n  b: 1\n":                 "- x\n\n- &a\n\n  b: 1\n",
		"z: 1\n?\n\n  !t\n  - a\n: c\n":              "z: 1\n\n? !t\n  - a\n: c\n",
	} {
		for _, option := range []string{"retain_line_breaks", "retain_line_breaks_single"} {
			f := formatter(t, map[string]any{option: true})

			out, err := f.Format([]byte(in))
			if err != nil {
				t.Fatalf("%s: %q: %v", option, in, err)
			}

			if string(out) != want {
				t.Errorf("%s: %q was written as %q, want %q", option, in, out, want)
			}

			if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", option, in, out, again, err)
			}
		}
	}
}

// TestContractRetainLineBreaksNamesTheSameLineInAnError: a file that is
// refused for one error is refused with that error, at the same line,
// whether its empty lines are retained or not, wherever they stand before
// the line.
func TestContractRetainLineBreaksNamesTheSameLineInAnError(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"a: 1\n\n\nb: [\n",
		"# c\n\na: [\n",
		"a: 1\n# c\n\n\n# d\n\nb: [\n",
		"a: 1 # c\n\nb: [\n",
		"# c\r\n\r\na: [\r\n",
		"# c\r\r\ra: [\r",
		"\n\n# c\n\n\n\t- a\n",
		"a: |\n  x\n\n\n# c\n\nb: [\n",
		"a: x\n\n\n  y\n\n# c\n\nb: [\n",
		"- a\n\n-\n\n  # c\n\n  b: [\n",
		"{a:\n  # c\n\n  b: c}\n",
	}

	plain := formatter(t, nil)

	for _, option := range []string{"retain_line_breaks", "retain_line_breaks_single"} {
		f := formatter(t, map[string]any{option: true})

		for _, in := range inputs {
			_, want := plain.Format([]byte(in))
			if want == nil {
				t.Fatalf("%q is not refused", in)
			}

			if _, err := f.Format([]byte(in)); err == nil || err.Error() != want.Error() {
				t.Errorf("%s: %q: %v, want %v", option, in, err, want)
			}
		}
	}
}
