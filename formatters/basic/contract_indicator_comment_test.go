// What the formatter does with the comments between a dash, the question
// mark of an explicit key or a value indicator that starts its line, and
// the node that starts on a later line: at the end of the indicator's
// line, and on lines of their own under it.

package basic_test

import (
	"strings"
	"testing"
)

// TestContractACommentOnAnIndicatorsLineStaysOnIt: the comment at the end
// of the line of a dash or of an explicit key's question mark stays on
// that line, and the node under it; so does the one after a value
// indicator that starts its line, whose key keeps its question mark: the
// comment after a key and its value indicator is another, the key's. The
// comments on the lines between the indicator and the node stay there,
// and one empty line between the first and them. A comment on
// a line of its own under a dash or a question mark stays on a line of its
// own under it, at the node's indent, with no empty line before it after
// an entry that ended deeper. A comment before a value indicator whose
// line has one stays before it, the value read as nothing or not. The
// comment of a value indicator that starts its line and has no value
// stays on that line, whatever its key, which keeps its question mark.
// Whatever the indent of the sequence, and with empty lines retained or
// not. The spaces that end these comments are trimmed with those of the
// others.
//
// A sequence written as a flow one has no dash: the comment takes a line
// of its own before the entry, after the entry's head comment and before
// the comments that were under it. The comment of the line of a block
// sequence's anchor or tag, which has no line in the flow form, follows
// them. In a flow mapping the value indicator is written on its key's
// line, and the comment of its line stays at the end of it, unless the key
// has a comment of its own there, one stood before the indicator, or the
// key is written after a question mark, whose line is the key's.
func TestContractACommentOnAnIndicatorsLineStaysOnIt(t *testing.T) {
	t.Parallel()

	var (
		indented   = map[string]any{"indent_root_array": true}
		indentless = map[string]any{"indentless_arrays": true}
		retained   = map[string]any{"retain_line_breaks": true}
		flow       = map[string]any{"force_array_style": "flow"}
		block      = map[string]any{"force_array_style": "block"}
		trimmed    = map[string]any{"trim_trailing_whitespace": true}
		long       = strings.Repeat("k", 129)
	)

	for _, row := range []struct {
		config   map[string]any
		in, want string
	}{
		{nil, "- #c\n  a\n- b\n", "- #c\n  a\n- b\n"},
		{nil, "- a\n- #c\n  b\n", "- a\n- #c\n  b\n"},
		{nil, "- #c\n  a: b\n- c\n", "- #c\n  a: b\n- c\n"},
		{nil, "- #c\n  - a\n", "- #c\n  - a\n"},
		{nil, "- #c\n  [a]\n", "- #c\n  [a]\n"},
		{nil, "- #c\n  |\n  a\n", "- #c\n  |\n  a\n"},
		{nil, "- - #c\n    a\n", "- - #c\n    a\n"},
		{nil, "k:\n  - #c\n    a\n  - b\n", "k:\n  - #c\n    a\n  - b\n"},
		{nil, "k:\n- #c\n  a: b\n", "k:\n  - #c\n    a: b\n"},
		{nil, "#h\n- #c\n  a\n", "#h\n- #c\n  a\n"},
		{nil, "- #c\n  #d\n  a\n", "- #c\n  #d\n  a\n"},
		{nil, "- #c\n  #d\n  a: b\n", "- #c\n  #d\n  a: b\n"},
		{nil, "- #c\n\n  #d\n  a: b\n", "- #c\n\n  #d\n  a: b\n"},
		{nil, "- #c\n\n\n  #d\n  a\n", "- #c\n\n  #d\n  a\n"},
		{nil, "- #c\n\n  a\n", "- #c\n  a\n"},
		{nil, "? #c\n  a\n: b\n", "? #c\n  a\n: b\n"},
		{nil, "? #c\n  - a\n: b\n", "? #c\n  - a\n: b\n"},
		{nil, "? #c\n  a: 1\n: b\n", "? #c\n  a: 1\n: b\n"},
		{nil, "? a\n: #c\n  b\n", "? a\n: #c\n  b\n"},
		{nil, "? - a\n: #c\n  b\n", "? - a\n: #c\n  b\n"},
		{nil, "? - a\n: #c\n  - b\n", "? - a\n: #c\n  - b\n"},
		{nil, "? a #k\n: #c\n  b\n", "? a #k\n: #c\n  b\n"},
		{nil, "? #c\n  a\n: #d\n  b\n", "? #c\n  a\n: #d\n  b\n"},
		// The comment before the value indicator stays before it.
		{nil, "? a\n#h\n: #c\n  b\n", "? a\n#h\n: #c\n  b\n"},
		{nil, "? a\n#h\n: #c\n  - b\n", "? a\n#h\n: #c\n  - b\n"},
		{nil, "k:\n  ? a\n  #h\n  : #c\n    b: c\n", "k:\n  ? a\n  #h\n  : #c\n    b: c\n"},
		// A node that reads as nothing keeps the comment on its line.
		{nil, "- #c\n", "- #c\n"},
		{nil, "- #c\n- b\n", "- #c\n- b\n"},
		// A comment on a line of its own under a dash or a question mark.
		{nil, "-\n  #c\n  a: b\n", "-\n  #c\n  a: b\n"},
		{nil, "-\n  #c\n  a\n- b\n", "-\n  #c\n  a\n- b\n"},
		{nil, "-\n#c\n  a\n", "-\n  #c\n  a\n"},
		{nil, "- a\n-\n  #c\n\n  #d\n  [b]\n", "- a\n-\n  #c\n\n  #d\n  [b]\n"},
		{nil, "#h\n-\n  #c\n  a\n", "#h\n-\n  #c\n  a\n"},
		{nil, "?\n  #c\n  a\n: b\n", "?\n  #c\n  a\n: b\n"},
		{nil, "? a\n:\n  #c\n  b\n", "? a\n:\n  #c\n  b\n"},
		{nil, "? - a\n:\n  #c\n  b\n", "? - a\n:\n  #c\n  b\n"},
		// Two indicators in a row: the comment stays with the inner one.
		{nil, "-\n  - #c\n    a\n", "- - #c\n    a\n"},
		{nil, "-\n  -\n    #c\n    a\n", "- -\n    #c\n    a\n"},
		{nil, "- #c\n  - #d\n    a\n", "- #c\n  - #d\n    a\n"},
		{nil, "?\n  ? #c\n    a\n  : b\n: c\n", "? ? #c\n    a\n  : b\n: c\n"},
		{nil, "- a\n-\n  #c\n  #d\n  b: c\n", "- a\n-\n  #c\n  #d\n  b: c\n"},
		{nil, "-\n  #c\n  - a\n", "-\n  #c\n  - a\n"},
		{nil, "k:\n  -\n    #c\n    a: b\n", "k:\n  -\n    #c\n    a: b\n"},
		{nil, "?\n  #c\n  - a\n: b\n", "?\n  #c\n  - a\n: b\n"},
		// A block collection with its anchor or tag on a line of its own.
		{nil, "- #c\n  #d\n  &x\n  - b\n", "- #c\n  #d\n  &x\n  - b\n"},
		{nil, "? a\n: #c\n  #d\n  &x\n  - b\n", "? a\n: #c\n  #d\n  &x\n  - b\n"},
		{nil, "-\n  #c\n  !t\n  a: b\n", "-\n  #c\n  !t\n  a: b\n"},
		{nil, "? a\n:\n  #c\n  - b\n", "? a\n:\n  #c\n  - b\n"},
		// After an entry that ended deeper, a value on a later line, and a
		// value that reads as nothing with a comment before its indicator.
		{nil, "- k:\n    - a\n- #c\n  #d\n  k: v\n", "- k:\n    - a\n- #c\n  #d\n  k: v\n"},
		{nil, "- k:\n    - a\n- #c\n#d\n  k: v\n", "- k:\n    - a\n- #c\n  #d\n  k: v\n"},
		{nil, "- - - a\n- #c\n  #d\n  - v\n", "- - - a\n- #c\n  #d\n  - v\n"},
		{nil, "- k:\n    - a\n-\n  #d\n  k: v\n", "- k:\n    - a\n-\n  #d\n  k: v\n"},
		{nil, "? a\n: #c\n  |\n  xa\n", "? a\n: #c\n  |\n  xa\n"},
		{nil, "? a\n: #c\n  b\n  #f\nc: d\n", "? a\n: #c\n  b\n#f\nc: d\n"},
		{nil, "a: #c\n  b\n", "a: #c\n  b\n"},
		{nil, "? a\n#h\n: #c\n", "? a\n#h\n: #c\n"},
		{nil, "? a\n#h\n: #c\nb: c\n", "? a\n#h\n: #c\nb: c\n"},
		{nil, "k:\n  ? a\n  #h\n  : #c\n", "k:\n  ? a\n  #h\n  : #c\n"},
		{nil, "- ? a\n  #h\n  : #c\n- b\n", "- ? a\n  #h\n  : #c\n- b\n"},

		{indented, "- #c\n  a\n- b\n", "  - #c\n    a\n  - b\n"},
		{indented, "- #c\n  a: b\n- c\n", "  - #c\n    a: b\n  - c\n"},
		{indented, "- #c\n  - a\n", "  - #c\n    - a\n"},
		{indented, "- - #c\n    a\n", "  - - #c\n      a\n"},
		{indented, "- #c\n  #d\n  a\n", "  - #c\n    #d\n    a\n"},
		{indented, "- #c\n\n  #d\n  a: b\n", "  - #c\n\n    #d\n    a: b\n"},
		{indented, "#h\n- #c\n  a\n", "  #h\n  - #c\n    a\n"},
		{indented, "-\n  #c\n  a: b\n", "  -\n    #c\n    a: b\n"},
		{indented, "-\n  #c\n  a\n", "  -\n    #c\n    a\n"},
		{indented, "-\n  - #c\n    a\n", "  - - #c\n      a\n"},
		{indented, "? #c\n  - a\n: b\n", "? #c\n  - a\n: b\n"},
		{indented, "- #c\n", "  - #c\n"},
		{indented, "- k:\n    - a\n- #c\n  #d\n  k: v\n", "  - k:\n      - a\n  - #c\n    #d\n    k: v\n"},
		{indented, "- k:\n    - a\n- #c\n#d\n  k: v\n", "  - k:\n      - a\n  - #c\n    #d\n    k: v\n"},
		{indented, "- - - a\n- #c\n  #d\n  - v\n", "  - - - a\n  - #c\n    #d\n    - v\n"},
		{indented, "- k:\n    - a\n-\n  #d\n  k: v\n", "  - k:\n      - a\n  -\n    #d\n    k: v\n"},
		{indented, "? a\n: #c\n  b\n", "? a\n: #c\n  b\n"},
		{indented, "? a\n: #c\n  |\n  xa\n", "? a\n: #c\n  |\n  xa\n"},
		{indented, "? a\n: #c\n  b\n  #f\nc: d\n", "? a\n: #c\n  b\n#f\nc: d\n"},
		{indented, "? a\n:\n  #c\n  b\n", "? a\n:\n  #c\n  b\n"},
		{indented, "a: #c\n  b\n", "a: #c\n  b\n"},
		{indented, "? a\n#h\n: #c\n", "? a\n#h\n: #c\n"},
		{indented, "? a\n#h\n: #c\nb: c\n", "? a\n#h\n: #c\nb: c\n"},
		{indented, "k:\n  ? a\n  #h\n  : #c\n", "k:\n  ? a\n  #h\n  : #c\n"},
		{indented, "- ? a\n  #h\n  : #c\n- b\n", "  - ? a\n    #h\n    : #c\n  - b\n"},

		{indentless, "- #c\n  a\n- b\n", "- #c\n  a\n- b\n"},
		{indentless, "k:\n  - #c\n    a\n  - b\n", "k:\n- #c\n  a\n- b\n"},
		{indentless, "k:\n  - #c\n    a: b\n", "k:\n- #c\n  a: b\n"},
		{indentless, "k:\n  - #c\n    #d\n    a\n", "k:\n- #c\n  #d\n  a\n"},
		{indentless, "k:\n  -\n    #c\n    a: b\n", "k:\n-\n  #c\n  a: b\n"},
		{indentless, "k:\n  -\n    #c\n    a\n", "k:\n-\n  #c\n  a\n"},
		{indentless, "k:\n  -\n    - #c\n      a\n", "k:\n- - #c\n    a\n"},
		{indentless, "? #c\n  - a\n: b\n", "? #c\n  - a\n: b\n"},
		{indentless, "? - a\n: #c\n  - b\n", "? - a\n: #c\n- b\n"},
		{indentless, "k:\n  - #c\n", "k:\n- #c\n"},
		{indentless, "- k:\n    - a\n- #c\n  #d\n  k: v\n", "- k:\n  - a\n- #c\n  #d\n  k: v\n"},
		{indentless, "- k:\n    - a\n- #c\n#d\n  k: v\n", "- k:\n  - a\n- #c\n  #d\n  k: v\n"},
		{indentless, "- - - a\n- #c\n  #d\n  - v\n", "- - - a\n- #c\n  #d\n  - v\n"},
		{indentless, "- k:\n    - a\n-\n  #d\n  k: v\n", "- k:\n  - a\n-\n  #d\n  k: v\n"},
		{indentless, "? a\n: #c\n  b\n", "? a\n: #c\n  b\n"},
		{indentless, "? a\n: #c\n  |\n  xa\n", "? a\n: #c\n  |\n  xa\n"},
		{indentless, "? a\n: #c\n  b\n  #f\nc: d\n", "? a\n: #c\n  b\n#f\nc: d\n"},
		{indentless, "? a\n:\n  #c\n  b\n", "? a\n:\n  #c\n  b\n"},
		{indentless, "a: #c\n  b\n", "a: #c\n  b\n"},
		{indentless, "? a\n#h\n: #c\n", "? a\n#h\n: #c\n"},
		{indentless, "? a\n#h\n: #c\nb: c\n", "? a\n#h\n: #c\nb: c\n"},
		{indentless, "k:\n  ? a\n  #h\n  : #c\n", "k:\n  ? a\n  #h\n  : #c\n"},
		{indentless, "- ? a\n  #h\n  : #c\n- b\n", "- ? a\n  #h\n  : #c\n- b\n"},

		{retained, "- #c\n  a\n- b\n", "- #c\n  a\n- b\n"},
		{retained, "- #c\n\n  a\n", "- #c\n\n  a\n"},
		{retained, "- #c\n\n  a: b\n", "- #c\n\n  a: b\n"},
		{retained, "- #c\n\n  #d\n  a\n", "- #c\n\n  #d\n  a\n"},
		{retained, "- #c\n\n  #d\n  a: b\n", "- #c\n\n  #d\n  a: b\n"},
		{retained, "- #c\n  #d\n\n  a\n", "- #c\n  #d\n\n  a\n"},
		{retained, "- a\n\n- #c\n  b\n", "- a\n\n- #c\n  b\n"},
		{retained, "? #c\n\n  a\n: b\n", "? #c\n\n  a\n: b\n"},
		{retained, "? - a\n: #c\n\n  b\n", "? - a\n: #c\n\n  b\n"},
		{retained, "-\n\n  #c\n  a: b\n", "-\n\n  #c\n  a: b\n"},
		{retained, "-\n\n  #c\n  a\n", "-\n\n  #c\n  a\n"},
		{retained, "-\n  #c\n\n  a\n", "-\n  #c\n\n  a\n"},
		{retained, "-\n  #c\n  a\n", "-\n  #c\n  a\n"},
		{retained, "-\n\n  - #c\n\n    a\n", "-\n\n  - #c\n\n    a\n"},
		{retained, "- #c\n", "- #c\n"},
		{retained, "- k:\n    - a\n- #c\n  #d\n  k: v\n", "- k:\n    - a\n- #c\n  #d\n  k: v\n"},
		{retained, "- k:\n    - a\n- #c\n#d\n  k: v\n", "- k:\n    - a\n- #c\n  #d\n  k: v\n"},
		{retained, "- - - a\n- #c\n  #d\n  - v\n", "- - - a\n- #c\n  #d\n  - v\n"},
		{retained, "- k:\n    - a\n-\n  #d\n  k: v\n", "- k:\n    - a\n-\n  #d\n  k: v\n"},
		{retained, "? a\n: #c\n  b\n", "? a\n: #c\n  b\n"},
		{retained, "? a\n: #c\n  |\n  xa\n", "? a\n: #c\n  |\n  xa\n"},
		{retained, "? a\n: #c\n  b\n  #f\nc: d\n", "? a\n: #c\n  b\n#f\nc: d\n"},
		{retained, "? a\n:\n  #c\n  b\n", "? a\n:\n  #c\n  b\n"},
		{retained, "a: #c\n  b\n", "a: #c\n  b\n"},
		{nil, "? a\n: #c\n\n  #d\n  b\n", "? a\n: #c\n\n  #d\n  b\n"},
		{nil, "? a\n: #c\n\n\n  #d\n  - b\n", "? a\n: #c\n\n  #d\n  - b\n"},
		{retained, "? a\n: #c\n\n  #d\n  b\n", "? a\n: #c\n\n  #d\n  b\n"},
		{nil, "? a\n: #c\nb: c\n", "? a\n: #c\nb: c\n"},
		{nil, "? a\n: #c\n", "? a\n: #c\n"},
		{nil, "? a #k\n: #c\nb: c\n", "? a #k\n: #c\nb: c\n"},
		{nil, "a: #c\nb: c\n", "a: #c\nb: c\n"},
		{nil, "- ? a\n  : #c\n- b\n", "- ? a\n  : #c\n- b\n"},
		{retained, "? a\n: #c\nb: c\n", "? a\n: #c\nb: c\n"},
		{indented, "- ? a\n  : #c\n- b\n", "  - ? a\n    : #c\n  - b\n"},
		{indentless, "k:\n  - ? a\n    : #c\n", "k:\n- ? a\n  : #c\n"},
		{block, "? a\n: #c\nb: c\n", "? a\n: #c\nb: c\n"},
		{flow, "? a\n: #c\nb: c\n", "? a\n: #c\nb: c\n"},
		{map[string]any{"max_line_length": 40}, "? " + long + "\n: #c\nb: c\n", "? " + long + "\n: #c\nb: c\n"},
		{nil, "? |\n  a\n: #c\nb: c\n", "? |\n  a\n: #c\nb: c\n"},
		{nil, "? [a]\n: #c\nb: c\n", "? [a]\n: #c\nb: c\n"},
		{retained, "? a\n#h\n: #c\n", "? a\n#h\n: #c\n"},
		{retained, "? a\n#h\n: #c\nb: c\n", "? a\n#h\n: #c\nb: c\n"},
		{retained, "k:\n  ? a\n  #h\n  : #c\n", "k:\n  ? a\n  #h\n  : #c\n"},
		{retained, "- ? a\n  #h\n  : #c\n- b\n", "- ? a\n  #h\n  : #c\n- b\n"},

		{trimmed, "- #c  \n  #d  \n  a\n- b\n", "- #c\n  #d\n  a\n- b\n"},
		{trimmed, "-\n  #d  \n  - a\n- b\n", "-\n  #d\n  - a\n- b\n"},
		{trimmed, "? a\n: #c  \n  b\n", "? a\n: #c\n  b\n"},

		{flow, "- #c\n  a\n- b\n", "[\n  #c\n  a, b]\n"},
		{flow, "- a\n- #c\n  b\n", "[a,\n  #c\n  b]\n"},
		{flow, "- #c\n  a: b\n- c\n", "[\n  #c\n  {a: b}, c]\n"},
		{flow, "- #c\n  - a\n", "[\n  #c\n  [a]]\n"},
		{flow, "- #c\n  #d\n  a\n", "[\n  #c\n  #d\n  a]\n"},
		{flow, "#h\n- #c\n  a\n", "[\n  #h\n  #c\n  a]\n"},
		{flow, "#h\n-\n  #c\n  a\n", "[\n  #h\n  #c\n  a]\n"},
		{flow, "- a\n-\n  #c\n  #d\n  b\n", "[a,\n  #c\n  #d\n  b]\n"},
		{flow, "-\n  - #c\n    a\n", "[[\n    #c\n    a]]\n"},
		{flow, "k:\n  - #c\n    a\n  - b\n", "k: [\n  #c\n  a, b]\n"},
		{flow, "? #c\n  - a\n: b\n", "? #c\n  [a]\n: b\n"},
		{flow, "? - a\n: #c\n  - b\n", "? [a]\n: #c\n  [b]\n"},
		{flow, "? #c\n  a\n: b\n", "? #c\n  a\n: b\n"},
		{flow, "- k:\n    - a\n- #c\n  #d\n  k: v\n", "[{k: [a]},\n  #c\n  #d\n  {k: v}]\n"},
		{flow, "- k:\n    - a\n- #c\n#d\n  k: v\n", "[{k: [a]},\n  #c\n  #d\n  {k: v}]\n"},
		{flow, "- - - a\n- #c\n  #d\n  - v\n", "[[[a]],\n  #c\n  #d\n  [v]]\n"},
		{flow, "- k:\n    - a\n-\n  #d\n  k: v\n", "[{k: [a]},\n  #d\n  {k: v}]\n"},
		{flow, "- #c\n  &x #l\n  - a\n- b\n", "[\n  #c\n  &x #l\n  [a], b]\n"},
		{flow, "-\n  #d\n  &x #l\n  - a\n- b\n", "[\n  #d\n  &x #l\n  [a], b]\n"},
		{flow, "? a\n: #c\n  &x #l\n  - b\n", "? a\n: #c\n  &x #l\n  [b]\n"},
		{flow, "? #c\n  #d\n  !t #l\n  - a\n: b\n", "? #c\n  #d\n  !t #l\n  [a]\n: b\n"},
		{flow, "? a\n: #c\n\n  #d\n  - b\n", "? a\n: #c\n\n  #d\n  [b]\n"},
		{flow, "? a\n: #c\n  b\n", "? a\n: #c\n  b\n"},
		{flow, "? a\n: #c\n  |\n  xa\n", "? a\n: #c\n  |\n  xa\n"},
		{flow, "? a\n: #c\n  b\n  #f\nc: d\n", "? a\n: #c\n  b\n#f\nc: d\n"},
		{flow, "? a\n:\n  #c\n  b\n", "? a\n:\n  #c\n  b\n"},
		{flow, "a: #c\n  b\n", "a: #c\n  b\n"},
		{flow, "? a\n#h\n: #c\n", "? a\n#h\n: #c\n"},
		{flow, "? a\n#h\n: #c\nb: c\n", "? a\n#h\n: #c\nb: c\n"},
		{flow, "k:\n  ? a\n  #h\n  : #c\n", "k:\n  ? a\n  #h\n  : #c\n"},
		{flow, "- ? a\n  #h\n  : #c\n- b\n", "[{? a\n    #h\n    : null, #c\n  }, b]\n"},
		{flow, "- ? k\n  : #c\n    v\n", "[{k: #c\n    v}]\n"},
		{flow, "- ? k\n  : #c\n    #d\n    v\n", "[{k: #c\n    #d\n    v}]\n"},
		{flow, "- ? k\n  : #c\n    [v]\n", "[{k: #c\n    [v]}]\n"},
		{flow, "- ? k\n  :\n    #d\n    v\n", "[{k:\n    #d\n    v}]\n"},
		{flow, "- ? k\n  #h\n  : #c\n    v\n", "[{? k\n    #h\n    : #c\n    v}]\n"},
		{flow, "- ? k #k\n  : #c\n    v\n", "[{? k #k\n    : #c\n    v}]\n"},
		{flow, "- ? [a]\n  : #c\n    v\n", "[{? [a]\n    : #c\n    v}]\n"},

		{block, "- #c\n  a\n- b\n", "- #c\n  a\n- b\n"},
		{block, "- #c\n  [a]\n", "- #c\n  - a\n"},
		{block, "- #c\n  a: b\n- c\n", "- #c\n  a: b\n- c\n"},
		{block, "? #c\n  [a]\n: b\n", "? #c\n  - a\n: b\n"},
		{block, "? - a\n: #c\n  [b]\n", "? - a\n: #c\n  - b\n"},
		{block, "-\n  #c\n  a: b\n", "-\n  #c\n  a: b\n"},
		{block, "-\n  #c\n  [a]\n", "-\n  #c\n  - a\n"},
		{block, "-\n  - #c\n    a\n", "- - #c\n    a\n"},
		{block, "- #c\n", "- #c\n"},
		// A flow sequence made a block one keeps the comments over it.
		{block, "? a\n:\n  #c\n  [b]\n", "? a\n:\n  #c\n  - b\n"},
		{block, "? a\n: #c\n  #d\n  [b]\n", "? a\n: #c\n  #d\n  - b\n"},
		{block, "-\n  #c\n  &x [b]\n", "-\n  #c\n  &x\n  - b\n"},
		{block, "- #c\n  #d\n  &x [b]\n", "- #c\n  #d\n  &x\n  - b\n"},
		{block, "?\n  #c\n  [a]\n: b\n", "?\n  #c\n  - a\n: b\n"},
		{block, "? a\n: #c\n\n  #d\n  [b]\n", "? a\n: #c\n\n  #d\n  - b\n"},
		{block, "- ? a\n  :\n    #c\n    [b, [c]]\n- d\n", "- ? a\n  :\n    #c\n    - b\n    - - c\n- d\n"},
		{block, "- k:\n    - a\n- #c\n  #d\n  k: v\n", "- k:\n    - a\n- #c\n  #d\n  k: v\n"},
		{block, "- k:\n    - a\n- #c\n#d\n  k: v\n", "- k:\n    - a\n- #c\n  #d\n  k: v\n"},
		{block, "- - - a\n- #c\n  #d\n  - v\n", "- - - a\n- #c\n  #d\n  - v\n"},
		{block, "- k:\n    - a\n-\n  #d\n  k: v\n", "- k:\n    - a\n-\n  #d\n  k: v\n"},
		{block, "? a\n: #c\n  b\n", "? a\n: #c\n  b\n"},
		{block, "? a\n: #c\n  |\n  xa\n", "? a\n: #c\n  |\n  xa\n"},
		{block, "? a\n: #c\n  b\n  #f\nc: d\n", "? a\n: #c\n  b\n#f\nc: d\n"},
		{block, "? a\n:\n  #c\n  b\n", "? a\n:\n  #c\n  b\n"},
		{block, "a: #c\n  b\n", "a: #c\n  b\n"},
		{block, "? a\n#h\n: #c\n", "? a\n#h\n: #c\n"},
		{block, "? a\n#h\n: #c\nb: c\n", "? a\n#h\n: #c\nb: c\n"},
		{block, "k:\n  ? a\n  #h\n  : #c\n", "k:\n  ? a\n  #h\n  : #c\n"},
		{block, "- ? a\n  #h\n  : #c\n- b\n", "- ? a\n  #h\n  : #c\n- b\n"},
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
