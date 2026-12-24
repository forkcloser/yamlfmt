// What the formatter does with the comment after a closing bracket that
// stands on the line of an empty node: a question mark with no key, or a
// tag or an anchor with no content.

package basic_test

import "testing"

// TestContractACommentAfterTheBracketAnEmptyNodeStandsBeforeStaysAfterIt:
// the comment after the bracket that closes a flow collection is written
// after that bracket when the last node before the bracket, on its line,
// is empty: it is not written inside the collection as that node's. It
// holds when sequences are forced to flow style, and the text is written
// the same again.
func TestContractACommentAfterTheBracketAnEmptyNodeStandsBeforeStaysAfterIt(t *testing.T) {
	t.Parallel()

	for _, config := range []map[string]any{
		nil,
		{"force_array_style": "flow"},
	} {
		f := formatter(t, config)

		for in, want := range map[string]string{
			"{ ? } #z0\n":                 "{null: null} #z0\n",
			"[ ? ] #z0\n":                 "[{null: null}] #z0\n",
			"{ a: b, ? } #z0\n":           "{a: b, null: null} #z0\n",
			"[ !t ] #z0\n":                "[!t ''] #z0\n",
			"[ a, &x ] #z0\n":             "[a, &x null] #z0\n",
			"{ !t } #z0\n":                "{!t '': null} #z0\n",
			"{ ? &x } #z0\n":              "{&x null: null} #z0\n",
			"{ a: !t } #z0\n":             "{a: !t ''} #z0\n",
			"[ !t\n  &x ] #z0\n":          "[&x !t ''] #z0\n",
			"[ !t #z0\n  &x ] #z1\n":      "[&x !t '', #z0\n] #z1\n",
			"[ { ? }, #z0\n  b ]\n":       "[{null: null}, #z0\n  b]\n",
			"k: [ !t ] #z0\nj: v\n":       "k: [!t ''] #z0\nj: v\n",
			"k: { ? } #z0\nj: v\n":        "k: {null: null} #z0\nj: v\n",
			"? { ? } #z0\n: v\n":          "? {null: null} #z0\n: v\n",
			"{ ? #z0\n} #z1\n":            "{null: #z0\n  null} #z1\n",
			"[ !t #z0\n] #z1\n":           "[!t '', #z0\n] #z1\n",
			"[ !t #z0\n  &x #z1\n] #z2\n": "[&x !t '', #z0 #z1\n] #z2\n",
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
