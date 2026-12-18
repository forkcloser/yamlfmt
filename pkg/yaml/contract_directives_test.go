// A document's directives on its node: what the decoder reads into
// Node.Directives, and what the encoder writes from it.

package yaml_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractDirectivesAreReadIntoTheDocument: each directive of a
// document is on its node, in the order written, with its name, its
// parameters, the comment over it and the comment on its line; those
// comments are not the document's as well, a tag written with a handle is
// the prefix and the suffix, and a document with no directive has none.
func TestContractDirectivesAreReadIntoTheDocument(t *testing.T) {
	t.Parallel()

	in := "# over\n%TAG !e! tag:e,1:   # on\n%YAML 1.2\n# marker\n---\na: !e!x 1\n---\nb: 2\n"
	decoder := yaml.NewDecoder(strings.NewReader(in))

	var first, second yaml.Node

	if err := decoder.Decode(&first); err != nil {
		t.Fatal(err)
	}

	if err := decoder.Decode(&second); err != nil {
		t.Fatal(err)
	}

	want := []yaml.Directive{
		{
			Name:              "TAG",
			Parameters:        []string{"!e!", "tag:e,1:"},
			HeadComment:       "# over",
			LineComment:       "# on",
			LineCommentColumn: 20,
		},
		{Name: "YAML", Parameters: []string{"1.2"}},
	}

	if !reflect.DeepEqual(first.Directives, want) {
		t.Errorf("%q: directives %#v, want %#v", in, first.Directives, want)
	}

	if first.HeadComment != "# marker" {
		t.Errorf("%q: the document's head comment is %q, want the one over its marker", in, first.HeadComment)
	}

	if tag := first.Content[0].Content[1].Tag; tag != "tag:e,1:x" {
		t.Errorf("%q: the value's tag is %q, want tag:e,1:x", in, tag)
	}

	if second.Directives != nil {
		t.Errorf("%q: the second document has directives %#v", in, second.Directives)
	}

	if (&yaml.Node{Directives: []yaml.Directive{}}).IsZero() {
		t.Error("a node with directives set is zero")
	}
}

func taggedScalar(tag, value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: value}
}

func document(content *yaml.Node, directives ...yaml.Directive) *yaml.Node {
	return &yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{content}, Directives: directives}
}

// TestContractDirectivesAreWrittenFromTheDocument: a document node's
// directives are written before its marker, in their order, each with its
// comments; a tag under a %TAG directive's prefix is written with its
// handle; and a document with directives that follows another is written
// after an end marker.
func TestContractDirectivesAreWrittenFromTheDocument(t *testing.T) {
	t.Parallel()

	version := yaml.Directive{Name: "YAML", Parameters: []string{"1.2"}, HeadComment: "# over", LineComment: "# on"}
	handle := yaml.Directive{Name: "TAG", Parameters: []string{"!e!", "tag:e,1:"}}

	cases := []struct {
		documents []*yaml.Node
		want      string
	}{
		{[]*yaml.Node{document(taggedScalar("", "a"), version)}, "# over\n%YAML 1.2 # on\n---\na\n"},
		{
			[]*yaml.Node{document(taggedScalar("tag:e,1:x", "a"), handle, version)},
			"%TAG !e! tag:e,1:\n# over\n%YAML 1.2 # on\n---\n!e!x a\n",
		},
		{[]*yaml.Node{document(taggedScalar("tag:e,1:x", "a"))}, "!<tag:e,1:x> a\n"},
		{
			[]*yaml.Node{
				document(taggedScalar("", "a")),
				document(taggedScalar("", "b"), handle),
				document(taggedScalar("", "c")),
			},
			"a\n...\n%TAG !e! tag:e,1:\n---\nb\n---\nc\n",
		},
		{[]*yaml.Node{document(taggedScalar("", ""), version)}, "# over\n%YAML 1.2 # on\n---\n"},
	}

	for _, c := range cases {
		var out bytes.Buffer

		encoder := yaml.NewEncoder(&out)

		for _, document := range c.documents {
			if err := encoder.Encode(document); err != nil {
				t.Fatalf("%q: %v", c.want, err)
			}
		}

		if err := encoder.Close(); err != nil {
			t.Fatalf("%q: %v", c.want, err)
		}

		if out.String() != c.want {
			t.Errorf("written as %q, want %q", out.String(), c.want)
		}
	}
}

