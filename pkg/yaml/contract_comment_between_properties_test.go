// What becomes of a comment on a line of its own between the tag and the
// anchor of a node that has no content.

package yaml_test

import (
	"maps"
	"testing"
)

// TestContractACommentBetweenAnEmptyNodesPropertiesIsRead: the comment is
// the node's head comment, after those that precede its first property,
// and no other node's. It went to the entry after the node, or to none
// when the node ended its collection.
func TestContractACommentBetweenAnEmptyNodesPropertiesIsRead(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]map[string]string{
		"k: !t\n  # m\n  &0\nj: 1\n":               {"/k": "# m"},
		"k: &0\n  # m\n  !t\nj: 1\n":               {"/k": "# m"},
		"k: !t\n  # m\n  &0\n":                     {"/k": "# m"},
		"k: !t\n  # m\n  # n\n  &0\nj: 1\n":        {"/k": "# m\n# n"},
		"k:\n  # a\n  !t\n  # m\n  &0\nj: 1\n":     {"/k": "# a\n# m"},
		"k:\n  # a\n  &0\n  # m\n  !t\nj: 1\n":     {"/k": "# a\n# m"},
		"# h\nk: !t\n  # m\n  &0\n# i\nj: 1\n":     {"/k?": "# h", "/k": "# m", "/j?": "# i"},
		"- !t\n  # m\n  &0\n":                      {"/-": "# m"},
		"- k: !t\n    # m\n    &0\n- b\n":          {"/-/k": "# m"},
		"[a, !t\n# m\n&0\n]\n":                     {"/-": "# m"},
		"? !t\n  # m\n  &0\n: v\n":                 {"/?": "# m"},
		"!t\n# m\n&0\n":                            {"": "# m"},
		"k: !t\n  # m\n  &0\nj: !t\n  # n\n  &1\n": {"/k": "# m", "/j": "# n"},
		// A collection has content: the comment heads its first entry, in
		// the order of the source with the one on the second property's line.
		"!t #x\n# m\n&0 #y\na: 1\n": {"/a?": "# m\n#y"},
		// Not between the two: after the node, the next entry's.
		"k: !t\n  &0\n# m\nj: 1\n": {"/j?": "# m"},
		"k: !t\n  &0\nj: 1\n":      {},
	} {
		if got := heads(t, in); !maps.Equal(got, want) {
			t.Errorf("%q: the head comments are %q, want %q", in, got, want)
		}
	}
}

// TestContractACommentBetweenAnEmptyNodesPropertiesIsWritten: the comment
// is kept, whatever the node is in and whatever follows it, in a form that
// is written the same again. A value or an item that ended its collection
// lost it.
func TestContractACommentBetweenAnEmptyNodesPropertiesIsWritten(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"k: !t\n  # m\n  &0\n":                        "k:\n    # m\n    &0 !t\n",
		"k: &0\n  # m\n  !t\n":                        "k:\n    # m\n    &0 !t\n",
		"k: !t\n  # m\n  &0\nj: 1\n":                  "k:\n    # m\n    &0 !t\nj: 1\n",
		"k: !t\n  # m\n  &0\n# f\nj: 1\n":             "k:\n    # m\n    &0 !t\n\n# f\nj: 1\n",
		"k: !t\n  # m\n  &0\n# f\n":                   "k:\n    # m\n    &0 !t\n\n# f\n",
		"- k: !t\n    # m\n    &0\n- b\n":             "- k:\n    # m\n    &0 !t\n- b\n",
		"a:\n  k: !t\n    # m\n    &0\n  # f\nb: 1\n": "a:\n    k:\n        # m\n        &0 !t\n    # f\nb: 1\n",
		"- !t\n  # m\n  &0\n":                         "# m\n- &0 !t\n",
		"- !t\n  # m\n  &0\n# f\n":                    "# m\n- &0 !t\n# f\n",
		"!t\n# m\n&0\n":                               "# m\n&0 !t\n",
		"? !t\n  # m\n  &0\n: v\n":                    "# m\n&0 !t '': v\n",
		"[!t\n# m\n&0\n]\n":                           "[\n    # m\n    &0 !t '']\n",
		"{k: !t\n# m\n&0\n}\n":                        "{k:\n    # m\n    &0 !t ''}\n",
		"[a, !t\n# m\n&0\n, b]\n":                     "[a,\n    # m\n    &0 !t '', b]\n",
		"!t #x\n# m\n&0 #y\na: 1\n":                   "&0 !t #x\n# m\n#y\na: 1\n",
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
