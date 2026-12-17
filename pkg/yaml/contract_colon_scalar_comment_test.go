// The comment on the line of a plain scalar that starts with a colon.

package yaml_test

import (
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractACommentAfterAScalarStartingWithAColonIsItsLineComment: a
// colon before anything but a blank starts a plain scalar, and the comment
// on its line is that scalar's. After a document with no end marker the
// comment was read as the start marker's and was on no node.
func TestContractACommentAfterAScalarStartingWithAColonIsItsLineComment(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in    string
		lines []string
	}{
		{"0\n---\n:0 # c\n", []string{"", "# c"}},
		{"0\n---\n:a #\n", []string{"", "#"}},
		{"x: 1\n---\n:0 # c\n", []string{"", "# c"}},
		{"0\n---\n  :0 # c\n", []string{"", "# c"}},
		{"0\n--- :0 # c\n", []string{"", "# c"}},
		{"0 # b\n---\n:0 # c\n", []string{"# b", "# c"}},
		{":0 # c\n---\n:1 # d\n---\n:2 # e\n", []string{"# c", "# d", "# e"}},
		{"0\n...\n---\n:0 # c\n", []string{"", "# c"}},
		{"0\n---\n::0 # c\n", []string{"", "# c"}},
	}

	for _, c := range cases {
		decoder := yaml.NewDecoder(strings.NewReader(c.in))

		for i, want := range c.lines {
			var document yaml.Node

			if err := decoder.Decode(&document); err != nil {
				t.Fatalf("%q: document %d: %v", c.in, i, err)
			}

			if got := document.Content[0].LineComment; got != want {
				t.Errorf("%q: the scalar of document %d has the line comment %q, want %q", c.in, i, got, want)
			}

			if document.HeadComment != "" || document.LineComment != "" || document.FootComment != "" {
				t.Errorf("%q: document %d has a comment of its own: %q, %q, %q",
					c.in, i, document.HeadComment, document.LineComment, document.FootComment)
			}
		}
	}
}

// TestContractACommentAfterAScalarStartingWithAColonIsWritten: the comment
// is written on the scalar's line, and the text is written the same again.
func TestContractACommentAfterAScalarStartingWithAColonIsWritten(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"0\n---\n:0 # c\n":                   "0\n---\n:0 # c\n",
		"0\n---\n:a #\n":                     "0\n---\n:a #\n",
		"x: 1\n---\n:0 #\n":                  "x: 1\n---\n:0 #\n",
		"0\n---\n  :0 # c\n":                 "0\n---\n:0 # c\n",
		":0 # c\n---\n:1 # d\n---\n:2 # e\n": ":0 # c\n---\n:1 # d\n---\n:2 # e\n",
		"0\n...\n---\n:0 # c\n":              "0\n---\n:0 # c\n",
		"0\n...\n--- :0 #":                   "0\n---\n:0 #\n",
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
