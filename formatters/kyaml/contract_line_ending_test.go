// What the kyaml formatter does with the line ending it is given.

package kyaml_test

import (
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt"
	"github.com/forkcloser/yamlfmt/formatters/kyaml"
)

// made is the formatter the factory makes for settings.
func made(tb testing.TB, settings map[string]any) yamlfmt.Formatter {
	tb.Helper()

	formatter, err := (&kyaml.KYAMLFormatterFactory{}).NewFormatter(settings)
	if err != nil {
		tb.Fatalf("%v: %v", settings, err)
	}

	return formatter
}

// written is what formatter writes for input.
func written(t *testing.T, formatter yamlfmt.Formatter, input string) string {
	t.Helper()

	out, err := formatter.Format([]byte(input))
	if err != nil {
		t.Fatalf("%q: %v", input, err)
	}

	return string(out)
}

// TestContractKYAMLWritesTheLineEndingItIsGiven: every line the formatter
// writes ends as line_ending says, lf where it says nothing, and what it
// writes does not depend on the line breaks of the file, crlf, lf or a
// carriage return alone: no comment moves or goes with them. So do the
// lines of a file that holds no document end. A string's own line breaks
// are its value and stay: written with one line ending and formatted
// again with the other, the text is the one the other gives.
func TestContractKYAMLWritesTheLineEndingItIsGiven(t *testing.T) {
	t.Parallel()

	const (
		document = "# head\na: |\n  one\n  two\nb: \"x\\r\\ny\" # line\nc: [1, 2]\n"
		comments = "# one\n\n# two\n"
		want     = "---\n{\n  # head\n  a: \"\\\n     one\\n\\\n     two\\n\\\n    \",\n" +
			"  b: \"\\\n     x\\r\\n\\\n     y\\\n    \", # line\n  c: [\n    1,\n    2,\n  ],\n}\n"
	)

	crlf := func(text string) string { return strings.ReplaceAll(text, "\n", "\r\n") }
	cr := func(text string) string { return strings.ReplaceAll(text, "\n", "\r") }

	lf := made(t, map[string]any{"line_ending": "lf"})
	none := made(t, nil)
	wide := made(t, map[string]any{"line_ending": "crlf"})

	for _, tc := range []struct {
		name      string
		formatter yamlfmt.Formatter
		input     string
		want      string
	}{
		{"lf", lf, document, want},
		{"lf, a crlf file", lf, crlf(document), want},
		{"none named", none, crlf(document), want},
		{"lf, a file of carriage returns", lf, cr(document), want},
		{"crlf, a file of carriage returns", wide, cr(document), crlf(want)},
		{"crlf", wide, document, crlf(want)},
		{"crlf, a crlf file", wide, crlf(document), crlf(want)},
		{"crlf, what crlf wrote", wide, crlf(want), crlf(want)},
		{"lf, what crlf wrote", lf, crlf(want), want},
		{"crlf, what lf wrote", wide, want, crlf(want)},
		{"lf, no document", lf, crlf(comments), comments},
		{"none named, no document", none, crlf(comments), comments},
		{"crlf, no document", wide, comments, crlf(comments)},
		{"crlf, no document, a crlf file", wide, crlf(comments), crlf(comments)},
		{"crlf, no document, no last line break", wide, "# one\n# two", "# one\r\n# two"},
		{"crlf, an empty file", wide, "", ""},
		{"lf, no document, a carriage return alone", lf, "# one\r# two\r\r\n", "# one\n# two\n\n"},
		{"crlf, no document, a carriage return alone", wide, "# one\r# two\r\r\n", "# one\r\n# two\r\n\r\n"},
	} {
		if got := written(t, tc.formatter, tc.input); got != tc.want {
			t.Errorf("%s: %q was written as %q, want %q", tc.name, tc.input, got, tc.want)
		}
	}
}

// TestContractKYAMLRefusesALineEndingThatIsNone: the factory makes no
// formatter for a line ending that is neither lf nor crlf, in whatever
// case it is written, and its error names the value.
func TestContractKYAMLRefusesALineEndingThatIsNone(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"bogus", "CRLF", "cr", ""} {
		got, err := (&kyaml.KYAMLFormatterFactory{}).NewFormatter(map[string]any{"line_ending": value})
		if err == nil || !strings.Contains(err.Error(), "line break style "+value) {
			t.Errorf(
				"line_ending %q: got the formatter %v and the error %v, want one naming the value",
				value,
				got,
				err,
			)
		}
	}
}

// TestContractKYAMLNamesItsLineEnding: the formatter's configuration holds
// the line ending it writes with its type, and nothing else.
func TestContractKYAMLNamesItsLineEnding(t *testing.T) {
	t.Parallel()

	for settings, want := range map[string]string{"": "lf", "lf": "lf", "crlf": "crlf"} {
		given := map[string]any{}
		if settings != "" {
			given["line_ending"] = settings
		}

		got, err := made(t, given).ConfigMap()
		if err != nil {
			t.Fatalf("line_ending %q: %v", settings, err)
		}

		if len(got) != 2 || got["type"] != "kyaml" || got["line_ending"] != want {
			t.Errorf("line_ending %q: the configuration is %v, want the type and line_ending %s", settings, got, want)
		}
	}
}
