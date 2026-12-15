// What the kyaml formatter does with what its encoder writes as something
// else: keys that are not scalars, merges, empty sequence items, and files
// with no document.

package kyaml_test

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	yaml "go.yaml.in/yaml/v3"

	"github.com/forkcloser/yamlfmt/formatters/kyaml"
)

// TestContractKYAMLRefusesAKeyItWouldRewrite: the encoder writes a key that
// is a sequence or a mapping as the empty string, an alias used as a key as
// its anchor's name, and a merge as a key named <<, each a document that
// reads as another. Such a document is refused with an error that names the
// key's line, and comes back as it went in.
func TestContractKYAMLRefusesAKeyItWouldRewrite(t *testing.T) {
	t.Parallel()

	cases := map[string][]string{
		// A collection as a key.
		"? [a, b]\n: 1\n":                      {"line 1", "as a key"},
		"? {a: 1}\n: 1\n":                      {"line 1", "as a key"},
		"a: {? [1] : 2}\n":                     {"line 1", "as a key"},
		"- ? [a]\n  : 1\n":                     {"line 1", "as a key"},
		"x: 1\n---\ny:\n  ? - a\n  : 1\n":      {"line 4", "as a key"},
		"\"a b\": 1\n? [c, d]\n: 2\n\"\": 3\n": {"line 2", "as a key"},
		// An alias as a key.
		"x: &k s\n*k : 1\n":      {"line 2", "*k", "as a key"},
		"x: &k [a]\n? *k\n: 1\n": {"line 2", "*k", "as a key"},
		"- &k s\n- {*k : 1}\n":   {"line 2", "*k", "as a key"},
		// A merge.
		"base: &b {a: 1}\nd:\n  <<: *b\n  c: 2\n":                  {"line 3", "merge"},
		"d:\n  <<: {a: 1}\n  c: 2\n":                               {"line 2", "merge"},
		"b: &b {a: 1}\nc: &c {z: 1}\nd:\n  c: 2\n  <<: [*b, *c]\n": {"line 5", "merge"},
		"- - {<<: {a: 1}}\n":                                       {"line 1", "merge"},
	}

	for input, named := range cases {
		out, err := (&kyaml.KYAMLFormatter{}).Format([]byte(input))
		if err == nil {
			t.Errorf("%q was written as %q", input, out)

			continue
		}

		for _, name := range named {
			if !strings.Contains(err.Error(), name) {
				t.Errorf("%q: the error does not say %q: %v", input, name, err)
			}
		}

		if string(out) != input {
			t.Errorf("%q: refused, and yet returned as %q", input, out)
		}
	}
}

// TestContractKYAMLRefusesAnEmptyItem: the encoder writes a null that has no
// text as nothing, which as a sequence's item leaves a comma alone: a file
// that no longer parses. A document with such an item, the item's own or
// one an alias names, is refused with an error that names the item's line,
// and comes back as it went in.
func TestContractKYAMLRefusesAnEmptyItem(t *testing.T) {
	t.Parallel()

	for input, line := range map[string]string{
		"- \n":                        "line 1",
		"- a\n-\n- b\n":               "line 2",
		"- -\n":                       "line 1",
		"- - a\n  -\n":                "line 2",
		"a:\n  - b\n  -\n":            "line 3",
		"x: 1\n---\n- a\n-\n":         "line 4",
		"- !!null\n":                  "line 1",
		"- !!null ''\n":               "line 1",
		"[a, !!null , b]\n":           "line 1",
		"- # only a comment\n- b\n":   "line 1",
		"a: &x\nb: [*x]\n":            "line 2",
		"- a\n- &x\n":                 "line 2",
		"a: &x\nb:\n  - c\n  - *x\n":  "line 4",
		"- {a: [b, !!null ]}\n":       "line 1",
		"- a\n- # a comment\n\n- b\n": "line 2",
	} {
		out, err := (&kyaml.KYAMLFormatter{}).Format([]byte(input))
		if err == nil {
			t.Errorf("%q was written as %q", input, out)

			continue
		}

		if !strings.Contains(err.Error(), line) || !strings.Contains(err.Error(), "empty sequence item") {
			t.Errorf("%q: the error does not say %q and what is refused: %v", input, line, err)
		}

		if string(out) != input {
			t.Errorf("%q: refused, and yet returned as %q", input, out)
		}
	}
}

