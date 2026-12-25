// What the decoder reads of a tab before content on a line of the block
// context, and of a tab after the indentation of a block scalar.

package yaml_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractATabBeforeContentSeparatesIt: a tab between the indentation
// of a line, or an indicator, and the content after it separates the two
// (YAML 1.2.2, s-separate-in-line): the content reads as it does after a
// space. The indentation is the spaces ahead of the tab.
func TestContractATabBeforeContentSeparatesIt(t *testing.T) {
	t.Parallel()

	for in, same := range map[string]string{
		"\ta\n":                  "a\n",
		"\t\ta\t\n":              "a\n",
		"\t{}\n":                 "{}\n",
		"\t[\n\t]\n":             "[\n]\n",
		"#z\n\ta\n":              "#z\na\n",
		"\t# c\na: 1\n":          "# c\na: 1\n",
		"---\n\ta\n...\n":        "---\na\n...\n",
		"\t&x a\n":               "&x a\n",
		"\t---\n":                "'---'\n",
		"\t|\n x\n":              "|\n x\n",
		"-\ta\n":                 "- a\n",
		"-\t-1\n":                "- -1\n",
		"-\t|\n  x\n":            "- |\n  x\n",
		"- a #z\n-\tb\n":         "- a #z\n- b\n",
		"? a\n:\tb\n":            "? a\n: b\n",
		"? \ta\n: \tb\n":         "? a\n: b\n",
		"foo:\n \tbar\n":         "foo:\n  bar\n",
		"a:\n\n \tb\n":           "a:\n\n  b\n",
		"a:\n  #z\n \tb\n":       "a:\n  #z\n  b\n",
		"a:\n \tb\n \tc\n":       "a:\n  b\n  c\n",
		"a:\n \t[b,\n \tc]\n":    "a:\n  [b,\n  c]\n",
		"a:\n  b:\n   \tc\nd: e": "a:\n  b:\n    c\nd: e",
		// YAML 1.2.2, example 6.2.
		"? a\n: -\tb\n  -  -\tc\n     - d\n": "? a\n: - b\n  -  - c\n     - d\n",
	} {
		var got, want any

		if err := yaml.Unmarshal([]byte(same), &want); err != nil {
			t.Fatalf("%q: %v", same, err)
		}

		if err := yaml.Unmarshal([]byte(in), &got); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%q was read as %#v (%v), want %#v", in, got, err, want)
		}
	}
}

// TestContractATabIndentsNoBlockCollection: spaces alone indent (YAML 1.2.2,
// s-indent). A key, or an entry of a block collection, after a tab on its
// line is refused, and so is content after a tab that fewer spaces precede
// than indent it.
func TestContractATabIndentsNoBlockCollection(t *testing.T) {
	t.Parallel()

	const violates = "found a tab character that violates indentation"

	for in, line := range map[string]string{
		"\ta: 1\n":          "line 1: ",
		"\t\"a\": 1\n":      "line 1: ",
		"\t[a]: 1\n":        "line 1: ",
		"\t- a\n":           "line 1: ",
		"\t? a\n":           "line 1: ",
		"#z\n\ta: 1\n":      "line 2: ",
		"-\ta: 1\n":         "line 1: ",
		"- \ta: 1\n":        "line 1: ",
		"-\t-\n":            "line 1: ",
		"- \t-\n":           "line 1: ",
		"-\t? a\n":          "line 1: ",
		"?\t-\n":            "line 1: ",
		"? -\n:\t-\n":       "line 2: ",
		"?\tkey:\n":         "line 1: ",
		"? key:\n:\tkey:\n": "line 2: ",
		"? a\n\t: b\n":      "line 2: ",
		"a:\n \t- b\n":      "line 2: ",
		"a:\n \tb: 1\n":     "line 2: ",
		"foo:\n\tbar\n":     "line 2: ",
		"a:\n  #z\n\tb\n":   "line 3: ",
		"a:\n  b:\n  \tc\n": "line 3: ",
		"a:\n \tb\n\tc\n":   "line 3: ",
		"- a #z\n\t- b\n":   "line 2: ",
		"a: 1 #z\n\tb: 2\n": "line 2: ",
		"a:\n\n\tb\n":       "line 3: ",
	} {
		var got any

		err := yaml.Unmarshal([]byte(in), &got)
		if err == nil || !strings.HasSuffix(err.Error(), line+violates) {
			t.Errorf("%q: %v, want an error that ends with %q", in, err, line+violates)
		}
	}
}

// TestContractATabAfterABlockScalarsIndentationIsItsText: with no
// indentation indicator, a block scalar is indented by the spaces that
// start its first line that is not empty (YAML 1.2.2, 8.1.1.1), and a tab
// after them is the first character of the text. Under fewer spaces than
// indent the scalar at all, the tab is refused.
func TestContractATabAfterABlockScalarsIndentationIsItsText(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]any{
		"a: |\n \tb\n":                 map[string]any{"a": "\tb\n"},
		"a: |\n  \tb\n  c\n":           map[string]any{"a": "\tb\nc\n"},
		"a: |\n \t\n  b\n":             map[string]any{"a": "\t\n b\n"},
		"c: >-\n \t d\ne: f\n":         map[string]any{"c": "\t d", "e": "f"},
		"foo: |\n \t\nbar: 1\n":        map[string]any{"foo": "\t\n", "bar": 1},
		"- |\n \tb\n":                  []any{"\tb\n"},
		"|\n\tb\n":                     "\tb\n",
		"a:\n  b: |\n   \tx\n  c: 1\n": map[string]any{"a": map[string]any{"b": "\tx\n", "c": 1}},
		// YAML 1.2.2, example 8.2.
		"- |\n detected\n- >\n \n  \n  # detected\n- |1\n  explicit\n- >\n \t\n detected\n": []any{
			"detected\n", "\n\n# detected\n", " explicit\n", "\t\ndetected\n",
		},
	} {
		var got any

		if err := yaml.Unmarshal([]byte(in), &got); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%q was read as %#v (%v), want %#v", in, got, err, want)
		}
	}

	const expected = "found a tab character where an indentation space is expected"

	for in, line := range map[string]string{
		"a: |\n\tb\n":                 "line 2: ",
		"foo: |\n\t\nbar: 1\n":        "line 2: ",
		"- |\n\tb\n":                  "line 2: ",
		"a:\n  b: |\n  \tx\n  c: 1\n": "line 3: ",
		"a: |\n  b\n \tc\n":           "line 3: ",
		"a: |2\n \tb\n":               "line 2: ",
	} {
		var got any

		err := yaml.Unmarshal([]byte(in), &got)
		if err == nil || !strings.HasSuffix(err.Error(), line+expected) {
			t.Errorf("%q: %v, want an error that ends with %q", in, err, line+expected)
		}
	}
}
