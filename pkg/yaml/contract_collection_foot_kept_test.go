// What the decoder does with the comment between a key and its value
// indicator, and with the one after a collection; what is written for the
// first.

package yaml_test

import "testing"

// TestContractAFootPendingAtACollectionsStartIsKept: the comment between a
// key and its value indicator is no foot, whatever the key is, and with an
// empty line after it or none: it heads the value. The comment after a
// collection is the foot of its key, or its own in a flow collection.
func TestContractAFootPendingAtACollectionsStartIsKept(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"? - w\n# c\n\n: [x]\n":              "",
		"? - w\n# c\n\n: []\n":               "",
		"? - w\n# c\n\n: {a: 1}\n":           "",
		"? - w\n# c\n\n: {}\n":               "",
		"? x: 1\n# c\n\n: [x]\n":             "",
		"?\n# c\n\n: [x]\n":                  "",
		"?\n# c\n\n: {a: 1}\nb: 2\n":         "",
		"- ? - w\n  # c\n\n  : [x]\n":        "",
		"? - w\n# c\n\n: !!seq [x]\n":        "",
		"?\n# c\n\n: [x]\n# n\n":             "[8  # n]",
		"?\n# c\n\n: {a: 1}\n# n\n":          "[8  # n]",
		"? - w\n# c\n\n: [x]\n# n\n\nb: 2\n": "[2  # n]",
		// The end's alone, and a value that is no flow collection.
		"a: [x]\n# n\n":         "[8 a # n]",
		"? - w\n: [x]\n# n\n":   "[2  # n]",
		"? - w\n# c\n\n: x\n":   "",
		"? a\n# c\n\n: [x]\n":   "",
		"? [w]\n# c\n\n: [x]\n": "",
		"[a, [x]\n# n\n\n]\n":   "[2  # n]",
	} {
		if got := footsOf(t, in); got != want {
			t.Errorf("%q: the foot comments are %q, want %q", in, got, want)
		}
	}
}

// TestContractACommentBeforeAFlowValuesIndicatorIsWritten: the comment
// between a key and its value indicator, before an empty line, is written
// over the value, whether the key is empty or a block collection, and the
// value takes the line after it; the text is written the same again.
func TestContractACommentBeforeAFlowValuesIndicatorIsWritten(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"? - w\n# c\n\n: [x]\n":              "? - w\n:\n  # c\n  [x]\n",
		"? - w\n# c\n\n: []\n":               "? - w\n:\n  # c\n  []\n",
		"? - w\n# c\n\n: {a: 1}\n":           "? - w\n:\n  # c\n  {a: 1}\n",
		"? - w\n# c\n\n: {}\n":               "? - w\n:\n  # c\n  {}\n",
		"? x: 1\n# c\n\n: [x]\n":             "? x: 1\n:\n  # c\n  [x]\n",
		"?\n# c\n\n: [x]\n":                  "null:\n  # c\n  [x]\n",
		"?\n# c\n\n: {a: 1}\nb: 2\n":         "null:\n  # c\n  {a: 1}\nb: 2\n",
		"- ? - w\n  # c\n\n  : [x]\n":        "- ? - w\n  :\n    # c\n    [x]\n",
		"? - w\n# c\n\n: !!seq [x]\n":        "? - w\n:\n  # c\n  !!seq [x]\n",
		"? - w\n# c\n\n: &a [x] # l\n":       "? - w\n:\n  # c\n  &a [x] # l\n",
		"?\n# c\n\n: [x]\n# n\n":             "null:\n  # c\n  [x]\n# n\n",
		"?\n# c\n\n: {a: 1}\n# n\n":          "null:\n  # c\n  {a: 1}\n# n\n",
		"? - w\n# c\n\n: [x]\n# n\n\nb: 2\n": "? - w\n:\n  # c\n  [x]\n# n\n\nb: 2\n",
		"? - w\n# c\n\n: x\n":                "? - w\n:\n  # c\n  x\n",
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
