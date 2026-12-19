// What the formatter does with a comment wherever it stands: one comment,
// then two, at every place of small documents, under every configuration.

package basic_test

import (
	"bytes"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"go.yaml.in/yaml/v4"
)

// knownPlacesFile lists the places that fail, one a line: the
// configuration, what fails, the document. A place that fails and is not
// listed fails the test, and so does a listed place that fails no more.
const knownPlacesFile = "comment_places_known.txt"

// updatePlaces, when set in the environment, has the test write
// knownPlacesFile anew from what fails.
const updatePlaces = "YAMLFMT_UPDATE_PLACES"

// placeBases are the documents the comments are put in.
func placeBases() []string {
	return []string{
		"a: b\nc: d\n",
		"a:\n  b: c\n  d: e\nf: g\n",
		"- a\n- b\n",
		"a:\n  - b\n  - c\nd: e\n",
		"a:\n- b\n- c\nd: e\n",
		"- a: b\n  c: d\n- e: f\n",
		"- - a\n  - b\n- c\n",
		"a: [b, c]\nd: {e: f}\n",
		"a: [\n  b,\n  c\n]\nd: {\n  e: f\n}\n",
		"---\na: b\n---\nc: d\n",
		"---\na: b\n...\n",
		"a: |\n  b\nc: >-\n  d\ne: f\n",
		"a: !t b\nc: &x d\ne: *x\n",
		"a:\n  !t\n  b: c\nd: e\n",
		"a: !t\n  b: c\nd: e\n",
		"? a\n: b\n? - c\n: d\n",
		"? a: b\n: c\nd: e\n",
		"- a\n-\n- b\n",
		"a:\n  -\n  - b\nc: d\n",
		"a:\nb: c\n",
		"a: 'b'\nc: \"d\"\n",
		"%YAML 1.2\n---\na: b\n",
		"a:\n  b:\n    c: d\ne: f\n",
		"a:\n  b:\n    - c\n    - d\n",
		"[\n  a\n  ,\n  b\n]\n",
		"{\n  a\n  :\n  b\n  ,\n  c: d\n}\n",
		"- [\n    a,\n    [\n      b\n    ],\n    {\n      c: d\n    }\n  ]\n- e\n",
		"a: [\n]\nb: {\n}\nc: d\n",
		"[\n  !t\n  ,\n  &x\n  b\n  ,\n  ? c\n  : d\n]\n",
		"a: {\n  b: [\n    c\n  ],\n  d: e\n}\nf: g\n",
		"[\n  a\n  ,\n]\n",
		"a: {\n  b: c\n  ,\n}\nd: e\n",
		"- !t\n  - a\n- b\n",
		"&x\n- a\n- b\n",
		"---\n- a\n- b\n",
	}
}

// commentColumns are the columns a comment on a line of its own is put at.
func commentColumns() []int {
	return []int{0, 2, 4}
}

// ownLine is a comment on a line of its own, after an empty line or not.
func ownLine(column int, comment string, emptyBefore bool) []string {
	line := strings.Repeat(" ", column) + comment
	if emptyBefore {
		return []string{"", line}
	}

	return []string{line}
}

// joined is the lines as a document.
func joined(parts ...[]string) string {
	return strings.Join(slices.Concat(parts...), "\n") + "\n"
}

// withOneComment is base with "#zz" at every place: on a line of its own
// before each line and after the last, at each column, with and without an
// empty line before it and after it; at the end of each line; and last,
// with no line break after it.
func withOneComment(base string) []string {
	lines := strings.Split(strings.TrimSuffix(base, "\n"), "\n")

	var documents []string

	for at := range len(lines) + 1 {
		for _, column := range commentColumns() {
			for _, before := range []bool{false, true} {
				comment := ownLine(column, "#zz", before)
				documents = append(documents,
					joined(lines[:at], comment, lines[at:]),
					joined(lines[:at], comment, []string{""}, lines[at:]),
				)
			}
		}
	}

	for at := range lines {
		documents = append(documents, joined(lines[:at], []string{lines[at] + " #zz"}, lines[at+1:]))
	}

	return append(documents, base+"#zz")
}

// withTwoComments is base with "#zz" then "#zy", each on a line of its own
// before a line or after the last, at each column, after an empty line or
// not.
func withTwoComments(base string) []string {
	lines := strings.Split(strings.TrimSuffix(base, "\n"), "\n")

	var documents []string

	for first := range len(lines) + 1 {
		for second := first; second <= len(lines); second++ {
			for _, one := range ownLines("#zz") {
				for _, two := range ownLines("#zy") {
					documents = append(documents, joined(lines[:first], one, lines[first:second], two, lines[second:]))
				}
			}
		}
	}

	return documents
}

