// What the formatter does with a comment after a flow collection that
// force_array_style writes as a block.

package basic_test

import (
	"bytes"
	"testing"
)

// TestContractACommentAfterAForcedBlockStaysBeforeTheNextEntry: under
// every configuration, force_array_style block among them, a comment and
// an empty line between an item that is a flow collection and the next
// item are written between the two, in text that is written the same
// again. Under force_array_style block the comment was written after the
// next dash, where the output was not YAML, or after the next item.
func TestContractACommentAfterAForcedBlockStaysBeforeTheNextEntry(t *testing.T) {
	t.Parallel()

	documents := []string{
		"- [first]\n# c\n\n- {next: 1}\n",
		"- [first]\n# c\n\n- [next]\n",
		"- [first]\n# c\n\n- next\n",
		"k:\n  - [first]\n  # c\n\n  - {next: 1}\n",
		"- {a: [first]}\n# c\n\n- {next: 1}\n",
		"- [[first]]\n# c\n\n- next\n",
		"- [first, [x]]\n# c\n\n- next\n",
		"- [first]\n# c\n\n- [next]\n# d\n\n- last\n",
	}

	for name, config := range configurations() {
		f := formatter(t, config)

		for _, document := range documents {
			out, err := f.Format([]byte(document))
			if err != nil {
				t.Fatalf("%s: %q: %v", name, document, err)
			}

			first, comment := bytes.Index(out, []byte("first")), bytes.Index(out, []byte("# c"))
			if next := bytes.Index(out, []byte("next")); comment < first || next < comment {
				t.Errorf("%s: %q was written as %q", name, document, out)
			}

			again, err := f.Format(out)
			if err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", name, document, out, again, err)
			}
		}
	}
}
