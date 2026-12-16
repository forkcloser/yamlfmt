// The comments around a document end marker on the nodes the decoder
// makes.

package yaml_test

import (
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractCommentsAroundAnEndMarkerAreTheDocumentsFoot: the comments
// before an end marker, on its line and after it are the foot comment of
// the document it ends, in their order, with the ones after an empty line
// when the stream ends there; before another document, the comment over
// that document is its head.
func TestContractCommentsAroundAnEndMarkerAreTheDocumentsFoot(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in    string
		feet  []string
		heads []string
	}{
		{"a\n# before\n... # on\n# after\n\n# far\n", []string{"# before\n# on\n# after\n\n# far"}, []string{""}},
		{"a\n... # on\n... # more\n", []string{"# on\n# more"}, []string{""}},
		{"a\n... # on\n\n# head\n---\nb\n...\n\n# last\n", []string{"# on", "# last"}, []string{"", "# head"}},
		{"a\n...\n", []string{""}, []string{""}},
		{"a\n\n# before\n\n...\n", []string{"# before"}, []string{""}},
		{"a\n\n# before\n\n...\n# after\n...\n", []string{"# before\n\n# after"}, []string{""}},
	}

	for _, c := range cases {
		decoder := yaml.NewDecoder(strings.NewReader(c.in))

		for i := range c.feet {
			var document yaml.Node

			if err := decoder.Decode(&document); err != nil {
				t.Fatalf("%q: document %d: %v", c.in, i, err)
			}

			if document.FootComment != c.feet[i] {
				t.Errorf("%q: document %d has the foot %q, want %q", c.in, i, document.FootComment, c.feet[i])
			}

			if document.HeadComment != c.heads[i] {
				t.Errorf("%q: document %d has the head %q, want %q", c.in, i, document.HeadComment, c.heads[i])
			}
		}
	}
}
