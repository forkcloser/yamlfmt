// The line an error names.

package yaml_test

import (
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractAnErrorNamesTheLineOfItsProblem: an error of the scanner or
// of the parser names the line its problem is on, counted from 1 as an
// editor counts, the first line included. That is the line of the token
// the parser refused or of the character the scanner refused; of the key
// when a key has no ':', and of the opening quote when a quoted scalar is
// never closed, as the scanner finds those out lines further. The end of
// a stream is on its last line, or at the start of the line after its
// last line break.
func TestContractAnErrorNamesTheLineOfItsProblem(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		// The parser, at a token.
		"[a] b\n":                          "yaml: line 1: did not find expected <document start>",
		"[a]\n[b]\n":                       "yaml: line 2: did not find expected <document start>",
		"\n\n[a]\n[b]\n":                   "yaml: line 4: did not find expected <document start>",
		"a: 1\n- b\n":                      "yaml: line 2: did not find expected key",
		"a:\n  b: 1\n c: 2\n":              "yaml: line 3: did not find expected key",
		"x:\n  a: 1\n  - b\n":              "yaml: line 3: did not find expected key",
		"a:\n  - 1\n  - 2\n b\n":           "yaml: line 4: did not find expected key",
		"- [a,\n  b: c: d]\n":              "yaml: line 2: did not find expected ',' or ']'",
		"- {a: 1\n- c\n":                   "yaml: line 3: did not find expected ',' or '}'",
		"%YAML 2.0\n---\na\n":              "yaml: line 1: found incompatible YAML document",
		"\n\n%YAML 1.1\n%YAML 1.1\n---\n":  "yaml: line 4: found duplicate %YAML directive",
		"a\n...\n%TAG !e! x\n%TAG !e! y\n": "yaml: line 4: found duplicate %TAG directive",
		// The parser, at the end of the stream.
		"v: [A,":        "yaml: line 1: did not find expected node content",
		"v:\n- [A,":     "yaml: line 2: did not find expected node content",
		"k: [a,\n  b":   "yaml: line 2: did not find expected ',' or ']'",
		"k: [a,\n  b\n": "yaml: line 3: did not find expected ',' or ']'",
		"{a: 1\n\n\n":   "yaml: line 4: did not find expected ',' or '}'",
		// The scanner, at a character.
		"a: b: c\n":                "yaml: line 1: mapping values are not allowed in this context",
		"\n\na: 1\n  b: 2\n":       "yaml: line 4: mapping values are not allowed in this context",
		"value: -":                 "yaml: line 1: block sequence entries are not allowed in this context",
		"a: 1\n\n\n\n@\n":          "yaml: line 5: found character that cannot start any token",
		"a: 1\n\tb: 2\n":           "yaml: line 2: found a tab character that violates indentation",
		"x: 0\na: 1\n\tb: 2\n":     "yaml: line 3: found a tab character that violates indentation",
		"a: |\n\n\tx\n":            "yaml: line 3: found a tab character where an indentation space is expected",
		"a: \"x\n  \\q\"\n":        "yaml: line 2: found unknown escape character",
		"x: 1\na: \"x\n  \\q\"\n":  "yaml: line 3: found unknown escape character",
		"x: 1\n\"a\n\n---\nb\"\n":  "yaml: line 4: found unexpected document indicator",
		"a: &\n":                   "yaml: line 1: did not find expected alphabetic or numeric character",
		"- !!str\n- &a\n- *\n":     "yaml: line 3: did not find expected alphabetic or numeric character",
		"a: !<x\n":                 "yaml: line 1: did not find the expected '>'",
		"a: |2x\n":                 "yaml: line 1: did not find expected comment or line break",
		"a: 1\n%YAML 1.3 2\n---\n": "yaml: line 2: did not find expected comment or line break",
		// The scanner, lines after the start of what it was reading.
		"- a\nb\n":                "yaml: line 2: could not find expected ':'",
		"a: 1\nb: 2\nc 2\nd: 3\n": "yaml: line 3: could not find expected ':'",
		"a: 1\n? b\nc\n":          "yaml: line 3: could not find expected ':'",
		"#\n-\n{":                 "yaml: line 3: could not find expected ':'",
		"#\n-\n{\n\n\n":           "yaml: line 3: could not find expected ':'",
		"a: \"b\n":                "yaml: line 1: found unexpected end of stream",
		"x: 1\na: \"b\n\n\n":      "yaml: line 2: found unexpected end of stream",
		"'a\n\n\n":                "yaml: line 1: found unexpected end of stream",
		"- a\n- \"b\n  c\n":       "yaml: line 2: found unexpected end of stream",
		// No mark, no line.
		"a: *b\n":       "yaml: unknown anchor 'b' referenced",
		"a: \xff\xfe\n": "yaml: invalid leading UTF-8 octet",
	}

	for input, want := range cases {
		if err := refusal(input); err.Error() != want {
			t.Errorf("%q: %v, want %q", input, err, want)
		}
	}
}

// TestContractAStreamWithTwoProblemsIsRefusedForTheFirst: the error of a
// stream is its first problem, at that problem's line, whatever stands
// before it. Each input holds a tab the scanner refuses in a block
// scalar, and a second one lines further.
func TestContractAStreamWithTwoProblemsIsRefusedForTheFirst(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"t: |\n\t\n  one\n\t\n  two\n":                  "yaml: line 2: found a tab character where an indentation space is expected",
		"# c\nt: |\n\t\n  one\n\t\n  two\n":             "yaml: line 3: found a tab character where an indentation space is expected",
		"# c\nt: >\n\t\n  one\n\t\n  two\n":             "yaml: line 3: found a tab character where an indentation space is expected",
		"a: 1\n# c\nt: |\n\t\n  one\n\t\n  two\n":       "yaml: line 4: found a tab character where an indentation space is expected",
		"# c\n&a\nt: |\n\t\n  one\n\t\n  two\n":         "yaml: line 4: found a tab character where an indentation space is expected",
		"t:\n  # c\n  u: |\n\t\n    one\n\t\n    two\n": "yaml: line 4: found a tab character where an indentation space is expected",
		"# c\n- |\n\t\n  one\n\t\n  two\n":              "yaml: line 3: found a tab character where an indentation space is expected",
		"# c\n? |\n\t\n  one\n\t\n  two\n":              "yaml: line 3: found a tab character where an indentation space is expected",
	}

	for input, want := range cases {
		if err := refusal(input); err.Error() != want {
			t.Errorf("%q: %v, want %q", input, err, want)
		}
	}
}

// refusal decodes every document of input: an error may be past the first
// one.
func refusal(input string) error {
	var err error

	for decoder := yaml.NewDecoder(strings.NewReader(input)); err == nil; {
		var document yaml.Node

		err = decoder.Decode(&document)
	}

	return err
}
