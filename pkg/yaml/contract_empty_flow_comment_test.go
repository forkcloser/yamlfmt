// What the decoder and the encoder do with the comment blocks before the
// closing bracket of a flow collection, one that holds nothing else first.

package yaml_test

import "testing"

// TestContractCommentBlocksBeforeAClosingBracketAreFeet: the comment blocks
// before a flow collection's closing bracket are the foot of the entry
// before it, the collection's own when it holds none: all of them, with
// the empty lines between them.
func TestContractCommentBlocksBeforeAClosingBracketAreFeet(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"[\n  # h\n]\n":                        "[2  # h]",
		"{\n  # h\n}\n":                        "[4  # h]",
		"k: [\n  # h\n]\n":                     "[8 k # h]",
		"[a, [\n  # h\n]]\n":                   "[2  # h]",
		"- [\n    # h\n  ]\n- b\n":             "[2  # h]",
		"{ # l\n  # h\n}\n":                    "[4  # h]",
		"[\n  # h\n\n  # i\n]\n":               "[2  # h\n\n# i]",
		"[[\n\n# a\n\n# b\n\n# c\n]]\n":        "[2  # a\n\n# b\n\n# c]",
		"k: [{\n\n# a\n\n# b\n\n# c\n}]\n":     "[4  # a\n\n# b\n\n# c]",
		"[{\n\n#\n\n#\n\n#\n}]":                "[4  #\n\n#\n\n#]",
		"- [\n\n# a\n\n# b\n\n# c\n]\n- z\n":   "[2  # a\n\n# b\n\n# c]",
		"[a\n\n# a\n\n# b\n\n# c\n]\n":         "[8 a # a\n\n# b\n\n# c]",
		"{k: 1,\n  # a\n\n  # b\n\n  # c\n}\n": "[8 k # a\n\n# b\n\n# c]",
		"[[a\n\n# a\n\n# b\n\n# c\n], z]\n":    "[8 a # a\n\n# b\n\n# c]",
		"[a\n\n# a\n\n# b\n\n# c\n\n# d\n]\n":  "[8 a # a\n\n# b\n\n# c\n\n# d]",
		"[a\n\n# b\n\n# c\n]\n":                "[8 a # b\n\n# c]",
		"[a,\n  # c\n]\n":                      "[8 a # c]",
	} {
		if got := footsOf(t, in); got != want {
			t.Errorf("%q: the foot comments are %q, want %q", in, got, want)
		}
	}
}

// TestContractCommentBlocksBeforeAClosingBracketAreWritten: every comment
// block before a flow collection's closing bracket is written after the
// last entry, inside the collection, or after a collection that holds
// none, and the text is written the same again.
func TestContractCommentBlocksBeforeAClosingBracketAreWritten(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"[\n  # h\n]\n":                        "[]\n# h\n",
		"{\n  # h\n}\n":                        "{}\n# h\n",
		"k: [\n  # h\n]\n":                     "k: []\n# h\n",
		"[a, [\n  # h\n]]\n":                   "[a, [],\n  # h\n]\n",
		"- [\n    # h\n  ]\n- b\n":             "- []\n# h\n\n- b\n",
		"{ # l\n  # h\n}\n":                    "{} # l\n# h\n",
		"[\n  # h\n\n  # i\n]\n":               "[]\n# h\n\n# i\n",
		"[[\n\n# a\n\n# b\n\n# c\n]]\n":        "[[],\n  # a\n\n  # b\n\n  # c\n]\n",
		"k: [{\n\n# a\n\n# b\n\n# c\n}]\n":     "k: [{},\n  # a\n\n  # b\n\n  # c\n  ]\n",
		"[{\n\n#\n\n#\n\n#\n}]":                "[{},\n  #\n\n  #\n\n  #\n]\n",
		"- [\n\n# a\n\n# b\n\n# c\n]\n- z\n":   "- []\n# a\n\n# b\n\n# c\n\n- z\n",
		"[a\n\n# a\n\n# b\n\n# c\n]\n":         "[a,\n  # a\n\n  # b\n\n  # c\n]\n",
		"{k: 1,\n  # a\n\n  # b\n\n  # c\n}\n": "{k: 1,\n  # a\n\n  # b\n\n  # c\n}\n",
		"[[a\n\n# a\n\n# b\n\n# c\n], z]\n":    "[[a,\n    # a\n\n    # b\n\n    # c\n  ], z]\n",
		"[a\n\n# a\n\n# b\n\n# c\n\n# d\n]\n":  "[a,\n  # a\n\n  # b\n\n  # c\n\n  # d\n]\n",
		"[a\n\n# b\n\n# c\n]\n":                "[a,\n  # b\n\n  # c\n]\n",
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
