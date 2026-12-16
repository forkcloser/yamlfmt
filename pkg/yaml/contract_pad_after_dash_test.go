// What the encoder's line comment padding does with a comment written on
// the line of a sequence dash.

package yaml_test

import (
	"bytes"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractAHeadCommentOnADashsLineIsPadded: the head comment of an
// item's first key is written on the dash's line, and is padded there as a
// line comment is; one written on a line of its own is not.
func TestContractAHeadCommentOnADashsLineIsPadded(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"- # c\n  a: 1 # d\n":   "-   # c\n  a: 1   # d\n",
		"- - # c\n    a: 1\n":   "- -   # c\n    a: 1\n",
		"# c\n- a: 1\n":         "# c\n- a: 1\n",
		"k:\n  # c\n  - a: 1\n": "k:\n  # c\n  - a: 1\n",
	} {
		var node yaml.Node

		if err := yaml.Unmarshal([]byte(in), &node); err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		var out bytes.Buffer

		encoder := yaml.NewEncoder(&out)
		encoder.SetIndent(2)
		encoder.SetPadLineComments(3)

		if err := encoder.Encode(&node); err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		if err := encoder.Close(); err != nil {
			t.Fatal(err)
		}

		if out.String() != want {
			t.Errorf("%q was written as %q, want %q", in, out.String(), want)
		}
	}
}
