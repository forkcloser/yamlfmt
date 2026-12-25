// The basic formatter's contract from the outside, against an independent
// YAML parser as the oracle: what comes out parses, means what went in, and
// does not change when formatted again.
package basic_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt"
	"github.com/forkcloser/yamlfmt/formatters/basic"
	"github.com/forkcloser/yamlfmt/internal/judge"
)

func formatter(t *testing.T, config map[string]any) yamlfmt.Formatter {
	t.Helper()

	f, err := (&basic.BasicFormatterFactory{}).NewFormatter(config)
	if err != nil {
		t.Fatalf("formatter with %v: %v", config, err)
	}

	return f
}

// writtenTwice holds in, formatted under config, to want, and want,
// formatted again, to itself.
func writtenTwice(t *testing.T, config map[string]any, in, want string) {
	t.Helper()

	f := formatter(t, config)

	out, err := f.Format([]byte(in))
	if err != nil || string(out) != want {
		t.Errorf("%v: %q was written as %q (%v), want %q", config, in, out, err, want)

		return
	}

	if again, err := f.Format(out); err != nil || string(again) != want {
		t.Errorf("%v: %q was written as %q, and that as %q (%v)", config, in, out, again, err)
	}
}

// configurations are the default and each documented knob on its own.
func configurations() map[string]map[string]any {
	return map[string]map[string]any{
		"default":                   nil,
		"indent 4":                  {"indent": 4},
		"include_document_start":    {"include_document_start": true},
		"retain_line_breaks":        {"retain_line_breaks": true},
		"retain_line_breaks_single": {"retain_line_breaks_single": true},
		"indentless_arrays":         {"indentless_arrays": true},
		"drop_merge_tag":            {"drop_merge_tag": true},
		"pad_line_comments 2":       {"pad_line_comments": 2},
		"preserve_comment_indents":  {"preserve_comment_indents": true},
		"trim_trailing_whitespace":  {"trim_trailing_whitespace": true},
		"eof_newline":               {"eof_newline": true},
		"array_indent 2":            {"array_indent": 2},
		"indent_root_array":         {"indent_root_array": true},
		"max_line_length 40":        {"max_line_length": 40},
		"scan_folded_as_literal":    {"scan_folded_as_literal": true},
		"force_array_style flow":    {"force_array_style": "flow"},
		"force_array_style block":   {"force_array_style": "block"},
		"force_quote_style single":  {"force_quote_style": "single"},
		"force_quote_style double":  {"force_quote_style": "double"},
		"line_ending crlf":          {"line_ending": "crlf"},
	}
}

// TestContractFormatPreservesTheDocument: for every configuration and
// every corpus input the oracle parses, the formatted bytes parse, decode
// to the same documents as the input, and format to themselves.
func TestContractFormatPreservesTheDocument(t *testing.T) {
	t.Parallel()

	for cname, config := range configurations() {
		t.Run(cname, func(t *testing.T) {
			t.Parallel()

			f := formatter(t, config)

			for iname, input := range judge.Shapes() {
				before, err := judge.ReadAsNodes([]byte(input))
				if err != nil {
					continue // not the oracle's YAML: the fuzzer's territory
				}

				out, err := f.Format([]byte(input))
				if err != nil {
					t.Errorf("%s: Format: %v", iname, err)

					continue
				}

				after, err := judge.ReadAsNodes(out)
				if err != nil {
					t.Errorf("%s: the output does not parse: %v\n%s", iname, err, out)

					continue
				}

				if before != after {
					t.Errorf(
						"%s: the documents changed\ninput:\n%s\noutput:\n%s\nbefore %s\nafter  %s",
						iname,
						input,
						out,
						before,
						after,
					)
				}

				if problem := judge.SameValues([]byte(input), out); problem != "" {
					t.Errorf("%s: %s\ninput:\n%s\noutput:\n%s", iname, problem, input, out)
				}

				again, err := f.Format(out)
				if err != nil {
					t.Errorf("%s: a second Format: %v", iname, err)
				} else if !bytes.Equal(again, out) {
					t.Errorf("%s: not idempotent\nfirst:\n%s\nsecond:\n%s", iname, out, again)
				}
			}
		})
	}
}

// seedsTheOracleRefuses are the seeds the formatter's parser takes and the
// oracle does not: with nothing to compare, each is held to idempotence.
func seedsTheOracleRefuses() map[string]string {
	return map[string]string{
		// `{? #\r}#`: a comment is set off by white space (YAML 1.2.2, 6.6).
		"fuzz-comment-inside-a-flow-mapping-and-after": "found a comment without preceding whitespace",
		// `&0\n--- *0`: an alias reaches no anchor of another document (7.1).
		"fuzz-anchored-empty-node-referenced-from-the-next-document": "unknown anchor",
		// `{[#\n]}`: a comment is set off by white space (6.6).
		"fuzz-comment-inside-an-empty-sequence-that-is-a-flow-key": "found a comment without preceding whitespace",
	}
}

