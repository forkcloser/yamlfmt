// What the kyaml formatter does with what its encoder writes as something
// else: keys that are not scalars, merges, and files with no document.

package kyaml_test

import (
	"strings"
	"testing"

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
