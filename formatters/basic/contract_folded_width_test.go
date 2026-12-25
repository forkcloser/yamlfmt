// What max_line_length does to a scalar: it breaks a line where a reader
// folds the break back into the space it stood for, and nowhere else.

package basic_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/internal/judge"
)

// TestContractAMoreIndentedLineOfAFoldedScalarIsNotBroken: in a folded
// scalar a line that starts with a blank keeps its line breaks when read,
// so a break written inside it at max_line_length, or before a tab, where
// the rest would start with one, is a line break added to the text. Such a
// line is written whole, and the lines a reader folds are broken as
// before: where the length is passed, at a space that no blank follows.
func TestContractAMoreIndentedLineOfAFoldedScalarIsNotBroken(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("word ", 20) + "end"

	for _, row := range []struct {
		length   int
		in, want string
	}{
		{
			80,
			"k: >\n  Some text.\n    code " + long + "\n  More text.\n",
			"k: >\n  Some text.\n    code " + long + "\n  More text.\n",
		},
		{5, "d:\n  e:\n    k: >-\n      a\n        b\n", "d:\n  e:\n    k: >-\n      a\n        b\n"},
		{5, "k: >-\n  a b c d\n   s t u v\n", "k: >-\n  a b c\n  d\n   s t u v\n"},
		{5, "k: >\n  aaaa eeee \tbbbb cccc\n", "k: >\n  aaaa\n  eeee \tbbbb\n  cccc\n"},
		{5, "k: >2\n   aaaa bbbb\n  cccc dddd\n", "k: >2\n   aaaa bbbb\n  cccc\n  dddd\n"},
		{5, "k: >2\n  \taaaa bbbb\n  cccc dddd\n", "k: >2\n  \taaaa bbbb\n  cccc\n  dddd\n"},
		{
			80,
			"k: >\n  Some text.\n\n  " + long + "\n  More text.\n",
			"k: >\n  Some text.\n\n  " + strings.Repeat("word ", 15) + "word\n  " + strings.Repeat("word ", 4) + "end More text.\n",
		},
	} {
		writtenTwice(t, map[string]any{"max_line_length": row.length}, row.in, row.want)
	}
}

// TestContractMaxLineLengthChangesNoScalar: whatever the style of a scalar,
// its depth and the length, the document read back holds the text it held,
// and is written again as it is: with lines that start with a space or a
// tab, runs of spaces, a tab after a space, and empty lines, and with a
// folded scalar read as its lines too.
func TestContractMaxLineLengthChangesNoScalar(t *testing.T) {
	t.Parallel()

	texts := [][]string{
		{"aaaa bbbb cccc dddd"},
		{"aaaa bbbb", " cccc dddd eeee", "ffff gggg"},
		{"aaaa bbbb", "   cccc dddd eeee ffff", "", "gggg hhhh iiii"},
		{"aaaa  bbbb   cccc dddd"},
		{"aaaa bbbb \tcccc dddd"},
		{"aaaa bbbb", "\tcccc dddd eeee", "ffff"},
		{" aaaa bbbb cccc", "dddd eeee ffff"},
		{"aaaa bbbb", "", "", " cccc dddd", "  eeee ffff gggg", "hhhh"},
		{"k: v", " - x y z"},
	}

	quoted := func(lines []string, quote, escaped string) string {
		text := strings.Join(lines, "\n\n")
		if quote == `"` {
			text = strings.Join(lines, `\n`)
		}

		return quote + strings.ReplaceAll(text, quote, escaped) + quote + "\n"
	}

	block := func(indicator string, lines []string, indent string) string {
		var text strings.Builder

		text.WriteString(indicator + "\n")

		for _, line := range lines {
			if line != "" {
				text.WriteString(indent + "  " + line)
			}

			text.WriteString("\n")
		}

		return text.String()
	}

	for _, lines := range texts {
		// The depth of a scalar, and the indent of the line it starts on.
		for depth, indent := range map[string]string{"k: ": "", "d:\n  e:\n    k: ": "    ", "- - ": "  "} {
			documents := []string{
				depth + quoted(lines, `'`, `''`),
				depth + quoted(lines, `"`, `\"`),
			}

			for _, indicator := range []string{">", ">-", ">+", "|", "|-"} {
				// A first line that starts with a blank needs the indentation
				// said.
				if strings.TrimLeft(lines[0], " \t") != lines[0] {
					indicator = indicator[:1] + "2" + indicator[1:]
				}

				documents = append(documents, depth+block(indicator, lines, indent))
			}

			for _, document := range documents {
				for _, length := range []int{5, 12, 30, 80} {
					held(t, map[string]any{"max_line_length": length}, document)
					held(t, map[string]any{"max_line_length": length, "scan_folded_as_literal": true}, document)
				}
			}
		}
	}
}

// held holds what the formatter writes for document to the nodes document
// reads as, and to itself when written again.
func held(t *testing.T, config map[string]any, document string) {
	t.Helper()

	f := formatter(t, config)

	before, err := judge.ReadAsOwnNodes([]byte(document))
	if err != nil {
		t.Fatalf("%q: %v", document, err)
	}

	out, err := f.Format([]byte(document))
	if err != nil {
		t.Errorf("%v: %q: %v", config, document, err)

		return
	}

	if after, err := judge.ReadAsOwnNodes(out); err != nil || after != before {
		t.Errorf("%v: %q was written as %q, which reads as another document (%v)", config, document, out, err)

		return
	}

	if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
		t.Errorf("%v: %q was written as %q, and that as %q (%v)", config, document, out, again, err)
	}
}
