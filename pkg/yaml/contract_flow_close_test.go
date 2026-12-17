// Where the encoder writes the closing bracket of a flow collection that
// starts a line.

package yaml_test

import "testing"

// TestContractAFlowCollectionsClosingLineIsIndented: the closing bracket
// of a flow collection in a block one, when a comment before it puts it on
// a line of its own, is written at the indent of the collection's entries.
// At the column of the key or the dash that holds the collection the text
// is not YAML. Nothing holds a collection that is the document: its
// bracket stays at no indent, and one inside another flow collection at the
// indent of that one's entries.
func TestContractAFlowCollectionsClosingLineIsIndented(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a: [x\n  # c\n  ]\n":                      "a: [x,\n  # c\n  ]\n",
		"a: {x: 1\n  # c\n  }\n":                   "a: {x: 1,\n  # c\n  }\n",
		"a: [x # c\n  ]\n":                         "a: [x, # c\n  ]\n",
		"- [x\n  # c\n  ]\n":                       "- [x,\n  # c\n  ]\n",
		"- - {x: 1\n    # c\n    }\n":              "- - {x: 1,\n    # c\n    }\n",
		"a:\n  b: {x: 1\n    # c\n    }\n  d: 2\n": "a:\n  b: {x: 1,\n    # c\n    }\n  d: 2\n",
		"a: {x: {y: 1\n  # c\n  }}\n":              "a: {x: {y: 1,\n    # c\n  }}\n",
		"a: [x, [y\n  # c\n  ]]\n":                 "a: [x, [y,\n    # c\n  ]]\n",
		"[x\n  # c\n]\n":                           "[x,\n  # c\n]\n",
		"{x: 1\n  # c\n}\n":                        "{x: 1,\n  # c\n}\n",
		"[{x: 1\n  # c\n  }]\n":                    "[{x: 1,\n    # c\n  }]\n",
	} {
		got := written(t, in, asRead)
		if got != want {
			t.Errorf("%q: written as %q, want %q", in, got, want)

			continue
		}

		sameAndStable(t, in, got, asRead)
	}
}
