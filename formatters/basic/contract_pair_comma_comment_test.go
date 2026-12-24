// What the formatter does with the comments after the comma that ends a
// pair written without braces in a flow sequence.

package basic_test

import "testing"

// TestContractACommentAfterAPairsCommaIsWrittenAfterItsBraces: the
// formatter writes a pair without braces of a flow sequence in braces. The
// comment at the end of the line of the comma that ends the pair, and the
// comments under it before the closing bracket, are written after the
// closing brace and the comma, where the comma stood: never inside the
// braces. A comment before the comma stays inside them. It holds when
// sequences are forced to flow style, and the text is written the same
// again.
func TestContractACommentAfterAPairsCommaIsWrittenAfterItsBraces(t *testing.T) {
	t.Parallel()

	for _, config := range []map[string]any{
		nil,
		{"force_array_style": "flow"},
	} {
		f := formatter(t, config)

		for in, want := range map[string]string{
			"[ a: 1, #z0\n  b ]\n":            "[{a: 1}, #z0\n  b]\n",
			"[ a: 1 , #z0\n  b ]\n":           "[{a: 1}, #z0\n  b]\n",
			"[ a: 1, #z0\n  #z1\n  b ]\n":     "[{a: 1}, #z0\n  #z1\n  b]\n",
			"[ a: 1, #z0\n  #z1\n]\n":         "[{a: 1}, #z0\n  #z1\n]\n",
			"[ a: 1,\n  #z1\n]\n":             "[{a: 1},\n  #z1\n]\n",
			"[ a: 1, #z0\n]\n":                "[{a: 1}, #z0\n]\n",
			"[ a: , #z0\n  b ]\n":             "[{a: null}, #z0\n  b]\n",
			"[ a:, #z0\n  #z1\n]\n":           "[{a: null}, #z0\n  #z1\n]\n",
			"[ ? a, #z0\n  b ]\n":             "[{a: null}, #z0\n  b]\n",
			"[ ? , #z0\n  b ]\n":              "[{null: null}, #z0\n  b]\n",
			"[ ? !t , #z0\n  b ]\n":           "[{!t '': null}, #z0\n  b]\n",
			"[ a: !t , #z0\n  b ]\n":          "[{a: !t ''}, #z0\n  b]\n",
			"[ a: [x], #z0\n  b ]\n":          "[{a: [x]}, #z0\n  b]\n",
			"[ a: {x: }, #z0\n  b ]\n":        "[{a: {x: null}}, #z0\n  b]\n",
			"[ ? :, #z0\n  b ]\n":             "[{null: null}, #z0\n  b]\n",
			"[ ? :, #z0\n  #z1\n]\n":          "[{null: null}, #z0\n  #z1\n]\n",
			"[ !t :, #z0\n  b ]\n":            "[{!t '': null}, #z0\n  b]\n",
			"[ &x :, #z0\n  b ]\n":            "[{&x null: null}, #z0\n  b]\n",
			"[ ? &x\n  !t :, #z0\n  b ]\n":    "[{&x !t '': null}, #z0\n  b]\n",
			"[ :, #z0\n  b ]\n":               "[{null: null}, #z0\n  b]\n",
			"\n[ :, #z0\n  b ]\n":             "[{null: null}, #z0\n  b]\n",
			"[ ? a, :, #z0\n  b ]\n":          "[{a: null}, {null: null}, #z0\n  b]\n",
			"[ ? #z0\n  :, #z1\n  b ]\n":      "[{null: #z0\n    null}, #z1\n  b]\n",
			"[ a: [b: 1], #z0\n  c ]\n":       "[{a: [{b: 1}]}, #z0\n  c]\n",
			"[ a: [b: 1, #z0\n  c], d ]\n":    "[{a: [{b: 1}, #z0\n      c]}, d]\n",
			"[ a: 1, #z0\n  b: 2, #z1\n]\n":   "[{a: 1}, #z0\n  {b: 2}, #z1\n]\n",
			"{ k: [ a: 1, #z0\n  b ] }\n":     "{k: [{a: 1}, #z0\n    b]}\n",
			"k: [ a: 1, #z0\n  b ] #z1\n":     "k: [{a: 1}, #z0\n  b] #z1\n",
			"[ a: 1\n  , #z0\n  b ]\n":        "[{a: 1}, #z0\n  b]\n",
			"[ a: 1 #z0\n  , #z1\n  b ]\n":    "[{a: 1, #z0\n  }, #z1\n  b]\n",
			"[ a: 1\n  #z1\n  , #z2\n  b ]\n": "[{a: 1,\n    #z1\n  }, #z2\n  b]\n",
			"[ a: 1 #z0\n  , b ]\n":           "[{a: 1, #z0\n  }, b]\n",
			"[ a: 1\n  #z1\n  , b ]\n":        "[{a: 1,\n    #z1\n  }, b]\n",
			"[ a: !t #z0\n  1, #z1\n  b ]\n":  "[{a: !t #z0\n    1}, #z1\n  b]\n",
			"[ {a: 1}, #z0\n  #z1\n]\n":       "[{a: 1}, #z0\n  #z1\n]\n",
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
