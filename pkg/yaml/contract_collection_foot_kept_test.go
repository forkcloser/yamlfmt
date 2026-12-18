// What the decoder does with a foot comment that is pending when a
// collection starts: the comment after a key that is empty or a block
// collection, before an empty line and the key's value indicator.

package yaml_test

import "testing"

// TestContractAFootPendingAtACollectionsStartIsKept: a foot comment that
// arrives with the start of a collection is the collection's, before the
// one that arrives with its end. As a value's it is its key's.
func TestContractAFootPendingAtACollectionsStartIsKept(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"? - w\n# c\n\n: [x]\n":              "[2  # c]",
		"? - w\n# c\n\n: []\n":               "[2  # c]",
		"? - w\n# c\n\n: {a: 1}\n":           "[2  # c]",
		"? - w\n# c\n\n: {}\n":               "[2  # c]",
		"? x: 1\n# c\n\n: [x]\n":             "[4  # c]",
		"?\n# c\n\n: [x]\n":                  "[8  # c]",
		"?\n# c\n\n: {a: 1}\nb: 2\n":         "[8  # c]",
		"- ? - w\n  # c\n\n  : [x]\n":        "[2  # c]",
		"? - w\n# c\n\n: !!seq [x]\n":        "[2  # c]",
		"?\n# c\n\n: [x]\n# n\n":             "[8  # c\n# n]",
		"?\n# c\n\n: {a: 1}\n# n\n":          "[8  # c\n# n]",
		"? - w\n# c\n\n: [x]\n# n\n\nb: 2\n": "[2  # c\n# n]",
		// The end's alone, and a value that is no flow collection.
		"a: [x]\n# n\n":         "[8 a # n]",
		"? - w\n: [x]\n# n\n":   "[2  # n]",
		"? - w\n# c\n\n: x\n":   "[2  # c]",
		"? a\n# c\n\n: [x]\n":   "[8 a # c]",
		"? [w]\n# c\n\n: [x]\n": "[2  # c]",
		"[a, [x]\n# n\n\n]\n":   "[2  # n]",
	} {
		if got := footsOf(t, in); got != want {
			t.Errorf("%q: the foot comments are %q, want %q", in, got, want)
		}
	}
}

// TestContractACommentBeforeAFlowValuesIndicatorIsWritten: the comment
// between a key that is empty or a block collection and its value
// indicator, before an empty line, is written after the entry when the
// value is a flow collection, as it is when the value is a scalar, and the
// text is written the same again.
func TestContractACommentBeforeAFlowValuesIndicatorIsWritten(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"? - w\n# c\n\n: [x]\n":              "? - w\n: [x]\n# c\n",
		"? - w\n# c\n\n: []\n":               "? - w\n: []\n# c\n",
		"? - w\n# c\n\n: {a: 1}\n":           "? - w\n: {a: 1}\n# c\n",
		"? - w\n# c\n\n: {}\n":               "? - w\n: {}\n# c\n",
		"? x: 1\n# c\n\n: [x]\n":             "? x: 1\n: [x]\n# c\n",
		"?\n# c\n\n: [x]\n":                  "null: [x]\n# c\n",
		"?\n# c\n\n: {a: 1}\nb: 2\n":         "null: {a: 1}\n# c\n\nb: 2\n",
		"- ? - w\n  # c\n\n  : [x]\n":        "- ? - w\n  : [x]\n  # c\n",
		"? - w\n# c\n\n: !!seq [x]\n":        "? - w\n: !!seq [x]\n# c\n",
		"? - w\n# c\n\n: &a [x] # l\n":       "? - w\n: &a [x] # l\n# c\n",
		"?\n# c\n\n: [x]\n# n\n":             "null: [x]\n# c\n# n\n",
		"?\n# c\n\n: {a: 1}\n# n\n":          "null: {a: 1}\n# c\n# n\n",
		"? - w\n# c\n\n: [x]\n# n\n\nb: 2\n": "? - w\n: [x]\n# c\n# n\n\nb: 2\n",
		"? - w\n# c\n\n: x\n":                "? - w\n: x\n# c\n",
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
