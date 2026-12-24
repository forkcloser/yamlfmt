// What the formatter does with two comments an empty line parts: they
// keep their order, and are written once and the same again.

package basic_test

import "testing"

// TestContractCommentsAnEmptyLinePartsKeepTheirOrder: the comment on the
// line of a dash that holds nothing stays on that line, and the comment
// under it stays under it; and between a key that is a block
// collection and its value indicator both comments are the value's, and
// are written there, before the indicator. A
// sequence that is a key keeps its indent with indentless arrays, where a
// comment after its last item, at the key's column, is the value's; and a
// comment after a null item that ends a document stays the key's.
func TestContractCommentsAnEmptyLinePartsKeepTheirOrder(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		config   map[string]any
		in, want string
	}{
		{nil, "- #za\n#zb\n\n- v\n", "- #za\n#zb\n\n- v\n"},
		{nil, "k:\n- #za\n#zb\n\nj: 1\n", "k:\n  - #za\n#zb\n\nj: 1\n"},
		{nil, "? a: b\n#zz\n\n  #zy\n: c\nd: e\n", "? a: b\n#zz\n\n#zy\n: c\nd: e\n"},
		{nil, "? - c\n#zz\n\n#zy\n: d\n", "? - c\n#zz\n\n#zy\n: d\n"},
		{map[string]any{"indentless_arrays": true}, "? - c\n  #zz\n: d\n", "? - c\n  #zz\n: d\n"},
		{map[string]any{"indentless_arrays": true}, "?\n- c\n#zz\n\n: d\n", "? - c\n#zz\n: d\n"},
		{map[string]any{"indentless_arrays": true}, "? - c: 1\n  #zz\n: d\n", "? - c: 1\n  #zz\n: d\n"},
		{map[string]any{"indentless_arrays": true}, "? - c\n: - d\n", "? - c\n:\n- d\n"},
		{map[string]any{"indentless_arrays": true}, "k:\n  -\n\n  #zb\n", "k:\n-\n#zb\n"},
		{nil, "k:\n  -\n#zb\n", "k:\n  -\n#zb\n"},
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
