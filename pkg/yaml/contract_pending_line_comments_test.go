// What the decoder and the encoder do with two line comments that one node
// takes: the one on the line of a key after a ? and the one on the line of
// its value indicator, with the value on the next line.

package yaml_test

import (
	"slices"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractTwoLineCommentsOfOneNodeAreOne: the comment on an explicit
// key's line and the one on its value indicator's line are both the key's
// line comment, the first before the second, and either alone is read as
// it is.
func TestContractTwoLineCommentsOfOneNodeAreOne(t *testing.T) {
	t.Parallel()

	const mapping, scalar = yaml.MappingNode, yaml.ScalarNode

	for in, want := range map[string][]commented{
		"? a # k\n: # v\n  1\n":              {{scalar, "a", "", "# k # v", ""}},
		"? a # k\n: # v\n  - 1\n":            {{scalar, "a", "", "# k # v", ""}},
		"? a # k\n: # v\n  x: 1\n":           {{scalar, "a", "", "# k # v", ""}},
		"? a # k\n: # v\n  1\n# n\n\nb: 2\n": {{scalar, "a", "", "# k # v", "# n"}},
		"? a # k\n: # v\n  1\nb: 2\n":        {{scalar, "a", "", "# k # v", ""}},
		"- ? a # k\n  : # v\n    1\n  # n\n": {{scalar, "a", "", "# k # v", "# n"}},
		"top:\n  ? a # k\n  : # v\n    1\n":  {{scalar, "a", "", "# k # v", ""}},
		"? !t # p\n  a # k\n: # v\n  1\n":    {{scalar, "a", "# p", "# k # v", ""}},
		"{? # k\n} # v\n":                    {{mapping, "", "", "# k # v", ""}},
		"{? # k\n: # m\n} # v\n":             {{mapping, "", "", "# k # m # v", ""}},
		// One alone, and one on the value's own line.
		"? a # k\n: 1\n":        {{scalar, "a", "", "# k", ""}},
		"a: # v\n  1\n":         {{scalar, "a", "", "# v", ""}},
		"? a # k\n: 1 # v\n":    {{scalar, "a", "", "# k", ""}, {scalar, "1", "", "# v", ""}},
		"? a # k\n  # m\n: 1\n": {{scalar, "a", "", "# k", ""}, {scalar, "1", "# m", "", ""}},
	} {
		if got := commentedNodes(t, in); !slices.Equal(got, want) {
			t.Errorf("%q: the comments are %+v, want %+v", in, got, want)
		}
	}
}

// TestContractTwoLineCommentsOfOneNodeAreWritten: the two line comments a
// node takes are written on one line, where either alone is, and the text
// is written the same again.
func TestContractTwoLineCommentsOfOneNodeAreWritten(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"? a # k\n: # v\n  1\n":              "a: # k # v\n  1\n",
		"? a # k\n: # v\n  - 1\n":            "a: # k # v\n  - 1\n",
		"? a # k\n: # v\n  x: 1\n":           "a: # k # v\n  x: 1\n",
		"? a # k\n: # v\n  1\n# n\n\nb: 2\n": "a: # k # v\n  1\n# n\n\nb: 2\n",
		"? a # k\n: # v\n  1\nb: 2\n":        "a: # k # v\n  1\nb: 2\n",
		"- ? a # k\n  : # v\n    1\n  # n\n": "- a: # k # v\n    1\n  # n\n",
		"top:\n  ? a # k\n  : # v\n    1\n":  "top:\n  a: # k # v\n    1\n",
		"? !t # p\n  a # k\n: # v\n  1\n":    "# p\n!t a: # k # v\n  1\n",
		"{? # k\n} # v\n":                    "{null: null} # k # v\n",
		"{? # k\n: # m\n} # v\n":             "{null: null} # k # m # v\n",
		// One alone, and one on the value's own line.
		"? a # k\n: 1\n":        "a: # k\n  1\n",
		"a: # v\n  1\n":         "a: # v\n  1\n",
		"? a # k\n: 1 # v\n":    "a: # k\n  1 # v\n",
		"? a # k\n  # m\n: 1\n": "a: # k\n  # m\n  1\n",
	} {
		out := written(t, in, asRead)
		if out != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)

			continue
		}

		if again := written(t, out, asRead); again != out {
			t.Errorf("%q was written as %q, and that as %q", in, out, again)
		}
	}
}
