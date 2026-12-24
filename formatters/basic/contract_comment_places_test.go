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

// knownPlacesFile lists the places that fail, one a line: what fails, the
// document, and the configurations it fails under, or for more than half
// of them "*" and those it does not fail under. A
// place that fails and is not listed fails the test, and so does a listed
// place that fails no more.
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
		"-\n  a\n- b\n",
		"-\n  a: b\n- c\n",
		"?\n  a\n:\n  b\n",
		"a:\n  b\nc: d\n",
		"a:\n  -\n    b\n",
		"- !t\n  a\n- b\n",
		"a: &x\n  b\nc: d\n",
		"? |\n  a\n: b\n",
		"{\n  a:\n  ,\n  b\n}\n",
		"a:\n  [\n  ]\nb: c\n",
		"%YAML 1.2\n---\na: b\n...\n%YAML 1.2\n---\nc: d\n",
		"-\n  -\n    a\n- b\n",
		"?\n  ?\n    a\n  :\n    b\n:\n  c\n",
		"---\n-\n  a\n- b\n",
		"- [[\n    a]]\n- [{\n    b: c}]\n",
		"? a\n:\n  |\n  b\n",
		"? a\n:\n  b\nc: d\n",
		"- k:\n    - a\n-\n  j: v\n",
		"- - - a\n-\n  - v\n",
		"? a\n:\n  [b]\n",
		"- ? a\n  :\n    [b, [c]]\n- d\n",
		"-\n  &x [a]\n- b\n",
		"? a\n:\n  !t\n  b: c\nd: e\n",
		"-\n  &x\n  - a\n- b\n",
		"a:\n  -\n    &x\n    b: c\n",
		"? [a, b]\n: |\n  c\nd: e\n",
		"? [a]\n: b\nc: d\n",
		"? a\n:\n  -\n    &x\n    b\n  - c\n",
		"? |\n  a\n: &x\n  - v\n",
		"? |\n  a\n:\n  &x\n  - v\nk: w\n",
		"a: [\n  [\n  ]\n]\n",
		"- [\n  ]\n- {\n  }\n- a\n",
		"? [\n  ]\n: a\n? {\n  }\n: b\n",
		"- k:\n    - a\n- [\n    b\n  ]\n",
		"[\n  a,\n  b: c\n]\n",
		"a: {\n  b: [\n  ],\n  c: {\n  }\n}\n",
		"--- |\n  a\n...\n",
		"---\n[a, b]\n",
		"---\n!t\na: b\n",
		"--- &x\n- a\n- b\n",
		"---\n...\n",
		"a\n...\n---\nb\n...\n",
		"%TAG !e! tag:e.com,2000:\n---\n!e!a b\n...\n",
		"a\n...\n...\n---\nb\n",
		"...\n---\na: b\n",
		"...\n- a\n...\n...\n",
		"{\n  a:,\n  b: c\n}\n",
		"[\n  a:,\n  b\n]\n",
		"a: {\n  b: c,\n  d:,\n}\ne: f\n",
		"[\n  [a]\n  ,\n  b: c\n  ,\n]\n",
		"[\n  [a: b]\n  ,\n  c\n]\n",
		"[\n  {a:}\n  ,\n  c\n]\n",
		"{\n  ? a\n  ,\n  b: c\n}\n",
		"{\n  a: b,\n  ?\n  : c\n}\n",
		"? [a]\n:\nc: d\n",
		"- ? [a]\n  : b\n- c\n",
		"k:\n  ? [a]\n  : b\nc: d\n",
		"? |\n  a\n: - b\nc: d\n",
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

// withACommentAtALineEnd is base with "#zz" at the end of a line and "#zy"
// on a line of its own before a line or after the last, at each column, or
// at the end of a later line.
func withACommentAtALineEnd(base string) []string {
	lines := strings.Split(strings.TrimSuffix(base, "\n"), "\n")

	var documents []string

	for first := range lines {
		ended := slices.Concat(lines[:first], []string{lines[first] + " #zz"}, lines[first+1:])

		for second := range len(lines) + 1 {
			for _, column := range commentColumns() {
				documents = append(documents, joined(ended[:second], ownLine(column, "#zy", false), ended[second:]))
			}
		}

		for second := first + 1; second < len(lines); second++ {
			documents = append(documents, joined(ended[:second], []string{ended[second] + " #zy"}, ended[second+1:]))
		}
	}

	return documents
}

