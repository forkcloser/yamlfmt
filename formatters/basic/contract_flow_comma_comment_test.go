// What the formatter does with the comments between an entry of a flow
// collection and the comma after it, on the comma's line, and on the line
// of a value indicator that stands alone in a flow mapping.

package basic_test

import "testing"

// TestContractCommentsBeforeAFlowCommaAreTheEntrys: the comments between
// an entry and its comma are written after the entry. When another entry
// follows, the comma comes after them on a line of its own, with the
// comment of its line after it; written after the comma they read as the
// next entry's head. The last entry's comma, which the formatter writes
// whether the text had it or not, follows the entry on its line, the
// comments after it, unless the comma has a comment of its own. So
// whatever empty line stands among them. The text is written the same
// again.
func TestContractCommentsBeforeAFlowCommaAreTheEntrys(t *testing.T) {
	t.Parallel()

	f := formatter(t, nil)

	for in, want := range map[string]string{
		"[a\n#zz\n\n,\n]\n":                                "[a,\n  #zz\n]\n",
		"[a\n#zz\n,\n]\n":                                  "[a,\n  #zz\n]\n",
		"[a\n#zz\n\n,\n#zy\n]\n":                           "[a,\n  #zz\n  #zy\n]\n",
		"[a\n#zz\n\n, b]\n":                                "[a\n  #zz\n  , b]\n",
		"{a: 1\n#zz\n\n,\n}\n":                             "{a: 1,\n  #zz\n}\n",
		"{a\n#zz\n,\n}\n":                                  "{a: null,\n  #zz\n}\n",
		"[a: 1\n#zz\n\n,\n]\n":                             "[{a: 1,\n    #zz\n  }]\n",
		"k: [a, [b\n#zz\n,\n], c]\n":                       "k: [a, [b,\n    #zz\n  ], c]\n",
		"[a\n#zz\n, #zy\n b]\n":                            "[a\n  #zz\n  , #zy\n  b]\n",
		"[a #zx\n#zz\n\n,\n#zy\n]\n":                       "[a, #zx\n  #zz\n  #zy\n]\n",
		"[\n  a\n  #zz\n  ,\n  #zy\n]\n":                   "[a,\n  #zz\n  #zy\n]\n",
		"[\n  w1\n  #z0\n  ,\n  w2\n]\n":                   "[w1\n  #z0\n  , w2]\n",
		"{\n  a: b\n  #z0\n  ,\n  c: d\n}\n":               "{a: b\n  #z0\n  , c: d}\n",
		"[\n  [a]\n  #z0\n  ,\n  b\n]\n":                   "[[a]\n  #z0\n  , b]\n",
		"[ w1\n#z0\n\n  , w2\n]\n":                         "[w1\n  #z0\n  , w2]\n",
		"[ w1\n#z0\n  , w2\n]\n":                           "[w1\n  #z0\n  , w2]\n",
		"[\n  a: b\n  #z0\n  ,\n  c\n]\n":                  "[{a: b,\n    #z0\n  }, c]\n",
		"[\n  [\n    w1\n    #z0\n    ,\n    w2\n  ]\n]\n": "[[w1\n    #z0\n    , w2]]\n",
		"{\n  a: [b]\n  #z0\n\n  ,\n  c: d\n}\n":           "{a: [b]\n  #z0\n  , c: d}\n",
		"[\n  w1\n  #z0\n  ,\n]\n":                         "[w1,\n  #z0\n]\n",
		"{\n  a: b\n  #z0\n  ,\n}\n":                       "{a: b,\n  #z0\n}\n",
		"- {\n    a: b\n    #z0\n    ,\n    c: d\n  }\n":   "- {a: b\n  #z0\n  , c: d}\n",
		"{\n  a: b\n  #z0\n  ,\n  #h\n  c: d\n}\n":         "{a: b\n  #z0\n  ,\n  #h\n  c: d}\n",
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

// TestContractACommentAroundAFlowCommaStaysWhereItStands: each comment
// around a comma or a lone value indicator of a flow collection is written
// once, where it stood among the others: on the entry's line, after a
// comma written on a line of its own, after the indicator written on a
// line of its own; an empty value before a comma keeps the comment after
// the comma, which never passes the next entry. It holds when sequences
// are forced to flow style and under a line length, and the text is
// written the same again.
func TestContractACommentAroundAFlowCommaStaysWhereItStands(t *testing.T) {
	t.Parallel()

	for _, config := range []map[string]any{
		nil,
		{"force_array_style": "flow"},
		{"max_line_length": 10},
	} {
		f := formatter(t, config)

		for in, want := range map[string]string{
			"[\n  a #zz\n  , #zy\n  b\n]\n":                 "[a #zz\n  , #zy\n  b]\n",
			"{\n  a:\n  , #zz\n  b\n}\n":                    "{a: null, #zz\n  b: null}\n",
			"{\n  a\n  #zy\n  : #zz\n  b\n  ,\n  c: d\n}\n": "{? a\n  #zy\n  : #zz\n  b, c: d}\n",
			"{w1:, #z1\n  w2: w3}\n":                        "{w1: null, #z1\n  w2: w3}\n",
			"{w1:, #z1\n  } #z2\n":                          "{w1: null, #z1\n} #z2\n",
			"[w1:, #z1\n  w2]\n":                            "[{w1: null}, #z1\n  w2]\n",
		} {
			out, err := f.Format([]byte(in))
			if err != nil || string(out) != want {
				t.Errorf("%v: %q was written as %q (%v), want %q", config, in, out, err, want)

				continue
			}

			if again, err := f.Format(out); err != nil || string(again) != want {
				t.Errorf("%v: %q was written as %q, and that as %q (%v)", config, in, out, again, err)
			}
		}
	}
}

// TestContractTheCommentsOfACommaFollowTheFootBeforeIt: the comments on
// lines of their own between an entry and its comma, and the comment on
// the comma's line, keep their order when the comma is written on a line
// of its own and when the collection is written in block style with no
// comma at all. A value indicator after a key written with a question
// mark, with comments around it, takes a line of its own between them.
func TestContractTheCommentsOfACommaFollowTheFootBeforeIt(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		config  map[string]any
		in, out string
	}{
		{nil, "{\n  a\n  #zx\n  , #zy\n  b: c}\n", "{a: null\n  #zx\n  , #zy\n  b: c}\n"},
		{nil, "{\n  a: [b]\n  #zx\n  , #zy\n  c: d}\n", "{a: [b]\n  #zx\n  , #zy\n  c: d}\n"},
		{
			map[string]any{"force_array_style": "block"},
			"{\n  a: [b]\n  #zx\n  , #zy\n  c: d}\n",
			"a:\n  - b\n#zx\n#zy\n\nc: d\n",
		},
		{
			map[string]any{"force_array_style": "flow"},
			"- ? [a, b]\n  #zx\n  :\n    #zy\n    c\n",
			"[{? [a, b]\n    #zx\n    :\n    #zy\n    c}]\n",
		},
		{
			map[string]any{"force_array_style": "flow"},
			"- ? |\n    a\n  :\n    #zy\n    c\n",
			"[{? \"a\\n\"\n    :\n    #zy\n    c}]\n",
		},
	} {
		f := formatter(t, row.config)

		out, err := f.Format([]byte(row.in))
		if err != nil || string(out) != row.out {
			t.Errorf("%v: %q was written as %q (%v), want %q", row.config, row.in, out, err, row.out)

			continue
		}

		if again, err := f.Format(out); err != nil || string(again) != row.out {
			t.Errorf("%v: %q was written as %q, and that as %q (%v)", row.config, row.in, out, again, err)
		}
	}
}

// TestContractACommasCommentIsTheEntrysOfItsCollection: the comment on the
// line of a comma that starts its line belongs to the entry of the
// collection the comma stands in, whatever that entry's last node is and
// however many collections end before the comma: a pair without braces, a
// pair with no value, a key alone or after a question mark inside the
// entry do not take it. It is written after the entry and its comments,
// never inside the entry, after the braces a pair is written in, and a
// key's foot before it.
func TestContractACommasCommentIsTheEntrysOfItsCollection(t *testing.T) {
	t.Parallel()

	f := formatter(t, nil)

	for in, want := range map[string]string{
		"{? a\n  #zx\n  , #zy\n  b: c}\n":       "{a: null\n  #zx\n  , #zy\n  b: c}\n",
		"{? a\n  #zx\n  , #zy\n}\n":             "{a: null\n  #zx\n  , #zy\n}\n",
		"[? a\n  #zx\n  , #zy\n  b]\n":          "[{a: null,\n    #zx\n  }, #zy\n  b]\n",
		"[[a: b] #zx\n  , #zy\n  c]\n":          "[[{a: b}] #zx\n  , #zy\n  c]\n",
		"[[a: b]\n  , #zy\n  c]\n":              "[[{a: b}], #zy\n  c]\n",
		"[{a:}\n  #zx\n  , #zy\n  c]\n":         "[{a: null}\n  #zx\n  , #zy\n  c]\n",
		"[{a:}\n  , #zy\n  c]\n":                "[{a: null}, #zy\n  c]\n",
		"[{? a}\n  #zx\n  , #zy\n  c]\n":        "[{a: null}\n  #zx\n  , #zy\n  c]\n",
		"[{a}\n  #zx\n  , #zy\n  c]\n":          "[{a: null}\n  #zx\n  , #zy\n  c]\n",
		"[[a, b: c] #zx\n  , #zy\n  d]\n":       "[[a, {b: c}] #zx\n  , #zy\n  d]\n",
		"{k: [a: b]\n  #zx\n  , #zy\n  c: d}\n": "{k: [{a: b}]\n  #zx\n  , #zy\n  c: d}\n",
		"[[a] #zx\n  , #zy\n  c]\n":             "[[a] #zx\n  , #zy\n  c]\n",
		"[{a: b} #zx\n  , #zy\n  c]\n":          "[{a: b} #zx\n  , #zy\n  c]\n",
		"[[{b: c}] #zx\n  , #zy\n  c]\n":        "[[{b: c}] #zx\n  , #zy\n  c]\n",
		"[[{b: c}]\n  , #zy\n  c]\n":            "[[{b: c}], #zy\n  c]\n",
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

// TestContractTheCommentsOfAnEmptyKeyAndValueStayInsideTheBrackets: in a
// flow collection, an empty key after its ? and an empty value after its
// value indicator are nodes, and the comment on the indicator's line is
// that node's own: it is written inside the brackets, before the comment
// of the comma after it and before the closing bracket, never past it,
// and the same on a second run.
func TestContractTheCommentsOfAnEmptyKeyAndValueStayInsideTheBrackets(t *testing.T) {
	t.Parallel()

	f := formatter(t, nil)

	for in, want := range map[string]string{
		"{\n  ? #k1\n  : #v1\n  , #y1\n}\n":                              "{null: #k1\n  null #v1\n  , #y1\n}\n",
		"{\n  ? #k1\n  , #y1\n}\n":                                       "{null: #k1\n  null, #y1\n}\n",
		"{\n  ? #k1\n  :\n  , #y1\n}\n":                                  "{null: #k1\n  null, #y1\n}\n",
		"[\n  ? #k1\n  : #v1\n  , #y1\n]\n":                              "[{null: #k1\n    null, #v1\n  }, #y1\n]\n",
		"k:\n  {\n    ? #k1\n    : #v1\n    , #y1\n  }\n":                "k: {null: #k1\n  null #v1\n  , #y1\n  }\n",
		"- {\n    ? #k1\n    : #v1\n    , #y1\n  }\n":                    "- {null: #k1\n  null #v1\n  , #y1\n  }\n",
		"{\n  ? a #k1\n  : #v1\n  , #y1\n}\n":                            "{a: #k1\n  null #v1\n  , #y1\n}\n",
		"{\n  ? #k1\n  : b #v1\n  , #y1\n}\n":                            "{null: #k1\n  b #v1\n  , #y1\n}\n",
		"{\n  ? #k1\n  : #v1\n  ,\n}\n":                                  "{null: #k1\n  null, #v1\n}\n",
		"{\n  ? #k1\n  : #v1\n  , a: b\n}\n":                             "{null: #k1\n  null, #v1\n  a: b}\n",
		"{\n  ? #k1\n  : #v1\n  , #y1\n  a: b\n}\n":                      "{null: #k1\n  null #v1\n  , #y1\n  a: b}\n",
		"[\n  [\n    ? #k1\n    : #v1\n    , #y1\n  ]\n]\n":              "[[{null: #k1\n      null, #v1\n    }, #y1\n  ]]\n",
		"{\n  ? #k1\n  #k2\n  : #v1\n  #v2\n  , #y1\n  #y2\n  a: b\n}\n": "{? null #k1\n  #k2\n  : null #v1\n  #v2\n  , #y1\n  #y2\n  a: b}\n",
		"{? #k\n} #v\n":                                                      "{null: #k\n  null} #v\n",
		"{? #k\n: #m\n} #v\n":                                                "{null: #k\n  null, #m\n} #v\n",
		"{\n  a1: b1,\n  #z1\n  ? #z0\n  :}\n":                               "{a1: b1,\n  #z1\n  null: #z0\n  null}\n",
		"{\n  a1: b1,\n  #z1\n  ?\n  : v}\n":                                 "{a1: b1,\n  #z1\n  null: v}\n",
		"k: {\n  a1: b1,\n  #z1\n  ?\n  : v}\n":                              "k: {a1: b1,\n  #z1\n  null: v}\n",
		"{\n  a1: b1,\n  #z1\n  ? #z0\n  #z2\n  : v #z3\n  , #z4\n  c: d}\n": "{a1: b1,\n  #z1\n  ? null #z0\n  #z2\n  : v #z3\n  , #z4\n  c: d}\n",
		"[a,\n  #z1\n  ? #z0\n  :]\n":                                        "[a,\n  #z1\n  {null: #z0\n    null}]\n",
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

// TestContractACommentAfterTheCommaOfAnEmptyKeysEntryStaysAfterIt: in a
// flow mapping, an empty key, after its ? or of properties alone, whose
// value indicator and the comma that ends its entry stand on its line,
// takes no comment: the one at the end of that line is written after the
// comma, as after a key with a text, never before the value. The key
// keeps the comment of its own line when the value indicator stands on a
// later one.
func TestContractACommentAfterTheCommaOfAnEmptyKeysEntryStaysAfterIt(t *testing.T) {
	t.Parallel()

	f := formatter(t, nil)

	for in, want := range map[string]string{
		"{ ? a :, #z0\n  b: c }\n":        "{a: null, #z0\n  b: c}\n",
		"{ ? :, #z0\n  b: c }\n":          "{null: null, #z0\n  b: c}\n",
		"{ ? :, #z0\n  #z1\n}\n":          "{null: null, #z0\n  #z1\n}\n",
		"{ !t :, #z0\n  b: c }\n":         "{!t '': null, #z0\n  b: c}\n",
		"{ &x :, #z0\n  b: c }\n":         "{&x null: null, #z0\n  b: c}\n",
		"{ ? !t :, #z0\n  b: c }\n":       "{!t '': null, #z0\n  b: c}\n",
		"{ ? &x\n  !t :, #z0\n  b: c }\n": "{&x !t '': null, #z0\n  b: c}\n",
		"[ { ? :, #z0\n  b: c } ]\n":      "[{null: null, #z0\n    b: c}]\n",
		"{ ? #z0\n  :, #z1\n  b: c }\n":   "{null: #z0\n  null, #z1\n  b: c}\n",
		"{ ? : #z0\n  v, b: c }\n":        "{null: #z0\n  v, b: c}\n",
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

// TestContractCommentsBeforeALoneIndicatorStayBeforeItsCommasComment: in a
// flow mapping, the comments on lines of their own between a key and its
// value indicator stay before the comment at the end of the line that
// holds the indicator and the comma after it, when there is no value
// between the two: they are written before the value, and that comment
// after the comma. The text is written the same again.
func TestContractCommentsBeforeALoneIndicatorStayBeforeItsCommasComment(t *testing.T) {
	t.Parallel()

	for _, config := range []map[string]any{
		nil,
		{"force_array_style": "flow"},
		{"retain_line_breaks": true},
	} {
		f := formatter(t, config)

		for in, want := range map[string]string{
			"{\n  ?\n  #za\n  :, #zb\n}\n":         "{? null\n  #za\n  : null, #zb\n}\n",
			"{\n  ? a\n  #za\n  : , #zb\n}\n":      "{? a\n  #za\n  : null, #zb\n}\n",
			"{\n  a\n  #za\n  :, #zb\n}\n":         "{? a\n  #za\n  : null, #zb\n}\n",
			"[\n  ?\n  #za\n  :, #zb\n]\n":         "[{? null\n    #za\n    : null}, #zb\n]\n",
			"{\n  ?\n  #za\n  :, #zb\n  c: d\n}\n": "{? null\n  #za\n  : null, #zb\n  c: d}\n",
			"{\n  ?\n  #za\n  #zc\n  :, #zb\n}\n":  "{? null\n  #za\n  #zc\n  : null, #zb\n}\n",
			"{\n  ?\n  #za\n  :\n  , #zb\n}\n":     "{? null\n  #za\n  : null, #zb\n}\n",
			"{\n  ?\n  #za\n  : v, #zb\n}\n":       "{? null\n  #za\n  : v, #zb\n}\n",
			"{\n  ?\n  #za\n  :,\n  #zb\n}\n":      "{? null\n  #za\n  : null,\n  #zb\n}\n",
			"k: {\n  ?\n  #za\n  :, #zb\n}\n":      "k: {? null\n  #za\n  : null, #zb\n  }\n",
		} {
			out, err := f.Format([]byte(in))
			if err != nil || string(out) != want {
				t.Errorf("%v: %q was written as %q (%v), want %q", config, in, out, err, want)

				continue
			}

			if again, err := f.Format(out); err != nil || string(again) != want {
				t.Errorf("%v: %q was written as %q, and that as %q (%v)", config, in, out, again, err)
			}
		}
	}
}

// TestContractAnEmptyLineBeforeAFlowCommaHoldsNoComma: with empty lines
// retained, the empty lines between an entry and its comma are written
// after the comma, which follows the entry on its line, as in a text with
// no comment at all; with a comment among them the comma comes after them
// on a line of its own. The text is written the same again.
func TestContractAnEmptyLineBeforeAFlowCommaHoldsNoComma(t *testing.T) {
	t.Parallel()

	for _, option := range []string{"retain_line_breaks", "retain_line_breaks_single"} {
		f := formatter(t, map[string]any{option: true})

		for in, want := range map[string]string{
			"[\n  a\n\n  ,\n  b\n]\n":        "[a,\n\n  b]\n",
			"{\n  a: 1\n\n  ,\n  b: 2\n}\n":  "{a: 1,\n\n  b: 2}\n",
			"[\n  [a]\n\n  ,\n  b\n]\n":      "[[a],\n\n  b]\n",
			"k: [\n  a\n\n  ,\n  b\n]\n":     "k: [a,\n\n  b]\n",
			"[\n  a #l\n\n  ,\n  b\n]\n":     "[a, #l\n\n  b]\n",
			"[\n  a\n\n  # c\n  ,\n  b\n]\n": "[a\n\n  # c\n  , b]\n",
			"[\n  a\n  # c\n\n  ,\n  b\n]\n": "[a\n  # c\n\n  , b]\n",
			"[\n  a\n\n  , # c\n  b\n]\n":    "[a\n\n  , # c\n  b]\n",
		} {
			out, err := f.Format([]byte(in))
			if err != nil || string(out) != want {
				t.Errorf("%s: %q was written as %q (%v), want %q", option, in, out, err, want)

				continue
			}

			if again, err := f.Format(out); err != nil || string(again) != want {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", option, in, out, again, err)
			}
		}
	}
}
