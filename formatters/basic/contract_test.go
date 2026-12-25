// The basic formatter's contract from the outside, against an independent
// YAML parser as the oracle: what comes out parses, means what went in, and
// does not change when formatted again.
package basic_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"

	"github.com/forkcloser/yamlfmt"
	"github.com/forkcloser/yamlfmt/formatters/basic"
	own "github.com/forkcloser/yamlfmt/pkg/yaml"
)

// decode is the oracle's reading of every document in the bytes, as
// plain Go values; an error is the oracle's.
func decode(data []byte) ([]any, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))

	var docs []any

	for {
		var v any

		err := dec.Decode(&v)
		if err != nil {
			if err.Error() == "EOF" {
				return docs, nil
			}

			return nil, err
		}

		docs = append(docs, v)
	}
}

// plain is a node less its comments, its style and its place: its kind,
// tag, value and anchor, an alias by the anchor it names.
type plain struct {
	kind               int
	tag, value, anchor string
	content            []plain
}

func (node plain) write(text *strings.Builder) {
	text.WriteString(strconv.Itoa(node.kind))
	text.WriteString(strconv.Quote(node.tag))

	// A null is written as nothing, or as a word.
	if node.tag != "!!null" {
		text.WriteString(strconv.Quote(node.value))
	}

	text.WriteString(strconv.Quote(node.anchor))
	text.WriteString("(")

	for _, child := range node.content {
		child.write(text)
	}

	text.WriteString(")")
}

func oraclePlain(node *yaml.Node) plain {
	content := make([]plain, len(node.Content))
	for index, child := range node.Content {
		content[index] = oraclePlain(child)
	}

	return plain{int(node.Kind), node.ShortTag(), node.Value, node.Anchor, content}
}

func ownPlain(node *own.Node) plain {
	content := make([]plain, len(node.Content))
	for index, child := range node.Content {
		content[index] = ownPlain(child)
	}

	return plain{int(node.Kind), node.ShortTag(), node.Value, node.Anchor, content}
}

// everyDocument is every document that next reads, as plain nodes in a text.
func everyDocument[N any](next func(*N) error, plainOf func(*N) plain) (string, error) {
	var text strings.Builder

	for {
		var document N

		err := next(&document)
		if errors.Is(err, io.EOF) {
			return text.String(), nil
		}

		if err != nil {
			return "", err
		}

		plainOf(&document).write(&text)
	}
}

// readAsNodes is the oracle's reading of every document in the bytes, as
// plain nodes: a key that is a collection is a node, and no Go value, which
// the oracle refuses as a key.
func readAsNodes(data []byte) (string, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))

	return everyDocument(func(node *yaml.Node) error { return dec.Decode(node) }, oraclePlain)
}

// readAsOwnNodes is the reading of the formatter's own decoder, as plain
// nodes: the one reading there is of a document the oracle refuses.
func readAsOwnNodes(data []byte) (string, error) {
	dec := own.NewDecoder(bytes.NewReader(data))

	return everyDocument(func(node *own.Node) error { return dec.Decode(node) }, ownPlain)
}

// sameValues holds the output to the Go values the oracle reads from the
// input, where it reads any: it has none for a key that is a collection.
// Reading into Go values is what refuses a key that a mapping repeats,
// which the nodes do not show. An input whose null keys collide is held to
// nothing here. What is returned says what fails, and is empty when
// nothing does.
func sameValues(input, out []byte) string {
	before, refusal := decode(input)
	if refusal != nil || nullKeysCollide(input) {
		return ""
	}

	after, err := decode(out)
	if err != nil {
		return fmt.Sprintf("the output does not load: %v", err)
	}

	if !reflect.DeepEqual(numbered(before), numbered(after)) {
		return fmt.Sprintf("the values changed\nbefore %#v\nafter  %#v", before, after)
	}

	return ""
}

// notANumber stands for a NaN, which is equal to nothing, itself included.
type notANumber struct{}

