// What the formatter does with the comments around a document end marker,
// which it writes back when the marker has comments.

package basic_test

import (
	"bytes"
	"reflect"
	"regexp"
	"testing"

	"github.com/forkcloser/yamlfmt/internal/judge"
)

var commentText = regexp.MustCompile(`#[^\r\n]*`)

// comments is the comments of a text, in their order.
func comments(text []byte) []string {
	var found []string

	for _, comment := range commentText.FindAll(text, -1) {
		found = append(found, string(bytes.TrimRight(comment, " ")))
	}

	return found
}

// kept formats an input under a configuration and holds the output to what
// every input here is owed: its comments are all there, in their order, its
// documents read back as they read, and a second pass changes nothing. It
// returns the output, nil when there is none.
func kept(t *testing.T, name string, config map[string]any, input string) []byte {
	t.Helper()

	f := formatter(t, config)

	out, err := f.Format([]byte(input))
	if err != nil {
		t.Errorf("%s: %q: %v", name, input, err)

		return nil
	}

	if got, had := comments(out), comments([]byte(input)); !reflect.DeepEqual(got, had) {
		t.Errorf("%s: %q was written as %q: comments %q, want %q", name, input, out, got, had)
	}

	meant, err := judge.Decode([]byte(input))
	if err != nil {
		t.Fatalf("%q: the oracle: %v", input, err)
	}

	if read, err := judge.Decode(out); err != nil || !reflect.DeepEqual(read, meant) {
		t.Errorf("%s: %q was written as %q, which reads back as %#v (%v), want %#v", name, input, out, read, err, meant)
	}

	if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
		t.Errorf("%s: %q was written as %q, then as %q (%v)", name, input, out, again, err)
	}

	return out
}

// TestContractCommentsAroundAnEndMarkerAreKept: the comments before a
// document end marker are the foot of the document it ends; the one on its
// line stays there, and at the end of the stream those after it stay after
// it, the marker written for them; the comments of a marker more follow on
// lines of their own. Before another document the comment over its start
// marker is still its head. None is lost, the documents read back as they
// read, and a second pass changes nothing.
func TestContractCommentsAroundAnEndMarkerAreKept(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"a: 1\n... # end\n":                             "a: 1\n... # end\n",
		"a\n... # end\n":                                "a\n... # end\n",
		"[a]\n... # end\n":                              "[a]\n... # end\n",
		"a: 1 # x\n... # end\n":                         "a: 1 # x\n... # end\n",
		"a: 1\r\n... # end\r\n":                         "a: 1\n... # end\n",
		"a: 1\n...     # end\n":                         "a: 1\n... # end\n",
		"a: 1\n# foot\n... # end\n# after\n":            "a: 1\n# foot\n... # end\n# after\n",
		"a: 1\n# foot\n...\n# after\n":                  "a: 1\n# foot\n...\n# after\n",
		"a: 1\n\n# far foot\n... # end\n":               "a: 1\n\n# far foot\n... # end\n",
		"a: 1\n... # end\n\n# far\n":                    "a: 1\n... # end\n\n# far\n",
		"a: 1\n...\n\n# far\n":                          "a: 1\n...\n# far\n",
		"a: 1\n...\n# after\n\n# far\n\n# farther\n":    "a: 1\n...\n# after\n\n# far\n\n# farther\n",
		"a\n...\n... # second\n":                        "a\n...\n... # second\n",
		"a\n... # first\n... # second\n":                "a\n... # first\n... # second\n",
		"a\n...\n# between\n...\n# after\n":             "a\n...\n# between\n...\n# after\n",
		"a\n...\n\n# x\n\n... # y\n\n# z\n\n":           "a\n...\n# x\n\n... # y\n\n# z\n",
		"a\n\n# x\n\n...\n# y\n...\n":                   "a\n# x\n...\n# y\n...\n",
		"a: 1\n\n# x\n\n...\n\n# y\n...\n# z\n":         "a: 1\n\n# x\n...\n# y\n...\n# z\n",
		"a\n\n# x\n\n...\n# y\n":                        "a\n# x\n...\n# y\n",
		"a: |\n  x\n... # end\n":                        "a: |\n  x\n... # end\n",
		"a: |+\n  x\n\n... # end\n":                     "a: |+\n  x\n\n... # end\n",
		"--- # start\n... # end\n":                      "--- # start\n... # end\n",
		"--- # start\n...\n# after\n":                   "--- # start\n...\n# after\n",
		"- a\n... # end\n---\n- b\n... # last\n":        "- a\n... # end\n---\n- b\n... # last\n",
		"a: 1\n... # end\n# after\n---\nb: 2\n":         "a: 1\n... # end\n# after\n---\nb: 2\n",
		"a: 1\n... # end\n\n# head\n---\nb: 2\n":        "a: 1\n... # end\n\n# head\n---\nb: 2\n",
		"a: 1\n... # end\n---\n... # empty\n":           "a: 1\n... # end\n---\n... # empty\n",
		"a\n... # end\n---\n!t # on the tag\nb: 1\n":    "a\n... # end\n---\n!t # on the tag\nb: 1\n",
		"a: 1\n...\n":                                   "a: 1\n",
		"a: 1\n...\n...\n---\nb\n":                      "a: 1\n---\nb\n",
		"a\n... # z1\n\n# z2\n---\n...\n# z3\n---\nb\n": "a\n... # z1\n\n# z2\n---\n...\n# z3\n---\nb\n",
		"a\n...\n... # z2\n# z3\n\n--- # z5\n":          "a\n...\n... # z2\n# z3\n--- # z5\n",
		"t\n...\n# z2\n\n... # z3\n- a\n":               "t\n...\n# z2\n\n... # z3\n---\n- a\n",
		"a\n... # z2\n\n# z3\n... # z4\n---\n":          "a\n... # z2\n\n# z3\n... # z4\n---\n",
		"a\n... # z0\n\n# z1\nb\n":                      "a\n... # z0\n---\n# z1\nb\n",
		// The empty line under a marker more with no comment on its line.
		"0\n... #\n...\n\n#\n\n---\n":      "0\n... #\n...\n\n#\n\n---\n",
		"0\n... #\n...\n\n#\n\n---":        "0\n... #\n...\n\n#\n\n---\n",
		"0\n... #\n...\n\n#\n---\n":        "0\n... #\n...\n\n#\n---\n",
		"0\n... #\n...\n...\n\n#\n\n---\n": "0\n... #\n...\n...\n\n#\n\n---\n",
		"0\n... #\n...\n\n#\n\n---\n---\n": "0\n... #\n...\n\n#\n\n---\n---\n",
		"0\n... #\n...\n\n#\n\n--- a\n":    "0\n... #\n...\n\n#\n---\na\n",
		"0\n... #\n...\n#\n\n---\n":        "0\n... #\n...\n#\n---\n",
		"0\n... #\n...\n\n---\n":           "0\n... #\n...\n---\n",
	}

	for input, want := range cases {
		if out := kept(t, "default", nil, input); out != nil && string(out) != want {
			t.Errorf("%q was written as %q, want %q", input, out, want)
		}
	}
}

