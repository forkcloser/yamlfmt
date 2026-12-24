// What the decoder and the encoder do with two line comments that one node
// takes, and with the one on the line of a key after a ? when the line of
// its value indicator has one too, with the value on the next line.

package yaml_test

import (
	"slices"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractTwoLineCommentsOfOneNodeAreOne: the comment on the line of
// the ? of a flow mapping's empty key is the key's line comment, the one
// on its value indicator's line the empty value's, and the one after the
// closing bracket the mapping's, and either alone is read as it is. The comment
// on an explicit key's line is the key's alone when its value indicator's
// line has one and the value stands under it: that one is the value's.
func TestContractTwoLineCommentsOfOneNodeAreOne(t *testing.T) {
	t.Parallel()

	const mapping, scalar = yaml.MappingNode, yaml.ScalarNode

	for in, want := range map[string][]commented{
		"? a # k\n: # v\n  1\n":              {{scalar, "a", "", "# k", ""}},
		"? a # k\n: # v\n  - 1\n":            {{scalar, "a", "", "# k", ""}},
		"? a # k\n: # v\n  x: 1\n":           {{scalar, "a", "", "# k", ""}},
		"? a # k\n: # v\n  1\n# n\n\nb: 2\n": {{scalar, "a", "", "# k", "# n"}},
		"? a # k\n: # v\n  1\nb: 2\n":        {{scalar, "a", "", "# k", ""}},
		"- ? a # k\n  : # v\n    1\n  # n\n": {{scalar, "a", "", "# k", "# n"}},
		"top:\n  ? a # k\n  : # v\n    1\n":  {{scalar, "a", "", "# k", ""}},
		"? !t # p\n  a # k\n: # v\n  1\n":    {{scalar, "a", "", "# k", ""}},
		"{? # k\n} # v\n":                    {{mapping, "", "", "# v", ""}, {scalar, "", "", "# k", ""}},
		"{? # k\n: # m\n} # v\n":             {{mapping, "", "", "# v", ""}, {scalar, "", "", "# k", ""}, {scalar, "", "", "# m", ""}},
		// One alone, and one on the value's own line.
		"? a # k\n: 1\n":     {{scalar, "a", "", "# k", ""}},
		"a: # v\n  1\n":      {{scalar, "a", "", "# v", ""}},
		"? a # k\n: 1 # v\n": {{scalar, "a", "", "# k", ""}, {scalar, "1", "", "# v", ""}},
		// The one under the key's line stands before the value indicator,
		// and is no comment of the key's line.
		"? a # k\n  # m\n: 1\n": {{scalar, "a", "", "# k", ""}},
	} {
		if got := commentedNodes(t, in); !slices.Equal(got, want) {
			t.Errorf("%q: the comments are %+v, want %+v", in, got, want)
		}
	}
}

// TestContractTwoLineCommentsOfOneNodeAreWritten: the comments of an empty
// key and an empty value of a flow mapping are written inside its
// brackets, each on its line, before the one after the bracket; the comment
// on an explicit key's line and the one on its value indicator's line
// stay each on its line, the key written after its ?. The text is written
// the same again.
func TestContractTwoLineCommentsOfOneNodeAreWritten(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"? a # k\n: # v\n  1\n":              "? a # k\n: # v\n  1\n",
		"? a # k\n: # v\n  - 1\n":            "? a # k\n: # v\n  - 1\n",
		"? a # k\n: # v\n  x: 1\n":           "? a # k\n: # v\n  x: 1\n",
		"? a # k\n: # v\n  1\n# n\n\nb: 2\n": "? a # k\n: # v\n  1\n# n\n\nb: 2\n",
		"? a # k\n: # v\n  1\nb: 2\n":        "? a # k\n: # v\n  1\nb: 2\n",
		"- ? a # k\n  : # v\n    1\n  # n\n": "- ? a # k\n  : # v\n    1\n  # n\n",
		"top:\n  ? a # k\n  : # v\n    1\n":  "top:\n  ? a # k\n  : # v\n    1\n",
		"? !t # p\n  a # k\n: # v\n  1\n":    "? !t # p\n  a # k\n: # v\n  1\n",
		"{? # k\n} # v\n":                    "{null: # k\n  null} # v\n",
		"{? # k\n: # m\n} # v\n":             "{null: # k\n  null, # m\n} # v\n",
		// One alone, and one on the value's own line.
		"? a # k\n: 1\n":        "a: # k\n  1\n",
		"a: # v\n  1\n":         "a: # v\n  1\n",
		"? a # k\n: 1 # v\n":    "a: # k\n  1 # v\n",
		"? a # k\n  # m\n: 1\n": "? a # k\n# m\n: 1\n",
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
