// What the formatter writes of a tab before content on a line of the block
// context, and of a tab after the indentation of a block scalar.

package basic_test

import "testing"

// TestContractATabThatSeparatesIsWrittenAsASpace: content after a tab that
// separates it from the indentation, or from an indicator, is written as
// it is after a space. A block scalar whose text starts with a tab keeps
// the tab, under an indentation indicator, and the text is written the
// same again.
func TestContractATabThatSeparatesIsWrittenAsASpace(t *testing.T) {
	t.Parallel()

	f := formatter(t, nil)

	for in, want := range map[string]string{
		"\ta\n":                              "a\n",
		"\t{}\n":                             "{}\n",
		"#z\n\ta\n":                          "#z\na\n",
		"-\ta\n":                             "- a\n",
		"-\t-1\n":                            "- -1\n",
		"? a\n:\tb\n":                        "a: b\n",
		"foo:\n \tbar\n":                     "foo: bar\n",
		"a:\n  #z\n \tb\n":                   "a:\n  #z\n  b\n",
		"a:\n \t[b,\n \tc]\n":                "a: [b, c]\n",
		"a: |\n \tb\n":                       "a: |2\n  \tb\n",
		"a: |\n \t\n  b\n":                   "a: |2\n  \t\n   b\n",
		"c: >-\n \t d\ne: f\n":               "c: >2-\n  \t d\ne: f\n",
		"foo: |\n \t\nbar: 1\n":              "foo: |2\n  \t\nbar: 1\n",
		"|\n\tb\n":                           "|2\n  \tb\n",
		"? a\n: -\tb\n  -  -\tc\n     - d\n": "a:\n  - b\n  - - c\n    - d\n",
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
