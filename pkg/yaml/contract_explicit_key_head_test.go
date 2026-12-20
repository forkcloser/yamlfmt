// Where the comment above an explicit key is read and written when the key
// is a block collection.

package yaml_test

import (
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractACommentAboveAnExplicitKeyStaysAboveIt: the comment on the
// lines before a `?` whose key is a block sequence, indented or not, or a
// block mapping is
// written above the `?`, as it is above any other key, and the text is
// written the same again. The comment on the line of the `?` stays on it,
// and the ones under it, the first entry's, on lines of their own.
func TestContractACommentAboveAnExplicitKeyStaysAboveIt(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"# c\n? - a\n: c\n":                    "# c\n? - a\n: c\n",
		"# c\n? a: 1\n: c\n":                   "# c\n? a: 1\n: c\n",
		"# c\n# d\n? - a\n: c\n":               "# c\n# d\n? - a\n: c\n",
		"x: 1\n# c\n? - a\n: c\n":              "x: 1\n# c\n? - a\n: c\n",
		"x: 1 # l\n# c\n? - a\n: c\n":          "x: 1 # l\n# c\n? - a\n: c\n",
		"# c\n? - a\n: c\n# d\n? - b\n: d\n":   "# c\n? - a\n: c\n# d\n? - b\n: d\n",
		"# c\n? - a\n: c\n# d\n? b: 1\n: d\n":  "# c\n? - a\n: c\n# d\n? b: 1\n: d\n",
		"# c\n? - - a\n: c\n":                  "# c\n? - - a\n: c\n",
		"# c\n? ? - a\n  : b\n: c\n":           "# c\n? ? - a\n  : b\n: c\n",
		"? # c\n  ? - a\n  : b\n: c\n":         "? # c\n  ? - a\n  : b\n: c\n",
		"- # c\n  ? - a\n  : c\n":              "- # c\n  ? - a\n  : c\n",
		"- x\n- # c\n  ? - a\n  : c\n":         "- x\n- # c\n  ? - a\n  : c\n",
		"k:\n  # c\n  ? - a\n  : c\n":          "k:\n  # c\n  ? - a\n  : c\n",
		"k:\n  x: 1\n  # c\n  ? - a\n  : c\n":  "k:\n  x: 1\n  # c\n  ? - a\n  : c\n",
		"# c\n? - a # l\n: c\n":                "# c\n? - a # l\n: c\n",
		"# c\n? - a\n  # f\n: c\n":             "# c\n? - a\n  # f\n: c\n",
		"# c\n? - a\n: - b\n":                  "# c\n? - a\n: - b\n",
		"# c\n? - a\n:\n  # d\n  - b\n":        "# c\n? - a\n:\n  # d\n  - b\n",
		"# c\n? - a\n":                         "# c\n? - a\n:\n",
		"# c\n?\n  - a\n: c\n":                 "# c\n? - a\n: c\n",
		"# c\n? # k\n  - a\n: c\n":             "# c\n? # k\n  - a\n: c\n",
		"# c\n?\n  # h\n  - a\n: c\n":          "# c\n?\n  # h\n  - a\n: c\n",
		"# c\n? # k\n  a: 1\n: c\n":            "# c\n? # k\n  a: 1\n: c\n",
		"x: 1\n# c\n? # k\n  - a\n: c\n":       "x: 1\n# c\n? # k\n  - a\n: c\n",
		"# c\n? # k\n  - a\n: c\n# d\n? - b\n": "# c\n? # k\n  - a\n: c\n# d\n? - b\n:\n",
		"# c\n?\n- a\n: c\n":                   "# c\n? - a\n: c\n",
		"x: 1\n# c\n?\n- a\n- b\n: c\n":        "x: 1\n# c\n? - a\n  - b\n: c\n",
		"# c\n?\n# h\n- a\n: c\n":              "# c\n?\n  # h\n  - a\n: c\n",
		"# c\n? # k\n- a\n: c\n":               "# c\n? # k\n  - a\n: c\n",
		"k:\n  # c\n  ?\n  - a\n  : c\n":       "k:\n  # c\n  ? - a\n  : c\n",
		"? # k\n  - a\n: c\n":                  "? # k\n  - a\n: c\n",
		"# c\n\n? - a\n: c\n":                  "# c\n\n? - a\n: c\n",
		"# c\n? [a]\n: c\n":                    "# c\n? [a]\n: c\n",
		"# c\n? {a: 1}\n: c\n":                 "# c\n? {a: 1}\n: c\n",
		"# c\n? |\n  a\n: c\n":                 "# c\n? |\n  a\n: c\n",
		"# c\n-\n- - a\n":                      "# c\n-\n- - a\n",
		"k:\n# c\n-\n- - a\n":                  "k:\n  # c\n  -\n  - - a\n",
		"# c\na: c\n":                          "# c\na: c\n",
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

// TestContractACommentAboveAnExplicitKeyHeadsItsCollection: the comment
// above the `?` is the head comment of the key, the collection; the one
// on the line of the `?` and those under it are the key's too, between
// that indicator and the collection, and no head comment of its first
// entry.
func TestContractACommentAboveAnExplicitKeyHeadsItsCollection(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		in, key, indicator, entry string
	}{
		{"# c\n? - a\n: c\n", "# c", "", ""},
		{"# c\n? a: 1\n: c\n", "# c", "", ""},
		{"# c\n# d\n? - a\n: c\n", "# c\n# d", "", ""},
		{"x: 1\n# c\n? - a\n: c\n", "# c", "", ""},
		{"# c\n? # k\n  - a\n: c\n", "# c", "# k", ""},
		{"# c\n? # k\n  # h\n  - a\n: c\n", "# c", "# k\n# h", ""},
		{"# c\n?\n  # h\n  a: 1\n: c\n", "# c", "\n# h", ""},
		{"# c\n?\n- a\n: c\n", "# c", "", ""},
		{"# c\n?\n# h\n- a\n: c\n", "# c", "\n# h", ""},
		{"# c\n? # k\n- a\n: c\n", "# c", "# k", ""},
		{"? # k\n  - a\n: c\n", "", "# k", ""},
		{"?\n# h\n- a\n: c\n", "", "\n# h", ""},
		{"?\n  # h\n  - a\n: c\n", "", "\n# h", ""},
	} {
		var document yaml.Node

		if err := yaml.Unmarshal([]byte(row.in), &document); err != nil {
			t.Fatalf("%q: %v", row.in, err)
		}

		mapping := document.Content[0]
		key := mapping.Content[len(mapping.Content)-2]

		if key.HeadComment != row.key || key.IndicatorComment != row.indicator ||
			key.Content[0].HeadComment != row.entry {
			t.Errorf(
				"%q: the key is headed by %q, has %q after its ? and its first entry is headed by %q, want %q, %q and %q",
				row.in,
				key.HeadComment,
				key.IndicatorComment,
				key.Content[0].HeadComment,
				row.key,
				row.indicator,
				row.entry,
			)
		}

		if document.HeadComment != "" || mapping.HeadComment != "" {
			t.Errorf(
				"%q: the document is headed by %q and the mapping by %q, want neither",
				row.in, document.HeadComment, mapping.HeadComment,
			)
		}
	}
}
