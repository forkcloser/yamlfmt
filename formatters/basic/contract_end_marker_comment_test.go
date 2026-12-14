// What the formatter does with the comments around a document end marker,
// which it does not write back.

package basic_test

import (
	"bytes"
	"reflect"
	"regexp"
	"testing"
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

// TestContractCommentsAroundAnEndMarkerAreKept: the comment on the line of
// a document end marker, the comments before and after it, after an empty
// line too, and those around each marker more, are the foot of the document
// the marker ends, in the order they were written; before another document
// the comment over its start marker is still its head. None is lost, the
// documents read back as they read, and a second pass changes nothing.
func TestContractCommentsAroundAnEndMarkerAreKept(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"a: 1\n... # end\n":                          "a: 1\n\n# end\n",
		"a\n... # end\n":                             "a\n# end\n",
		"[a]\n... # end\n":                           "[a]\n# end\n",
		"a: 1 # x\n... # end\n":                      "a: 1 # x\n\n# end\n",
		"a: 1\r\n... # end\r\n":                      "a: 1\n\n# end\n",
		"a: 1\n...     # end\n":                      "a: 1\n\n# end\n",
		"a: 1\n# foot\n... # end\n# after\n":         "a: 1\n\n# foot\n# end\n# after\n",
		"a: 1\n# foot\n...\n# after\n":               "a: 1\n\n# foot\n# after\n",
		"a: 1\n\n# far foot\n... # end\n":            "a: 1\n\n# far foot\n# end\n",
		"a: 1\n... # end\n\n# far\n":                 "a: 1\n\n# end\n\n# far\n",
		"a: 1\n...\n\n# far\n":                       "a: 1\n\n# far\n",
		"a: 1\n...\n# after\n\n# far\n\n# farther\n": "a: 1\n\n# after\n\n# far\n\n# farther\n",
		"a\n...\n... # second\n":                     "a\n# second\n",
		"a\n... # first\n... # second\n":             "a\n# first\n# second\n",
		"a\n...\n# between\n...\n# after\n":          "a\n# between\n# after\n",
		"a\n...\n\n# x\n\n... # y\n\n# z\n\n":        "a\n# x\n\n# y\n\n# z\n",
		"a\n\n# x\n\n...\n# y\n...\n":                "a\n# x\n\n# y\n",
		"a: 1\n\n# x\n\n...\n\n# y\n...\n# z\n":      "a: 1\n\n# x\n\n# y\n# z\n",
		"a\n\n# x\n\n...\n# y\n":                     "a\n# x\n\n# y\n",
		"a: |\n  x\n... # end\n":                     "a: |\n  x\n\n# end\n",
		"a: |+\n  x\n\n... # end\n":                  "a: |+\n  x\n\n# end\n",
		"--- # start\n... # end\n":                   "---\n# start\n# end\n",
		"--- # start\n...\n# after\n":                "---\n# start\n# after\n",
		"- a\n... # end\n---\n- b\n... # last\n":     "- a\n# end\n---\n- b\n# last\n",
		"a: 1\n... # end\n# after\n---\nb: 2\n":      "a: 1\n\n# end\n...\n# after\n---\nb: 2\n",
		"a: 1\n... # end\n\n# head\n---\nb: 2\n":     "a: 1\n\n# end\n...\n# head\n---\nb: 2\n",
		"a: 1\n... # end\n---\n... # empty\n":        "a: 1\n\n# end\n--- # empty\n",
		"a\n... # end\n---\n!t # on the tag\nb: 1\n": "a\n# end\n---\n!t # on the tag\nb: 1\n",
		"a: 1\n...\n":                                "a: 1\n",
		"a: 1\n...\n...\n---\nb\n":                   "a: 1\n---\nb\n",
	}

	f := formatter(t, nil)

	for input, want := range cases {
		out, err := f.Format([]byte(input))
		if err != nil {
			t.Errorf("%q: %v", input, err)

			continue
		}

		if string(out) != want {
			t.Errorf("%q was written as %q, want %q", input, out, want)
		}

		if got, had := comments(out), comments([]byte(input)); !reflect.DeepEqual(got, had) {
			t.Errorf("%q was written as %q: comments %q, want %q", input, out, got, had)
		}

		meant, err := decode([]byte(input))
		if err != nil {
			t.Fatalf("%q: the oracle: %v", input, err)
		}

		if read, err := decode(out); err != nil || !reflect.DeepEqual(read, meant) {
			t.Errorf("%q was written as %q, which reads back as %#v (%v), want %#v", input, out, read, err, meant)
		}

		if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
			t.Errorf("%q was written as %q, then as %q (%v)", input, out, again, err)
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
	}

	for name, config := range configurations() {
		f := formatter(t, config)

		for _, input := range inputs {
			out, err := f.Format([]byte(input))
			if err != nil {
				t.Errorf("%s: %q: %v", name, input, err)

				continue
			}

			if got, had := comments(out), comments([]byte(input)); !reflect.DeepEqual(got, had) {
				t.Errorf("%s: %q was written as %q: comments %q, want %q", name, input, out, got, had)
			}

			meant, err := decode([]byte(input))
			if err != nil {
				t.Fatalf("%q: the oracle: %v", input, err)
			}

			if read, err := decode(out); err != nil || !reflect.DeepEqual(read, meant) {
				t.Errorf(
					"%s: %q was written as %q, which reads back as %#v (%v), want %#v",
					name,
					input,
					out,
					read,
					err,
					meant,
				)
			}

			if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, then as %q (%v)", name, input, out, again, err)
			}
		}
	}
}
