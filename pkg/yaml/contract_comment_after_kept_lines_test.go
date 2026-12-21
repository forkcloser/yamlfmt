// What the scanner makes of a comment under the last lines of a block
// scalar: the empty lines it keeps, or a line of blanks.

package yaml_test

import (
	"testing"
)

// TestContractACommentUnderKeptLinesFollowsTheScalar: the empty lines a
// scalar keeps are its text, and so is a last line of blanks: none is a
// line between the scalar and the comment under it. That comment follows
// the scalar as one right under any other content does. With an empty line
// after it, or where the document ends, it is the foot of the scalar's
// entry, and an empty line after it is written again; before content with
// no empty line between, it heads that content.
func TestContractACommentUnderKeptLinesFollowsTheScalar(t *testing.T) {
	t.Parallel()

	for in, foot := range map[string]string{
		"a: |+\n    w\n\n# c\n\nb: 1\n":            "# c",
		"a: >+\n    w\n\n# c\n\nb: 1\n":            "# c",
		"a: |+\n    w\n\n\n# c\n\nb: 1\n":          "# c",
		"a: |+\n    w\n\n# c\n# d\n\nb: 1\n":       "# c\n# d",
		"a: |+\n    w\n\n# c\nb: 1\n":              "",
		"a: |+\n    w\n\n# c\n\n# d\nb: 1\n":       "# c",
		"a: |\n    w\n# c\n\nb: 1\n":               "# c",
		"a:\n    - |+\n      w\n\n# c\n\nb: 1\n":   "# c",
		"a:\n    - |+\n      w\n\n    # c\nb: 1\n": "",
		// Where the document ends, the comment is the entry's, not the
		// document's.
		"a: |+\n    w\n\n# c\n":   "# c",
		"a: |+\n    w\n\n\n# c\n": "# c",
		// A last line of blanks, whatever the scalar does with the lines
		// after its text.
		"a: |\n    w\n    \t\n# c\n\nb: 1\n":  "# c",
		"a: |-\n    w\n    \t\n# c\n\nb: 1\n": "# c",
		"a: |\n    w\n    \t\n# c\nb: 1\n":    "",
		"a: |\n    w\n    \t\n# c\n":          "# c",
	} {
		if got := rewritten(t, in); got != in {
			t.Errorf("%q was written as %q", in, got)
		}

		read := nodes(t, in)
		if len(read) != 1 || len(read[0].Content) != 1 || len(read[0].Content[0].Content) < 2 {
			t.Fatalf("%q: not one mapping", in)
		}

		if read[0].FootComment != "" {
			t.Errorf("%q: the foot of the document is %q", in, read[0].FootComment)
		}

		if key := read[0].Content[0].Content[0]; key.FootComment != foot {
			t.Errorf("%q: the foot of the first key is %q, want %q", in, key.FootComment, foot)
		}
	}
}
