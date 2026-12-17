// What the decoder and the encoder do with the comment blocks before the
// closing bracket of a flow collection, one that holds nothing else first.

package yaml_test

import "testing"

// TestContractCommentBlocksBeforeAClosingBracketAreFeet: the first block
// before a flow collection's closing bracket is the foot of the entry
// before it, the collection's own when it holds none; the blocks after an
// empty line are the collection's foot, with no empty line between them.
func TestContractCommentBlocksBeforeAClosingBracketAreFeet(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"[\n  # h\n]\n":                        "[2  # h]",
		"{\n  # h\n}\n":                        "[4  # h]",
		"k: [\n  # h\n]\n":                     "[8 k # h]",
		"[a, [\n  # h\n]]\n":                   "[2  # h]",
		"- [\n    # h\n  ]\n- b\n":             "[2  # h]",
		"{ # l\n  # h\n}\n":                    "[4  # h]",
		"[\n  # h\n\n  # i\n]\n":               "[2  # h\n# i]",
		"[[\n\n# a\n\n# b\n\n# c\n]]\n":        "[2  # a\n# b\n# c]",
		"k: [{\n\n# a\n\n# b\n\n# c\n}]\n":     "[4  # a\n# b\n# c]",
		"[{\n\n#\n\n#\n\n#\n}]":                "[4  #\n#\n#]",
		"- [\n\n# a\n\n# b\n\n# c\n]\n- z\n":   "[2  # a\n# b\n# c]",
		"[a\n\n# a\n\n# b\n\n# c\n]\n":         "[2  # b\n# c][8 a # a]",
		"{k: 1,\n  # a\n\n  # b\n\n  # c\n}\n": "[4  # b\n# c][8 k # a]",
		"[[a\n\n# a\n\n# b\n\n# c\n], z]\n":    "[2  # b\n# c][8 a # a]",
		"[a\n\n# a\n\n# b\n\n# c\n\n# d\n]\n":  "[2  # b\n# c\n# d][8 a # a]",
		"[a\n\n# b\n\n# c\n]\n":                "[2  # c][8 a # b]",
		"[a,\n  # c\n]\n":                      "[8 a # c]",
	} {
		if got := footsOf(t, in); got != want {
			t.Errorf("%q: the foot comments are %q, want %q", in, got, want)
		}
	}
}

// TestContractCommentBlocksBeforeAClosingBracketAreWritten: every comment
// block before a flow collection's closing bracket is written, after the
// entry or after the collection, and the text is written the same again.
func TestContractCommentBlocksBeforeAClosingBracketAreWritten(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"[\n  # h\n]\n":                        "[]\n# h\n",
		"{\n  # h\n}\n":                        "{}\n# h\n",
		"k: [\n  # h\n]\n":                     "k: []\n# h\n",
		"[a, [\n  # h\n]]\n":                   "[a, [],\n  # h\n]\n",
		"- [\n    # h\n  ]\n- b\n":             "- []\n# h\n\n- b\n",
		"{ # l\n  # h\n}\n":                    "{} # l\n# h\n",
		"[\n  # h\n\n  # i\n]\n":               "[]\n# h\n# i\n",
		"[[\n\n# a\n\n# b\n\n# c\n]]\n":        "[[],\n  # a\n  # b\n  # c\n]\n",
		"k: [{\n\n# a\n\n# b\n\n# c\n}]\n":     "k: [{},\n  # a\n  # b\n  # c\n  ]\n",
		"[{\n\n#\n\n#\n\n#\n}]":                "[{},\n  #\n  #\n  #\n]\n",
		"- [\n\n# a\n\n# b\n\n# c\n]\n- z\n":   "- []\n# a\n# b\n# c\n\n- z\n",
		"[a\n\n# a\n\n# b\n\n# c\n]\n":         "[a,\n  # a\n]\n# b\n# c\n",
		"{k: 1,\n  # a\n\n  # b\n\n  # c\n}\n": "{k: 1,\n  # a\n}\n# b\n# c\n",
		"[[a\n\n# a\n\n# b\n\n# c\n], z]\n":    "[[a,\n    # a\n  ],\n  # b\n  # c\n\n  z]\n",
		"[a\n\n# a\n\n# b\n\n# c\n\n# d\n]\n":  "[a,\n  # a\n]\n# b\n# c\n# d\n",
		"[a\n\n# b\n\n# c\n]\n":                "[a,\n  # b\n]\n# c\n",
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
