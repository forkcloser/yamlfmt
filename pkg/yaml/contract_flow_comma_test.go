// Where the encoder writes the comma after a flow collection that stands
// inside another one.

package yaml_test

import "testing"

// TestContractTheCommaAfterANestedFlowCollectionIsOnItsLine: the comma
// after a flow collection that is an item or a value of another one is
// written before the comment on its closing line, as it is after a scalar,
// the last entry's included. After the comment it starts a line at no
// indent: at the column of the key or the dash that holds the outer
// collection, where the text is not YAML.
func TestContractTheCommaAfterANestedFlowCollectionIsOnItsLine(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a: {b: [x], # c\n  d: 2}\n":        "a: {b: [x], # c\n  d: 2}\n",
		"a: {b: {c: 1}, # c\n  d: 2}\n":     "a: {b: {c: 1}, # c\n  d: 2}\n",
		"- [[x], # c\n  y]\n":               "- [[x], # c\n  y]\n",
		"- [{a: 1}, # c\n  y]\n":            "- [{a: 1}, # c\n  y]\n",
		"- - [[x], # c\n    y]\n":           "- - [[x], # c\n    y]\n",
		"[[x], # c\n  y]\n":                 "[[x], # c\n  y]\n",
		"- [[x], # c\n  # f\n\n  y]\n":      "- [[x], # c\n  # f\n\n  y]\n",
		"- [[x] # c\n  ]\n":                 "- [[x], # c\n  ]\n",
		"a: {b: [x] # c\n  }\n":             "a: {b: [x], # c\n  }\n",
		"a: [x, [y, [z], # c\n  w], v]\n":   "a: [x, [y, [z], # c\n    w], v]\n",
		"- [[x], y] # c\n":                  "- [[x], y] # c\n",
		"a: {b: [x], d: 2} # c\ne: [[x]]\n": "a: {b: [x], d: 2} # c\ne: [[x]]\n",
	} {
		got := written(t, in, asRead)
		if got != want {
			t.Errorf("%q: written as %q, want %q", in, got, want)

			continue
		}

		sameAndStable(t, in, got, asRead)
	}
}
