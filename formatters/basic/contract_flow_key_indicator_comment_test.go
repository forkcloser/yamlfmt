// What the formatter does with the comment on the line of a question mark
// in a flow collection, and with the empty line after the comment of an
// indicator's line there.

package basic_test

import "testing"

// TestContractACommentOnAFlowQuestionMarksLineStaysOnIt: in a flow
// collection, the comment at the end of the line of a question mark whose
// key starts on a later line stays there, before the key, with the
// comments between the two under it: written after the key it would stand
// after it, and after the key's own line comment. A key that reads as
// nothing has no later line, and the comment is its line's. The text is
// written the same again.
func TestContractACommentOnAFlowQuestionMarksLineStaysOnIt(t *testing.T) {
	t.Parallel()

	f := formatter(t, nil)

	for in, want := range map[string]string{
		"{? # c\n  a\n  : b}\n":                        "{? # c\n  a : b}\n",
		"{? # c\n  # d\n  a\n  : b}\n":                 "{? # c\n  # d\n  a : b}\n",
		"{? # c\n\n  # d\n  a\n  : b}\n":               "{? # c\n\n  # d\n  a : b}\n",
		"[ ? # c\n    a # d\n]\n":                      "[{? # c\n    a # d\n    : null}]\n",
		"[? # c\n  a\n  : b]\n":                        "[{? # c\n    a : b}]\n",
		"k:\n  - {x: 1, ? # c\n    a\n    : b}\n":      "k:\n  - {x: 1, ? # c\n    a : b}\n",
		"{? # c\n  a # d\n  : # e\n  b, f: g}\n":       "{? # c\n  a # d\n  : # e\n  b, f: g}\n",
		"{\n  # h\n  ? # c\n  a\n  : b\n}\n":           "{\n  # h\n  ? # c\n  a : b}\n",
		"{? # c\n  [x]\n  : b}\n":                      "{? # c\n  [x] : b}\n",
		"{? # c\n  : b}\n":                             "{null: # c\n  b}\n",
		"? # c\n  a\n: {? # d\n   e\n   : f}\n":        "? # c\n  a\n: {? # d\n  e : f}\n",
		"- ? # c\n    a\n  : - {? # d\n       e: f}\n": "- ? # c\n    a\n  : - {? # d\n      e : f}\n",
	} {
		out, err := f.Format([]byte(in))
		if err != nil || string(out) != want {
			t.Errorf("%q was written as %q (%v), want %q", in, out, err, want)

			continue
		}

		if again, err := f.Format(out); err != nil || string(again) != want {
			t.Errorf("%q was written as %q, and that as %q (%v)", in, out, again, err)
		}
	}
}

// TestContractAnIndicatorsCommentIsWrittenTheSameInAFlowCollection: the
// comments of the line of a question mark, and of a value indicator that
// starts its line, are written in a flow collection as they stand in a
// block one, the empty line after the first of them included: a block
// collection written as a flow one is written the same again, and so is a
// flow one written as a block one.
func TestContractAnIndicatorsCommentIsWrittenTheSameInAFlowCollection(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		config   map[string]any
		in, want string
	}{
		{
			map[string]any{"force_array_style": "flow"},
			"- ? a # l1\n  : # c2\n\n    # u3\n    b\n",
			"[{? a # l1\n    : # c2\n\n    # u3\n    b}]\n",
		},
		{
			map[string]any{"force_array_style": "flow"},
			"- ? # c2\n    a\n  : b\n",
			"[{? # c2\n    a : b}]\n",
		},
		{
			map[string]any{"force_array_style": "flow"},
			"- ? # c2\n\n    # u3\n    a\n  : b\n",
			"[{? # c2\n\n    # u3\n    a : b}]\n",
		},
		{
			map[string]any{"force_array_style": "flow"},
			"- - ? # c2\n      a\n    : b\n",
			"[[{? # c2\n      a : b}]]\n",
		},
		{
			map[string]any{"force_array_style": "block"},
			"[? # c2\n  a\n  : b]\n",
			"- {? # c2\n  a : b}\n",
		},
		{
			map[string]any{"force_array_style": "block"},
			"[[? # c2\n  a\n  : b]]\n",
			"- - {? # c2\n    a : b}\n",
		},
		{
			map[string]any{"retain_line_breaks": true},
			"{? # c\n\n  # d\n  a\n  : b}\n",
			"{? # c\n\n  # d\n  a : b}\n",
		},
		{
			map[string]any{"retain_line_breaks": true},
			"{? a # l\n  : # c\n\n  # d\n  b}\n",
			"{? a # l\n  : # c\n\n  # d\n  b}\n",
		},
		{
			map[string]any{"retain_line_breaks_single": true},
			"{? # c\n\n\n  # d\n  a\n  : b}\n",
			"{? # c\n\n  # d\n  a : b}\n",
		},
		{
			map[string]any{"retain_line_breaks": true, "force_array_style": "flow"},
			"- ? a # l1\n  : # c2\n\n    # u3\n    b\n",
			"[{? a # l1\n    : # c2\n\n    # u3\n    b}]\n",
		},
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