// ownLines is the comment at each column, after an empty line and not.
func ownLines(comment string) [][]string {
	var all [][]string

	for _, column := range commentColumns() {
		all = append(all, ownLine(column, comment, false), ownLine(column, comment, true))
	}

	return all
}

func indentOf(line string) int {
	return len(line) - len(strings.TrimLeft(line, " "))
}

var blockKey = regexp.MustCompile(`^[^#\[{'"]*:( |$)`)

// levelOf is the column of the innermost block collection the line's
// content is an entry of.
func levelOf(line string) int {
	column, dash := indentOf(line), -1
	rest := strings.TrimLeft(line, " ")

	for strings.HasPrefix(rest, "- ") {
		dash, column, rest = column, column+2, rest[2:]
	}

	if dash < 0 || blockKey.MatchString(rest) || strings.HasPrefix(rest, "? ") || strings.HasPrefix(rest, ": ") {
		return column
	}

	return dash
}

func isComment(line string) bool {
	return strings.HasPrefix(strings.TrimLeft(line, " "), "#z")
}

func isContent(line string) bool {
	return strings.TrimSpace(line) != "" && !isComment(line)
}

// atALevel is whether every comment on a line of its own stands at the
// column of a collection that is open there: under a key whose value
// starts on a later line, or a dash or a question mark whose node does,
// the column of that value or node; anywhere else, a column
// from that of the content after it to that of the collection the content
// before it is in, and no deeper than a comment between that content and it.
func atALevel(document string) bool {
	lines := strings.Split(strings.TrimSuffix(document, "\n"), "\n")

	for at, line := range lines {
		if !isComment(line) {
			continue
		}

		low, high, underKey := 0, 0, false

		// closed is the column of the comment before it that stands the
		// least deep: the collections past it have ended.
		closed := -1

		for before := at - 1; before >= 0; before-- {
			if isContent(lines[before]) {
				high = levelOf(lines[before])
				// A dash or a question mark whose node starts on a later
				// line awaits it as a key does its value.
				bare := strings.TrimRight(properties.ReplaceAllString(lines[before], ""), " ")
				underKey = strings.HasSuffix(bare, ":") || strings.HasSuffix(bare, "-") || strings.HasSuffix(bare, "?")

				break
			}

			if isComment(lines[before]) && (closed < 0 || indentOf(lines[before]) < closed) {
				closed = indentOf(lines[before])
			}
		}

		if closed >= 0 {
			high = min(high, closed)
		}

		if after := slices.IndexFunc(lines[at+1:], isContent); after >= 0 {
			low = indentOf(lines[at+1+after])
		}

		column := indentOf(line)

		if underKey && low > high {
			if column != low {
				return false
			}

			continue
		}

		if column%2 != 0 || column < min(low, high) || column > max(low, high) {
			return false
		}
	}

	return true
}

var padding = regexp.MustCompile(`(\S) +#z`)

// withoutEmptyLines is the text's lines that are not empty, a comment at
// the end of a line one space after the content: how far it is written is
// an option's.
func withoutEmptyLines(text string) []string {
	text = padding.ReplaceAllString(text, "$1 #z")

	return slices.DeleteFunc(strings.Split(text, "\n"), func(line string) bool {
		return strings.TrimSpace(line) == ""
	})
}

var (
	properties = regexp.MustCompile(`[!&][A-Za-z0-9]*`)
	word       = regexp.MustCompile(`#z[zy]|[A-Za-z0-9][A-Za-z0-9.]*`)
)

// words is the comments and the words of the content in the order they are
// written, less quotes, tags and anchors: a tag or an anchor on a line of
// its own is written on its key's line. Less the nulls too: one written as
// nothing in a block collection is a word in a flow one.
func words(text string) []string {
	text = strings.NewReplacer("'", "", `"`, "").Replace(text)

	return slices.DeleteFunc(word.FindAllString(properties.ReplaceAllString(text, ""), -1), func(found string) bool {
		return found == "null"
	})
}

// oracleNodes is the oracle's reading of every document in the bytes as nodes,
// each one's kind, tag, value and anchor, without its comments, its style
// or its place: a key that is a collection is a node, and no Go value.
func oracleNodes(data []byte) (string, error) {
	var (
		text  strings.Builder
		write func(node *yaml.Node)
	)

	write = func(node *yaml.Node) {
		text.WriteString(strconv.Itoa(int(node.Kind)))
		text.WriteString(strconv.Quote(node.ShortTag()))

		// A null is written as nothing, or as a word.
		if node.ShortTag() != "!!null" {
			text.WriteString(strconv.Quote(node.Value))
		}

		text.WriteString(strconv.Quote(node.Anchor))
		text.WriteString("(")

		for _, child := range node.Content {
			write(child)
		}

		text.WriteString(")")
	}

	dec := yaml.NewDecoder(bytes.NewReader(data))

	for {
		var document yaml.Node

		err := dec.Decode(&document)
		if errors.Is(err, io.EOF) {
			return text.String(), nil
		}

		if err != nil {
			return "", err
		}

		write(&document)
	}
}

