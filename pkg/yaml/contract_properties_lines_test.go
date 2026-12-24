// What becomes of the comments on the lines of a block collection's
// properties when its tag and its anchor are on a line each.

package yaml_test

import (
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractCommentsOnTwoPropertiesLinesAreRead: the comment on the first
// of the two lines is the first line of the collection's properties
// comment, and the one on the second a line of its own after it, before
// the comments between the properties and the first entry, which are the
// collection's too, and no head of that entry; the comments that stood
// before the collection are its head. The two were one comment of two
// lines, the first key's or the mapping's, or no node's at all.
func TestContractCommentsOnTwoPropertiesLinesAreRead(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in         string
		line, head string
	}{
		{"!t #x\n&0 #y\na: 1\n", "#x\n#y", ""},
		{"&0 #y\n!t #x\na: 1\n", "#y\n#x", ""},
		{"!t #x\n&0 #y\n- a\n", "#x\n#y", ""},
		{"!t #x\n&0 #y\n-\n", "#x\n#y", ""},
		{"!t #x\n&0 #y\n?\n", "#x\n#y", ""},
		{"!t #x\n&0 #y\n# i\na: 1\n", "#x\n#y\n# i", ""},
		{"# h\n!t #x\n&0 #y\na: 1\n", "#x\n#y", ""},
		{"# h\n!t #x\n&0 #y\n# i\n- a\n", "#x\n#y\n# i", ""},
		// One comment, on either line, is the line's.
		{"!t #x\n&0\na: 1\n", "#x", ""},
		{"!t\n&0 #y\na: 1\n", "#y", ""},
		{"# h\n!t\n&0 #y\n# i\na: 1\n", "#y\n# i", ""},
		{"&0 !t #x\n#y\na: 1\n", "#x\n#y", ""},
	} {
		var document yaml.Node

		if err := yaml.Unmarshal([]byte(tc.in), &document); err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}

		collection := document.Content[0]
		if len(collection.Content) == 0 {
			t.Fatalf("%q: no entry was read", tc.in)
		}

		if entry := collection.Content[0]; collection.PropertiesComment != tc.line || entry.HeadComment != tc.head ||
			collection.LineComment != "" {
			t.Errorf(
				"%q: the collection's properties comment is %q, its line comment %q and its first entry's head %q, want %q, none and %q",
				tc.in,
				collection.PropertiesComment,
				collection.LineComment,
				entry.HeadComment,
				tc.line,
				tc.head,
			)
		}
	}
}

// TestContractCommentsOnTwoPropertiesLinesAreWritten: the properties are
// written on one line with the first comment, and the second on a line of
// its own before the first entry, a form that is written the same again.
// The second pass moved an empty line, and a sequence with a null item lost
// both comments.
func TestContractCommentsOnTwoPropertiesLinesAreWritten(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"!t #x\n&0 #y\n?":                         "&0 !t #x\n#y\nnull:\n",
		"!t #x\n&0 #y\n? a":                       "&0 !t #x\n#y\na:\n",
		"!t #x\n&0 #y\na: 1\n":                    "&0 !t #x\n#y\na: 1\n",
		"!t #x\n&0 #y\n-\n":                       "&0 !t #x\n#y\n-\n",
		"!t #x\n&0 #y\n- !u\n":                    "&0 !t #x\n#y\n- !u\n",
		"!t #x\n&0 #y\n- a\n- b\n":                "&0 !t #x\n#y\n- a\n- b\n",
		"!t #x\n&0 #y\n- - a\n":                   "&0 !t #x\n#y\n- - a\n",
		"!t #x\n&0 #y\n[a]: b\n":                  "&0 !t #x\n#y\n? [a]\n: b\n",
		"k:\n  !t #x\n  &0 #y\n  a: 1\nj: 2\n":    "k: &0 !t #x\n    #y\n    a: 1\nj: 2\n",
		"- - !t #x\n    &0 #y\n    a: 1\n":        "- - &0 !t #x\n    #y\n    a: 1\n",
		"a: 1\n---\n!t #x\n&0 #y\nb: 1 # l\n":     "a: 1\n---\n&0 !t #x\n#y\nb: 1 # l\n",
		"!t #x\n&0\na: 1\n":                       "&0 !t #x\na: 1\n",
		"# h\n!t #x\n&0 #y\n# i\na: 1 # l\n":      "# h\n&0 !t #x\n#y\n# i\na: 1 # l\n",
		"!t #x\r\n&0 #y\r\na: 1\r\n":              "&0 !t #x\n#y\na: 1\n",
		"!t #x\n&0 #y\n- !u #z\n  &1 #w\n  - a\n": "&0 !t #x\n#y\n- &1 !u #z\n  #w\n  - a\n",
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
