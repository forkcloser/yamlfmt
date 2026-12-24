// What the decoder does with the comments after the comma that ends a pair
// written without braces in a flow sequence.

package yaml_test

import "testing"

// TestContractTheCommentsAfterAPairsCommaAreItsMappings: a pair without
// braces in a flow sequence is a mapping, the entry of the sequence. The
// comment at the end of the line of the comma that ends it, and the
// comments on the lines under that one before the closing bracket, are
// that mapping's line comment and foot, as they are when the pair is
// written in braces: they are no comment of the pair's key or value,
// which stand before the comma: not of an empty key either, after its
// question mark or of properties alone, whose value indicator stands on
// its line, nor of the empty key of a pair its value indicator opens, on
// whatever line. The comments before the comma stay the key's or the
// value's.
func TestContractTheCommentsAfterAPairsCommaAreItsMappings(t *testing.T) {
	t.Parallel()

	for _, row := range []struct{ bare, braced, want string }{
		{"[a: 1, #z0\n  b]\n", "[{a: 1}, #z0\n  b]\n", `map L="#z0"`},
		{"[a: 1, #z0\n  #z1\n]\n", "[{a: 1}, #z0\n  #z1\n]\n", `map L="#z0" F="#z1"`},
		{"[a: 1,\n  #z1\n]\n", "[{a: 1},\n  #z1\n]\n", `map F="#z1"`},
		{"[a:, #z0\n  #z1\n]\n", "[{a:}, #z0\n  #z1\n]\n", `map L="#z0" F="#z1"`},
		{"[a: , #z0\n  b]\n", "[{a: }, #z0\n  b]\n", `map L="#z0"`},
		{"[a:,\n  #z1\n]\n", "[{a:},\n  #z1\n]\n", `map F="#z1"`},
		{"[? a, #z0\n  b]\n", "[{? a}, #z0\n  b]\n", `map L="#z0"`},
		{"[? a, #z0\n  #z1\n]\n", "[{? a}, #z0\n  #z1\n]\n", `map L="#z0" F="#z1"`},
		{"[? , #z0\n  b]\n", "[{? }, #z0\n  b]\n", `map L="#z0"`},
		{"[? !t , #z0\n  b]\n", "[{? !t }, #z0\n  b]\n", `map L="#z0"`},
		{"[a: !t , #z0\n  b]\n", "[{a: !t }, #z0\n  b]\n", `map L="#z0"`},
		{"[a: [x], #z0\n  b]\n", "[{a: [x]}, #z0\n  b]\n", `map L="#z0"`},
		{"[a: {x: }, #z0\n  b]\n", "[{a: {x: }}, #z0\n  b]\n", `map L="#z0"`},
		{"[a: [b: 1], #z0\n  c]\n", "[{a: [{b: 1}]}, #z0\n  c]\n", `map L="#z0"`},
		{"[a: 1\n  , #z0\n  b]\n", "[{a: 1}\n  , #z0\n  b]\n", `map L="#z0"`},
		{"[a: 1, #z0\n  b: 2, #z1\n]\n", "[{a: 1}, #z0\n  {b: 2}, #z1\n]\n", `map L="#z0"; map L="#z1"`},
		{"k: [a: 1, #z0\n  b] #z1\n", "k: [{a: 1}, #z0\n  b] #z1\n", `seq L="#z1"; map L="#z0"`},
		// An empty key.
		{"[? :, #z0\n  b]\n", "[{? :}, #z0\n  b]\n", `map L="#z0"`},
		{"[? :, #z0\n  #z1\n]\n", "[{? :}, #z0\n  #z1\n]\n", `map L="#z0" F="#z1"`},
		{"[!t :, #z0\n  b]\n", "[{!t :}, #z0\n  b]\n", `map L="#z0"`},
		{"[&x :, #z0\n  b]\n", "[{&x :}, #z0\n  b]\n", `map L="#z0"`},
		{"[? !t :, #z0\n  b]\n", "[{? !t :}, #z0\n  b]\n", `map L="#z0"`},
		{"[? &x\n  !t :, #z0\n  b]\n", "[{? &x\n  !t :}, #z0\n  b]\n", `map L="#z0"`},
		{"[:, #z0\n  b]\n", "[{:}, #z0\n  b]\n", `map L="#z0"`},
		{"\n[:, #z0\n  b]\n", "\n[{:}, #z0\n  b]\n", `map L="#z0"`},
		{"- x\n- [:, #z0\n    b]\n", "- x\n- [{:}, #z0\n    b]\n", `map L="#z0"`},
		{"[? a, :, #z0\n  b]\n", "[{? a}, {:}, #z0\n  b]\n", `map L="#z0"`},
		{"{? a, b: [:, #z0\n  c]}\n", "{? a, b: [{:}, #z0\n  c]}\n", `map L="#z0"`},
		{"[? #z0\n  :, #z1\n  b]\n", "[{? #z0\n  :}, #z1\n  b]\n", `map L="#z1"; null L="#z0"`},
		// Before the comma.
		{"[a: 1 #z0\n  , b]\n", "[{a: 1 #z0\n  }, b]\n", `"1" L="#z0"`},
		{"[a: 1 #z0\n  , #z1\n  b]\n", "[{a: 1 #z0\n  }, #z1\n  b]\n", `map L="#z1"; "1" L="#z0"`},
		{"[a: 1\n  #z1\n  , b]\n", "[{a: 1\n  #z1\n  }, b]\n", `"a" F="#z1"`},
		{"[a: !t #z0\n  1, #z1\n  b]\n", "[{a: !t #z0\n  1}, #z1\n  b]\n", `map L="#z1"; "1" P="#z0"`},
	} {
		if got := placesOf(t, row.bare); got != row.want {
			t.Errorf("%q: the comments are %s, want %s", row.bare, got, row.want)
		}

		if got := placesOf(t, row.braced); got != row.want {
			t.Errorf("%q, in braces: the comments are %s, want %s", row.braced, got, row.want)
		}
	}
}
