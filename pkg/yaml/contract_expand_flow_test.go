// A flow collection written over lines, and a double-quoted scalar written
// over those of its text.

package yaml_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// overLines is in, read and written by an encoder that is set as given.
func overLines(t *testing.T, in string, set func(*yaml.Encoder)) string {
	t.Helper()

	var document yaml.Node

	if err := yaml.Unmarshal([]byte(in), &document); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer

	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	set(encoder)

	if err := encoder.Encode(&document); err != nil {
		t.Fatal(err)
	}

	if err := encoder.Close(); err != nil {
		t.Fatal(err)
	}

	return out.String()
}

// rows holds each text, written as set, to what it is paired with, and
// that, written again, to itself.
func rows(t *testing.T, set func(*yaml.Encoder), pairs map[string][]string) {
	t.Helper()

	for in, lines := range pairs {
		want := strings.Join(lines, "\n") + "\n"

		if out := overLines(t, in, set); out != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)

			continue
		}

		if again := overLines(t, want, set); again != want {
			t.Errorf("%q was written as %q, and that as %q", in, want, again)
		}
	}
}

// TestContractSetExpandFlowWritesAFlowCollectionOverLines: with
// SetExpandFlow, a flow collection that holds anything has each entry on a
// line of its own, indented under the line the collection starts on, a
// comma after the last one too, and its closing bracket on a line of its
// own: under the line the collection starts on, or under its entries where
// a block collection holds it, whose lines a bracket cannot start under.
// An empty one is its two brackets, a block collection is written as it
// is, and with nothing set a flow collection is written on its line.
func TestContractSetExpandFlowWritesAFlowCollectionOverLines(t *testing.T) {
	t.Parallel()

	rows(t, func(e *yaml.Encoder) { e.SetExpandFlow(true) }, map[string][]string{
		"[1, 2]\n":                 {"[", "  1,", "  2,", "]"},
		"{a: 1, b: [2, {c: 3}]}\n": {"{", "  a: 1,", "  b: [", "    2,", "    {", "      c: 3,", "    },", "  ],", "}"},
		"a: [1, 2]\nb:\n  - {c: 3}\n  - []\n  - {}\n": {
			"a: [", "  1,", "  2,", "  ]", "b:", "  - {", "    c: 3,", "    }", "  - []", "  - {}",
		},
		"a:\n  - 1\nb:\n  c: 2\n": {"a:", "  - 1", "b:", "  c: 2"},
		"[a, [b], c: d]\n": {
			"[",
			"  a,",
			"  [",
			"    b,",
			"  ],",
			"  {",
			"    c: d,",
			"  },",
			"]",
		},
		"{a: 1, b: 2} # line\n":                         {"{", "  a: 1,", "  b: 2,", "} # line"},
		"[\n  # head\n  a, # line\n  b,\n  # foot\n]\n": {"[", "  # head", "  a, # line", "  b,", "  # foot", "]"},
	})

	rows(t, func(*yaml.Encoder) {}, map[string][]string{
		"{a: 1, b: [2, {c: 3}]}\n": {"{a: 1, b: [2, {c: 3}]}"},
		"[{a: 1}, [2]]\n":          {"[{a: 1}, [2]]"},
	})
}

// TestContractSetExpandFlowJoinsASequenceToItsCollections: with
// SetExpandFlow, a flow sequence whose items are all collections has its
// brackets on the lines of theirs, and the items one after the other with
// no line or indent of their own. One that holds anything else, or an item
// with a comment before or after it, is written with a line for each item;
// a comment inside an item leaves it joined.
func TestContractSetExpandFlowJoinsASequenceToItsCollections(t *testing.T) {
	t.Parallel()

	rows(t, func(e *yaml.Encoder) { e.SetExpandFlow(true) }, map[string][]string{
		"[{a: 1, b: 2}, {c: 3}]\n":   {"[{", "  a: 1,", "  b: 2,", "}, {", "  c: 3,", "}]"},
		"k: [[1], {a: 2}, [], {}]\n": {"k: [[", "  1,", "], {", "  a: 2,", "}, [], {}]"},
		"[[[1]]]\n":                  {"[[[", "  1,", "]]]"},
		"[{a: 1}, 2]\n":              {"[", "  {", "    a: 1,", "  },", "  2,", "]"},
		"[&x {a: 1}, *x]\n":          {"[", "  &x {", "    a: 1,", "  },", "  *x,", "]"},
		"[\n  # head\n  {a: 1},\n  {b: 2},\n]\n": {
			"[", "  # head", "  {", "    a: 1,", "  },", "  {", "    b: 2,", "  },", "]",
		},
		"[{a: 1}, # line\n  {b: 2}]\n": {"[", "  {", "    a: 1,", "  }, # line", "  {", "    b: 2,", "  },", "]"},
		"[{\n  # inside\n  a: 1, # line\n}, {b: 2}]\n": {
			"[{", "  # inside", "  a: 1, # line", "}, {", "  b: 2,", "}]",
		},
		"[&a {a: 1}, !t [2]]\n": {"[&a {", "  a: 1,", "}, !t [", "  2,", "]]"},
	})
}

