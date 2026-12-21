// What the formatter does with the comments after the bracket that opens a
// flow collection, and with those before a pair that stands in a flow
// sequence without braces: they stay where they stand, and are written
// there again on a second run.

package basic_test

import (
	"bytes"
	"strings"
	"testing"
)

// TestContractACommentAfterAnOpeningBracketStaysAfterIt: the comment at
// the end of the line of a flow collection's opening bracket stays on that
// line, and the comments on lines of their own under it stay between the
// bracket and what follows it, in a collection with entries and in one
// with none, whose closing bracket takes the line after them. A collection
// with no entry and no comment stays on one line.
//
// Under a forced block style no bracket is written for a sequence with
// entries: the comments take lines of their own before its first entry,
// in their order, after the comments of its indicator and of its
// properties. Under a forced flow style the comments before the first
// entry of a block sequence are written after the bracket, on lines of
// their own.
func TestContractACommentAfterAnOpeningBracketStaysAfterIt(t *testing.T) {
	t.Parallel()

	rootArray := map[string]any{"indent_root_array": true}
	indentless := map[string]any{"indentless_arrays": true}
	retained := map[string]any{"retain_line_breaks": true}
	narrow := map[string]any{"max_line_length": 40}
	flow := map[string]any{"force_array_style": "flow"}
	block := map[string]any{"force_array_style": "block"}
	four := map[string]any{"indent": 4}
	padded := map[string]any{"pad_line_comments": 2}
	started := map[string]any{"include_document_start": true}
	crlf := map[string]any{"line_ending": "crlf"}

	for _, row := range []struct {
		config   map[string]any
		in, want string
	}{
		{nil, "a: [ #c\n  b ]\n", "a: [ #c\n  b]\n"},
		{nil, "a: [\n  #c\n  b ]\n", "a: [\n  #c\n  b]\n"},
		{nil, "a: [ #c\n  #d\n  b, e ]\n", "a: [ #c\n  #d\n  b, e]\n"},
		{nil, "a: { #c\n  b: 1 }\n", "a: { #c\n  b: 1}\n"},
		{nil, "a: {\n  #c\n  b: 1 }\n", "a: {\n  #c\n  b: 1}\n"},
		{nil, "a: [ #c\n]\n", "a: [ #c\n  ]\n"},
		{nil, "a: [\n  #c\n]\nb: 1\n", "a: [\n  #c\n  ]\nb: 1\n"},
		{nil, "a: [ #c\n  #d\n]\n", "a: [ #c\n  #d\n  ]\n"},
		{nil, "a: { #c\n}\n", "a: { #c\n  }\n"},
		{nil, "[ #c\n] #e\n", "[ #c\n] #e\n"},
		{nil, "- [ #c\n  ]\n- { #d\n  }\n- z\n", "- [ #c\n  ]\n- { #d\n  }\n- z\n"},
		{nil, "? [ #c\n  ]\n: v\n", "? [ #c\n  ]\n: v\n"},
		{nil, "? [ #c\n    a ]\n: v\n", "? [ #c\n  a]\n: v\n"},
		{nil, "a: [\n  [ #c\n  ]\n]\n", "a: [[ #c\n  ]]\n"},
		{nil, "a: [ #c\n  [ #d\n    b ] ]\n", "a: [ #c\n  [ #d\n    b]]\n"},
		{nil, "{a: [ #c\n  b], d: { #e\n}}\n", "{a: [ #c\n    b], d: { #e\n  }}\n"},
		{nil, "- k:\n    - a\n- [ #c\n    b ]\n- [\n    #d\n  ]\n", "- k:\n    - a\n- [ #c\n  b]\n- [\n  #d\n  ]\n"},
		{nil, "a: [ #c\n\n  #d\n\n  b ]\n", "a: [ #c\n\n  #d\n  b]\n"},
		{nil, "a: !t [ #c\n  b ]\n", "a: !t [ #c\n  b]\n"},
		{nil, "a: !t #p\n  [ #c\n    b ]\n", "a: !t #p\n  [ #c\n  b]\n"},
		{nil, "- #i\n  [ #c\n    b ]\n", "- #i\n  [ #c\n  b]\n"},
		{nil, "a: [ #c\n  b ] #e\n#f\n", "a: [ #c\n  b] #e\n#f\n"},
		{nil, "a: [ #c\n  c: d]\n", "a: [ #c\n  {c: d}]\n"},
		{nil, "a: [\n]\nb: {\n}\n", "a: []\nb: {}\n"},

		{rootArray, "- [ #c\n    b ]\n- [\n    #d\n  ]\n", "  - [ #c\n    b]\n  - [\n    #d\n    ]\n"},
		{rootArray, "[ #c\n  b ]\n", "[ #c\n  b]\n"},
		{indentless, "a:\n  - [ #c\n      b ]\n  - [\n      #d\n    ]\n", "a:\n- [ #c\n  b]\n- [\n  #d\n  ]\n"},
		{indentless, "a: [ #c\n  b ]\n", "a: [ #c\n  b]\n"},
		{four, "a: [ #c\n  b ]\n", "a: [ #c\n    b]\n"},
		{four, "a:\n  b: [ #c\n    #d\n    c ]\n", "a:\n    b: [ #c\n        #d\n        c]\n"},
		{padded, "a: [ #c\n  b ]\n", "a: [  #c\n  b]\n"},
		{padded, "a: [ #c\n]\n", "a: [  #c\n  ]\n"},
		{started, "[ #c\n  b ]\n", "---\n[ #c\n  b]\n"},
		{crlf, "a: [ #c\r\n  #d\r\n  b ]\r\n", "a: [ #c\r\n  #d\r\n  b]\r\n"},

		{retained, "a: [ #c\n\n  #d\n\n  b ]\n", "a: [ #c\n\n  #d\n\n  b]\n"},
		{retained, "a: [\n\n  #c\n  b ]\n", "a: [\n\n  #c\n  b]\n"},
		{retained, "a: [ #c\n\n]\n", "a: [ #c\n\n  ]\n"},
		{retained, "a: [\n\n  b ]\n", "a: [\n\n  b]\n"},
		{retained, "a: [ #c\n  b ]\n\nd: 1\n", "a: [ #c\n  b]\n\nd: 1\n"},

		{narrow, "a: [ #c\n  b ]\n", "a: [ #c\n  b]\n"},
		{
			narrow,
			"a: [ #a comment that is longer than forty columns\n" +
				"  bbbbbbbbbb, cccccccccc, dddddddddd, eeeeeeeeee, ffffffffff ]\n",
			"a: [ #a comment that is longer than forty columns\n" +
				"  bbbbbbbbbb, cccccccccc, dddddddddd, eeeeeeeeee,\n  ffffffffff]\n",
		},
		{narrow, "a: [\n  #c\n]\n", "a: [\n  #c\n  ]\n"},

		{flow, "a: [ #c\n  b ]\n", "a: [ #c\n  b]\n"},
		{flow, "a: [\n  #c\n]\n", "a: [\n  #c\n  ]\n"},
		{flow, "- [ #c\n    b ]\n- z\n", "[[ #c\n    b], z]\n"},
		{flow, "a: { #c\n  k: [ #d\n    b ] }\n", "a: { #c\n  k: [ #d\n    b]}\n"},
		{flow, "- k:\n    - a\n- [ #c\n    b ]\n", "[{k: [a]}, [ #c\n    b]]\n"},
		{flow, "a:\n  #c\n  - b\n", "a: [\n  #c\n  b]\n"},
		{flow, "a:\n  - #c\n    b\n", "a: [\n  #c\n  b]\n"},
		{flow, "-\n  #c\n  - a\n", "[\n  #c\n  [a]]\n"},
		{flow, "- #i\n  - a\n- b\n", "[\n  #i\n  [a], b]\n"},
		{flow, "- #i\n  #j\n  - a\n- b\n", "[\n  #i\n  #j\n  [a], b]\n"},
		{flow, "? #i\n  - a\n: v\n", "? #i\n  [a]\n: v\n"},
		{flow, "a: !t #p\n  #q\n  - b\n", "a: !t #p\n  #q\n  [b]\n"},
		{flow, "a: &x\n  #q\n  - b\n", "a: &x\n  #q\n  [b]\n"},
		{flow, "- !t #p\n  #q\n  - a\n- b\n", "[!t #p\n  #q\n  [a], b]\n"},

		{block, "a: [ #c\n  b ]\n", "a:\n  #c\n  - b\n"},
		{block, "a: [\n  #c\n  b ]\n", "a:\n  #c\n  - b\n"},
		{block, "a: [ #c\n  #d\n  b, e ]\n", "a:\n  #c\n  #d\n  - b\n  - e\n"},
		{block, "a: [ #c\n\n  #d\n  b ]\n", "a:\n  #c\n\n  #d\n  - b\n"},
		{block, "a: [ #c\n]\n", "a: [ #c\n  ]\n"},
		{block, "[[ #c\n  ]]\n", "- [ #c\n  ]\n"},
		{block, "- [ #c\n    b ]\n- z\n", "-\n  #c\n  - b\n- z\n"},
		{block, "[ #c\n  [ #d\n    b ] ]\n", "#c\n-\n  #d\n  - b\n"},
		{block, "[ #c\n  a, #l\n  #h\n  b]\n", "#c\n- a #l\n#h\n- b\n"},
		{block, "#h\n[ #c\n  #d\n  a ]\n", "#h\n#c\n#d\n- a\n"},
		{block, "? [ #c\n    a ]\n: v\n", "?\n  #c\n  - a\n: v\n"},
		{block, "- k:\n    - a\n- [ #c\n    b ]\n", "- k:\n    - a\n-\n  #c\n  - b\n"},
		{block, "a: [ #c\n  b ] #e\n#f\n", "a:\n  #c\n  - b\n#e\n\n#f\n"},
		{block, "a: { #c\n  k: v }\n", "a: { #c\n  k: v}\n"},
		{block, "a: { #c\n  k: [ #d\n    b ] }\n", "a:\n  #c\n  k:\n    #d\n    - b\n"},
		{block, "{a: [ #c\n  b], d: { #e\n}}\n", "a:\n  #c\n  - b\nd: { #e\n  }\n"},
		{block, "a: &x [ #c\n  b ]\nc: *x\n", "a: &x\n  #c\n  - b\nc: *x\n"},
		{block, "a: !t #p\n  [ #c\n    b ]\n", "a: !t #p\n  #c\n  - b\n"},
		{block, "a: !t #p\n  #q\n  [ #c\n    #d\n    b ]\n", "a: !t #p\n  #q\n  #c\n  #d\n  - b\n"},
		{block, "- #i\n  [ #c\n    b ]\n", "- #i\n  #c\n  - b\n"},
		{block, "- #i\n  #j\n  [ #c\n    #d\n    b ]\n- z\n", "- #i\n  #j\n  #c\n  #d\n  - b\n- z\n"},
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

// TestContractACommentAfterAnOpeningBracketIsKept: under every
// configuration, the comments after a flow collection's opening bracket,
// with those around the collection and those of its indicator and of its
// properties, are each written once, no line ends on a space, and the
// text is written the same again.
func TestContractACommentAfterAnOpeningBracketIsKept(t *testing.T) {
	t.Parallel()

	documents := []string{
		"a: [ #c1\n  b ]\n",
		"a: [\n  #c1\n  #c2\n  b, c ] #c3\n",
		"a: [ #c1\n]\nb: {\n  #c2\n} #c3\n",
		"- [ #c1\n    #c2\n  ]\n- { #c3\n  }\n- z\n",
		"? [ #c1\n  ]\n: v\n? { #c2\n    k: j }\n: w\n",
		"a: [\n  [ #c1\n    #c2\n  ]\n]\n",
		"a: [ #c1\n  [ #c2\n    b ], { #c3\n    c: d } ]\n",
		"- k:\n    - a\n- [ #c1\n    b ]\n- [\n    #c2\n  ]\n#c3\n",
		"#c1\n[ #c2\n  a ] #c3\n",
		"a: !t #c1\n  [ #c2\n    #c3\n    b ]\n",
		"- #c1\n  [ #c2\n    #c3\n    b ]\n- z\n",
		"- #c1\n  #c2\n  - a\n- !t #c3\n  - b\n",
		"a: &x #c1\n  #c2\n  - b\nc:\n  #c3\n  - d\n",
		"a: [b,\n  #c1\n  c: d,\n  #c2\n  ? e\n  : f ]\n",
		"{a: [ #c1\n  b], d: { #c2\n  #c3\n}}\n",
		"a: [ #c1\n\n  #c2\n\n  b ]\n\nc: [\n\n  #c3\n]\n",
	}

	for name, config := range configurations() {
		f := formatter(t, config)

		for _, document := range documents {
			out, err := f.Format([]byte(document))
			if err != nil {
				t.Fatalf("%s: %q: %v", name, document, err)
			}

			for _, comment := range []string{"#c1", "#c2", "#c3"} {
				if bytes.Count(out, []byte(comment)) != strings.Count(document, comment) {
					t.Errorf("%s: %q was written as %q", name, document, out)
				}
			}

			if bytes.Contains(out, []byte(" \n")) || bytes.Contains(out, []byte(" \r")) {
				t.Errorf("%s: %q was written as %q, with a line that ends on a space", name, document, out)
			}

			again, err := f.Format(out)
			if err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", name, document, out, again, err)
			}
		}
	}
}

// TestContractACommentAfterAnOpeningBracketKeepsItsColumn: with comment
// indents preserved, the comment at the end of the line of a flow
// collection's opening bracket is written at the column it had, in a
// collection with entries and in one with none.
func TestContractACommentAfterAnOpeningBracketKeepsItsColumn(t *testing.T) {
	t.Parallel()

	f := formatter(t, map[string]any{"preserve_comment_indents": true})

	for _, in := range []string{
		"k: [      # c\n  v]\nj: 1 # d\n",
		"k: [      # c\n  ]\nj: 1   # d\n",
		"k: {      # c\n  a: v}\n",
		"- [       # c\n  v]\n- b       # d\n",
	} {
		out, err := f.Format([]byte(in))
		if err != nil || string(out) != in {
			t.Errorf("%q was written as %q (%v)", in, out, err)
		}
	}
}

// TestContractACommentBeforeAPairOfAFlowSequenceStaysBeforeIt: a comment
// on a line of its own before a pair that stands in a flow sequence
// without braces is written before the brace the formatter writes the
// pair with, after the entry before it, and not inside the braces; under
// a forced block style, before the pair's dash.
func TestContractACommentBeforeAPairOfAFlowSequenceStaysBeforeIt(t *testing.T) {
	t.Parallel()

	block := map[string]any{"force_array_style": "block"}

	for _, row := range []struct {
		config   map[string]any
		in, want string
	}{
		{nil, "a: [b,\n  #zy\n  c: d]\n", "a: [b,\n  #zy\n  {c: d}]\n"},
		{nil, "a: [b,\n  #zy\n  ? c\n  : d, e]\n", "a: [b,\n  #zy\n  {c: d}, e]\n"},
		{nil, "[\n  a\n  ,\n  #zy\n  ? c\n  : d\n]\n", "[a,\n  #zy\n  {c: d}]\n"},
		{nil, "[a,\n  #zy\n  : d]\n", "[a,\n  #zy\n  {null: d}]\n"},
		{nil, "- [a,\n    #zz\n\n    #zy\n    c: d]\n- e\n", "- [a,\n  #zz\n\n  #zy\n  {c: d}]\n- e\n"},
		{block, "a: [b,\n  #zy\n  c: d]\n", "a:\n  - b\n  #zy\n  - {c: d}\n"},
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
