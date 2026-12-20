// What the formatter does with a comment that one form of a document
// holds on one node and the form it is written in holds on another: it is
// written where the second form has it, and stays there.

package basic_test

import "testing"

// TestContractACommentIsWrittenWhereTheWrittenFormHoldsIt: the comment at
// the end of the line of a key that is a flow sequence is written, once
// the sequence is a block one, on the line of the value indicator, with
// the value's own after it on that line, and the value under them; the
// comment that was before the value indicator follows, on a line of its
// own. The comments between a value indicator and a block sequence whose
// dashes stand at the key's column stand at that column too, with no empty
// line before them that the text had not. The comment of the line of a
// block sequence's anchor stays on that line when the sequence is written
// as a flow one. Formatted again, each is written the same.
func TestContractACommentIsWrittenWhereTheWrittenFormHoldsIt(t *testing.T) {
	t.Parallel()

	var (
		block      = map[string]any{"force_array_style": "block"}
		flow       = map[string]any{"force_array_style": "flow"}
		indentless = map[string]any{"indentless_arrays": true}
		both       = map[string]any{"force_array_style": "block", "indentless_arrays": true}
		indented   = map[string]any{"indent_root_array": true}
	)

	for _, row := range []struct {
		config   map[string]any
		in, want string
	}{
		{block, "? [a] #c\n: b\n", "? - a\n: #c\n  b\n"},
		{block, "? [a] #c\n: |\n  b\n", "? - a\n: #c\n  |\n  b\n"},
		{block, "? [a] #c\n: b\n#d\ne: f\n", "? - a\n: #c\n  b\n#d\ne: f\n"},
		{block, "? [a, b] #c\n: c\n#d\nd: e\n", "? - a\n  - b\n: #c\n  c\n#d\nd: e\n"},
		{block, "? [a] #c\n: [b]\n", "? - a\n: #c\n  - b\n"},
		{block, "? [a] #c\n: {b: c}\n", "? - a\n: #c\n  {b: c}\n"},
		{block, "? [a] #c\n: &x\n  - b\n", "? - a\n: #c\n  &x\n  - b\n"},
		{block, "? [a] #c\n: #d\n  #e\n  [b]\n", "? - a\n: #c #d\n  #e\n  - b\n"},
		{block, "? [a] #c\n:\n", "? - a\n: #c\n"},
		{block, "? [a] #c\n#h\n: b\n", "? - a\n: #c\n  #h\n  b\n"},
		{block, "? [a] #c\n#h\n: #d\n", "? - a\n: #c\n\n#h\n#d\n"},
		{both, "? [a] #c\n: [b]\n", "? - a\n: #c\n- b\n"},

		{indentless, "? a\n:\n  #c\n  - b\n", "? a\n:\n#c\n- b\n"},
		{indentless, "? a\n: #c\n  #d\n  - b\n", "? a\n: #c\n#d\n- b\n"},
		{indentless, "? a\n: #c\n\n  #d\n  - b\n", "? a\n: #c\n\n#d\n- b\n"},
		{indentless, "? a\n#h\n:\n  #c\n  - b\n", "? a\n#h\n:\n#c\n- b\n"},
		{indentless, "? k\n: #a\n  -\n    &x #b\n    v\n", "? k\n: #a\n- &x #b\n  v\n"},
		{indentless, "k:\n  ? a\n  : #c\n    #d\n    - b\n", "k:\n  ? a\n  : #c\n  #d\n  - b\n"},
		// Its anchor on a line of its own is not at the key's column.
		{indentless, "? a\n: #c\n  #d\n  &x\n  - b\n", "? a\n: #c\n  #d\n  &x\n- b\n"},

		{flow, "? |\n  a\n: &x #c\n  - v\n", "? |\n  a\n: &x #c\n  [v]\n"},

		{indented, "#h\n- b\n", "  #h\n  - b\n"},

		// The comments before the indicator of a value read as nothing,
		// with the empty line between them.
		{nil, "? k\n#c\n\n#d\n: #L\ny: z\n", "? k\n#c\n\n#d\n: #L\ny: z\n"},
		{nil, "? k\n#c\n\n#d\n: #L\n", "? k\n#c\n\n#d\n: #L\n"},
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

// TestContractALineCommentKeepsItsColumnAfterAnAnchorsLine: with
// preserve_comment_indents, the comment at the end of a line keeps its
// column when the line before it, the one of the anchor or tag of the
// collection it is in, has a comment too, which keeps its own. Formatted
// again, each is written the same.
func TestContractALineCommentKeepsItsColumnAfterAnAnchorsLine(t *testing.T) {
	t.Parallel()

	f := formatter(t, map[string]any{"preserve_comment_indents": true})

	for in, want := range map[string]string{
		"&x #f\n? k #g\n: q\n":               "&x #f\nk:  #g\n  q\n",
		"&x   #f\nk:    #g\n  q\n":           "&x   #f\nk:    #g\n  q\n",
		"- !t   #f\n  k:    #g\n    q\n":     "- !t   #f\n  k:    #g\n    q\n",
		"&x #f\nk: q    #g\n":                "&x #f\nk: q    #g\n",
		"k: &x   #f\n  j: q      #g\n":       "k: &x   #f\n  j: q      #g\n",
		"k: !t     #f\n  - q    #g\n  - r\n": "k: !t     #f\n  - q    #g\n  - r\n",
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