// numbered is the value with every NaN in it replaced by notANumber, so
// that two readings of one NaN compare equal.
func numbered(value any) any {
	switch value := value.(type) {
	case float64:
		if value != value {
			return notANumber{}
		}
	case []any:
		list := make([]any, len(value))
		for index, element := range value {
			list[index] = numbered(element)
		}

		return list
	case map[string]any:
		pairs := make(map[string]any, len(value))
		for key, element := range value {
			pairs[key] = numbered(element)
		}

		return pairs
	case map[any]any:
		// Two NaN keys are two entries: their values are kept as a list,
		// in an order of its own, under the one key that stands for them.
		var (
			pairs = make(map[any]any, len(value))
			nans  []string
		)

		for key, element := range value {
			if number, is := key.(float64); is && number != number {
				nans = append(nans, fmt.Sprintf("%#v", numbered(element)))

				continue
			}

			pairs[key] = numbered(element)
		}

		if len(nans) > 0 {
			slices.Sort(nans)
			pairs[notANumber{}] = nans
		}

		return pairs
	}

	return value
}

// nullKeysCollide is whether a mapping in the bytes has keys the oracle's
// Go reading cannot be held to. It tells two keys apart by their spelling
// alone, and the formatter writes an empty key as the word null. Two null
// keys, however spelled, are one key twice, which the oracle takes when
// the spellings differ: no document (YAML 1.2.2, 3.2.1.1). An empty key
// beside a string spelled null is two keys, which the oracle takes for
// one once the empty key is written as the word.
func nullKeysCollide(data []byte) bool {
	var collide func(node *yaml.Node) bool

	collide = func(node *yaml.Node) bool {
		var (
			nulls       int
			empty, word bool
		)

		for index, child := range node.Content {
			if node.Kind == yaml.MappingNode && index%2 == 0 && child.Kind == yaml.ScalarNode {
				null := child.ShortTag() == "!!null"
				if null {
					nulls++
				}

				empty = empty || null && child.Value == ""
				word = word || !null && child.Value == "null"
			}

			if collide(child) {
				return true
			}
		}

		return nulls > 1 || empty && word
	}

	dec := yaml.NewDecoder(bytes.NewReader(data))

	for {
		var document yaml.Node

		if err := dec.Decode(&document); err != nil {
			return false
		}

		if collide(&document) {
			return true
		}
	}
}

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

