// The comments around a document end marker on the nodes the decoder
// makes.

package yaml_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractCommentsAroundAnEndMarkerAreTheDocumentsFootAndEnd: the
// comments before an end marker are the foot comment of the document it
// ends; the one on its line is the first line of its end comment, and the
// ones after it up to the last marker in a row, and at the end of the
// stream the ones after that, are the lines after that one, an empty line
// between two kept as one. A marker more is a line of it, an
// EndMarkerLine, when a comment stands on its line or before it. Before
// another document, the comments that start on the line under the last
// marker, up to an empty line, are lines of it, and it ends with a line
// break when a head comment of that document follows the empty line;
// with no empty line under them they are that document's head. So it ends
// when the empty line stands right under a marker more with no comment on
// its line.
func TestContractCommentsAroundAnEndMarkerAreTheDocumentsFootAndEnd(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in    string
		feet  []string
		ends  []string
		heads []string
	}{
		{
			"a\n# before\n... # on\n# after\n\n# far\n",
			[]string{"# before"},
			[]string{"# on\n# after\n\n# far"},
			[]string{""},
		},
		{"a\n... # on\n... # more\n", []string{""}, []string{"# on\n\x00... # more"}, []string{""}},
		{"a\n... # on\n...\n", []string{""}, []string{"# on\n\x00..."}, []string{""}},
		{"a\n...\n#z2\n#z3\n\n---\nb\n", []string{"", ""}, []string{"\n#z2\n#z3", ""}, []string{"", ""}},
		{"a\n... #z1\n#z2\n\n---\nb\n", []string{"", ""}, []string{"#z1\n#z2", ""}, []string{"", ""}},
		{"a\n...\n#z2\n\n#z3\n---\nb\n", []string{"", ""}, []string{"\n#z2\n", ""}, []string{"", "#z3"}},
		{"a\n...\n#c\n---\nb\n", []string{"", ""}, []string{"", ""}, []string{"", "#c"}},
		{
			"a\n...\n... # z2\n# z3\n\n--- # z5\nb\n",
			[]string{"", ""},
			[]string{"\n\x00... # z2\n# z3", ""},
			[]string{"", ""},
		},
		{"t\n...\n# z2\n\n... # z3\n- a\n", []string{"", ""}, []string{"\n# z2\n\n\x00... # z3", ""}, []string{"", ""}},
		{
			"a\n... # z2\n\n# z3\n... # z4\n---\n",
			[]string{"", ""},
			[]string{"# z2\n\n# z3\n\x00... # z4", ""},
			[]string{"", ""},
		},
		{"a\n... # z1\n\n# z2\n---\n", []string{"", ""}, []string{"# z1\n", ""}, []string{"", "# z2"}},
		{"a\n... # z1\n...\n\n# z2\n---\n", []string{"", ""}, []string{"# z1\n\x00...\n", ""}, []string{"", "# z2"}},
		{
			"a\n... # z1\n...\n\n# z2\n\n---\n",
			[]string{"", ""},
			[]string{"# z1\n\x00...\n", ""},
			[]string{"", "# z2\n"},
		},
		{
			"a\n... # z1\n...\n...\n\n# z2\n---\nb\n",
			[]string{"", ""},
			[]string{"# z1\n\x00...\n\x00...\n", ""},
			[]string{"", "# z2"},
		},
		{"a\n... # z1\n...\n# z2\n\n---\n", []string{"", ""}, []string{"# z1\n\x00...\n# z2", ""}, []string{"", ""}},
		{"a\n... # z1\n...\n# z2\n---\n", []string{"", ""}, []string{"# z1\n\x00...", ""}, []string{"", "# z2"}},
		{"a\n... # z1\n...\n\n---\n", []string{"", ""}, []string{"# z1\n\x00...", ""}, []string{"", ""}},
		{"a\n... # z1\n...\n\n# z2\n", []string{""}, []string{"# z1\n\x00...\n\n# z2"}, []string{""}},
		{
			"a\n... # on\n\n# head\n---\nb\n...\n\n# last\n",
			[]string{"", ""},
			[]string{"# on\n", "\n# last"},
			[]string{"", "# head"},
		},
		{"a\n...\n", []string{""}, []string{""}, []string{""}},
		{"a\n\n# before\n\n...\n", []string{"# before"}, []string{""}, []string{""}},
		{"a\n\n# before\n\n...\n# after\n...\n", []string{"# before"}, []string{"\n# after\n\x00..."}, []string{""}},
		{"a\n# before # x\n... # on\n", []string{"# before # x"}, []string{"# on"}, []string{""}},
	}

	for _, c := range cases {
		decoder := yaml.NewDecoder(strings.NewReader(c.in))

		for i := range c.feet {
			var document yaml.Node

			if err := decoder.Decode(&document); err != nil {
				t.Fatalf("%q: document %d: %v", c.in, i, err)
			}

			if document.FootComment != c.feet[i] || document.EndComment != c.ends[i] {
				t.Errorf("%q: document %d has the foot %q and the end %q, want %q and %q",
					c.in, i, document.FootComment, document.EndComment, c.feet[i], c.ends[i])
			}

			if document.HeadComment != c.heads[i] {
				t.Errorf("%q: document %d has the head %q, want %q", c.in, i, document.HeadComment, c.heads[i])
			}
		}
	}
}

