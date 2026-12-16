// What retaining line breaks keeps of a document that holds the text it
// marks empty lines with.

package basic_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

// TestContractRetainLineBreaksKeepsItsOwnMarkAsText: empty lines go through
// the formatter as comments of a fixed text, read back as empty lines after
// it. A document that holds that text itself, as a comment or in a scalar,
// keeps it: its lines are not read back as empty ones, and its empty lines
// are still retained.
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
					meant, err := decode([]byte(input))
					if err != nil {
						t.Fatalf("%q: %v", input, err)
					}

					out, err := f.Format([]byte(input))
					if err != nil {
						t.Fatalf("%s, %s: %q: %v", option, ending, input, err)
					}

					if read, err := decode(out); err != nil || !reflect.DeepEqual(read, meant) {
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
		meant, err := decode([]byte(document))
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

		if read, err := decode(out); err != nil || !reflect.DeepEqual(read, meant) {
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
