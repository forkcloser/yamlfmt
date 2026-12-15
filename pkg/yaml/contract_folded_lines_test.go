// A folded scalar read as its lines is written with the value it had.

package yaml_test

import (
	"bytes"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// foldedBodies is every body of one to four of the lines given, at the
// indentation of the item of a sequence.
func foldedBodies(lines []string) []string {
	bodies := []string{""}

	var all []string

	for range 4 {
		var longer []string

		for _, body := range bodies {
			for _, line := range lines {
				if line != "" {
					line = "  " + line
				}

				longer = append(longer, body+line+"\n")
			}
		}

		all = append(all, longer...)
		bodies = longer
	}

	return all
}

// TestContractAFoldedScalarReadAsItsLinesKeepsItsValue: a folded scalar that
// the decoder reads line by line (SetScanBlockScalarAsLiteral) and the
// encoder writes as those lines (SetAssumeBlockAsLiteral) reads back with
// the value the scalar has, written as a block or, in a flow sequence, in
// quotes: for every body of one to four lines that are a word, a word after
// a space or a tab, a word before a space, spaces, or nothing, under each
// chomping.
func TestContractAFoldedScalarReadAsItsLinesKeepsItsValue(t *testing.T) {
	t.Parallel()

	for _, body := range foldedBodies([]string{"x", " x", "\tx", "x ", "  ", ""}) {
		for _, chomping := range []string{"", "-", "+"} {
			in := "- >2" + chomping + "\n" + body

			var want []string

			if err := yaml.Unmarshal([]byte(in), &want); err != nil {
				t.Fatalf("%q: %v", in, err)
			}

			for _, flow := range []bool{false, true} {
				var document yaml.Node

				decoder := yaml.NewDecoder(strings.NewReader(in))
				decoder.SetScanBlockScalarAsLiteral(true)

				if err := decoder.Decode(&document); err != nil {
					t.Fatalf("%q: %v", in, err)
				}

				if flow {
					document.Content[0].Style = yaml.FlowStyle
				}

				var out bytes.Buffer

				encoder := yaml.NewEncoder(&out)
				encoder.SetIndent(2)
				encoder.SetAssumeBlockAsLiteral(true)

				if err := encoder.Encode(&document); err != nil {
					t.Fatalf("%q: %v", in, err)
				}

				if err := encoder.Close(); err != nil {
					t.Fatalf("%q: %v", in, err)
				}

				if flow && !strings.HasPrefix(out.String(), "[\"") {
					t.Errorf("%q in a flow sequence was written as %q, not in quotes", in, out.String())
				}

				var got []string

				if err := yaml.Unmarshal(out.Bytes(), &got); err != nil || !slices.Equal(got, want) {
					t.Errorf(
						"%q, which holds %q, was written as %q, which holds %q (%v)",
						in,
						want,
						out.String(),
						got,
						err,
					)
				}
			}
		}
	}
}

// asLines is text read with its folded scalars line by line and written
// as those lines.
func asLines(t *testing.T, text string) string {
	t.Helper()

	var document yaml.Node

	decoder := yaml.NewDecoder(strings.NewReader(text))
	decoder.SetScanBlockScalarAsLiteral(true)

	if err := decoder.Decode(&document); err != nil {
		t.Fatalf("%q: %v", text, err)
	}

	var out bytes.Buffer

	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	encoder.SetAssumeBlockAsLiteral(true)

	if err := encoder.Encode(&document); err != nil {
		t.Fatalf("%q: %v", text, err)
	}

	if err := encoder.Close(); err != nil {
		t.Fatalf("%q: %v", text, err)
	}

	return out.String()
}

// TestContractAFoldedKeyReadAsItsLinesIsWrittenOnce: a key that is a folded
// scalar, read and written as its lines, keeps its value and is written the
// same again, for the bodies and the chompings of the test above. A key
// that goes into quotes is judged by its text: one line of it is a key on
// the line of its value, which is how it is read back.
func TestContractAFoldedKeyReadAsItsLinesIsWrittenOnce(t *testing.T) {
	t.Parallel()

	for _, body := range foldedBodies([]string{"x", " x", "\tx", "x ", "  ", ""}) {
		for _, chomping := range []string{"", "-", "+"} {
			in := "? >2" + chomping + "\n" + body + ": v\n"

			var want map[string]string

			if err := yaml.Unmarshal([]byte(in), &want); err != nil {
				t.Fatalf("%q: %v", in, err)
			}

			out := asLines(t, in)

			var got map[string]string

			if err := yaml.Unmarshal([]byte(out), &got); err != nil || !maps.Equal(got, want) {
				t.Errorf("%q, which holds %q, was written as %q, which holds %q (%v)", in, want, out, got, err)
			}

			if again := asLines(t, out); again != out {
				t.Errorf("%q was written as %q, and that as %q", in, out, again)
			}
		}
	}
}
