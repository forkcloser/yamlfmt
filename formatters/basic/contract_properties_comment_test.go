// What the formatter does with the comments around the line of a block
// collection's tag or anchor: they stay on the side of that line they were
// read on, and are written there again on a second run.

package basic_test

import "testing"

// TestContractACommentOverAPropertiesLineStaysOverIt: the comment over a
// collection that opens with a tag or an anchor stays over that line, for
// an item, an explicit key, a value and a document's root, and the comment
// on that line stays on it; a value's properties take the line under the
// comment, the key's own comment staying on the key's line. The comment
// between a tag's line and an anchor's stays before the second line's
// comment. Under a forced flow style the comment on that line stays before
// the entries: at the end of the key's line when there is a key, over the
// collection otherwise.
func TestContractACommentOverAPropertiesLineStaysOverIt(t *testing.T) {
	t.Parallel()

	indentless := map[string]any{"indentless_arrays": true}
	flow := map[string]any{"force_array_style": "flow"}
	block := map[string]any{"force_array_style": "block"}

	for _, row := range []struct {
		config   map[string]any
		in, want string
	}{
		{nil, "#z0\n- !t\n  - a\n- b\n", "#z0\n- !t\n  - a\n- b\n"},
		{nil, "- x\n#z0\n- !t\n  a: 1\n- b\n", "- x\n#z0\n- !t\n  a: 1\n- b\n"},
		{nil, "#z0\n? !t #z1\n  a: b\n: c\n", "#z0\n? !t #z1\n  a: b\n: c\n"},
		{nil, "#z0\n!t\na: 1\n", "#z0\n!t\na: 1\n"},
		{nil, "#z0\n!t #z1\na: 1\n", "#z0\n!t #z1\na: 1\n"},
		{nil, "#z0\n&a\n- x\n", "#z0\n&a\n- x\n"},
		{nil, "k:\n  #z0\n  !t #z1\n  - a\nj: 2\n", "k:\n  #z0\n  !t #z1\n  - a\nj: 2\n"},
		{nil, "k:\n  #z0\n  &x\n  a: 1\nj: 2\n", "k:\n  #z0\n  &x\n  a: 1\nj: 2\n"},
		{nil, "k: #z0\n  !t\n  - a\nj: 2\n", "k: #z0\n  !t\n  - a\nj: 2\n"},
		{nil, "k: #z0\n  !t #z1\n  - a\nj: 2\n", "k: #z0\n  !t #z1\n  - a\nj: 2\n"},
		{nil, "k: !t #z0\n  - a\nj: 2\n", "k: !t #z0\n  - a\nj: 2\n"},
		{nil, "!t\n#z0\n&x #z1\na: 1\n", "&x !t\n#z0\n#z1\na: 1\n"},
		{nil, "!t #z0\n#z1\n&x #z2\na: 1\n", "&x !t #z0\n#z1\n#z2\na: 1\n"},
		{nil, "- !t\n#z0\n  &x #z1\n  - a\n", "- &x !t\n  #z0\n  #z1\n  - a\n"},
		{indentless, "k:\n  #z0\n  !t #z1\n  - a\nj: 2\n", "k:\n  #z0\n  !t #z1\n- a\nj: 2\n"},
		{indentless, "#z0\n? !t #z1\n- a\n: v\n", "#z0\n? !t #z1\n  - a\n: v\n"},
		{block, "#z0\n[!t [a], b]\n", "#z0\n- !t\n  - a\n- b\n"},
		{flow, "k: &x #z0\n  - a #z1\nj: 1\n", "k: #z0\n  &x [a, #z1\n  ]\nj: 1\n"},
		{flow, "k: &x #z0\n  - a\nj: 1\n", "k: #z0\n  &x [a]\nj: 1\n"},
		{flow, "&x #z0\n- a\n", "#z0\n&x [a]\n"},
		{flow, "- x\n- &x #z0\n  a: 1 #z1\n- b\n", "[x,\n  #z0\n  &x {a: 1, #z1\n  }, b]\n"},
		{flow, "!t #z0\n- a #z1\n- b\n", "#z0\n!t [a, #z1\n  b]\n"},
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
