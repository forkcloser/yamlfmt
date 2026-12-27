// A file in UTF-16, or in UTF-8 with a byte order mark, is formatted as the
// text it holds.

package basic_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/forkcloser/yamlfmt/internal/judge"
)

// inUTF16 is text in UTF-16 of the byte order given, after its mark.
func inUTF16(order binary.AppendByteOrder, text string) []byte {
	out := order.AppendUint16(nil, 0xFEFF)
	for _, unit := range utf16.Encode([]rune(text)) {
		out = order.AppendUint16(out, unit)
	}

	return out
}

// encodings are the forms of text the parser reads besides plain UTF-8.
func encodings(text string) map[string][]byte {
	return map[string][]byte{
		"UTF-8 with a mark":    append([]byte("\xef\xbb\xbf"), text...),
		"UTF-16 little endian": inUTF16(binary.LittleEndian, text),
		"UTF-16 big endian":    inUTF16(binary.BigEndian, text),
	}
}

// TestContractAnEncodedFileIsFormattedAsItsText: whatever the configuration,
// a file in UTF-16, or in UTF-8 after a byte order mark, is written as the
// same text in plain UTF-8 is, to the byte, and refused when that is: a file
// with documents, with comments alone, with nothing, and with characters
// that take a unit and a pair of them.
func TestContractAnEncodedFileIsFormattedAsItsText(t *testing.T) {
	t.Parallel()

	texts := slices.Collect(maps.Values(judge.Shapes()))
	texts = append(texts,
		"",
		"\n",
		"# c",
		"# c\n",
		"# c  \n",
		"\n\n# c\n\n# d\n",
		"a: 1\n\nb: 2\n",
		"a: 1  # c  \n",
		"%YAML 1.2\n---\na: 1\n",
		"k: \u00e9 \ufffd \U0001f642\n",
		"# \U0001f642",
		"\ufeff# c\n",
		"\ufeffa: 1\n",
	)

	for cname, config := range configurations() {
		t.Run(cname, func(t *testing.T) {
			t.Parallel()

			f := formatter(t, config)

			for _, text := range texts {
				want, wantErr := f.Format([]byte(text))

				for ename, input := range encodings(text) {
					got, err := f.Format(input)
					if fmt.Sprint(err) != fmt.Sprint(wantErr) || !bytes.Equal(got, want) {
						t.Errorf(
							"%q in %s was written as %q (%v), and in UTF-8 as %q (%v)",
							text,
							ename,
							got,
							err,
							want,
							wantErr,
						)
					}
				}
			}
		})
	}
}

// TestContractAFileWithNoDocumentIsWrittenInUTF8: a file with no document is
// written in UTF-8 with no byte order mark, as a file with one is, and the
// options that work on its text reach it: a mark alone is an empty file, to
// which eof_newline gives its line break; a comment gets the line break it
// lacks, in the encoding of the output, and loses the spaces that
// trim_trailing_whitespace trims. A mark after the mark, which the parser
// skips as a character, is not written at the start, where it would be the
// mark of the output, and a second run changes nothing.
func TestContractAFileWithNoDocumentIsWrittenInUTF8(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		config map[string]any
		text   string
		want   string
	}{
		{nil, "", ""},
		{nil, "# c\n", "# c\n"},
		{nil, "a: 1\n", "a: 1\n"},
		{map[string]any{"eof_newline": true}, "", "\n"},
		{map[string]any{"eof_newline": true}, "# c", "# c\n"},
		{map[string]any{"eof_newline": true}, "# c\n", "# c\n"},
		{map[string]any{"retain_line_breaks": true}, "# c\n\n# d\n", "# c\n\n# d\n"},
		{map[string]any{"retain_line_breaks": true}, "a: 1\n\nb: 2\n", "a: 1\n\nb: 2\n"},
		{map[string]any{"trim_trailing_whitespace": true}, "# c  \n", "# c\n"},
		{nil, "\ufeff", ""},
		{nil, "\ufeff\ufeff# c\n", "# c\n"},
		{map[string]any{"eof_newline": true}, "\ufeff", "\n"},
	} {
		f := formatter(t, row.config)

		for ename, input := range encodings(row.text) {
			out, err := f.Format(input)
			if err != nil || string(out) != row.want {
				t.Errorf(
					"%v: %q in %s was written as %q (%v), want %q",
					row.config,
					row.text,
					ename,
					out,
					err,
					row.want,
				)
			}

			if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
				t.Errorf(
					"%v: %q in %s was written as %q, and that as %q (%v)",
					row.config,
					row.text,
					ename,
					out,
					again,
					err,
				)
			}
		}
	}
}

// TestContractAFileThatIsNotTextInItsEncodingIsRefused: after a UTF-16 mark,
// half a unit or half a pair is refused with the parser's error, whatever
// the configuration: no option reads it first. So are the bytes of a UTF-16
// mark after a UTF-8 mark, which are no UTF-8: what follows them is not
// read as UTF-16.
func TestContractAFileThatIsNotTextInItsEncodingIsRefused(t *testing.T) {
	t.Parallel()

	refused := map[string]string{
		"\xff\xfea":                   "incomplete UTF-16 character",
		"\xfe\xff\x00a\x00":           "incomplete UTF-16 character",
		"\xff\xfea\x00\n":             "incomplete UTF-16 character",
		"\xfe\xff\xdc\x00":            "unexpected low surrogate area",
		"\xfe\xff\xd8\x00":            "incomplete UTF-16 surrogate pair",
		"\xfe\xff\xd8\x00\x00a":       "expected low surrogate area",
		"\xff\xfe\x00\xd8\x00\xd8":    "expected low surrogate area",
		"\xef\xbb\xbf\xfe\xff":        "invalid leading UTF-8 octet",
		"\xef\xbb\xbf\xff\xfe":        "invalid leading UTF-8 octet",
		"\xef\xbb\xbf\xfe\xff\x00a":   "invalid leading UTF-8 octet",
		"\xef\xbb\xbf\xff\xfea\x00\n": "invalid leading UTF-8 octet",
	}

	for cname, config := range configurations() {
		f := formatter(t, config)

		for input, want := range refused {
			out, err := f.Format([]byte(input))
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s: %q was written as %q (%v), want an error with %q", cname, input, out, err, want)
			}
		}
	}

	// A pair that is whole is a character.
	out, err := formatter(t, nil).Format([]byte("\xff\xfe\x00\xd8\x00\xdc"))
	if err != nil || string(out) != "\U00010000\n" {
		t.Errorf("a whole pair was written as %q (%v)", out, err)
	}
}