// TestContractADocumentsEndCommentIsWrittenOnItsMarker: an encoder writes a
// document with an end comment with its end marker, the comment's first
// line on the marker's line and the others under it, and writes no second
// marker before the next document's head; the end comment of a node that
// is no document follows the node.
func TestContractADocumentsEndCommentIsWrittenOnItsMarker(t *testing.T) {
	t.Parallel()

	scalar := func(value, head, end string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Value: value, HeadComment: head, EndComment: end}
	}

	for _, row := range []struct {
		documents []*yaml.Node
		want      string
	}{
		{
			[]*yaml.Node{{Kind: yaml.DocumentNode, EndComment: "# e", Content: []*yaml.Node{scalar("a", "", "")}}},
			"a\n... # e\n",
		},
		{
			[]*yaml.Node{{Kind: yaml.DocumentNode, EndComment: "\n# n", Content: []*yaml.Node{scalar("a", "", "")}}},
			"a\n...\n# n\n",
		},
		{
			[]*yaml.Node{
				{Kind: yaml.DocumentNode, EndComment: "# e\n# n", Content: []*yaml.Node{scalar("a", "", "")}},
				{Kind: yaml.DocumentNode, HeadComment: "# h", Content: []*yaml.Node{scalar("b", "", "")}},
			},
			"a\n... # e\n# n\n# h\n---\nb\n",
		},
		{
			[]*yaml.Node{
				{Kind: yaml.DocumentNode, EndComment: "\n# n\n", Content: []*yaml.Node{scalar("a", "", "")}},
				{Kind: yaml.DocumentNode, HeadComment: "# h", Content: []*yaml.Node{scalar("b", "", "")}},
			},
			"a\n...\n# n\n\n# h\n---\nb\n",
		},
		{
			[]*yaml.Node{
				{Kind: yaml.DocumentNode, EndComment: "# e\n", Content: []*yaml.Node{scalar("a", "", "")}},
				{Kind: yaml.DocumentNode, Content: []*yaml.Node{scalar("b", "", "")}},
			},
			"a\n... # e\n---\nb\n",
		},
		{
			[]*yaml.Node{{
				Kind: yaml.DocumentNode, EndComment: "# e\n" + yaml.EndMarkerLine + "   # f",
				Content: []*yaml.Node{scalar("a", "", "")},
			}},
			"a\n... # e\n... # f\n",
		},
		{
			[]*yaml.Node{{
				Kind: yaml.DocumentNode, HeadComment: yaml.EndMarkerLine + " # x",
				Content: []*yaml.Node{scalar("a", "", "")},
			}},
			"... # x\na\n",
		},
		{
			[]*yaml.Node{{Kind: yaml.DocumentNode, Content: []*yaml.Node{{
				Kind:    yaml.SequenceNode,
				Content: []*yaml.Node{scalar("a", "", "# e"), scalar("b", "", "")},
			}}}},
			"- a\n# e\n\n- b\n",
		},
	} {
		var out bytes.Buffer

		encoder := yaml.NewEncoder(&out)
		encoder.SetIndent(2)

		for _, document := range row.documents {
			if err := encoder.Encode(document); err != nil {
				t.Fatal(err)
			}
		}

		if err := encoder.Close(); err != nil {
			t.Fatal(err)
		}

		if out.String() != row.want {
			t.Errorf("%d documents were written as %q, want %q", len(row.documents), out.String(), row.want)
		}
	}
}

// TestContractTheEmptyLineAfterAnEndCommentGoesBeforeLinesWrittenOutside: an
// end comment that ends with a line break is set apart from the head comment
// of what follows by an empty line, whether a document or lines written
// outside one follow it, and from nothing else.
func TestContractTheEmptyLineAfterAnEndCommentGoesBeforeLinesWrittenOutside(t *testing.T) {
	t.Parallel()

	for outside, want := range map[string]string{
		"# h\n---": "a\n... # e\n\n# h\n---\n",
		"---":      "a\n... # e\n---\n",
	} {
		var out bytes.Buffer

		encoder := yaml.NewEncoder(&out)
		encoder.SetIndent(2)

		document := &yaml.Node{
			Kind: yaml.DocumentNode, EndComment: "# e\n",
			Content: []*yaml.Node{{Kind: yaml.ScalarNode, Value: "a"}},
		}

		if err := encoder.Encode(document); err != nil {
			t.Fatal(err)
		}

		if err := encoder.WriteOutside(outside); err != nil {
			t.Fatal(err)
		}

		if err := encoder.Close(); err != nil {
			t.Fatal(err)
		}

		if out.String() != want {
			t.Errorf("%q after the document was written as %q, want %q", outside, out.String(), want)
		}
	}
}
