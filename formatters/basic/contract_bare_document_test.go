// What the formatter does with a document that has no start marker and
// follows a document end marker, and with an end marker that ends nothing.

package basic_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/internal/judge"
)

// TestContractABareDocumentFollowsAnEndMarker: after a document end marker
// the next document needs no start marker (YAML 1.2.2, 9.2), and a marker
// may stand where no document is, at the start of the stream too. Each
// document is written, a start marker between two; the comments are all
// there, in their order; the documents read back as they read, and a
// second pass changes nothing.
func TestContractABareDocumentFollowsAnEndMarker(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"a: 1\n...\nb: 2\n":                        "a: 1\n---\nb: 2\n",
		"a: 1\n...\n...\nb\n":                      "a: 1\n---\nb\n",
		"a\n...\nb\n...\nc\n":                      "a\n---\nb\n---\nc\n",
		"a\n...\n- b\n...\n{c: d}\n":               "a\n---\n- b\n---\n{c: d}\n",
		"a\n...\n- b\n- c\n...\n- d\n":             "a\n---\n- b\n- c\n---\n- d\n",
		"a\n...\n? b\n: c\n":                       "a\n---\nb: c\n",
		"a\n...\n\"b\"\n...\n'c'\n...\n|\n d\n":    "a\n---\n\"b\"\n---\n'c'\n---\n|\n  d\n",
		"a\n...\n>\n e\n...\n!!str f\n":            "a\n---\n>\n  e\n---\n!!str f\n",
		"a: 1\n...\n&x b: *x\n":                    "a: 1\n---\n&x b: *x\n",
		"a\r\n...\r\nb\r\n":                        "a\n---\nb\n",
		"a\n...\n\n\nb\n":                          "a\n---\nb\n",
		"---\n...\nb\n":                            "---\n---\nb\n",
		"--- a\n...\nb\n":                          "a\n---\nb\n",
		"a: 1\n...\nb: 2\n---\nc: 3\n...\nd: 4\n":  "a: 1\n---\nb: 2\n---\nc: 3\n---\nd: 4\n",
		"a: 1\n...\n# c\nb: 2\n":                   "a: 1\n---\n# c\nb: 2\n",
		"a: 1\n... # e\n\n# h\nb: 2\n":             "a: 1\n... # e\n---\n# h\nb: 2\n",
		"a: 1\n...\n# d\n\n# k\nb: 2\n":            "a: 1\n...\n# d\n---\n# k\nb: 2\n",
		"a\n... # e\n... # f\nb # g\n... # h\nc\n": "a\n... # e\n... # f\n---\nb # g\n... # h\n---\nc\n",
		"...\na: 1\n":                              "a: 1\n",
		"...\n...\na: 1\n...\nb\n":                 "a: 1\n---\nb\n",
		"...\n---\na\n":                            "a\n",
		"# c\n...\na: 1\n":                         "# c\na: 1\n",
		"... # x\na: 1\n":                          "... # x\na: 1\n",
		"# c\n... # x\n# d\na\n":                   "# c\n... # x\n# d\na\n",
		"# c\n\n...\na: 1\n":                       "# c\n\na: 1\n",
		"...\n# d\n\n# e\na\n":                     "# d\n\n# e\na\n",
		"...\n# d\n\na\n# f\n\n":                   "# d\n\na\n# f\n",
		"...\n# d\n\n...\n# e\na\n":                "# d\n\n# e\na\n",
		"# c\n...\n# d\n\n# e\nk: v # l\n# f\n":    "# c\n# d\n\n# e\nk: v # l\n# f\n",
		"Bare\ndocument\n...\n# No document\n...\n|\n%!PS-Adobe-2.0 # Not the first line\n": "Bare document\n...\n# No document\n...\n---\n|\n  %!PS-Adobe-2.0 # Not the first line\n",
	}

	for input, want := range cases {
		if out := kept(t, "default", nil, input); out != nil && string(out) != want {
			t.Errorf("%q was written as %q, want %q", input, out, want)
		}
	}
}

// TestContractABareDocumentUnderEveryConfiguration: under each knob the
// comments are all there, in their order, the documents read back as they
// read, and a second pass changes nothing.
func TestContractABareDocumentUnderEveryConfiguration(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"a: 1\n...\nb: [1, 2]\n... # end\n- c\n",
		"# c\n... # x\na: 1\n...\n# h\nb\n",
		"a\n...\n- b\n...\n{c: d} # e\n...\n# f\n",
	}

	for name, config := range configurations() {
		for _, input := range inputs {
			kept(t, name, config, input)
		}
	}
}

