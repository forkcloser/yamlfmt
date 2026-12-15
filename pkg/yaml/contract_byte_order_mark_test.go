// A byte order mark: where it starts a document, where it is content, and
// where it is neither.

package yaml_test

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"testing"
	"unicode/utf16"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractAMarkAtTheStartOfALineIsNoColumn: a byte order mark after the
// stream's own is skipped at the start of a line and is no column of it. The
// line that follows it starts where it would without, and so does every
// line after: a key, a document marker and a directive keep their column,
// and no later line loses a character, in UTF-8 and in UTF-16.
func TestContractAMarkAtTheStartOfALineIsNoColumn(t *testing.T) {
	t.Parallel()

	const mark = "\xef\xbb\xbf"

	three := []any{map[string]any{"a": 1, "bc": 2, "def": 3}}

	inUTF16 := func(order func([]byte, uint16) []byte, text string) string {
		var out []byte
		for _, unit := range utf16.Encode([]rune("\ufeff\ufeff" + text)) {
			out = order(out, unit)
		}

		return string(out)
	}

	little := func(out []byte, unit uint16) []byte { return append(out, byte(unit), byte(unit>>8)) }
	big := func(out []byte, unit uint16) []byte { return append(out, byte(unit>>8), byte(unit)) }

	for in, want := range map[string][]any{
		mark + mark + "a: 1\nbc: 2\ndef: 3\n":                 three,
		mark + mark + mark + "a: 1\nbc: 2\ndef: 3\n":          three,
		mark + mark + "# c\n# d\na: 1\nbc: 2\ndef: 3\n":       three,
		mark + mark + "---\na: 1\nbc: 2\ndef: 3\n":            three,
		mark + mark + "%YAML 1.2\n---\na: 1\nbc: 2\ndef: 3\n": three,
		mark + "a: 1\n" + mark + "---\nbc: 2\n":               {map[string]any{"a": 1}, map[string]any{"bc": 2}},
		mark + mark + "- a\n- bc\n":                           {[]any{"a", "bc"}},
		inUTF16(little, "a: 1\nbc: 2\ndef: 3\n"):              three,
		inUTF16(big, "a: 1\nbc: 2\ndef: 3\n"):                 three,
	} {
		if got, err := everyDocument(in); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%q was read as %#v (%v), want %#v", in, got, err, want)
		}
	}
}

// everyDocument reads the documents of in, up to its first error.
func everyDocument(in string) ([]any, error) {
	decoder := yaml.NewDecoder(bytes.NewReader([]byte(in)))

	var documents []any

	for {
		var document any

		err := decoder.Decode(&document)
		if errors.Is(err, io.EOF) {
			return documents, nil
		}

		if err != nil {
			return documents, err
		}

		documents = append(documents, document)
	}
}

// TestContractAMarkStartsADocument: a byte order mark at the start of a line
// is skipped where a document may start. That is before the first document,
// and between the comments before it; after a document end marker; and
// after a document, when what follows the mark, past comments and other
// marks, is a document marker or the end of the stream. A scalar that could
// go on to the next line ends at a mark that starts it.
func TestContractAMarkStartsADocument(t *testing.T) {
	t.Parallel()

	const mark = "\xef\xbb\xbf"

	one := map[string]any{"a": 1}

	for in, want := range map[string][]any{
		"# c\n" + mark + "# d\na: 1\n":                       {one},
		mark + mark + " # c\na: 1\n":                         {one},
		mark + mark + "  a: 1\n":                             {one},
		"a: 1\n...\n" + mark + "---\nb\n":                    {one, "b"},
		"a: 1\n...\n" + mark + "%YAML 1.2\n---\nb\n":         {one, "b"},
		"a: 1\n...\n# c\n" + mark + "# d\n---\nb\n":          {one, "b"},
		"a: 1\n" + mark + "---\nb\n":                         {one, "b"},
		"a: 1\n" + mark + mark + "---\nb\n":                  {one, "b"},
		"a: 1\n" + mark + "\n# c\n" + mark + "# d\n---\nb\n": {one, "b"},
		"a: 1\n" + mark + "# c\n...\n":                       {one},
		"a: 1\n" + mark + "...\n":                            {one},
		"a: 1\n" + mark:                                      {one},
		"a: 1\n" + mark + "\n":                               {one},
		"a: 1\n" + mark + "# c\n":                            {one},
		"---\n" + mark + "---\n":                             {nil, nil},
		"- a\n" + mark + "---\n- b\n":                        {[]any{"a"}, []any{"b"}},
		"[a]\n" + mark + "---\nb\n":                          {[]any{"a"}, "b"},
		"a: |\n  x\n" + mark + "---\nb\n":                    {map[string]any{"a": "x\n"}, "b"},
		"a: >\n  x\n" + mark + "...\n":                       {map[string]any{"a": "x\n"}},
		"a: x\n" + mark + "---\ny\n":                         {map[string]any{"a": "x"}, "y"},
		"x\n" + mark + "---\ny\n":                            {"x", "y"},
	} {
		if got, err := everyDocument(in); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%q was read as %#v (%v), want %#v", in, got, err, want)
		}
	}
}

