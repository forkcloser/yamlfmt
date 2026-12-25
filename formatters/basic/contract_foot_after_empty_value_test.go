// What the formatter does with the comment right under the last key of a
// document's mapping when that key has no value.

package basic_test

import "testing"

// TestContractACommentUnderALastKeyWithNoValueGetsNoEmptyLine: the comment
// right under the last key of the root mapping, a key with no value, or
// with a tag or an anchor alone, is written right under it: the formatter
// adds no empty line between the two. An empty line that stood there is
// kept, the comment being the document's after it. The text is written
// the same again.
func TestContractACommentUnderALastKeyWithNoValueGetsNoEmptyLine(t *testing.T) {
	t.Parallel()

	f := formatter(t, nil)

	for in, want := range map[string]string{
		"a:\n#z\n":              "a:\n#z\n",
		"a:\n  #z\n":            "a:\n#z\n",
		"a:\n#z\n#y\n":          "a:\n#z\n#y\n",
		"a: !t\n#z\n":           "a: !t\n#z\n",
		"a: &x\n#z\n":           "a: &x\n#z\n",
		"? a\n#z\n":             "a:\n#z\n",
		"b: 1\na:\n#z\n":        "b: 1\na:\n#z\n",
		"a:\n#z\n...\n":         "a:\n#z\n",
		"---\na:\n#z\n---\nb\n": "a:\n#z\n---\nb\n",
		"a:\n\n#z\n":            "a:\n\n#z\n",
		"a:\n#z\n\n#y\n":        "a:\n#z\n\n#y\n",
		"a: b\n#z\n":            "a: b\n#z\n",
		"k:\n  a:\n  #z\n":      "k:\n  a:\n  #z\n",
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