// TestContractCommentsAroundAnEndMarkerUnderEveryConfiguration: under each
// knob the comments are all there, in their order, the documents read back
// as they read, and a second pass changes nothing.
func TestContractCommentsAroundAnEndMarkerUnderEveryConfiguration(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"a: 1\n# foot\n... # end\n# after\n\n# far\n",
		"- a\n... # end\n... # more\n---\nb: [1, 2]\n... # last\n",
		"--- # start\n... # end\n",
		"0\n... #\n...\n\n#\n\n---\n",
		"0\n... # a\n...\n...\n\n# b\n\n---\n- c\n",
	}

	for name, config := range configurations() {
		for _, input := range inputs {
			kept(t, name, config, input)
		}
	}
}

// TestContractEmptyLinesAfterAnEndMarkerAreNoComment: where empty lines are
// retained, those after an end marker that has no comment, at the end of
// the stream, are written with no marker, as the empty lines they are.
func TestContractEmptyLinesAfterAnEndMarkerAreNoComment(t *testing.T) {
	t.Parallel()

	for _, retain := range []string{"retain_line_breaks", "retain_line_breaks_single"} {
		f := formatter(t, map[string]any{retain: true})

		for input, want := range map[string]string{
			"a\n...\n\n...\n": "a\n\n",
			"a\n...\n...\n\n": "a\n\n",
			"a\n...\n\n":      "a\n\n",
			"a\n...\n":        "a\n",
			"a\n...\n\n# c\n": "a\n...\n\n# c\n",
			"a\n... # e\n\n":  "a\n... # e\n\n",
		} {
			out, err := f.Format([]byte(input))
			if err != nil || string(out) != want {
				t.Errorf("%s: %q was written as %q (%v), want %q", retain, input, out, err, want)
			}
		}
	}
}

// TestContractAMarkersCommentIsALineComment: the comment at the end of a
// marker's line is a line comment, padded under pad_line_comments and kept
// at its column under preserve_comment_indents, on every marker: a
// document's start and end marker, a marker that ends nothing, and the
// markers of an empty document.
func TestContractAMarkersCommentIsALineComment(t *testing.T) {
	t.Parallel()

	for config, cases := range map[string]map[string]string{
		"pad_line_comments": {
			"a\n... #e\n... #f\n":  "a\n...  #e\n...  #f\n",
			"--- #c\n... #e\n":     "---  #c\n...  #e\n",
			"...   #x\na\n":        "...  #x\na\n",
			"--- #c\na\n... #e\n":  "---  #c\na\n...  #e\n",
			"a\n...\n#d\n... #f\n": "a\n...\n#d\n...  #f\n",
		},
		"preserve_comment_indents": {
			"a\n... #e\n...      #f\n": "a\n... #e\n...      #f\n",
			"--- #c\n...     #e\n":     "--- #c\n...     #e\n",
			"...   #x\na\n":            "...   #x\na\n",
			"---    #c\na\n...   #e\n": "---    #c\na\n...   #e\n",
		},
	} {
		value := any(true)
		if config == "pad_line_comments" {
			value = 2
		}

		f := formatter(t, map[string]any{config: value})

		for input, want := range cases {
			out, err := f.Format([]byte(input))
			if err != nil || string(out) != want {
				t.Errorf("%s: %q was written as %q (%v), want %q", config, input, out, err, want)

				continue
			}

			if again, err := f.Format(out); err != nil || string(again) != want {
				t.Errorf("%s: %q was written again as %q (%v)", config, want, again, err)
			}
		}
	}
}
