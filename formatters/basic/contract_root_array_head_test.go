// What the formatter does, with indent_root_array, with the head comment of
// a root sequence's first item that holds an empty line.

package basic_test

import (
	"bytes"
	"maps"
	"strings"
	"testing"
)

// TestContractAnIndentedRootSequencesFirstHeadSettles: with
// indent_root_array beside every other configuration, a root sequence whose
// first item's head comment holds an empty line is written with each of its
// comments, and the text is written the same again.
func TestContractAnIndentedRootSequencesFirstHeadSettles(t *testing.T) {
	t.Parallel()

	documents := []string{
		"-\n\n  # c1\n\n  # c2\n  v\n",
		"# c3\n\n-\n\n  # c1\n\n  # c2\n  v\n",
		"-\n\n  # c1\n\n  # c2\n\n  # c3\n  v\n",
		"-\n\n  # c1\n\n  # c2\n  [v]\n",
		"-\n\n  # c1\n\n  # c2\n  !t v\n",
		"-\n\n  # c1\n\n  # c2\n  v\n- w\n",
		"-\n\n  # c1\n\n  # c2\n  x: 1\n",
		"!t\n-\n\n  # c1\n\n  # c2\n  v\n",
		"k: 1\n---\n-\n\n  # c1\n\n  # c2\n  v\n",
	}

	for name, config := range configurations() {
		config = maps.Clone(config)
		if config == nil {
			config = map[string]any{}
		}

		config["indent_root_array"] = true

		f := formatter(t, config)

		for _, document := range documents {
			out, err := f.Format([]byte(document))
			if err != nil {
				t.Fatalf("%s: %q: %v", name, document, err)
			}

			for _, comment := range []string{"# c1", "# c2", "# c3"} {
				if bytes.Count(out, []byte(comment)) != strings.Count(document, comment) {
					t.Errorf("%s: %q was written as %q", name, document, out)
				}
			}

			again, err := f.Format(out)
			if err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", name, document, out, again, err)
			}
		}
	}
}
