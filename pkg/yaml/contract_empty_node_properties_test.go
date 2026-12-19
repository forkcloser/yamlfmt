// What becomes of the comments on the lines of an empty node's properties
// when its tag and its anchor are on a line each.

package yaml_test

import (
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractCommentsOnAnEmptyNodesTwoPropertiesLinesAreRead: the two
// comments are the node's line comment, the second after the first, and
// no other node's. The node took neither: they went to the next entry, or
// to none.
func TestContractCommentsOnAnEmptyNodesTwoPropertiesLinesAreRead(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in   string
		line string
		next string
	}{
		{"k: !t #x\n  &0 #y\nj: 1\n", "#x #y", ""},
		{"k: &0 #y\n  !t #x\nj: 1\n", "#y #x", ""},
		{"k: !t #x\n  &0 #y\nj: 1 #l\n", "#x #y", "#l"},
		// One comment, on either line or on the only one.
		{"k: !t #x\n  &0\nj: 1 #l\n", "#x", "#l"},
		{"k: !t\n  &0 #y\nj: 1 #l\n", "#y", "#l"},
		{"k: &0 !t #x\nj: 1 #l\n", "#x", "#l"},
		{"k: !t\n  &0\nj: 1 #l\n", "", "#l"},
	} {
		var document yaml.Node

		if err := yaml.Unmarshal([]byte(tc.in), &document); err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}

		entries := document.Content[0].Content
		if len(entries) != 4 {
			t.Fatalf("%q: %d nodes were read", tc.in, len(entries))
		}

		if entries[1].LineComment != tc.line || entries[3].LineComment != tc.next ||
			entries[2].HeadComment != "" || entries[0].FootComment != "" {
			t.Errorf("%q: the node's line comment is %q and the next value's %q, want %q and %q; "+
				"the next key's head is %q and the node's key's foot %q",
				tc.in, entries[1].LineComment, entries[3].LineComment, tc.line, tc.next,
				entries[2].HeadComment, entries[0].FootComment)
		}
	}
}

// TestContractCommentsOnAnEmptyNodesTwoPropertiesLinesAreWritten: the
// properties are written on one line with the two comments after them,
// whatever the node is in, a form that is written the same again. A value
// or an item that ends its collection, and a document that is one such
// node, lost both.
func TestContractCommentsOnAnEmptyNodesTwoPropertiesLinesAreWritten(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"- !t #x\n  &0 #y\n":                     "- &0 !t #x #y\n",
		"!t #x\n&0 #y\n":                         "&0 !t #x #y\n",
		"k: !t #x\n  &0 #y\n":                    "k: &0 !t #x #y\n",
		"k: !t #x\n  &0 #y\nj: 1\n":              "k: &0 !t #x #y\nj: 1\n",
		"- !t #x\n  &0 #y\n- b\n":                "- &0 !t #x #y\n- b\n",
		"a:\n  k: !t #x\n    &0 #y\n  # z\nb:\n": "a:\n    k: &0 !t #x #y\n    # z\nb:\n",
		"# h\nk: !t #x\n  &0 #y\n# i\nj: 1\n":    "# h\nk: &0 !t #x #y\n# i\nj: 1\n",
		"a: 1\n---\n!t #x\n&0 #y\n---\nb: 1\n":   "a: 1\n---\n&0 !t #x #y\n---\nb: 1\n",
		"? !t #x\n  &0 #y\n: v\n":                "&0 !t '': #x #y\n    v\n",
		"[!t #x\n&0 #y\n]\n":                     "[&0 !t '', #x #y\n]\n",
		"{k: !t #x\n&0 #y\n}\n":                  "{k: &0 !t '', #x #y\n}\n",
		"k: !t #x\n  &0\nj: 1\n":                 "k: &0 !t #x\nj: 1\n",
	} {
		got := rewritten(t, in)
		if got != want {
			t.Errorf("%q was written as %q, want %q", in, got, want)
		}

		if again := rewritten(t, got); again != got {
			t.Errorf("%q was written again as %q", got, again)
		}
	}
}
