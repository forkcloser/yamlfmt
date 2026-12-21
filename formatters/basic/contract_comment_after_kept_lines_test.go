// What the formatter does with a comment under the last lines of a block
// scalar: the empty lines it keeps, or a line of blanks.

package basic_test

import (
	"bytes"
	"testing"
)

// TestContractACommentUnderKeptLinesIsWrittenTheSameAgain: under every
// configuration, indentless_arrays among them, where a sequence and the
// mapping it is in start at one column, a comment under the lines a scalar
// keeps is written, and that text is written the same again.
func TestContractACommentUnderKeptLinesIsWrittenTheSameAgain(t *testing.T) {
	t.Parallel()

	documents := []string{
		"k:\n  - a\n  - |+\n    w\n\n  # c\nb: 1\n",
		"k:\n- a\n- |+\n  w\n\n# c\n\nb: 1\n",
		"k:\n- a\n- |+\n  w\n\n# c\nb: 1\n",
		"k:\n  - a\n  - >+\n    w\n\n  # c\n\nb: 1\n",
		"k: |+\n  w\n\n# c\n\nb: 1\n",
		"- |+\n  w\n\n# c\n\n- b\n",
		"- |+\n  w\n\n# c\n",
		"k: |+\n  w\n\n# c\n",
		"k: |+\n  w\n   \n\n# c\n",
		"k: |\n  w\n  \t\n# c\n\nb: 1\n",
		"k: |\n  w\n  \t\n# c\n",
	}

	for name, config := range configurations() {
		f := formatter(t, config)

		for _, document := range documents {
			out, err := f.Format([]byte(document))
			if err != nil {
				t.Fatalf("%s: %q: %v", name, document, err)
			}

			if !bytes.Contains(out, []byte("# c")) {
				t.Errorf("%s: %q was written as %q", name, document, out)
			}

			again, err := f.Format(out)
			if err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", name, document, out, again, err)
			}
		}
	}
}

// TestContractACommentUnderKeptLinesIsWrittenWithItsEntry: the comment is
// the foot of the scalar's entry, as it is under a plain scalar. It is
// written inside the brackets a forced flow style puts around the entry, at
// the column indent_root_array gives the entries, and right under a scalar
// written between quotes.
func TestContractACommentUnderKeptLinesIsWrittenWithItsEntry(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		config   map[string]any
		in, want string
	}{
		{map[string]any{"force_array_style": "flow"}, "- |+\n  w\n\n# c\n", "[\"w\\n\\n\",\n  # c\n]\n"},
		{map[string]any{"force_array_style": "flow"}, "- w\n# c\n", "[w,\n  # c\n]\n"},
		{map[string]any{"indent_root_array": true}, "- |+\n  w\n\n# c\n", "  - |+\n    w\n\n  # c\n"},
		{map[string]any{"indent_root_array": true}, "- w\n# c\n", "  - w\n  # c\n"},
		{nil, "k: |+\n  w\n   \n\n# c\n", "k: \"w\\n \\n\\n\"\n# c\n"},
		{nil, "k: |\n  w\n  \t\n# c\n\nb: 1\n", "k: |\n  w\n  \t\n# c\n\nb: 1\n"},
		{nil, "k: |\n  w\n  \t\n# c\n", "k: |\n  w\n  \t\n# c\n"},
	} {
		out, err := formatter(t, row.config).Format([]byte(row.in))
		if err != nil {
			t.Fatalf("%v: %q: %v", row.config, row.in, err)
		}

		if string(out) != row.want {
			t.Errorf("%v: %q was written as %q, want %q", row.config, row.in, out, row.want)
		}
	}
}