// lexeme is a token of a text as the judge reads it, with no parser: a
// comment, a marker, a tag, anchor or alias, the header of a block scalar,
// a word, or an indicator. Quotes are none.
var lexeme = regexp.MustCompile(
	`#z[zy]|---|\.\.\.|[!&*][A-Za-z0-9!]*|[|>][-+0-9]*|[A-Za-z0-9%][A-Za-z0-9.]*|[-?:,\[\]{}]`,
)

// keyless is that the question mark before after has no key: no token but
// comments and a null stands between it and its value indicator, a comma or
// the end of its mapping.
func keyless(after []string) bool {
	for _, found := range after {
		if !strings.HasPrefix(found, "#z") && found != "null" {
			return found == ":" || found == "," || found == "}"
		}
	}

	return true
}

// trailing is that the comma before after is a trailing one: no token but
// comments stands between it and a closing bracket.
func trailing(after []string) bool {
	for _, found := range after {
		if !strings.HasPrefix(found, "#z") {
			return found == "]" || found == "}"
		}
	}

	return false
}

// standing is how the comment stands in the text: on a line of its own or
// at the end of a line, and after which token. A word is told by its text
// and its number among the words of that text; any other token by the word
// before it, its own text, and its number among the tokens of that text
// since that word: the formatter drops a question mark or a marker, and
// never a word. A comma or a value indicator is the token's it follows,
// since "a ," is written "a," and "? a" is written "a:"; a null is none,
// written as a word or as nothing, and so is the question mark of a key
// that is one to the comment at the end of its line: "? #c", ": b" is
// written "null: #c", "  b" as "? a #c", ": b" is written "a: #c", "  b",
// the comment on its key's line. To a comment on a line of its own a
// comma is a token all the same, but for a trailing one, which the
// formatter writes or not: the comment stands before the comma or after
// it, and a comma joins a line that ends in a comment, which keeps
// following its entry. The start marker that opens the text
// and the end marker that ends it, which the formatter writes or not, are
// tokens to the comment at the end of their line and none to one on a line
// of its own. At the end of a line after another comment, the token is
// that comment. Braced is that the formatter writes the document in more
// braces than it stands in, those around a pair of a flow sequence: a
// brace is then no token.
func standing(text, comment string, braced bool) (bool, string) {
	at := strings.Index(text, comment)
	if at < 0 {
		return false, ""
	}

	var (
		last, word string
		since      []string
		words      = map[string]int{}
	)

	own := strings.TrimSpace(text[strings.LastIndex(text[:at], "\n")+1:at]) == ""
	lexemes := lexeme.FindAllString(text, -1)

	for index, found := range lexeme.FindAllString(text[:at], -1) {
		last = found

		switch {
		case own && found == "," && !trailing(lexemes[index+1:]):
			since = append(since, found)
		case strings.HasPrefix(found, "#z"), found == "null", found == ",", found == ":":
		case !own && found == "?" && keyless(lexemes[index+1:]):
		case braced && (found == "{" || found == "}"):
		case found == "---", found == "...", strings.ContainsAny(found[:1], "-?[]{}!&*"):
			since = append(since, found)
		case strings.ContainsAny(found[:1], "|>"):
			since = append(since, found[:1])
		default:
			words[found]++
			word, since = found+"/"+strconv.Itoa(words[found]), nil
		}
	}

	if own {
		// The marker that opens the text, and the one that ends it.
		if word == "" && len(since) > 0 && since[0] == "---" {
			since = since[1:]
		}

		after := lexeme.FindAllString(text[at+len(comment):], -1)
		if last := len(since) - 1; last >= 0 && since[last] == "..." &&
			!slices.ContainsFunc(after, func(found string) bool { return !strings.HasPrefix(found, "#z") }) {
			since = since[:last]
		}
	}

	switch {
	case !own && strings.HasPrefix(last, "#z"):
		return false, "#"
	case len(since) == 0:
		return own, word
	}

	token := since[len(since)-1]
	number := 0

	for _, other := range since {
		if other == token {
			number++
		}
	}

	return own, word + " " + token + "/" + strconv.Itoa(number)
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
				// less its tag, anchor and the comment it ends with
				bare := strings.TrimRight(
					properties.ReplaceAllString(ended.ReplaceAllString(lines[before], ""), ""),
					" ",
				)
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

var (
	padding = regexp.MustCompile(`(\S) +#z`)
	ended   = regexp.MustCompile(` +#z[zy]$`)
)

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

// oracleNodes is the oracle's reading of every document in the bytes, less
// their %YAML directives, as nodes,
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

	// The oracle refuses a document that says it is YAML 1.2.
	dec := yaml.NewDecoder(bytes.NewReader(versionDirective.ReplaceAll(data, nil)))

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
// comments, which reads as other values than base. Styled is whether the
// configuration writes base in another style than it stands in, without
// the indicators it had: a comment is then held to no token, and one at
// the end of a line to no line.
func placeFailures(f interface {
	Format(input []byte) ([]byte, error)
}, base, document string, fixed, styled, braced bool,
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

	if !slices.Contains(failures, "lost") {
		for _, comment := range []string{"#zz", "#zy"} {
			ownBefore, tokenBefore := standing(document, comment, braced)
			own, token := standing(text, comment, braced)

			// In another style a comment on a line of its own still has one.
			if own != ownBefore && (!styled || ownBefore) || !styled && token != tokenBefore {
				failures = append(failures, "line")

				break
			}
		}
	}

	if len(failures) == 0 && fixed && atALevel(document) &&
		!slices.Equal(withoutEmptyLines(text), withoutEmptyLines(document)) {
		failures = append(failures, "moved")
	}

	return failures
}

// listed is the lines of knownPlacesFile for what was found to fail, each
// a configuration, what fails and the document.
func listed(found map[string]struct{}, configurations []string) []string {
	under := map[string][]string{}

	for failure := range found {
		name, place, _ := strings.Cut(failure, "\t")
		under[place] = append(under[place], name)
	}

	lines := make([]string, 0, len(under))

	for place, names := range under {
		slices.Sort(names)

		if len(names) > len(configurations)/2 {
			others := slices.DeleteFunc(slices.Clone(configurations), func(name string) bool {
				return slices.Contains(names, name)
			})
			names = append([]string{"*"}, others...)
		}

		lines = append(lines, place+"\t"+strings.Join(names, ","))
	}

	slices.Sort(lines)

	return lines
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
// written once, comments and content keep their order, a comment at the
// end of a line stays at the end of a line and one on a line of its own on
// a line of its own, each after the token it followed, and what is written
// is written the same again. Where force_array_style writes the document
// without comments in another style than no style does, a comment is held
// to no token, and only one on a line of its own to its line. Where the formatter writes the document
// without comments as it stands, and each comment is at the column of a
// collection open at its place, it writes the document with them as it
// stands too, but for empty lines. Under the race detector the documents
// with one comment are run, and those with two are not.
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

				f, plain := formatter(t, config), formatter(t, nil)
				_, forced := config["force_array_style"]

				for _, base := range placeBases() {
					if _, err := oracleNodes([]byte(base)); err != nil {
						t.Errorf("%q: the oracle: %v", base, err)
					}

					same, err := f.Format([]byte(base))
					fixed := err == nil && string(same) == base

					braced := err == nil && strings.Count(string(same), "{") != strings.Count(base, "{")
					styled := false

					if forced {
						unstyled, _ := plain.Format([]byte(base))
						styled = !bytes.Equal(unstyled, same)
					}

					seen := map[string]struct{}{}

					documents := withOneComment(base)

					// Those with two comments are nine in ten of the documents,
					// and under the detector cost more than the package's time.
					if !underDetector {
						documents = slices.Concat(documents, withTwoComments(base), withACommentAtALineEnd(base))
					}

					for _, document := range documents {
						if _, again := seen[document]; again {
							continue
						}

						seen[document] = struct{}{}

						for _, failure := range placeFailures(f, base, document, fixed, styled, braced) {
							lock.Lock()
							found[name+"\t"+failure+"\t"+strconv.Quote(document)] = struct{}{}
							lock.Unlock()
						}
					}
				}
			})
		}
	})

	failing := listed(found, slices.Sorted(maps.Keys(configurations())))

	if os.Getenv(updatePlaces) != "" {
		if underDetector {
			t.Fatal("the list is written without the race detector, which runs a part of the documents")
		}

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
		// A document with two comments is not run under the detector.
		if underDetector && strings.Contains(line, "#zy") {
			continue
		}

		if _, ok := slices.BinarySearch(failing, line); !ok {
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
