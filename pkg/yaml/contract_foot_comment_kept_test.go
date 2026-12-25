// What the encoder writes when the comment after a last key that has no
// value meets the foot comment the document has.

package yaml_test

import (
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractACommentUnderALastKeyWithNoValueIsKept: at the root
// mapping's end the comment right under a last key that has no value is
// the key's foot, and is written right under the key, as it was read: no
// empty line is added, which made it the document's. A document that has
// a foot comment of its own keeps both, the key's first, an empty line
// between the two as there was. After an empty line the comment is the
// document's, and stays after one.
func TestContractACommentUnderALastKeyWithNoValueIsKept(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a:\n# f\n\n# h\n":              "a:\n# f\n\n# h\n",
		"a:\n# f\n\n\n# h\n":            "a:\n# f\n\n# h\n",
		"a:\n  # f\n\n# h\n":            "a:\n# f\n\n# h\n",
		"a:\n# f\n# g\n\n# h\n\n# i\n":  "a:\n# f\n# g\n\n# h\n\n# i\n",
		"a: 1\nb:\n# f\n\n# h\n":        "a: 1\nb:\n# f\n\n# h\n",
		"a: |\n  t\nb:\n  # f\n\n# h\n": "a: |\n  t\nb:\n# f\n\n# h\n",
		// One comment, and the document has none of its own.
		"a:\n# f\n":          "a:\n# f\n",
		"a:\n\n# f\n\n# h\n": "a:\n\n# f\n\n# h\n",
	} {
		got := written(t, in, asRead)
		if got != want {
			t.Errorf("%q was written as %q, want %q", in, got, want)

			continue
		}

		sameAndStable(t, in, got, asRead)
	}
}

// TestContractACommentBeforeTheDocumentsFootIsOneEmptyLineAway: a comment
// read before an empty line, between a key and its value, and written
// before the document's own foot is one empty line from it, both there,
// and what is written is written the same again: there were two empty
// lines, and a second pass took one away.
func TestContractACommentBeforeTheDocumentsFootIsOneEmptyLineAway(t *testing.T) {
	t.Parallel()

	for _, in := range []string{
		"a:\n# x\n\n b\n\n# y\n",
		"a:\n# x\n\n [b]\n\n# y\n",
		"a: 1\nb:\n# x\n\n c\n\n# y\n",
		"a:\n# x\n\n b\n\n# y\n\n# z\n",
	} {
		got := written(t, in, asRead)

		if !strings.Contains(got, "# x\n") || !strings.Contains(got, "# y\n") {
			t.Errorf("%q was written as %q, a comment short", in, got)
		}

		if strings.Contains(got, "\n\n\n") {
			t.Errorf("%q was written as %q, with two empty lines", in, got)
		}

		sameAndStable(t, in, got, asRead)
	}
}

// TestContractACommentMadeTheDocumentsFootInATreeMadeByHand: the head
// comment of a last value written as nothing has nothing left to head and
// is the document's foot too, before the one the document has.
func TestContractACommentMadeTheDocumentsFootInATreeMadeByHand(t *testing.T) {
	t.Parallel()

	document := &yaml.Node{Kind: yaml.DocumentNode, FootComment: "# F", Content: []*yaml.Node{{
		Kind: yaml.MappingNode, Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "a"},
			{Kind: yaml.ScalarNode, Tag: "!!null", HeadComment: "# h"},
		},
	}}}

	out, err := yaml.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}

	const want = "a:\n\n# h\n\n# F\n"

	if string(out) != want {
		t.Fatalf("written as %q, want %q", out, want)
	}

	var again yaml.Node

	if err = yaml.Unmarshal(out, &again); err != nil {
		t.Fatal(err)
	}

	back, err := yaml.Marshal(&again)
	if err != nil {
		t.Fatal(err)
	}

	if string(back) != want {
		t.Errorf("%q was written again as %q", want, back)
	}
}
