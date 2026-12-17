// What the parser does with the comments between a key and its value
// indicator when the value is empty.

package yaml_test

import "testing"

// TestContractACommentBeforeAnEmptyValueIsItsEntrysFoot: a comment between
// a key and its value indicator heads the value, and an empty value has no
// place for one: the comment is the foot of the entry, with the comments
// that follow the indicator after it, and without the empty lines between
// them: a foot holds none. A value with content keeps its head.
func TestContractACommentBeforeAnEmptyValueIsItsEntrysFoot(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"? a\n# m\n:\n":                     "[8 a # m]",
		"? a\n# m\n:\nb: 2\n":               "[8 a # m]",
		"? a\n# m\n:\n# n\n":                "[8 a # m\n# n]",
		"? a\n# m\n:\n# n\nb: 2\n":          "[8 a # m]",
		"? a\n# m\n# o\n:\n":                "[8 a # m\n# o]",
		"- ? a\n  # m\n  :\n- b\n":          "[8 a # m]",
		"? - x\n# m\n:\n":                   "[2  # m]",
		"? [x]\n# m\n:\n":                   "[2  # m]",
		"{a\n# m\n:\n}\n":                   "[8 a # m]",
		"{a\n# m\n:\n# n\n}\n":              "[8 a # m\n# n]",
		"{a\n# m\n:\n, b: 1}\n":             "[8 a # m]",
		"[? a\n# m\n:\n]\n":                 "[8 a # m]",
		"? a\n# m\n\n# o\n:\n# n\n\nb: 2\n": "[8 a # m\n# o\n# n]",
		"{a\n# m\n\n# o\n:\n# n\n}\n":       "[8 a # m\n# o\n# n]",
		"?\n# m\n\n# o\n:\nb: 2\n":          "[8  # m\n# o]",
		"? a\n\n# m\n\n# o\n:\nb: 2\n":      "[8 a # m\n# o]",
		"{a\n\n# m\n\n# o\n:}\n":            "[8 a # m\n# o]",
		"{\n\n# m\n\n# o\n:}\n":             "[8  # m\n# o]",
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
// key and the value indicator of an empty value is written after the
// entry, and the text is written the same again.
func TestContractACommentBeforeAnEmptyValueIsWritten(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"? a\n# m\n:\n":       "a:\n\n# m\n",
		"? a\n# m\n:\nb: 2\n": "a:\n# m\n\nb: 2\n",
		"? a\n# m\n:\n# n\n":  "a:\n\n# m\n# n\n",
		// The comment after the indicator and over the next key heads that key.
		"? a\n# m\n:\n# n\nb: 2\n":                 "a:\n# m\n\n# n\nb: 2\n",
		"{a\n# m\n:\n# n\n, b: 2}\n":               "{a: null,\n  # m\n\n  # n\n  b: 2}\n",
		"? a # k\n# m\n:\n":                        "a: # k\n\n# m\n",
		"- ? a\n  # m\n  :\n- b\n":                 "- a:\n  # m\n- b\n",
		"? - x\n# m\n:\n":                          "? - x\n:\n\n# m\n",
		"? [x]\n# m\n:\n":                          "? [x]\n:\n\n# m\n",
		"{a\n# m\n:\n}\n":                          "{a: null,\n  # m\n}\n",
		"{a\n# m\n:\n# n\n}\n":                     "{a: null,\n  # m\n  # n\n}\n",
		"{a\n# m\n:\n, b: 1}\n":                    "{a: null,\n  # m\n\n  b: 1}\n",
		"[? a\n# m\n:\n]\n":                        "[{a: null,\n    # m\n  }]\n",
		"? a\n# m\n\n# o\n:\n# n\n\nb: 2\n":        "a:\n# m\n# o\n# n\n\nb: 2\n",
		"{a\n# m\n\n# o\n:\n# n\n}\n":              "{a: null,\n  # m\n  # o\n  # n\n}\n",
		"?\n# m\n\n# o\n:\nb: 2\n":                 "null:\n# m\n# o\n\nb: 2\n",
		"? a\n\n# m\n\n# o\n:\nb: 2\n":             "a:\n# m\n# o\n\nb: 2\n",
		"- ? a\n\n  # m\n\n  # o\n  :\n- x\n":      "- a:\n  # m\n  # o\n- x\n",
		"k:\n  ? a\n\n  # m\n\n  # o\n  :\nb: 2\n": "k:\n  a:\n  # m\n  # o\nb: 2\n",
		"{\n\n# m\n\n# o\n:}\n":                    "{null: null,\n  # m\n  # o\n}\n",
		"[{a\n\n# m\n\n# o\n:}, b]\n":              "[{a: null,\n    # m\n    # o\n  }, b]\n",
		"? a\n# m\n: 1\n":                          "a:\n  # m\n  1\n",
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
