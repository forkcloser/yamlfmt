// A byte order mark at the start of a line, and one inside a scalar.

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
// and no later line loses a character, in UTF-8 and in UTF-16. A mark that
// starts no line is not skipped.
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
		"[" + mark + "a]\n":                                   {[]any{"\ufeffa"}},
	} {
		decoder := yaml.NewDecoder(bytes.NewReader([]byte(in)))

		var got []any

		for {
			var document any

			err := decoder.Decode(&document)
			if errors.Is(err, io.EOF) {
				break
			}

			if err != nil {
				t.Errorf("%q: %v", in, err)

				break
			}

			got = append(got, document)
		}

		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q was read as %#v, want %#v", in, got, want)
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