// TestContractKYAMLWritesAnItemOrAValueThatIsNull: an item that is a null
// with its text, a string with none or an empty collection is written, and
// so is a value with no text, a null still after its key: each output
// parses, and holds as many nulls as the input.
func TestContractKYAMLWritesAnItemOrAValueThatIsNull(t *testing.T) {
	t.Parallel()

	for input, want := range map[string]string{
		"- ~\n":              "---\n[\n  ~,\n]\n",
		"- null\n":           "---\n[\n  null,\n]\n",
		"- ''\n":             "---\n[\n  \"\",\n]\n",
		"- !!str\n":          "---\n[\n  \"\",\n]\n",
		"- a\n- ~\n- b\n":    "---\n[\n  \"a\",\n  ~,\n  \"b\",\n]\n",
		"a:\n":               "---\n{\n  a: ,\n}\n",
		"a:\nb: 1\n":         "---\n{\n  a: ,\n  b: 1,\n}\n",
		"- a:\n":             "---\n[{\n  a: ,\n}]\n",
		"a: &x\nb: *x\n":     "---\n{\n  a: ,\n  b: ,\n}\n",
		"a: &x ~\nb: [*x]\n": "---\n{\n  a: ~,\n  b: [\n    ~,\n  ],\n}\n",
		"- []\n- {}\n":       "---\n[[], {}]\n",
		// A collection is no null, whatever its tag says.
		"- !!null []\n": "---\n[[]]\n",
	} {
		out, err := (&kyaml.KYAMLFormatter{}).Format([]byte(input))
		if err != nil {
			t.Errorf("%q: %v", input, err)

			continue
		}

		if string(out) != want {
			t.Errorf("%q was written as %q, not %q", input, out, want)
		}

		before, after := nulls(t, []byte(input)), nulls(t, out)
		if before != after {
			t.Errorf("%q holds %d nulls, and %q %d", input, before, out, after)
		}
	}
}

// nulls counts the nulls a stream holds, an alias of one for one; a stream
// that does not parse fails the test.
func nulls(t *testing.T, stream []byte) int {
	t.Helper()

	var count func(node *yaml.Node) int

	count = func(node *yaml.Node) int {
		if node.Kind == yaml.AliasNode {
			return count(node.Alias)
		}

		total := 0
		if node.Kind == yaml.ScalarNode && node.ShortTag() == "!!null" {
			total = 1
		}

		for _, child := range node.Content {
			total += count(child)
		}

		return total
	}

	decoder := yaml.NewDecoder(bytes.NewReader(stream))
	total := 0

	for {
		var document yaml.Node

		err := decoder.Decode(&document)
		if errors.Is(err, io.EOF) {
			return total
		}

		if err != nil {
			t.Fatalf("%q does not parse: %v", stream, err)
		}

		total += count(&document)
	}
}

// TestContractKYAMLWritesAStringKeyNamedLikeAMerge: a key that is the string
// << and no merge, quoted or tagged as a string, is a key like any other.
func TestContractKYAMLWritesAStringKeyNamedLikeAMerge(t *testing.T) {
	t.Parallel()

	const want = "---\n{\n  d: {\n    \"<<\": {\n      a: 1,\n    },\n  },\n}\n"

	for _, input := range []string{
		"d:\n  \"<<\": {a: 1}\n",
		"d:\n  '<<': {a: 1}\n",
		"d:\n  !!str <<: {a: 1}\n",
	} {
		out, err := (&kyaml.KYAMLFormatter{}).Format([]byte(input))
		if err != nil {
			t.Errorf("%q: %v", input, err)

			continue
		}

		if string(out) != want {
			t.Errorf("%q was written as %q, not %q", input, out, want)
		}
	}
}

// TestContractKYAMLLeavesAFileWithNoDocument: the encoder writes nothing for
// a file that holds no document, and so drops the comments that are all
// such a file holds. It comes back as it went in. A file with a document
// keeps its comments in the encoder's own way.
func TestContractKYAMLLeavesAFileWithNoDocument(t *testing.T) {
	t.Parallel()

	for _, input := range []string{
		"# only a comment\n",
		"# one\n\n# two\n",
		"\n# after an empty line",
		"",
	} {
		out, err := (&kyaml.KYAMLFormatter{}).Format([]byte(input))
		if err != nil {
			t.Errorf("%q: %v", input, err)

			continue
		}

		if string(out) != input {
			t.Errorf("%q was written as %q", input, out)
		}
	}

	const (
		commented = "# head\na: 1 # line\n# foot\n"
		want      = "---\n{\n  # head\n  a: 1, # line\n  # foot\n}\n"
	)

	out, err := (&kyaml.KYAMLFormatter{}).Format([]byte(commented))
	if err != nil {
		t.Fatalf("%q: %v", commented, err)
	}

	if string(out) != want {
		t.Errorf("%q was written as %q, not %q", commented, out, want)
	}
}

// TestContractKYAMLReportsWhatDoesNotParse: a file that does not parse is no
// file with no document: it is an error, and comes back as it went in.
func TestContractKYAMLReportsWhatDoesNotParse(t *testing.T) {
	t.Parallel()

	for _, input := range []string{
		"a: [\n",
		"a: b: c\n",
		"# a comment\n\ta: 1\n",
		"a: 1\n---\nb: [\n",
	} {
		out, err := (&kyaml.KYAMLFormatter{}).Format([]byte(input))
		if err == nil {
			t.Errorf("%q was written as %q", input, out)

			continue
		}

		if string(out) != input {
			t.Errorf("%q: refused, and yet returned as %q", input, out)
		}
	}
}
