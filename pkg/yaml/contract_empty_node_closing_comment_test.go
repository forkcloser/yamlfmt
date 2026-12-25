// What the decoder does with the comment after a closing bracket that
// stands on the line of an empty node: a question mark with no key, or a
// tag or an anchor with no content.

package yaml_test

import "testing"

// TestContractACommentAfterTheBracketAnEmptyNodeStandsBeforeIsTheCollections:
// the comment at the end of the line of an empty node is that node's line
// comment when nothing stands between the two. After the bracket that
// closes the collection on that line, it is the collection's line comment,
// as it is after a node with content.
func TestContractACommentAfterTheBracketAnEmptyNodeStandsBeforeIsTheCollections(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		// After the bracket.
		"{ ? } #z0\n":            `map L="#z0"`,
		"[ ? ] #z0\n":            `seq L="#z0"`,
		"{ a: b, ? } #z0\n":      `map L="#z0"`,
		"[ !t ] #z0\n":           `seq L="#z0"`,
		"[ a, &x ] #z0\n":        `seq L="#z0"`,
		"{ !t } #z0\n":           `map L="#z0"`,
		"{ ? &x } #z0\n":         `map L="#z0"`,
		"{ a: !t } #z0\n":        `map L="#z0"`,
		"[ !t\n  &x ] #z0\n":     `seq L="#z0"`,
		"[ !t #z0\n  &x ] #z1\n": `seq L="#z1"; "" L="#z0"`,
		"[ { ? }, #z0\n  b ]\n":  `map L="#z0"`,
		"k: [ !t ] #z0\nj: v\n":  `seq L="#z0"`,
		"- { ? } #z0\n- b\n":     `map L="#z0"`,
		// After the node.
		"{ ? #z0\n} #z1\n":            `map L="#z1"; null L="#z0"`,
		"[ !t #z0\n] #z1\n":           `seq L="#z1"; "" L="#z0"`,
		"[ !t #z0\n  &x #z1\n] #z2\n": `seq L="#z2"; "" L="#z0 #z1"`,
	} {
		if got := placesOf(t, in); got != want {
			t.Errorf("%q: the comments are %s, want %s", in, got, want)
		}
	}
}
