// What the formatter does with the column of the comment at the end of an
// indicator's line, under preserve_comment_indents and pad_line_comments.

package basic_test

import "testing"

// TestContractAnIndicatorCommentKeepsItsColumn: under
// preserve_comment_indents the comment at the end of the line of a dash, a
// question mark or a value indicator whose node starts on a later line is
// written at the column it stood at, as a comment at the end of any other
// line is, in a flow collection as in a block one. Where what is written
// before it reaches that column, it is written after pad_line_comments
// spaces, one with no option, as it is without preserve_comment_indents.
// The text is written the same again.
func TestContractAnIndicatorCommentKeepsItsColumn(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		config   map[string]any
		in, want string
	}{
		{map[string]any{"preserve_comment_indents": true}, "-      # c\n  a: 1\n", "-      # c\n  a: 1\n"},
		{map[string]any{"preserve_comment_indents": true}, "-      # c\n  - a\n", "-      # c\n  - a\n"},
		{map[string]any{"preserve_comment_indents": true}, "-      # c\n  a\n", "-      # c\n  a\n"},
		{map[string]any{"preserve_comment_indents": true}, "-      # c\n  # d\n  a: 1\n", "-      # c\n  # d\n  a: 1\n"},
		{map[string]any{"preserve_comment_indents": true}, "-      # c\n  !t\n  a: 1\n", "-      # c\n  !t\n  a: 1\n"},
		{map[string]any{"preserve_comment_indents": true}, "- - -      # c\n      a\n", "- - -      # c\n      a\n"},
		{map[string]any{"preserve_comment_indents": true}, "? a\n:      # c\n  b\n", "? a\n:      # c\n  b\n"},
		{map[string]any{"preserve_comment_indents": true}, "?      # c\n  a\n: b\n", "?      # c\n  a\n: b\n"},
		{map[string]any{"preserve_comment_indents": true}, "? a\n:      # c\n", "? a\n:      # c\n"},
		{map[string]any{"preserve_comment_indents": true}, "-      # c\n", "-      # c\n"},
		{map[string]any{"preserve_comment_indents": true}, "{? a\n  :      # c\n  b}\n", "{a:      # c\n  b}\n"},
		{map[string]any{"preserve_comment_indents": true}, "x:\n-    # c\n  a: 1\n", "x:\n  -  # c\n    a: 1\n"},
		// The question mark of a flow collection.
		{map[string]any{"preserve_comment_indents": true}, "{?      # c\n  a\n  : b}\n", "{?      # c\n  a : b}\n"},
		{map[string]any{"preserve_comment_indents": true}, "{?      # c\n  # d\n  a\n  : b}\n", "{?      # c\n  # d\n  a : b}\n"},
		{map[string]any{"preserve_comment_indents": true}, "[ ?     # c\n    a   # d\n]\n", "[{?     # c\n    a   # d\n    : null}]\n"},
		{map[string]any{"preserve_comment_indents": true}, "{x: 1, ?        # c\n  a\n  : b}\n", "{x: 1, ?        # c\n  a : b}\n"},
		{
			map[string]any{"preserve_comment_indents": true},
			"{?      # c\n  a\n  :       # e\n  b}\n", "{?      # c\n  a\n  :       # e\n  b}\n",
		},
		{
			map[string]any{"preserve_comment_indents": true, "force_array_style": "flow"},
			"- ?      # c\n    a\n  : b\n", "[{?      # c\n    a : b}]\n",
		},
		{
			map[string]any{"preserve_comment_indents": true, "force_array_style": "flow"},
			"- k:\n    ?            # c\n      a\n    : b\n", "[{k: {?          # c\n      a : b}}]\n",
		},
		{
			map[string]any{"preserve_comment_indents": true, "pad_line_comments": 3},
			"{? # c\n  a\n  : b}\n", "{?   # c\n  a : b}\n",
		},
		{nil, "{?      # c\n  a\n  : b}\n", "{? # c\n  a : b}\n"},
		// What is written before it reaches the column.
		{map[string]any{"preserve_comment_indents": true}, "x:\n-  # c\n  a: 1\n", "x:\n  - # c\n    a: 1\n"},
		{
			map[string]any{"preserve_comment_indents": true, "pad_line_comments": 3},
			"x:\n-  # c\n  a: 1\n", "x:\n  -   # c\n    a: 1\n",
		},
		// Without the option.
		{nil, "-      # c\n  a: 1\n", "- # c\n  a: 1\n"},
		{map[string]any{"pad_line_comments": 2}, "-      # c\n  a: 1\n", "-  # c\n  a: 1\n"},
	} {
		f := formatter(t, row.config)

		out, err := f.Format([]byte(row.in))
		if err != nil || string(out) != row.want {
			t.Errorf("%v: %q was written as %q (%v), want %q", row.config, row.in, out, err, row.want)

			continue
		}

		if again, err := f.Format(out); err != nil || string(again) != row.want {
			t.Errorf("%v: %q was written as %q, and that as %q (%v)", row.config, row.in, out, again, err)
		}
	}
}