// TestContractAMarkerBeforeTheFirstDocumentKeepsItsComment: an end marker
// before the first document ends nothing, and with a comment on its line it
// is written as read, the comment on its line, before the first document
// whatever its root, under every configuration.
func TestContractAMarkerBeforeTheFirstDocumentKeepsItsComment(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"... # x\n---\na\n":                                "... # x\na\n",
		"# c\n... # x\n# d\na\n":                           "# c\n... # x\n# d\na\n",
		"# c\n\n... # x\n\n# d\na\n":                       "# c\n\n... # x\n# d\na\n",
		"... # x\n- !t # y\n  b\n":                         "... # x\n- !t # y\n  b\n",
		"... # x\n!t # y\n- b\n":                           "... # x\n!t # y\n- b\n",
		"... # x\n&a # y\nb: 1\n":                          "... # x\n&a # y\nb: 1\n",
		"... # x\n... # y\n- a\n":                          "... # x\n... # y\n- a\n",
		"... # x\n%TAG !e! tag:e.com,2000:\n---\n!e!a b\n": "... # x\n%TAG !e! tag:e.com,2000:\n---\n!e!a b\n",
		"... # x\n--- # s\n...\n":                          "... # x\n--- # s\n",
	}

	for input, want := range cases {
		if out := kept(t, "default", nil, input); out != nil && string(out) != want {
			t.Errorf("%q was written as %q, want %q", input, out, want)
		}

		for name, config := range configurations() {
			kept(t, name, config, input)
		}
	}
}

// TestContractAMarkerBeforeTheFirstDocumentIsAsIfNotThere: an end marker
// with no comment on its line before the first document ends nothing, and
// the stream is written as the same stream without it.
func TestContractAMarkerBeforeTheFirstDocumentIsAsIfNotThere(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"...\n...\na: 1\n":                             "a: 1\n",
		"...\n# d\n\n--- # s\na: 1\n":                  "# d\n\n--- # s\na: 1\n",
		"...\n# d\n\na\n# f\n\n":                       "# d\n\na\n# f\n\n",
		"...\n# d\n\n!t\n# f\n\na: 1\n":                "# d\n\n!t\n# f\n\na: 1\n",
		"...\n# d\n\n...\n# e\n\n...\na: # f\n\n  b\n": "# d\n\n# e\n\na: # f\n\n  b\n",
		"...\n# d\n\n[a,\n# f\n\nb]\n":                 "# d\n\n[a,\n# f\n\nb]\n",
	}

	f := formatter(t, nil)

	for input, same := range cases {
		out, err := f.Format([]byte(input))
		if err != nil {
			t.Errorf("%q: %v", input, err)

			continue
		}

		want, err := f.Format([]byte(same))
		if err != nil {
			t.Fatalf("%q: %v", same, err)
		}

		if !bytes.Equal(out, want) {
			t.Errorf("%q was written as %q, and %q as %q", input, out, same, want)
		}
	}
}

// TestContractAnEndMarkerWithNoDocumentIsText: a stream of end markers and
// comments holds no document, and is given back as it is.
func TestContractAnEndMarkerWithNoDocumentIsText(t *testing.T) {
	t.Parallel()

	f := formatter(t, nil)

	for _, input := range []string{"...\n", "...\n...\n", "# c\n... # x\n# d\n", "...\n# d\n\n", "\n...\n"} {
		out, err := f.Format([]byte(input))
		if err != nil || string(out) != input {
			t.Errorf("%q was written as %q (%v), want it as it is", input, out, err)
		}

		if docs, err := judge.Decode([]byte(input)); err != nil || len(docs) != 0 {
			t.Fatalf("%q: the oracle reads %#v (%v), want no document", input, docs, err)
		}
	}
}

// TestContractADocumentAfterNoMarkerIsRefused: a document that follows
// another with no marker between them is not a stream, and neither is a
// directive with no start marker under it.
func TestContractADocumentAfterNoMarkerIsRefused(t *testing.T) {
	t.Parallel()

	const want = "did not find expected <document start>"

	f := formatter(t, nil)

	for _, input := range []string{
		"[a]\n[b]\n",
		"\"a\"\n\"b\"\n",
		"a\n...\n[b]\n[c]\n",
		"a\n...\n%YAML 1.2\nb\n",
		"a\n...\n{b: c}\n...\n{d: e}\n}\n",
	} {
		out, err := f.Format([]byte(input))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q was written as %q (%v), want an error with %q", input, out, err, want)
		}

		if _, err := judge.Decode([]byte(input)); err == nil {
			t.Errorf("%q: the oracle reads it", input)
		}
	}
}
