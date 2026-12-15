package yaml_test

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// writtenTags gives the tags a stream's nodes are written with, in the
// order of the stream.
func writtenTags(t *testing.T, in string) []string {
	t.Helper()

	var (
		tags []string
		walk func(n *yaml.Node)
	)

	walk = func(n *yaml.Node) {
		if n.Style&yaml.TaggedStyle != 0 {
			tags = append(tags, n.Tag)
		}

		for _, c := range n.Content {
			walk(c)
		}
	}

	dec := yaml.NewDecoder(bytes.NewReader([]byte(in)))

	for {
		var n yaml.Node

		err := dec.Decode(&n)
		if errors.Is(err, io.EOF) {
			return tags
		}

		if err != nil {
			t.Fatalf("decode %q: %v", in, err)
		}

		walk(&n)
	}
}

// TestContractATagHoldsANumberSign: "#" is a URI character (YAML 1.2.2,
// 5.6, production 39), so a tag holds it, in a verbatim tag, in a
// shorthand's suffix and in a directive's prefix. It starts a comment only
// after white space, which ends the tag before it. The tag is written with
// the character escaped, which a parser that takes no "#" in a tag reads
// as well; it reads back as the same tag, and is written the same again.
func TestContractATagHoldsANumberSign(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in   string
		tags []string
		out  string
	}{
		{"!<tag:x#y> a\n", []string{"tag:x#y"}, "!<tag:x%23y> a\n"},
		{"!x#y a\n", []string{"!x#y"}, "!x%23y a\n"},
		{"!x# a\n", []string{"!x#"}, "!x%23 a\n"},
		{"!#x a\n", []string{"!#x"}, "!%23x a\n"},
		{"!# a\n", []string{"!#"}, "!%23 a\n"},
		{"!!x#y a\n", []string{"!!x#y"}, "!!x%23y a\n"},
		{"!x%23y a\n", []string{"!x#y"}, "!x%23y a\n"},
		{"- !x#y\n  - a\n", []string{"!x#y"}, "- !x%23y\n  - a\n"},
		{"[!x#y a, !z# b]\n", []string{"!x#y", "!z#"}, "[!x%23y a, !z%23 b]\n"},
		{"{!x#y a: !z# b}\n", []string{"!x#y", "!z#"}, "{!x%23y a: !z%23 b}\n"},
		{
			"%TAG !e! tag:e#1:\n---\n!e!z#w a\n",
			[]string{"tag:e#1:z#w"},
			"%TAG !e! tag:e%231:\n---\n!e!z%23w a\n",
		},
		{"!x #c\n", []string{"!x"}, "!x #c\n"},
		{"!x#y #c\n", []string{"!x#y"}, "!x%23y #c\n"},
	} {
		if got := writtenTags(t, tc.in); !slices.Equal(got, tc.tags) {
			t.Errorf("%q reads with the tags %q, want %q", tc.in, got, tc.tags)
		}

		out := rewritten(t, tc.in)
		if out != tc.out {
			t.Errorf("%q is written %q, want %q", tc.in, out, tc.out)
		}

		if got := writtenTags(t, out); !slices.Equal(got, tc.tags) {
			t.Errorf("%q, written %q, reads back with the tags %q, want %q", tc.in, out, got, tc.tags)
		}

		if again := rewritten(t, out); again != out {
			t.Errorf("%q is written %q, then %q", tc.in, out, again)
		}
	}
}