// seedsTheOracleMisreads are the seeds whose input the oracle reads as the
// specification does not, so its two readings differ where the documents do
// not: each is held to an output the oracle parses, and to idempotence.
func seedsTheOracleMisreads() map[string]struct{} {
	return map[string]struct{}{
		// "|\na\n---\nb\n": the oracle takes the marker for content of the
		// scalar; a marker ends the document (YAML 1.2.2, 9.1.2).
		"fuzz-marker-after-a-document-literal-at-column-zero": {},
	}
}

// TestContractSeedsStayFixed: every seed under testdata/fuzz/FuzzFormat is a
// shape the formatter once wrote wrong and now writes right; each is judged
// whole here, decode equality and idempotence, with none of the holds the
// fuzz target keeps for generated input. The seeds the oracle cannot judge
// are named, with the reason, and held to the formatter's own decoder; a
// name the oracle no longer needs fails.
func TestContractSeedsStayFixed(t *testing.T) {
	t.Parallel()

	formatter, err := (&basic.BasicFormatterFactory{}).NewFormatter(nil)
	if err != nil {
		t.Fatal(err)
	}

	seeds, err := filepath.Glob(filepath.Join("testdata", "fuzz", "FuzzFormat", "*"))
	if err != nil || len(seeds) == 0 {
		t.Fatalf("no seeds: %v", err)
	}

	for _, seed := range seeds {
		input := seedInput(t, seed)

		t.Run(filepath.Base(seed), func(t *testing.T) {
			t.Parallel()

			out, err := formatter.Format(input)
			if err != nil {
				t.Fatalf("Format: %v", err)
			}

			before, err := judge.ReadAsNodes(input)

			refusal, refused := seedsTheOracleRefuses()[filepath.Base(seed)]

			switch {
			case refused && (err == nil || !strings.Contains(err.Error(), refusal)):
				t.Fatalf("the oracle is expected to refuse the seed with %q, got: %v", refusal, err)
			case !refused && err != nil:
				t.Fatalf("the oracle does not parse the seed: %v", err)
			}

			if !refused {
				after, aerr := judge.ReadAsNodes(out)
				if aerr != nil {
					t.Fatalf("the output does not parse: %v\noutput: %q", aerr, out)
				}

				_, misread := seedsTheOracleMisreads()[filepath.Base(seed)]
				if same := before == after; same == misread {
					t.Fatalf("the oracle's readings are the same: %t, expected otherwise\noutput: %q", same, out)
				}

				if !misread {
					if problem := judge.SameValues(input, out); problem != "" {
						t.Fatalf("%s\noutput: %q", problem, out)
					}
				}
			} else {
				read, rerr := judge.ReadAsOwnNodes(input)

				written, werr := judge.ReadAsOwnNodes(out)
				if rerr != nil || werr != nil || read != written {
					t.Fatalf("the formatter's decoder reads the output otherwise: %v, %v\noutput: %q", rerr, werr, out)
				}
			}

			again, err := formatter.Format(out)
			if err != nil || !bytes.Equal(again, out) {
				t.Fatalf("not idempotent: %v\nfirst: %q\nsecond: %q", err, out, again)
			}
		})
	}
}

// seedInput reads a go test fuzz corpus file with one []byte argument.
func seedInput(t *testing.T, path string) []byte {
	t.Helper()

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 2 || lines[0] != "go test fuzz v1" || !strings.HasPrefix(lines[1], "[]byte(") ||
		!strings.HasSuffix(lines[1], ")") {
		t.Fatalf("%s: not a one-argument fuzz corpus file", path)
	}

	input, err := strconv.Unquote(strings.TrimSuffix(strings.TrimPrefix(lines[1], "[]byte("), ")"))
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}

	return []byte(input)
}

// FuzzFormat: whatever the bytes, Format returns or errs and never
// panics; when Format succeeds, the output parses and means the same, by
// the oracle where it parses the input and by the formatter's own decoder
// where it does not; Format is idempotent on its output.
func FuzzFormat(f *testing.F) {
	for _, in := range judge.Shapes() {
		f.Add([]byte(in))
	}

	for _, in := range judge.Seeds() {
		f.Add([]byte(in))
	}

	formatter, err := (&basic.BasicFormatterFactory{}).NewFormatter(nil)
	if err != nil {
		f.Fatal(err)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if problem := judge.Formatted(formatter.Format, input); problem != "" {
			t.Fatal(problem)
		}
	})
}
