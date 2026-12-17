// What the formatter does with the comment above an explicit key that is a
// block collection.

package basic_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

// TestContractACommentAboveAnExplicitKeyKeepsItsLine: under every
// configuration, the comment above a `?` whose key is a block collection
// is written on a line of its own, and the text is written the same again.
func TestContractACommentAboveAnExplicitKeyKeepsItsLine(t *testing.T) {
	t.Parallel()

	documents := []string{
		"x: 1\n# c\n? - a\n: c\n",
		"x: 1\n\n# c\n? b: 1\n: c\n",
		"k:\n  # c\n  ? - a\n  : c\n",
		"# c\n?\n- a\n: c\n",
		"# b\n\nx: 1\n# c\n? - a\n: c\n# d\n? - b\n",
	}

	for name, config := range configurations() {
		f := formatter(t, config)

		for _, document := range documents {
			out, err := f.Format([]byte(document))
			if err != nil {
				t.Fatalf("%s: %q: %v", name, document, err)
			}

			lines := strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n")
			for i := range lines {
				lines[i] = strings.TrimSpace(lines[i])
			}

			if !slices.Contains(lines, "# c") {
				t.Errorf("%s: %q was written as %q: the comment has no line of its own", name, document, out)
			}

			again, err := f.Format(out)
			if err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", name, document, out, again, err)
			}
		}
	}
}

// TestContractRetainLineBreaksKeepsTheLinesAboveAnExplicitKey: the empty
// line before or after the comment above such a key is kept where it is,
// and nothing of what marks it is left in the text.
func TestContractRetainLineBreaksKeepsTheLinesAboveAnExplicitKey(t *testing.T) {
	t.Parallel()

	documents := []string{
		"y: 2\n\n# d\n? - b\n: d\n",
		"y: 2\n# d\n\n? - b\n: d\n",
		"y: 2\n\n# d\n\n? b: 1\n: d\n",
		"# d\n\n? - b\n: d\n",
		"y: 2\n\n? - b\n: d\n",
		"- x\n\n- # d\n  ? - b\n  : d\n",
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