// corpus is the inputs every configuration is held on: the YAML shapes a
// formatter meets.
func corpus() map[string]string {
	return map[string]string{
		"flat map":            "a: 1\nb: two\nc: 3.5\nd: true\ne: null\n",
		"nested":              "a:\n  b:\n    c: [1, 2, 3]\n    d: {x: 1, y: 2}\n  e:\n    - one\n    - two\n",
		"root sequence":       "- a\n- b:\n    c: d\n- - nested\n  - seq\n",
		"comments":            "# head\na: 1 # trailing\n# between\nb:\n  # inner\n  c: 2\n",
		"anchors":             "base: &base\n  k: v\nderived:\n  <<: *base\n  extra: 1\nref: *base\n",
		"literal keep":        "text: |+\n  line one\n  line two\n\n\nafter: 1\n",
		"literal strip":       "text: |-\n  line one\n  line two\nafter: 1\n",
		"literal clip":        "text: |\n  line one\n  line two\nafter: 1\n",
		"folded":              "text: >\n  folded\n  text\n\n  paragraph\nafter: 1\n",
		"quoted":              "a: 'single ''quoted'''\nb: \"double \\\"quoted\\\" \\n escaped\"\nc: \"123\"\nd: 'true'\n",
		"special keys":        "\"a b\": 1\n? [complex, key]\n: value\n'with: colon': 2\n\"\": empty\n",
		"foot before a key":   "x: 1\n# c\n\n[a]: c\ny: 2\n",
		"multi document":      "a: 1\n---\nb: 2\n---\n- c\n",
		"document markers":    "---\na: 1\n...\n---\nb: 2\n",
		"end marker comments": "a: 1\n# b\n... # c\n# d\n\n# e\n... # f\n---\nb: 2\n... # g\n",
		"bare documents":      "... # a\nb: 1\n...\n# c\n- d\n...\n...\ne\n",
		"empty values":        "a:\nb: ''\nc: []\nd: {}\n",
		"long line":           "key: " + strings.Repeat("word ", 40) + "\n",
		"trailing spaces":     "a: 1   \nb:   \n  c: 2  \n",
		"tabs in scalars":     "a: \"tab\\there\"\n",
		"unicode":             "\u540d\u524d: \u5024\nemoji: \"\U0001f642\"\n",
		"numbers":             "a: 0x1f\nb: 1e3\nc: .inf\nd: -0\ne: 012\nf: 1_000\n",
		"timestamps":          "t: 2001-12-14t21:59:43.10-05:00\nd: 2002-12-14\n",
		"tags":                "a: !!str 123\nb: !!int \"42\"\nc: !custom x\n",
		"windows line ending": "a: 1\r\nb:\r\n  c: 2\r\n",
		"indentless":          "a:\n- 1\n- 2\nb:\n  - 3\n",
		"deep":                strings.Repeat("k:\n  ", 20) + "v: 1\n",
		"no final newline":    "a: 1",
		"only comment":        "# nothing else\n",
		"lines of blanks":     "a: 1\n\t\nb:\n  - c\n \t\n  - d\n\t# e\n  \nf: x\n\t\n",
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

			for iname, input := range corpus() {
				before, err := readAsNodes([]byte(input))
				if err != nil {
					continue // not the oracle's YAML: the fuzzer's territory
				}

				out, err := f.Format([]byte(input))
				if err != nil {
					t.Errorf("%s: Format: %v", iname, err)

					continue
				}

				after, err := readAsNodes(out)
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

				if problem := sameValues([]byte(input), out); problem != "" {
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

			before, err := readAsNodes(input)

			refusal, refused := seedsTheOracleRefuses()[filepath.Base(seed)]

			switch {
			case refused && (err == nil || !strings.Contains(err.Error(), refusal)):
				t.Fatalf("the oracle is expected to refuse the seed with %q, got: %v", refusal, err)
			case !refused && err != nil:
				t.Fatalf("the oracle does not parse the seed: %v", err)
			}

			if !refused {
				after, aerr := readAsNodes(out)
				if aerr != nil {
					t.Fatalf("the output does not parse: %v\noutput: %q", aerr, out)
				}

				_, misread := seedsTheOracleMisreads()[filepath.Base(seed)]
				if same := before == after; same == misread {
					t.Fatalf("the oracle's readings are the same: %t, expected otherwise\noutput: %q", same, out)
				}

				if !misread {
					if problem := sameValues(input, out); problem != "" {
						t.Fatalf("%s\noutput: %q", problem, out)
					}
				}
			} else {
				read, rerr := readAsOwnNodes(input)

				written, werr := readAsOwnNodes(out)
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

// A block scalar's header at the start of a line: the scalar is a document's
// own node, whose content may start at column 0.
var documentBlockScalar = regexp.MustCompile(
	`(?m)^[ \t]*(---[ \t]+)?([!&][^ \t\r\n]*[ \t]+)*[|>][-+0-9]*[ \t]*(#[^\r\n]*)?$`,
)

// A line break of YAML 1.1.
var lineBreak = regexp.MustCompile("\r\n|[\r\u0085\u2028\u2029]")

// A document marker at the start of a line.
var documentMarker = regexp.MustCompile(`(?m)^(---|\.{3})([ \t]|$)`)

// oracleMisreads reports an input the oracle reads as the specification does
// not, which a comparison of its two readings would blame on the formatter.
func oracleMisreads(input []byte) bool {
	// A marker after a document's own block scalar whose content is at
	// column 0: the oracle takes the marker as content, where it ends the
	// document (YAML 1.2.2, 9.1.2). Both end a line where YAML 1.1 does,
	// at a next line, a line separator or a paragraph separator too.
	normal := lineBreak.ReplaceAll(input, []byte("\n"))

	header := documentBlockScalar.FindIndex(normal)
	if len(header) == 2 && documentMarker.Match(normal[header[1]:]) {
		return true
	}

	// A byte order mark after the stream's own. The parser skips it where it
	// starts a document and refuses it elsewhere outside a quoted scalar;
	// the oracle reads it as content, and after one that follows the
	// stream's own skips a character of every line.
	for _, mark := range []string{"\xff\xfe", "\xfe\xff"} {
		if units, found := bytes.CutPrefix(input, []byte(mark)); found {
			for ; len(units) >= 2; units = units[2:] {
				if string(units[:2]) == mark {
					return true
				}
			}

			return false
		}
	}

	return bytes.Contains(bytes.TrimPrefix(input, []byte("\xef\xbb\xbf")), []byte("\xef\xbb\xbf"))
}

// FuzzFormat: whatever the bytes, Format returns or errs and never
// panics; when Format succeeds, the output parses and means the same, by
// the oracle where it parses the input and by the formatter's own decoder
// where it does not; Format is idempotent on its output.
func FuzzFormat(f *testing.F) {
	for _, in := range corpus() {
		f.Add([]byte(in))
	}

	for _, in := range []string{"", "\n", "---\n", "...\n", "- \n", "a: [\n", "a: {", "&a *a\n", "!!binary x\n", "%YAML 1.2\n---\na: 1\n", "%TAG ! !l-\n%TAG !! tag:e,1:\n%TAG !e! !l-e\n--- !e!x\n- !a b\n- !!c d\n- !<!e> f\n", "a: |\n", "\t\ta: 1\n", "a: 1\x00\n", "\xef\xbb\xbf\xef\xbb\xbfa: 1\nbc: 2\n", "\xfe\xff\xfe\xff\xfe\xff", "\xef\xbb\xbfa: 1\n", "\xff\xfea\x00:\x00 \x001\x00\n\x00", "a: \"\xef\xbb\xbfx\"\n", "? \n: a\nnull: b\n", "{: a, null: b}\n", "- .nan\n", "a: .NaN\n", ".nan: 1\n", ".nan: 1\n.NaN: 2\n", ">\u2028...", ">\u0085...", "|\u2029---\n", "? \n: a\n\"null\": b\n", "{: a, 'null': b}\n"} {
		f.Add([]byte(in))
	}

	formatter, err := (&basic.BasicFormatterFactory{}).NewFormatter(nil)
	if err != nil {
		f.Fatal(err)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		out, err := formatter.Format(input)
		if err != nil {
			return
		}

		if oracleMisreads(input) {
			return
		}

		// What the oracle refuses and the formatter reads is held to the
		// formatter's own decoder: it reads what is written as it read the
		// input.
		read := readAsNodes
		if _, refusal := readAsNodes(input); refusal != nil {
			read = readAsOwnNodes
		}

		before, err := read(input)
		if err != nil {
			t.Fatalf("the input is formatted and does not parse: %v\ninput: %q\noutput: %q", err, input, out)
		}

		after, err := read(out)
		if err != nil {
			t.Fatalf("the output does not parse: %v\ninput: %q\noutput: %q", err, input, out)
		}

		if before != after {
			t.Fatalf("the documents changed\ninput: %q\noutput: %q", input, out)
		}

		if problem := sameValues(input, out); problem != "" {
			t.Fatalf("%s\ninput: %q\noutput: %q", problem, input, out)
		}

		if os.Getenv("YAMLFMT_FUZZ_SKIP_IDEMPOTENCE") != "" {
			return
		}

		again, err := formatter.Format(out)
		if err != nil || !bytes.Equal(again, out) {
			t.Fatalf("not idempotent: %v\ninput: %q\nfirst: %q\nsecond: %q", err, input, out, again)
		}
	})
}