// placeFailures is what fails of the document, base with comments in it,
// when f formats it; nothing for a document where the comments are no
// comments, which reads as other values than base.
func placeFailures(f interface {
	Format(input []byte) ([]byte, error)
}, base, document string, fixed bool,
) []string {
	want, err := oracleNodes([]byte(base))
	if err != nil {
		return nil
	}

	read, err := oracleNodes([]byte(document))
	if err != nil || read != want {
		return nil
	}

	out, err := f.Format([]byte(document))
	if err != nil {
		return []string{"refused"}
	}

	var failures []string

	read, err = oracleNodes(out)
	if err != nil || read != want {
		failures = append(failures, "value")
	}

	text := string(out)

	switch {
	case strings.Count(text, "#zz") != 1 || strings.Count(text, "#zy") != strings.Count(document, "#zy"):
		failures = append(failures, "lost")
	case !slices.Equal(words(text), words(document)):
		failures = append(failures, "order")
	}

	if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
		failures = append(failures, "unstable")
	}

	if len(failures) == 0 && fixed && atALevel(document) &&
		!slices.Equal(withoutEmptyLines(text), withoutEmptyLines(document)) {
		failures = append(failures, "moved")
	}

	return failures
}

// knownPlaces is the lines of knownPlacesFile.
func knownPlaces(t *testing.T) map[string]struct{} {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", knownPlacesFile))
	if err != nil {
		t.Fatal(err)
	}

	known := map[string]struct{}{}

	for line := range strings.SplitSeq(string(data), "\n") {
		if line != "" {
			known[line] = struct{}{}
		}
	}

	return known
}

// TestContractACommentStaysWhereItStands: with one comment at every place
// of a document, and with two, under every configuration, the formatter
// writes the document: the values are those it read, each comment is
// written once, comments and content keep their order, and what is written
// is written the same again. Where the formatter writes the document
// without comments as it stands, and each comment is at the column of a
// collection open at its place, it writes the document with them as it
// stands too, but for empty lines.
//
//nolint:tparallel // the group is not run beside its parent: it must end before the list is compared
func TestContractACommentStaysWhereItStands(t *testing.T) {
	t.Parallel()

	var (
		lock  sync.Mutex
		found = map[string]struct{}{}
	)

	// Run returns when the configurations, run together, have all ended.
	t.Run("places", func(t *testing.T) {
		for name, config := range configurations() {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				f := formatter(t, config)

				for _, base := range placeBases() {
					same, err := f.Format([]byte(base))
					fixed := err == nil && string(same) == base

					seen := map[string]struct{}{}

					for _, document := range slices.Concat(withOneComment(base), withTwoComments(base)) {
						if _, again := seen[document]; again {
							continue
						}

						seen[document] = struct{}{}

						for _, failure := range placeFailures(f, base, document, fixed) {
							lock.Lock()
							found[name+"\t"+failure+"\t"+strconv.Quote(document)] = struct{}{}
							lock.Unlock()
						}
					}
				}
			})
		}
	})

	failing := slices.Sorted(maps.Keys(found))

	if os.Getenv(updatePlaces) != "" {
		err := os.WriteFile(filepath.Join("testdata", knownPlacesFile), []byte(strings.Join(failing, "\n")+"\n"), 0o600)
		if err != nil {
			t.Fatal(err)
		}

		return
	}

	known := knownPlaces(t)

	var unlisted, mended []string

	for _, line := range failing {
		if _, ok := known[line]; !ok {
			unlisted = append(unlisted, line)
		}
	}

	for line := range known {
		if _, ok := found[line]; !ok {
			mended = append(mended, line)
		}
	}

	slices.Sort(mended)

	const shown = 20

	if len(unlisted) > 0 {
		t.Errorf("%d places fail and are not in testdata/%s; the first:\n%s",
			len(unlisted), knownPlacesFile, strings.Join(unlisted[:min(len(unlisted), shown)], "\n"))
	}

	if len(mended) > 0 {
		t.Errorf("%d places are in testdata/%s and fail no more; the first:\n%s",
			len(mended), knownPlacesFile, strings.Join(mended[:min(len(mended), shown)], "\n"))
	}
}
