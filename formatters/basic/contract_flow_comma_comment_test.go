// What the formatter does with the comments between an entry of a flow
// collection and the comma after it.

package basic_test

import "testing"

// TestContractCommentsBeforeAFlowCommaAreTheEntrys: the comments between
// an entry and its comma are written after the entry, whatever follows the
// comma, another entry or the end of the collection, and whatever empty
// line stands among them; the comment on the comma's line follows them.
// The text is written the same again.
func TestContractCommentsBeforeAFlowCommaAreTheEntrys(t *testing.T) {
	t.Parallel()

	f := formatter(t, nil)

	for in, want := range map[string]string{
		"[a\n#zz\n\n,\n]\n":              "[a,\n  #zz\n]\n",
		"[a\n#zz\n,\n]\n":                "[a,\n  #zz\n]\n",
		"[a\n#zz\n\n,\n#zy\n]\n":         "[a,\n  #zz\n  #zy\n]\n",
		"[a\n#zz\n\n, b]\n":              "[a,\n  #zz\n  b]\n",
		"{a: 1\n#zz\n\n,\n}\n":           "{a: 1,\n  #zz\n}\n",
		"{a\n#zz\n,\n}\n":                "{a: null,\n  #zz\n}\n",
		"[a: 1\n#zz\n\n,\n]\n":           "[{a: 1,\n    #zz\n  }]\n",
		"k: [a, [b\n#zz\n,\n], c]\n":     "k: [a, [b,\n    #zz\n  ], c]\n",
		"[a\n#zz\n, #zy\n b]\n":          "[a,\n  #zz\n  #zy\n  b]\n",
		"[a #zx\n#zz\n\n,\n#zy\n]\n":     "[a, #zx\n  #zz\n  #zy\n]\n",
		"[\n  a\n  #zz\n  ,\n  #zy\n]\n": "[a,\n  #zz\n  #zy\n]\n",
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
