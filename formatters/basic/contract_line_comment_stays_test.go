// What the formatter does with a comment at the end of a line: it stays on
// that line, and is written there again on a second run.

package basic_test

import (
	"strings"
	"testing"
)

// TestContractACommentAtTheEndOfALineStaysOnIt: the comment after a value
// indicator stays after it, and the value takes the next line, whether the
// key is a scalar or a block collection, whose own entries take none of
// it; the comment on a properties line stays on it; and the comment after
// a dash that holds nothing stays after the dash, with the comment under
// it under it; the comment after the indicator of an explicit key keeps
// the empty line under it. However far on the line the comment stands.
func TestContractACommentAtTheEndOfALineStaysOnIt(t *testing.T) {
	t.Parallel()

	indentless := map[string]any{"indentless_arrays": true}
	flow := map[string]any{"force_array_style": "flow"}

	for _, row := range []struct {
		config   map[string]any
		in, want string
	}{
		{nil, "a: #z0\n  b\n", "a: #z0\n  b\n"},
		{nil, "a: #z0\n  [b]\n", "a: #z0\n  [b]\n"},
		{nil, "a: #z0\n  - b\n", "a: #z0\n  - b\n"},
		{nil, "{a: #z0\n  b, c: d}\n", "{a: #z0\n  b, c: d}\n"},
		{nil, "a:" + strings.Repeat(" ", 2000) + "#z0\n  b\n", "a: #z0\n  b\n"},
		{nil, "? a #z0\n: b\n", "a: #z0\n  b\n"},
		{nil, "? i1: 1\n: #z0\n  - a\n", "? i1: 1\n: #z0\n  - a\n"},
		{nil, "? - i1\n: #z0\n  a\n", "? - i1\n: #z0\n  a\n"},
		{nil, "? - - i1\n: #z0\n  a\n", "? - - i1\n: #z0\n  a\n"},
		{nil, "? a:\n    b: 1\n: #z0\n  v\n", "? a:\n    b: 1\n: #z0\n  v\n"},
		{nil, "? a: [b]\n: #z0\n  c\n", "? a: [b]\n: #z0\n  c\n"},
		{nil, "? a:\n    - b\n: #z0\n  c\n", "? a:\n    - b\n: #z0\n  c\n"},
		{nil, "? !t #z0\n  a: b\n: c\n", "? !t #z0\n  a: b\n: c\n"},
		{indentless, "? i1: 1\n: #z0\n  - a\n", "? i1: 1\n: #z0\n- a\n"},
		{indentless, "? a:\n    - b\n: #z0\n  c\n", "? a:\n  - b\n: #z0\n  c\n"},
		{flow, "? i1: 1\n: #z0\n  - a\n", "? i1: 1\n: #z0\n  [a]\n"},
		{flow, "? a:\n    - b\n: #z0\n  c\n", "? a: [b]\n: #z0\n  c\n"},
		{flow, "linters: #z0\n  - a\n  - b\n", "linters: #z0\n  [a, b]\n"},
		{nil, "? #z0\n\n  #z1\n  y: x\n: c\n", "? #z0\n\n  #z1\n  y: x\n: c\n"},
		{nil, "?\n#z0\n\n#z1\n- x\n: c\n", "?\n  #z0\n\n  #z1\n  - x\n: c\n"},
		{nil, "? #z0\n: c\n", "null: #z0\n  c\n"},
		{nil, "- a\n- #z0\n- b\n", "- a\n- #z0\n- b\n"},
		{nil, "- #z0\n", "- #z0\n"},
		{nil, "- #z0\n- b\n", "- #z0\n- b\n"},
		{nil, "- - #z0\n  - b\n", "- - #z0\n  - b\n"},
		{nil, "a:\n  - #z0\nc: d\n", "a:\n  - #z0\nc: d\n"},
		{nil, "- #z0\n#z1\n\n- b\n", "- #z0\n#z1\n\n- b\n"},
		{nil, "- #z0\n\n#z1\n- b\n", "- #z0\n#z1\n- b\n"},
		{indentless, "a:\n  - #z0\n  #z1\nc: d\n", "a:\n- #z0\n#z1\n\nc: d\n"},
		{flow, "- a\n- #z0\n- b\n", "[a, null, #z0\n  b]\n"},
		{flow, "- #z0\n", "[null, #z0\n]\n"},
	} {
		f := formatter(t, row.config)

		out, err := f.Format([]byte(row.in))
		if err != nil || string(out) != row.want {
			t.Errorf("%v: %.40q was written as %q (%v), want %q", row.config, row.in, out, err, row.want)

			continue
		}

		if again, err := f.Format(out); err != nil || string(again) != row.want {
			t.Errorf("%v: %.40q was written as %q, and that as %q (%v)", row.config, row.in, out, again, err)
		}
	}
}
