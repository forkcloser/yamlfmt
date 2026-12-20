// What the formatter does with the comments around the line of a node's
// tag or anchor: they stay on the side of that line they were read on, and
// those between the tag or the anchor and the content that starts on a
// later line stay between the two. They are written there again on a
// second run.

package basic_test

import "testing"

// TestContractACommentOverAPropertiesLineStaysOverIt: the comment over a
// collection that opens with a tag or an anchor stays over that line, for
// an item, an explicit key, a value and a document's root, and the comment
// on that line stays on it; a value's properties take the line under the
// comment, the key's own comment staying on the key's line. The comment
// between a tag's line and an anchor's stays before the second line's
// comment. Under a forced flow style the comment on that line stays on it,
// after the tag or the anchor, and the collection opens on the next line.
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
		{flow, "k: &x #z0\n  - a #z1\nj: 1\n", "k: &x #z0\n  [a, #z1\n  ]\nj: 1\n"},
		{flow, "k: &x #z0\n  - a\nj: 1\n", "k: &x #z0\n  [a]\nj: 1\n"},
		{flow, "&x #z0\n- a\n", "&x #z0\n[a]\n"},
		{flow, "- x\n- &x #z0\n  a: 1 #z1\n- b\n", "[x, &x #z0\n  {a: 1, #z1\n  }, b]\n"},
		{flow, "!t #z0\n- a #z1\n- b\n", "!t #z0\n[a, #z1\n  b]\n"},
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

