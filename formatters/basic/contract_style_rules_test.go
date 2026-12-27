// The rules that restyle a whole document, each alone and together, under
// every configuration: none of them changes a value, loses a comment, or
// writes what a second run writes otherwise.

package basic_test

import (
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt"
	"github.com/forkcloser/yamlfmt/formatters/basic"
	"github.com/forkcloser/yamlfmt/internal/judge"
)

// ruled is the formatter of config with the style rules set on it.
func ruled(t *testing.T, config map[string]any, flow, expand, quote, split bool) yamlfmt.Formatter {
	t.Helper()

	made, ok := formatter(t, config).(*basic.BasicFormatter)
	if !ok {
		t.Fatalf("the factory made a %T", made)
	}

	rules := *made.Config
	rules.FlowStyle = flow
	rules.ExpandFlow = expand
	rules.QuoteStrings = quote
	rules.SplitQuotedLines = split

	f, err := basic.NewFormatter(&rules)
	if err != nil {
		t.Fatalf("formatter with %v and the rules: %v", config, err)
	}

	return f
}

// restyledDocuments is what the rules are held on: the shapes, the seeds,
// and the scalars and keys that a width, a fold or a quote can change.
func restyledDocuments() []string {
	documents := judge.Seeds()

	for _, shape := range judge.Shapes() {
		documents = append(documents, shape)
	}

	long := strings.Repeat("word ", 20)

	return append(documents,
		"k: \"a\\n b\\n  c\"\n",
		"k: \"one "+long+"\\n two "+long+"\\n  three\\n\"\n",
		"- - - - \"first\\n second line\\n  third\"\n",
		"deep: {a: {b: {c: {d: {e: \"x\\n y\\n\"}}}}}\n",
		"k: >\n  folded\n  text\n\n  paragraph\n  last\n",
		"k: >-\n  a\n  b\n",
		"k: >+\n  a\n  b\n\n\n",
		"? >\n  folded\n  key\n: v\n",
		"? >-\n  folded\n  key\n\n  more\n: v\n",
		"? |\n  literal\n  key\n: v\n",
		"? \"a\\nb\"\n: v\n",
		"\"a\\n b\": v\n",
		"- ? >\n    in\n    a sequence\n  : v\n",
		"k: |\n  a\n   b\n\n  c\n",
		"k: 'a\n\n  b'\nn: plain\n  multi\n",
		"a: [[1, 2], [3, [4, 5]], {k: [6]}]\n",
		"a: [{b: 1}, {c: 2}] # line\n",
		"a:\n  # head\n  - {b: 1}\n  - {c: 2} # line\n  # foot\n",
		"a: [ # open\n  {b: 1}, # one\n  {c: 2}, # two\n]\n",
		"true: a\n\"true\": b\n\"truE\": c\n\"1\": d\n1: e\n\"null\": f\n\"\": g\n\"a b\": h\n",
		"t: 2001-12-14T21:59:43Z\nl: [2001-12-14T21:59:43Z, 2001-12-14]\n",
		"- "+long+long+"\n- \"quoted "+long+long+"\"\n",
	)
}

// TestContractTheStyleRulesPreserveTheDocument: under every configuration,
// and the widths and the folded scalars read as their lines besides, each
// set of the style rules writes a document that means what the input
// does, and writes it the same a second time.
func TestContractTheStyleRulesPreserveTheDocument(t *testing.T) {
	t.Parallel()

	configs := configurations()
	configs["max_line_length 12"] = map[string]any{"max_line_length": 12}
	configs["max_line_length 80"] = map[string]any{"max_line_length": 80}
	configs["folded as literal, 40"] = map[string]any{"scan_folded_as_literal": true, "max_line_length": 40}
	configs["folded as literal, retain"] = map[string]any{"scan_folded_as_literal": true, "retain_line_breaks": true}
	configs["indent 4, indentless, 40"] = map[string]any{"indent": 4, "indentless_arrays": true, "max_line_length": 40}

	rules := map[string][4]bool{
		"flow":             {true, false, false, false},
		"expand":           {false, true, false, false},
		"quote":            {false, false, true, false},
		"split":            {false, false, false, true},
		"flow and expand":  {true, true, false, false},
		"quote and split":  {false, false, true, true},
		"flow and quote":   {true, false, true, false},
		"expand and split": {false, true, false, true},
		"all":              {true, true, true, true},
	}

	documents := restyledDocuments()

	for cname, config := range configs {
		t.Run(cname, func(t *testing.T) {
			t.Parallel()

			plain := formatter(t, config)

			for rname, set := range rules {
				f := ruled(t, config, set[0], set[1], set[2], set[3])

				for _, document := range documents {
					input := []byte(document)

					if _, err := plain.Format(input); err != nil {
						continue
					}

					if _, err := f.Format(input); err != nil {
						t.Errorf("%s: %q is refused: %v", rname, document, err)

						continue
					}

					if problem := judge.Formatted(f.Format, input); problem != "" {
						t.Errorf("%s: %s", rname, problem)
					}
				}
			}
		})
	}
}
