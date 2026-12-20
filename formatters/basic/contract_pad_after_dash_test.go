// What pad_line_comments does with a comment that shares the line of a
// sequence dash with nothing else.

package basic_test

import (
	"bytes"
	"testing"
)

// TestContractACommentOnADashsLineIsPadded: a comment after a dash whose
// item starts on the next line is on a line with content, a line comment
// to a reader and to a linter, and gets pad_line_comments spaces before
// it as one after a key does. It was written one space after the dash
// whatever the padding.
func TestContractACommentOnADashsLineIsPadded(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		config map[string]any
		in     string
		want   string
	}{
		{
			map[string]any{"pad_line_comments": 2},
			"list:\n  - # first\n    a: 1\n  - b: 2 # second\n",
			"list:\n  -  # first\n    a: 1\n  - b: 2  # second\n",
		},
		{map[string]any{"pad_line_comments": 3}, "- # c\n  - a\n", "-   # c\n  - a\n"},
		{map[string]any{"pad_line_comments": 3}, "- # c\n  a: 1\n", "-   # c\n  a: 1\n"},
		{map[string]any{"pad_line_comments": 3}, "- # c\n  a\n", "-   # c\n  a\n"},
		{map[string]any{"pad_line_comments": 3}, "- # c\n  - # d\n    a: 1\n", "-   # c\n  -   # d\n    a: 1\n"},
		{map[string]any{"pad_line_comments": 3, "indent": 4}, "a:\n  - # c\n    b: 1\n", "a:\n    -   # c\n      b: 1\n"},
		// The lines of the comment after the first are on no dash's line.
		{map[string]any{"pad_line_comments": 3}, "- # c\n  # d\n  a: 1\n", "-   # c\n  # d\n  a: 1\n"},
		// One space, the least a comment takes, and the default.
		{map[string]any{"pad_line_comments": 1}, "- # c\n  a: 1\n", "- # c\n  a: 1\n"},
		{map[string]any{}, "- # c\n  a: 1\n", "- # c\n  a: 1\n"},
		// A comment on a line of its own is at its indent, with no padding.
		{map[string]any{"pad_line_comments": 3}, "# c\na: 1\n", "# c\na: 1\n"},
		{map[string]any{"pad_line_comments": 3}, "-\n  # c\n  a: 1\n", "-\n  # c\n  a: 1\n"},
		{map[string]any{"pad_line_comments": 3}, "a:\n  # c\n  b: 1\n", "a:\n  # c\n  b: 1\n"},
		{map[string]any{"pad_line_comments": 3}, "- a: 1\n  # c\n  b: 2\n", "- a: 1\n  # c\n  b: 2\n"},
		{map[string]any{"pad_line_comments": 3}, "a:\n  - b\n  # c\n  - d\n", "a:\n  - b\n  # c\n  - d\n"},
	} {
		f := formatter(t, tc.config)

		out, err := f.Format([]byte(tc.in))
		if err != nil {
			t.Fatalf("%v: %q: %v", tc.config, tc.in, err)
		}

		if string(out) != tc.want {
			t.Errorf("%v: %q was written as %q, want %q", tc.config, tc.in, out, tc.want)
		}

		again, err := f.Format(out)
		if err != nil || !bytes.Equal(again, out) {
			t.Errorf("%v: %q was written again as %q: %v", tc.config, out, again, err)
		}
	}
}
