// What the decoder reads of a line that holds blanks alone, or a comment
// after blanks, when a tab is among the blanks.

package yaml_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractALineOfBlanksIsACommentLine: a line of spaces and tabs alone,
// or of a comment after them, is a comment line wherever one may stand
// (YAML 1.2.2, 6.6): nothing on it is indented, so a tab on it abuses no
// indentation. Each input reads, and is written, comments and all, as the
// same lines do with no tab on them.
func TestContractALineOfBlanksIsACommentLine(t *testing.T) {
	t.Parallel()

	rows := []struct{ in, same string }{
		// Between two entries of a block collection, at any depth.
		{"a: 1\n\t\nb: 2\n", "a: 1\n\nb: 2\n"},
		{"a: 1\n\t \t\nb: 2\n", "a: 1\n\nb: 2\n"},
		{"- a\n\t\n- b\n", "- a\n\n- b\n"},
		{"a:\n  b: 1\n\t\n  c: 2\n", "a:\n  b: 1\n\n  c: 2\n"},
		{"a:\n  b:\n    c: x\n\t\n    d: y\n  \t\ne: z\n", "a:\n  b:\n    c: x\n\n    d: y\n\ne: z\n"},
		{"a:\n  - b\n\t\t\n  - c\n", "a:\n  - b\n\n  - c\n"},
		// After a quoted scalar, and after a plain one, which it ends
		// unless the scalar has no indent for a tab to stand before.
		{"a: \"x\"\n\t\nb: 1\n", "a: \"x\"\n\nb: 1\n"},
		{"a: \"x\"\n\t \t\nb: 1\n", "a: \"x\"\n\nb: 1\n"},
		{"a: \"x\"\n\t", "a: \"x\"\n"},
		{"a: x\n\t \t\n \t\nb: 2\n", "a: x\n\n\nb: 2\n"},
		{"k: [a\n\t\n]\n", "k: [a\n\n]\n"},
		{"x\n\t\ny\n", "x\n\ny\n"},
		// At the start and at the end of the stream, and of a document.
		{"\t\na: 1\n", "\na: 1\n"},
		{"a: 1\n\t\n", "a: 1\n\n"},
		{"a: 1\n\t", "a: 1\n"},
		{"---\n\t\na: 1\n...\n\t\n---\n\t\nb: 2\n", "---\n\na: 1\n...\n\n---\n\nb: 2\n"},
		{"\t", ""},
		{"\t\n\t\n", "\n\n"},
		// A comment after the blanks.
		{"a: 1\n\t# c\nb: 2\n", "a: 1\n # c\nb: 2\n"},
		{"a: x\n\t# c\nb: 2\n", "a: x\n # c\nb: 2\n"},
		{"\t# c\na: 1\n", " # c\na: 1\n"},
		{"\t \t# c\na: 1\n", "   # c\na: 1\n"},
		{"# c\n\t\na: 1\n", "# c\n\na: 1\n"},
		{"a:\n  - b\n\t # c\nd: 1\n", "a:\n  - b\n  # c\nd: 1\n"},
		{"\t# c", " # c"},
	}

	for _, row := range rows {
		got, want := documents(t, row.in), documents(t, row.same)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q reads as %#v, and %q as %#v", row.in, got, row.same, want)
		}

		// With no document there is nothing to write.
		if len(want) == 0 {
			continue
		}

		if got, want := rewritten(t, row.in), rewritten(t, row.same); got != want {
			t.Errorf("%q is written as %q, and %q as %q", row.in, got, row.same, want)
		}
	}
}

// TestContractATabAfterTheIndentationIsWhiteSpace: in a plain scalar, a tab
// after the indentation of a line separates as a space does, and one
// inside a line is the scalar's, at whatever column the line stands.
func TestContractATabAfterTheIndentationIsWhiteSpace(t *testing.T) {
	t.Parallel()

	rows := []struct{ in, same string }{
		{"a: x\n \ty\n", "a: x\n  y\n"},
		{"a: x\n \t\n  y\n", "a: x\n\n  y\n"},
		{"a:\n  b: x\n   \t y\n", "a:\n  b: x\n     y\n"},
		{"k:\n  j: [\na\tb]\n", "k:\n  j: [\"a\\tb\"]\n"},
	}

	for _, row := range rows {
		if got, want := documents(t, row.in), documents(t, row.same); !reflect.DeepEqual(got, want) {
			t.Errorf("%q reads as %#v, and %q as %#v", row.in, got, row.same, want)
		}
	}
}

// TestContractATabThatIndentsIsRefused: a tab before content at the start
// of a line of the block context is indentation, which a tab may not be.
// So is a line of a plain scalar after a line of blanks with a tab before
// the scalar's indent: an empty line of a scalar starts with the indent's
// spaces or holds nothing (l-empty), and a comment line ends the scalar.
func TestContractATabThatIndentsIsRefused(t *testing.T) {
	t.Parallel()

	const (
		violates = "line 2: found a tab character that violates indentation"
		noToken  = "found character that cannot start any token"
	)

	rows := []struct{ in, problem string }{
		{"a: 1\n\tb: 2\n", violates},
		{"a: 1\n\t \tb: 2\n", violates},
		{"a: x\n\ty\n", violates},
		{"a: x\n\t\n\ty\n", "line 3: found a tab character that violates indentation"},
		{"- a\n\t- b\n", violates},
		{"a: x\n\t\n  y\n", "line 3: found a tab character that violates indentation"},
		{"a: x\n\t \t\n \t\n  y\n", "line 4: found a tab character that violates indentation"},
		{"k: [a\n\t\n   b]\n", "line 3: found a tab character that violates indentation"},
		{"\ta: 1\n", noToken},
		{"\t \ta: 1\n", noToken},
		{"a:\n\tb: 1\n", "line 2: " + noToken},
		{"a: \"x\"\n\tb: 1\n", "line 2: " + noToken},
		{"# c\n\t- a\n", "line 2: " + noToken},
	}

	for _, row := range rows {
		var document yaml.Node

		err := yaml.Unmarshal([]byte(row.in), &document)
		if err == nil || !strings.HasSuffix(err.Error(), row.problem) {
			t.Errorf("%q: %v, want an error that ends with %q", row.in, err, row.problem)
		}
	}
}