// TestContractAMarkInAQuotedScalarIsContent: inside a quoted scalar of
// either kind a byte order mark is a character of the value, at the start
// of a line of it too.
func TestContractAMarkInAQuotedScalarIsContent(t *testing.T) {
	t.Parallel()

	const mark = "\xef\xbb\xbf"

	for in, want := range map[string]string{
		"\"x" + mark + "y\"\n":         "x\ufeffy",
		"'x" + mark + "y'\n":           "x\ufeffy",
		"\"" + mark + "\"\n":           "\ufeff",
		"\"a\n" + mark + "b\"\n":       "a \ufeffb",
		"'a\n" + mark + "b'\n":         "a \ufeffb",
		"k: \"a\n  " + mark + " b\"\n": "a \ufeff b",
		"[\"" + mark + "\", 'b']\n":    "\ufeff",
	} {
		got, err := everyDocument(in)
		if err != nil || len(got) != 1 {
			t.Errorf("%q was read as %#v (%v)", in, got, err)

			continue
		}

		value := got[0]
		if pairs, isMap := value.(map[string]any); isMap {
			value = pairs["k"]
		}

		if items, isList := value.([]any); isList {
			value = items[0]
		}

		if value != want {
			t.Errorf("%q was read as %#v, want %q", in, value, want)
		}
	}
}

