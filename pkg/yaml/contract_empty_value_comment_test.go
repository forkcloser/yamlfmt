// What the parser does with the comments between a key and its value
// indicator when the value is empty.

package yaml_test

import "testing"

// TestContractACommentBeforeAnEmptyValueIsItsEntrysFoot: a comment between
// a key and its value indicator heads the value, an empty one too, in a
// block mapping and in a flow mapping, and is no foot there. The comments
// after the indicator of an empty value are the entry's foot.
func TestContractACommentBeforeAnEmptyValueIsItsEntrysFoot(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"? a\n# m\n:\n":                     "",
		"? a\n# m\n:\nb: 2\n":               "",
		"? a\n# m\n:\n# n\n":                "[8 a # n]",
		"? a\n# m\n:\n# n\nb: 2\n":          "",
		"? a\n# m\n# o\n:\n":                "",
		"- ? a\n  # m\n  :\n- b\n":          "",
		"? - x\n# m\n:\n":                   "",
		"? [x]\n# m\n:\n":                   "",
		"{a\n# m\n:\n}\n":                   "",
		"{a\n# m\n:\n# n\n}\n":              "[8 a # n]",
		"{a\n# m\n:\n, b: 1}\n":             "",
		"[? a\n# m\n:\n]\n":                 "",
		"? a\n# m\n\n# o\n:\n# n\n\nb: 2\n": "[8 a # n]",
		"{a\n# m\n\n# o\n:\n# n\n}\n":       "[8 a # n]",
		"?\n# m\n\n# o\n:\nb: 2\n":          "",
		"? a\n\n# m\n\n# o\n:\nb: 2\n":      "",
		"{a\n\n# m\n\n# o\n:}\n":            "",
		"{\n\n# m\n\n# o\n:}\n":             "",
		// A value with content, and a comment after the indicator.
		"? a\n# m\n: 1\n":   "",
		"{a\n# m\n: 1}\n":   "",
		"? a\n# m\n: - x\n": "",
		"a:\n# n\nb: 1\n":   "",
		"a:\n# n\n\nb: 1\n": "[8 a # n]",
		"{a:\n# n\n\n}\n":   "[8 a # n]",
		"{a: , b: 1}\n":     "",
		"[a: ]\n":           "",
		"a:\n":              "",
	} {
		if got := footsOf(t, in); got != want {
			t.Errorf("%q: the foot comments are %q, want %q", in, got, want)
		}
	}
}

// TestContractACommentBeforeAnEmptyValueIsWritten: the comment between a
// key and the value indicator of an empty value is written there, before
// the indicator, in a block mapping whatever the key, which keeps its
// question mark; in a flow mapping, where the value is written as null,
// after a key written without one, under the key's line before the null.
// The text is written the same again.
func TestContractACommentBeforeAnEmptyValueIsWritten(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"? a\n# m\n:\n":       "? a\n# m\n:\n",
		"? a\n# m\n:\nb: 2\n": "? a\n# m\n:\nb: 2\n",
		"? a\n# m\n:\n# n\n":  "? a\n# m\n:\n\n# n\n",
		// The comment after the indicator and over the next key heads that key.
		"? a\n# m\n:\n# n\nb: 2\n":                 "? a\n# m\n:\n# n\nb: 2\n",
		"{a\n# m\n:\n# n\n, b: 2}\n":               "{? a\n  # m\n  : null\n  # n\n  , b: 2}\n",
		"? a # k\n# m\n:\n":                        "? a # k\n# m\n:\n",
		"- ? a\n  # m\n  :\n- b\n":                 "- ? a\n  # m\n  :\n- b\n",
		"? - x\n# m\n:\n":                          "? - x\n# m\n:\n",
		"? [x]\n# m\n:\n":                          "? [x]\n# m\n:\n",
		"{a\n# m\n:\n}\n":                          "{? a\n  # m\n  : null}\n",
		"{a\n# m\n:\n# n\n}\n":                     "{? a\n  # m\n  : null,\n  # n\n}\n",
		"{a\n# m\n:\n, b: 1}\n":                    "{? a\n  # m\n  : null, b: 1}\n",
		"[? a\n# m\n:\n]\n":                        "[{? a\n    # m\n    : null}]\n",
		"? a\n# m\n\n# o\n:\n# n\n\nb: 2\n":        "? a\n# m\n\n# o\n:\n# n\n\nb: 2\n",
		"{a\n# m\n\n# o\n:\n# n\n}\n":              "{? a\n  # m\n\n  # o\n  : null,\n  # n\n}\n",
		"?\n# m\n\n# o\n:\nb: 2\n":                 "? null\n# m\n\n# o\n:\nb: 2\n",
		"? a\n\n# m\n\n# o\n:\nb: 2\n":             "? a\n# m\n\n# o\n:\nb: 2\n",
		"- ? a\n\n  # m\n\n  # o\n  :\n- x\n":      "- ? a\n  # m\n\n  # o\n  :\n- x\n",
		"k:\n  ? a\n\n  # m\n\n  # o\n  :\nb: 2\n": "k:\n  ? a\n  # m\n\n  # o\n  :\nb: 2\n",
		"{\n\n# m\n\n# o\n:}\n":                    "{\n  # m\n\n  # o\n  null: null}\n",
		"[{a\n\n# m\n\n# o\n:}, b]\n":              "[{? a\n    # m\n\n    # o\n    : null}, b]\n",
		"? a\n# m\n: 1\n":                          "? a\n# m\n: 1\n",
		"a:\n# n\nb: 1\n":                          "a:\n# n\nb: 1\n",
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