// TestContractDirectivesThatAreNotOnesAreRefused: a directive the encoder
// has no line for fails the encoding with an error, and is not written as
// something else: no name, a name or a parameter that is not one word, a
// parameter that would read as a comment, a wrong count of parameters for
// %YAML or %TAG, a version that is not 1.1 or later in the first major
// version, two versions, a handle that is not one, an empty prefix, a
// handle given twice.
func TestContractDirectivesThatAreNotOnesAreRefused(t *testing.T) {
	t.Parallel()

	refused := map[string][]yaml.Directive{
		"no name":                {{}},
		"a name of two words":    {{Name: "FOO BAR"}},
		"a name on two lines":    {{Name: "FOO\nBAR"}},
		"a parameter of two":     {{Name: "FOO", Parameters: []string{"a b"}}},
		"a parameter with a tab": {{Name: "FOO", Parameters: []string{"a\tb"}}},
		"an empty parameter":     {{Name: "FOO", Parameters: []string{""}}},
		"a comment":              {{Name: "FOO", Parameters: []string{"a", "#b"}}},
		"a control character":    {{Name: "FOO", Parameters: []string{"a\x01"}}},
		"a version of no parts":  {{Name: "YAML", Parameters: []string{"1"}}},
		"no version":             {{Name: "YAML"}},
		"two parameters":         {{Name: "YAML", Parameters: []string{"1.2", "1.1"}}},
		"version 1.0":            {{Name: "YAML", Parameters: []string{"1.0"}}},
		"version 2.0":            {{Name: "YAML", Parameters: []string{"2.0"}}},
		"version 0.9":            {{Name: "YAML", Parameters: []string{"0.9"}}},
		"version 1.100":          {{Name: "YAML", Parameters: []string{"1.100"}}},
		"version 1.":             {{Name: "YAML", Parameters: []string{"1."}}},
		"version .2":             {{Name: "YAML", Parameters: []string{".2"}}},
		"version 1.x":            {{Name: "YAML", Parameters: []string{"1.x"}}},
		"version 1.\\x165":       {{Name: "YAML", Parameters: []string{"1.\x165"}}},
		"version x.y":            {{Name: "YAML", Parameters: []string{"x.y"}}},
		"version 1.2.3":          {{Name: "YAML", Parameters: []string{"1.2.3"}}},
		"version 11.2":           {{Name: "YAML", Parameters: []string{"11.2"}}},
		"a handle, two more":     {{Name: "TAG", Parameters: []string{"!e!", "tag:e,1:", "x"}}},
		"two versions": {
			{Name: "YAML", Parameters: []string{"1.2"}},
			{Name: "YAML", Parameters: []string{"1.2"}},
		},
		"a handle alone":        {{Name: "TAG", Parameters: []string{"!e!"}}},
		"a handle without !":    {{Name: "TAG", Parameters: []string{"e", "tag:e,1:"}}},
		"a handle not closed":   {{Name: "TAG", Parameters: []string{"!e", "tag:e,1:"}}},
		"a handle with a space": {{Name: "TAG", Parameters: []string{"!e e!", "tag:e,1:"}}},
		"an empty handle":       {{Name: "TAG", Parameters: []string{"", "tag:e,1:"}}},
		"an empty prefix":       {{Name: "TAG", Parameters: []string{"!e!", ""}}},
		"a handle given twice": {
			{Name: "TAG", Parameters: []string{"!e!", "tag:e,1:"}},
			{Name: "TAG", Parameters: []string{"!e!", "tag:e,2:"}},
		},
	}

	for name, directives := range refused {
		out, err := yaml.Marshal(document(taggedScalar("", "a"), directives...))
		if err == nil {
			t.Errorf("%s: written as %q", name, out)
		}
	}
}