// TestContractACommentAfterPropertiesStaysAfterThem: the comment at the end
// of the line of a node's tag or anchor stays on that line, and the node's
// content on the line under it; the comments on lines of their own between
// the two stay there, at the content's indent. For a scalar, a flow
// collection and a block collection, as a sequence entry, a value, a key,
// a document's root and an entry of a flow collection; whatever the indent
// of the sequence, with empty lines retained or not, and when the style of
// the sequences is forced, either way. The comment of a node that reads as
// nothing stays on its line.
//
// With the anchor and the tag on two lines, they are written on one, and
// the comments under it in their order.
func TestContractACommentAfterPropertiesStaysAfterThem(t *testing.T) {
	t.Parallel()

	var (
		indented   = map[string]any{"indent_root_array": true}
		indentless = map[string]any{"indentless_arrays": true}
		retained   = map[string]any{"retain_line_breaks": true}
		flow       = map[string]any{"force_array_style": "flow"}
		block      = map[string]any{"force_array_style": "block"}
		trimmed    = map[string]any{"trim_trailing_whitespace": true}
	)

	for _, row := range []struct {
		config   map[string]any
		in, want string
	}{
		{nil, "- !t #c\n  a\n- b\n", "- !t #c\n  a\n- b\n"},
		{nil, "- !t\n  #c\n  a\n- b\n", "- !t\n  #c\n  a\n- b\n"},
		{nil, "- !t\n    #c\n  a\n- b\n", "- !t\n  #c\n  a\n- b\n"},
		{nil, "a: &x #c\n  b\nc: d\n", "a: &x #c\n  b\nc: d\n"},
		{nil, "a: &x\n  #c\n  b\nc: d\n", "a: &x\n  #c\n  b\nc: d\n"},
		{nil, "a: &x #c\n  #d\n  b\n", "a: &x #c\n  #d\n  b\n"},
		{nil, "a: &x #c\n  #d\n\n  #e\n  b\n", "a: &x #c\n  #d\n\n  #e\n  b\n"},
		{nil, "a: &x #c\n\n  b\n", "a: &x #c\n  b\n"},
		{nil, "a: &x #c\n\n  #d\n  b\n", "a: &x #c\n\n  #d\n  b\n"},
		{nil, "- !t #c\n\n  #d\n  - a\n- b\n", "- !t #c\n\n  #d\n  - a\n- b\n"},
		{nil, "- k:\n    - a\n- !t #c\n\n  #d\n  k: v\n", "- k:\n    - a\n- !t #c\n\n  #d\n  k: v\n"},
		{flow, "- !t #c\n\n  #d\n  - a\n- b\n", "[!t #c\n\n  #d\n  [a], b]\n"},
		{flow, "a: !t #c\n\n  #d\n  b\n", "a: !t #c\n\n  #d\n  b\n"},
		{block, "a: !t #c\n\n  #d\n  [b]\n", "a: !t #c\n\n  #d\n  - b\n"},
		{nil, "a: &x #c\n  b #l\n", "a: &x #c\n  b #l\n"},
		{nil, "a:\n  #h\n  &x #c\n  b\n", "a:\n  #h\n  &x #c\n  b\n"},
		{nil, "k:\n  - !t #c\n    a\n", "k:\n  - !t #c\n    a\n"},
		{nil, "!t #c\na\n", "!t #c\na\n"},
		{nil, "!t\n#c\na\n", "!t\n#c\na\n"},
		{nil, "a: 1\n--- !t #c\nb\n", "a: 1\n---\n!t #c\nb\n"},
		{nil, "? !t #c\n  a\n: b\n", "? !t #c\n  a\n: b\n"},
		{nil, "? a\n: !t #c\n  b\n", "a: !t #c\n  b\n"},
		{nil, "- !t #c\n  |\n  a\n", "- !t #c\n  |\n  a\n"},
		{nil, "- !t #c\n  [a]\n", "- !t #c\n  [a]\n"},
		{nil, "a: !t #c\n  [b] #d\n", "a: !t #c\n  [b] #d\n"},
		{nil, "[a, !t #c\n  b, c]\n", "[a, !t #c\n  b, c]\n"},
		{nil, "[\n  !t\n  ,\n  &x #c\n  b\n  ,\n  ? c\n  : d\n]\n", "[!t '', &x #c\n  b, {c: d}]\n"},
		{nil, "[\n  !t\n  ,\n  &x\n    #c\n  b\n]\n", "[!t '', &x\n  #c\n  b]\n"},
		{nil, "{a: !t #c\n  b}\n", "{a: !t #c\n  b}\n"},
		{nil, "- #g\n  !t #k\n  a\n", "- #g\n  !t #k\n  a\n"},
		{nil, "- #g\n  #h\n  !t #k\n  #i\n  a\n", "- #g\n  #h\n  !t #k\n  #i\n  a\n"},
		{nil, "a: !t #c\n  b: c\nd: e\n", "a: !t #c\n  b: c\nd: e\n"},
		{nil, "a: !t #c\n  # d\n  - b\n", "a: !t #c\n  # d\n  - b\n"},
		{nil, "&x #c\n- a\n", "&x #c\n- a\n"},
		{nil, "- !t #c\n", "- !t #c\n"},
		{nil, "a: &x #c\nb: c\n", "a: &x #c\nb: c\n"},
		{nil, "- &x #1\n  !t #2\n  a\n", "- &x !t #1\n  #2\n  a\n"},
		{nil, "- k:\n    - a\n- !t #c\n  #d\n  k: v\n", "- k:\n    - a\n- !t #c\n  #d\n  k: v\n"},
		{nil, "- k:\n    - a\n- !t #c\n  #d\n  v\n- |\n  z\n", "- k:\n    - a\n- !t #c\n  #d\n  v\n- |\n  z\n"},
		{nil, "- k:\n    - a\n- !t\n  #c\n  - a\n  # f\n", "- k:\n    - a\n- !t\n  #c\n  - a\n  # f\n"},
		{nil, "- &x #1\n  !t a\n", "- &x !t #1\n  a\n"},
		{nil, "- &x\n  #1\n  !t\n  #2\n  a\n", "- &x !t\n  #1\n  #2\n  a\n"},

		{indented, "- !t #c\n  a\n- b\n", "  - !t #c\n    a\n  - b\n"},
		{indented, "- !t\n  #c\n  a\n", "  - !t\n    #c\n    a\n"},
		{indented, "- - &x #c\n    a\n", "  - - &x #c\n      a\n"},
		{indented, "!t #c\n- a\n", "  !t #c\n  - a\n"},

		{indentless, "k:\n  - !t #c\n    a\n", "k:\n- !t #c\n  a\n"},
		{indentless, "k:\n- &x\n  #c\n  a\n", "k:\n- &x\n  #c\n  a\n"},
		{indentless, "k: !t #c\n  - a\n", "k: !t #c\n- a\n"},
		{indentless, "k: &x #c\n  v\n", "k: &x #c\n  v\n"},

		{retained, "a: &x #c\n\n  #d\n\n  b\n", "a: &x #c\n\n  #d\n\n  b\n"},
		{retained, "a: &x #c\n\n  b\n", "a: &x #c\n\n  b\n"},
		{retained, "a: &x\n  #c\n\n  b\n", "a: &x\n  #c\n\n  b\n"},
		{retained, "- !t\n\n  #c\n  a\n", "- !t\n\n  #c\n  a\n"},
		{retained, "a: !t #c\n\n  - b\n", "a: !t #c\n\n  - b\n"},
		{retained, "[a, !t #c\n\n  b]\n", "[a, !t #c\n\n  b]\n"},
		{retained, "- !t #c\n  a\n", "- !t #c\n  a\n"},

		{flow, "- !t #c\n  a\n- b\n", "[!t #c\n  a, b]\n"},
		{flow, "- !t\n  #c\n  a\n", "[!t\n  #c\n  a]\n"},
		{flow, "k:\n  - !t #c\n    a\n", "k: [!t #c\n  a]\n"},
		{flow, "a: !t #c\n  - b\n", "a: !t #c\n  [b]\n"},
		{flow, "a: !t #c\n  # d\n  - b\n", "a: !t #c\n  # d\n  [b]\n"},
		{flow, "- &x #c\n  - a\n", "[&x #c\n  [a]]\n"},
		{flow, "- &x #c\n  a: 1\n", "[&x #c\n  {a: 1}]\n"},
		{flow, "- - !t #c\n    [a, b]\n", "[[!t #c\n    [a, b]]]\n"},
		{flow, "? !t #c\n  - a\n: b\n", "? !t #c\n  [a]\n: b\n"},
		{flow, "- #g\n  !t #k\n  a\n", "[\n  #g\n  !t #k\n  a]\n"},
		{flow, "a: &x #c\n  b\n", "a: &x #c\n  b\n"},

		{block, "[a, !t #c\n  b, c]\n", "- a\n- !t #c\n  b\n- c\n"},
		{block, "[!t\n  #c\n  a]\n", "- !t\n  #c\n  a\n"},
		{block, "a: !t #c\n  [b]\n", "a: !t #c\n  - b\n"},
		{block, "a: !t #c\n  #d\n  [b]\n", "a: !t #c\n  #d\n  - b\n"},
		{block, "[&x #c\n  [a], b]\n", "- &x #c\n  - a\n- b\n"},
		{block, "- - !t #c\n    [a, b]\n", "- - !t #c\n    - a\n    - b\n"},
		{block, "- !t #c\n  a\n- b\n", "- !t #c\n  a\n- b\n"},
		{block, "a: !t #c\n  - b\n", "a: !t #c\n  - b\n"},
		// A block collection has the lines under its properties as any node
		// has them: it keeps them when its style is forced, either way, and
		// with its properties on a line of their own.
		{nil, "k:\n  !t #c\n  #d\n  - a\n", "k: !t #c\n  #d\n  - a\n"},
		{nil, "-\n  &x #c\n  #d\n  a: b\n", "- &x #c\n  #d\n  a: b\n"},
		{nil, "?\n  !t #c\n  #d\n  - a\n: b\n", "? !t #c\n  #d\n  - a\n: b\n"},
		{nil, "? k\n:\n  !t #c\n  #d\n  - a\n", "k: !t #c\n  #d\n  - a\n"},
		{indented, "- !t #c\n  #d\n  - a\n", "  - !t #c\n    #d\n    - a\n"},
		{indentless, "k: !t #c\n  #d\n  - a\n", "k: !t #c\n#d\n- a\n"},
		{retained, "k: !t #c\n\n  #d\n\n  - a\n", "k: !t #c\n\n  #d\n\n  - a\n"},
		{flow, "!t #c\n#d\n- a\n", "!t #c\n#d\n[a]\n"},
		{block, "!t #c\n#d\n[a]\n", "!t #c\n#d\n- a\n"},
		{flow, "k: !t\n  #d\n  - a\n", "k: !t\n  #d\n  [a]\n"},
		{block, "k: !t\n  #d\n  [a]\n", "k: !t\n  #d\n  - a\n"},
		{flow, "k:\n  !t #c\n  #d\n  - a\n", "k: !t #c\n  #d\n  [a]\n"},
		{block, "?\n  !t #c\n  #d\n  [a]\n: b\n", "? !t #c\n  #d\n  - a\n: b\n"},
		{block, "- !t #c\n\n  #d\n  [a, [b]]\n", "- !t #c\n\n  #d\n  - a\n  - - b\n"},
		{flow, "- !t #c\n  #d\n  - #i\n    a\n", "[!t #c\n  #d\n  [\n    #i\n    a]]\n"},
		// Under an indicator on a line of its own that has comments, both
		// keep their lines, whatever the kind and the style forced.
		{nil, "-\n  #g\n  !t #c\n  #d\n  - a\n- b\n", "-\n  #g\n  !t #c\n  #d\n  - a\n- b\n"},
		{flow, "-\n  #g\n  !t #c\n  #d\n  - a\n- b\n", "[\n  #g\n  !t #c\n  #d\n  [a], b]\n"},
		{block, "-\n  #g\n  !t #c\n  #d\n  [a]\n- b\n", "-\n  #g\n  !t #c\n  #d\n  - a\n- b\n"},
		{nil, "- #i\n  #g\n  &x #c\n  #d\n  a: b\n", "- #i\n  #g\n  &x #c\n  #d\n  a: b\n"},
		{nil, "- #i\n  &x #c\n  a\n", "- #i\n  &x #c\n  a\n"},
		{nil, "? #i\n  !t #c\n  #d\n  - a\n: v\n", "? #i\n  !t #c\n  #d\n  - a\n: v\n"},
		{flow, "? #i\n  !t #c\n  #d\n  - a\n: v\n", "? #i\n  !t #c\n  #d\n  [a]\n: v\n"},
		{nil, "? k\n: #i\n  #g\n  !t #c\n  #d\n  - a\n", "? k\n: #i\n  #g\n  !t #c\n  #d\n  - a\n"},
		{flow, "? k\n: #i\n  #g\n  !t #c\n  #d\n  - a\n", "? k\n: #i\n  #g\n  !t #c\n  #d\n  [a]\n"},
		{block, "? k\n: #i\n  #g\n  !t #c\n  #d\n  [a]\n", "? k\n: #i\n  #g\n  !t #c\n  #d\n  - a\n"},
		// The spaces that end its lines are trimmed as those of any comment.
		{trimmed, "- !t #c  \n  #d  \n  a\n- b\n", "- !t #c\n  #d\n  a\n- b\n"},
		{trimmed, "k: &x #c  \n  #d  \n  - a\n", "k: &x #c\n  #d\n  - a\n"},
		{trimmed, "k: &x #c  \n  #d  \n  [a]\n", "k: &x #c\n  #d\n  [a]\n"},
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

// TestContractACommentAfterPropertiesKeepsItsColumn: with comment indents
// preserved, the comment at the end of the line of a node's tag or anchor
// is written at the column it had, for a block collection and for a node
// whose content is under that line.
func TestContractACommentAfterPropertiesKeepsItsColumn(t *testing.T) {
	t.Parallel()

	f := formatter(t, map[string]any{"preserve_comment_indents": true})

	for _, in := range []string{
		"a: &x      # c\n  b: 1\nc: 2      # d\n",
		"- !t       # c\n  - b\n",
		"a: &x      # c\n  b\nc: 2      # d\n",
		"a: !t      # c\n  [b]\n",
		"a: !t      # c\n  # e\n  b\n",
	} {
		out, err := f.Format([]byte(in))
		if err != nil || string(out) != in {
			t.Errorf("%q was written as %q (%v)", in, out, err)
		}
	}
}
