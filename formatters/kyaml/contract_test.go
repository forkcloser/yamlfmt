// The kyaml formatter's contract from the outside, against an independent
// YAML parser as the oracle: what comes out parses, means what went in, and
// does not change when formatted again.

package kyaml_test

import (
	"testing"

	"github.com/forkcloser/yamlfmt/internal/judge"
)

// TestContractKYAMLPreservesTheDocument: for every shape a formatter meets,
// what the formatter writes parses, holds the documents and the values of
// the input, and is written again as it is.
func TestContractKYAMLPreservesTheDocument(t *testing.T) {
	t.Parallel()

	formatter := made(t, nil)

	for name, input := range judge.Shapes() {
		if _, err := formatter.Format([]byte(input)); err != nil {
			t.Errorf("%s: %v", name, err)

			continue
		}

		if problem := judge.Formatted(formatter.Format, []byte(input)); problem != "" {
			t.Errorf("%s: %s", name, problem)
		}
	}
}

// FuzzKYAML: whatever the bytes, Format returns or errs and never panics;
// when Format succeeds, the output parses and means the same, by the oracle
// where it parses the input and by the formatter's own decoder where it
// does not; Format is idempotent on its output.
func FuzzKYAML(f *testing.F) {
	for _, in := range judge.Shapes() {
		f.Add([]byte(in))
	}

	for _, in := range judge.Seeds() {
		f.Add([]byte(in))
	}

	formatter := made(f, nil)

	f.Fuzz(func(t *testing.T, input []byte) {
		if problem := judge.Formatted(formatter.Format, input); problem != "" {
			t.Fatal(problem)
		}
	})
}