// TestContractSetSplitQuotedLinesWritesADoubleQuotedScalarOverLines: with
// SetSplitQuotedLines, a double-quoted scalar that holds a line feed opens
// with its quote and a backslash, has each line of its text on a line of
// its own, one column past the closing quote and ended by its escaped line
// feed and a backslash, and closes on a line of its own, indented past the
// line it opens on. A line that starts
// with a space starts with a backslash at the quote's column, which keeps
// the space. One with no line feed and one in any other style are written
// as with nothing set. A key that holds a line feed is written in double
// quotes on one line, whatever its style, where with nothing set it is
// written after a question mark.
func TestContractSetSplitQuotedLinesWritesADoubleQuotedScalarOverLines(t *testing.T) {
	t.Parallel()

	rows(t, func(e *yaml.Encoder) { e.SetSplitQuotedLines(true) }, map[string][]string{
		"a: \"one\\ntwo\\n\"\n":        {"a: \"\\", "   one\\n\\", "   two\\n\\", "  \""},
		"a: \"one\\ntwo\"\n":           {"a: \"\\", "   one\\n\\", "   two\\", "  \""},
		"- \"\\n\"\n":                  {"- \"\\", "   \\n\\", "  \""},
		"a:\n  b: \"x\\n\\n y \\n\"\n": {"a:", "  b: \"\\", "     x\\n\\", "     \\n\\", "    \\ y \\n\\", "    \""},
		"\"one\\ntwo\"\n":              {"\"\\", "   one\\n\\", "   two\\", "  \""},
		"a: \"x\\n\" # line\n":         {"a: \"\\", "   x\\n\\", "  \" # line"},
		"[\"x\\ny\", z]\n":             {"[\"\\", "     x\\n\\", "     y\\", "    \", z]"},
		"a: \"one two\"\nb: |\n  x\n  y\nc: 'p\n\n  q'\n": {
			"a: \"one two\"", "b: |", "  x", "  y", "c: 'p", "", "  q'",
		},
		"\"a\\nb\": 1\n":          {"\"a\\nb\": 1"},
		"? |\n  a\n  b\n: 1\n":    {"\"a\\nb\\n\": 1"},
		"{? !t 'a\n\n  b' : 1}\n": {"{!t \"a\\nb\": 1}"},
	})

	rows(t, func(*yaml.Encoder) {}, map[string][]string{
		"a: \"one\\ntwo\\n\"\n": {"a: \"one\\ntwo\\n\""},
		"\"a\\nb\": 1\n":        {"? \"a\\nb\"", ": 1"},
	})
}

// TestContractSetSplitQuotedLinesBreaksNoLineAtTheWidth: a scalar written
// over the lines of its text keeps each of them whole whatever SetWidth
// is, and reads back as the text: a break at the width would take the
// space it stands for.
func TestContractSetSplitQuotedLinesBreaksNoLineAtTheWidth(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		"one two three four five\n second line here\n  third\n",
		" a b\n c d",
		"a  b   c\n\n d e f g h i j k l m n o p\n",
		"x\n" + strings.Repeat("word ", 30),
	} {
		for _, width := range []int{5, 12, 30} {
			var out bytes.Buffer

			encoder := yaml.NewEncoder(&out)
			encoder.SetIndent(2)
			encoder.SetWidth(width)
			encoder.SetSplitQuotedLines(true)

			in := map[string]*yaml.Node{"k": {Kind: yaml.ScalarNode, Style: yaml.DoubleQuotedStyle, Value: text}}

			if err := encoder.Encode(in); err != nil {
				t.Fatal(err)
			}

			if err := encoder.Close(); err != nil {
				t.Fatal(err)
			}

			var got map[string]string

			if err := yaml.Unmarshal(out.Bytes(), &got); err != nil || got["k"] != text {
				t.Errorf(
					"width %d: %q was written as %q, which holds %q (%v)",
					width,
					text,
					out.String(),
					got["k"],
					err,
				)
			}

			// The opening quote's line, the closing one's, and the text's.
			want := 2 + len(strings.Split(strings.TrimSuffix(text, "\n"), "\n"))

			if lines := strings.Count(out.String(), "\n"); lines != want {
				t.Errorf("width %d: %q was written over %d lines:\n%s", width, text, lines, out.String())
			}
		}
	}
}

// TestContractSetSplitQuotedLinesWritesAFoldedKeyAsItsText: a folded key
// that is read as its lines and written in quotes on the key's line is
// written as the text those lines fold to.
func TestContractSetSplitQuotedLinesWritesAFoldedKeyAsItsText(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"? >\n  folded\n  key\n: v\n":            "\"folded key\\n\": v\n",
		"? >-\n  folded\n  key\n\n  more\n: v\n": "\"folded key\\nmore\": v\n",
		"- ? >\n    a\n    b\n  : v\n":           "- \"a b\\n\": v\n",
	} {
		var document yaml.Node

		decoder := yaml.NewDecoder(strings.NewReader(in))
		decoder.SetScanBlockScalarAsLiteral(true)

		if err := decoder.Decode(&document); err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		var out bytes.Buffer

		encoder := yaml.NewEncoder(&out)
		encoder.SetIndent(2)
		encoder.SetAssumeBlockAsLiteral(true)
		encoder.SetSplitQuotedLines(true)

		if err := encoder.Encode(&document); err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		if err := encoder.Close(); err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		if out.String() != want {
			t.Errorf("%q was written as %q, want %q", in, out.String(), want)
		}
	}
}
