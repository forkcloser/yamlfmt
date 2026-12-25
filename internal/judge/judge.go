// Package judge holds a formatter's output to its input: against an
// independent YAML parser as the oracle, what comes out parses, means what
// went in, and does not change when formatted again. Tests import it, and
// nothing else does.
package judge

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"

	own "github.com/forkcloser/yamlfmt/pkg/yaml"
)

// Decode is the oracle's reading of every document in the bytes, as
// plain Go values; an error is the oracle's.
func Decode(data []byte) ([]any, error) {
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

// ReadAsNodes is the oracle's reading of every document in the bytes, as
// plain nodes: a key that is a collection is a node, and no Go value, which
// the oracle refuses as a key.
func ReadAsNodes(data []byte) (string, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))

	return everyDocument(func(node *yaml.Node) error { return dec.Decode(node) }, oraclePlain)
}

// ReadAsOwnNodes is the reading of the formatter's own decoder, as plain
// nodes: the one reading there is of a document the oracle refuses.
func ReadAsOwnNodes(data []byte) (string, error) {
	dec := own.NewDecoder(bytes.NewReader(data))

	return everyDocument(func(node *own.Node) error { return dec.Decode(node) }, ownPlain)
}

// SameValues holds the output to the Go values the oracle reads from the
// input, where it reads any: it has none for a key that is a collection.
// Reading into Go values is what refuses a key that a mapping repeats,
// which the nodes do not show. An input whose null keys collide is held to
// nothing here. What is returned says what fails, and is empty when
// nothing does.
func SameValues(input, out []byte) string {
	before, refusal := Decode(input)
	if refusal != nil || nullKeysCollide(input) {
		return ""
	}

	after, err := Decode(out)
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

// A block scalar's header at the start of a line: the scalar is a document's
// own node, whose content may start at column 0.
var documentBlockScalar = regexp.MustCompile(
	`(?m)^[ \t]*(---[ \t]+)?([!&][^ \t\r\n]*[ \t]+)*[|>][-+0-9]*[ \t]*(#[^\r\n]*)?$`,
)

// A line break of YAML 1.1.
var lineBreak = regexp.MustCompile("\r\n|[\r\u0085\u2028\u2029]")

// A document marker at the start of a line.
var documentMarker = regexp.MustCompile(`(?m)^(---|\.{3})([ \t]|$)`)

// OracleMisreads reports an input the oracle reads as the specification does
// not, which a comparison of its two readings would blame on the formatter.
func OracleMisreads(input []byte) bool {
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

// Shapes is the inputs a formatter is held on under every configuration:
// the YAML shapes it meets.
func Shapes() map[string]string {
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
		"block scalar keys":   "? |\n  a\n  b\n: 1\n? !t >\n  c\n: 2\n? &k !t |-\n  d\n",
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

// Seeds is the inputs a fuzz target of a formatter starts from, besides
// Shapes: the shapes a formatter once wrote wrong.
func Seeds() []string {
	return []string{
		"",
		"\n",
		"---\n",
		"...\n",
		"- \n",
		"a: [\n",
		"a: {",
		"&a *a\n",
		"!!binary x\n",
		"%YAML 1.2\n---\na: 1\n",
		"%TAG ! !l-\n%TAG !! tag:e,1:\n%TAG !e! !l-e\n--- !e!x\n- !a b\n- !!c d\n- !<!e> f\n",
		"a: |\n",
		"\t\ta: 1\n",
		"a: 1\x00\n",
		"\xef\xbb\xbf\xef\xbb\xbfa: 1\nbc: 2\n",
		"\xfe\xff\xfe\xff\xfe\xff",
		"\xef\xbb\xbfa: 1\n",
		"\xff\xfea\x00:\x00 \x001\x00\n\x00",
		"a: \"\xef\xbb\xbfx\"\n",
		"? \n: a\nnull: b\n",
		"{: a, null: b}\n",
		"- .nan\n",
		"a: .NaN\n",
		".nan: 1\n",
		".nan: 1\n.NaN: 2\n",
		">\u2028...",
		">\u0085...",
		"|\u2029---\n",
		"? \n: a\n\"null\": b\n",
		"{: a, 'null': b}\n",
	}
}

// Formatted holds what format writes for input to the input, and says what
// fails, or nothing: when format succeeds, the output parses and means the
// same, by the oracle where it parses the input and by the formatter's own
// decoder where it does not, and format writes its output as it is. An
// input format refuses, and one the oracle misreads, are held to nothing.
func Formatted(format func([]byte) ([]byte, error), input []byte) string {
	out, err := format(input)
	if err != nil {
		return ""
	}

	if OracleMisreads(input) {
		return ""
	}

	// What the oracle refuses and the formatter reads is held to the
	// formatter's own decoder: it reads what is written as it read the
	// input.
	read := ReadAsNodes
	if _, refusal := ReadAsNodes(input); refusal != nil {
		read = ReadAsOwnNodes
	}

	before, err := read(input)
	if err != nil {
		return fmt.Sprintf("the input is formatted and does not parse: %v\ninput: %q\noutput: %q", err, input, out)
	}

	after, err := read(out)
	if err != nil {
		return fmt.Sprintf("the output does not parse: %v\ninput: %q\noutput: %q", err, input, out)
	}

	if before != after {
		return fmt.Sprintf("the documents changed\ninput: %q\noutput: %q", input, out)
	}

	if problem := SameValues(input, out); problem != "" {
		return fmt.Sprintf("%s\ninput: %q\noutput: %q", problem, input, out)
	}

	if os.Getenv("YAMLFMT_FUZZ_SKIP_IDEMPOTENCE") != "" {
		return ""
	}

	again, err := format(out)
	if err != nil || !bytes.Equal(again, out) {
		return fmt.Sprintf("not idempotent: %v\ninput: %q\nfirst: %q\nsecond: %q", err, input, out, again)
	}

	return ""
}