// TestContractAMarkInsideADocumentIsRefused: a byte order mark that starts
// no document and stands in no quoted scalar is refused, with the line it
// is on: at the start of a line that goes on with content, or that follows
// a directive; after the indentation or after an indicator; inside a plain
// scalar, a block scalar or a comment; in the name or a parameter of a
// directive; and after a node on its line.
func TestContractAMarkInsideADocumentIsRefused(t *testing.T) {
	t.Parallel()

	const (
		mark    = "\xef\xbb\xbf"
		inside  = ": found a byte order mark inside a document"
		nothing = ": found a byte order mark that starts no document"
	)

	for in, want := range map[string]string{
		"a: 1\n" + mark + "b: 2\n":                 "yaml: line 2" + inside,
		"- a\n" + mark + "- b\n":                   "yaml: line 2" + inside,
		"a: 1\n" + mark + "# c\nb: 2\n":            "yaml: line 2" + inside,
		"a: 1\n" + mark + " \n\nb: 2\n":            "yaml: line 2" + inside,
		"---\n" + mark + "a: 1\n":                  "yaml: line 2" + inside,
		"a: 1\n" + mark + "%YAML 1.2\n---\nb\n":    "yaml: line 2" + inside,
		"k: [\n" + mark + "a]\n":                   "yaml: line 2" + inside,
		"[a,\n" + mark + "b]\n":                    "yaml: line 2" + inside,
		"[a\n" + mark + "b]\n":                     "yaml: line 2" + inside,
		"{a: 1,\n" + mark + "b: 2}\n":              "yaml: line 2" + inside,
		"a: |\n" + mark + "  x\n":                  "yaml: line 2" + inside,
		"%YAML 1.2\n" + mark + "---\na\n":          "yaml: line 2" + nothing,
		"%TAG !e! !\n# c\n" + mark + "---\na\n":    "yaml: line 3" + nothing,
		"a:\n  " + mark + "b: 1\n":                 "yaml: line 2" + inside,
		"a: 1\n " + mark:                           "yaml: line 2" + inside,
		"-\n  - " + mark + "a\n":                   "yaml: line 2" + inside,
		"k: 0\n--- " + mark + "a\n":                "yaml: line 2" + inside,
		"a: 1\n... " + mark + "\n":                 "yaml: line 2" + inside,
		"k: [\n  " + mark + "a]\n":                 "yaml: line 2" + inside,
		"k: 0\na: " + mark + "x\n":                 "yaml: line 2" + inside,
		"k: 0\na: x" + mark + "\n":                 "yaml: line 2" + inside,
		"k: 0\na: x" + mark + "y\n":                "yaml: line 2" + inside,
		"k: 0\nkey" + mark + ": v\n":               "yaml: line 2" + inside,
		"x\n  " + mark + "y\n":                     "yaml: line 2" + inside,
		"k: 0\n[a" + mark + "]: v\n":               "yaml: line 2" + inside,
		"a: |\n  x" + mark + "y\n":                 "yaml: line 2" + inside,
		"a: >\n  x\n  " + mark + "y\n":             "yaml: line 3" + inside,
		"- |\n x" + mark + "\n":                    "yaml: line 2" + inside,
		"k: 0\n# c" + mark + "\n":                  "yaml: line 2" + inside,
		"a:\n# c" + mark + "\n  b\n":               "yaml: line 2" + inside,
		"k: 0\na: 1 # c" + mark + "d\n":            "yaml: line 2" + inside,
		"k: 0\na: | # c" + mark + "\n  x\n":        "yaml: line 2" + inside,
		"a\n...\n%YAML 1.2 # c" + mark + "\n---\n": "yaml: line 3" + inside,
		"%FOO bar" + mark + "\n---\na\n":           "yaml: line 1" + inside,
		"%FOO " + mark + "bar\n---\na\n":           "yaml: line 1" + inside,
		"%FOO b" + mark + "ar baz\n---\na\n":       "yaml: line 1" + inside,
		"%FOO bar " + mark + "\n---\na\n":          "yaml: line 1" + inside,
		"%FOO" + mark + " bar\n---\na\n":           "yaml: line 1" + inside,
		"a\n...\n%YAML" + mark + " 1.2\n---\nb\n":  "yaml: line 3" + inside,
		"k: 0\na: 'x'" + mark + "\n":               "yaml: line 2" + inside,
		"k: 0\na: \"x\" " + mark + "\n":            "yaml: line 2" + inside,
		"k: 0\na: [x] " + mark + "\n":              "yaml: line 2" + inside,
	} {
		if got, err := everyDocument(in); err == nil || err.Error() != want {
			t.Errorf("%q was read as %#v (%v), want %s", in, got, err, want)
		}
	}

	// After an anchor or a tag the character ends the property, and what is
	// refused is the property.
	for _, in := range []string{"&a" + mark + " x\n", "!t" + mark + " x\n", "*a" + mark + "\n"} {
		if got, err := everyDocument(in); err == nil {
			t.Errorf("%q was read as %#v", in, got)
		}
	}

	// In the value of a %YAML or a %TAG directive the character is no part
	// of the value, and what is refused is the directive.
	for _, in := range []string{
		"%YAML 1.2" + mark + "\n---\na\n",
		"%TAG !e! tag:e,1:" + mark + "\n---\na\n",
		"%TAG !e" + mark + "! tag:e,1:\n---\na\n",
	} {
		if got, err := everyDocument(in); err == nil {
			t.Errorf("%q was read as %#v", in, got)
		}
	}
}

// TestContractAMarkInAScalarIsItsOnlyEscape: a scalar that holds the
// character of the byte order mark is written in double quotes with that
// character as an escape, and the characters after it as they are.
func TestContractAMarkInAScalarIsItsOnlyEscape(t *testing.T) {
	t.Parallel()

	for value, want := range map[string]string{
		"\ufeffxy z":          "\"\\uFEFFxy z\"\n",
		"x\ufeffy z":          "\"x\\uFEFFy z\"\n",
		"\ufeff\u00e9 \ufeff": "\"\\uFEFF\u00e9 \\uFEFF\"\n",
	} {
		out, err := yaml.Marshal(value)
		if err != nil || string(out) != want {
			t.Errorf("%q was written as %q (%v), want %q", value, out, err, want)
		}

		var read string

		if err := yaml.Unmarshal(out, &read); err != nil || read != value {
			t.Errorf("%q was written as %q, which reads as %q (%v)", value, out, read, err)
		}
	}
}
