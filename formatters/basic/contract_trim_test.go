// What trim_trailing_whitespace trims, and what it leaves.

package basic_test

import (
	"maps"
	"reflect"
	"testing"

	"github.com/forkcloser/yamlfmt/internal/judge"
)

// TestContractTrimLeavesScalarsAlone: trim_trailing_whitespace never changes
// what a scalar holds. A block scalar keeps the spaces that end its lines,
// its lines of spaces, its final line break and its chomping, wherever it
// stands, the end of the file included: the document reads back as it read
// before, and one with nothing to trim is written as it was.
func TestContractTrimLeavesScalarsAlone(t *testing.T) {
	t.Parallel()

	unchanged := []string{
		"a: |\n  text\n",
		"a: |-\n  text\n",
		"a: |+\n  text\n\n",
		"a: >\n  folded\n",
		"a: >-\n  folded\n",
		"a: >+\n  folded\n\n",
		"- |\n  text\n- >\n  folded\n",
		"a: |\n  text\nb: 1\n",
	}

	content := []string{
		"a: |-\n  text",
		"a: |\n  text",
		"a: |\n  literal   \n  two\n",
		"a: |\n  literal   \n  two\nb: 1\n",
		"a: |+\n  text  \n     \n\n",
		"a: >\n  folded word \n",
		"- >-\n  folded   \n  on\n- |\n  # not a comment   \n",
		"--- |\n%not a directive   \n",
		"a: \"quoted\\ \n  next\"\nb: 'single   '\n",
	}

	f := formatter(t, map[string]any{"trim_trailing_whitespace": true})

	for _, input := range append(unchanged, content...) {
		meant, err := judge.Decode([]byte(input))
		if err != nil {
			t.Fatalf("%q: %v", input, err)
		}

		out, err := f.Format([]byte(input))
		if err != nil {
			t.Fatalf("%q: %v", input, err)
		}

		if read, err := judge.Decode(out); err != nil || !reflect.DeepEqual(read, meant) {
			t.Errorf("%q was written as %q, which reads back as %#v (%v), want %#v", input, out, read, err, meant)
		}
	}

	for _, input := range unchanged {
		if out, err := f.Format([]byte(input)); err != nil || string(out) != input {
			t.Errorf("%q, with nothing to trim, was written as %q (%v)", input, out, err)
		}
	}
}

// TestContractTrimTrimsWhatIsNotContent: the spaces that end a line after
// anything but a scalar's content are trimmed: after a value, a key, a
// marker, in a line of spaces, and at the end of a comment, wherever the
// comment is, in a file with no document too, and after a directive.
func TestContractTrimTrimsWhatIsNotContent(t *testing.T) {
	t.Parallel()

	cases := []struct {
		config map[string]any
		input  string
		want   string
	}{
		{
			nil,
			"# head   \na: 1   \nb:   \n  - x   \n  # in   \nk: v # line   \nl: [1,   \n  2]   \nm: 'q'   \n# foot   \n",
			"# head\na: 1\nb:\n  - x\n  # in\nk: v # line\nl: [1, 2]\nm: 'q'\n# foot\n",
		},
		{nil, "a: [ # c   \n  1, # d   \n  2\n]\n", "a: [ # c\n  1, # d\n  2]\n"},
		{nil, "- # c   \n  # d   \n  a   \n- b\n", "- # c\n  # d\n  a\n- b\n"},
		{nil, "? # c   \n  a\n: # d   \n\n  # e   \n  b\n", "? # c\n  a\n: # d\n\n  # e\n  b\n"},
		{nil, "---   \n# c   \n---\n...\n", "---\n# c\n---\n"},
		{nil, "a: 1\n--- # c   \n", "a: 1\n--- # c\n"},
		{nil, "# only   \n   \n# two   \n", "# only\n\n# two\n"},
		{nil, "# only   ", "# only"},
		{map[string]any{"retain_line_breaks": true}, "a: 1   \n   \n# c   \nb: 2\n", "a: 1\n\n# c\nb: 2\n"},
		{nil, "%YAML 1.2   \n---   \na: 1   \n", "%YAML 1.2\n---\na: 1\n"},
		{map[string]any{"line_ending": "crlf"}, "# only   \r\na: 1 # c   \r\n", "# only\r\na: 1 # c\r\n"},
		{map[string]any{"line_ending": "crlf"}, "# only   \r\n# two   \r\n", "# only\r\n# two\r\n"},
	}

	for _, c := range cases {
		config := map[string]any{"trim_trailing_whitespace": true}
		maps.Copy(config, c.config)

		out, err := formatter(t, config).Format([]byte(c.input))
		if err != nil {
			t.Fatalf("%v: %q: %v", c.config, c.input, err)
		}

		if string(out) != c.want {
			t.Errorf("%v: %q was written as %q, want %q", c.config, c.input, out, c.want)
		}
	}
}
