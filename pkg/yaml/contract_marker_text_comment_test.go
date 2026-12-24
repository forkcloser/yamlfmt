// A comment whose text is a document marker, on the nodes the encoder
// writes.

package yaml_test

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractACommentThatReadsAsAMarkerIsWrittenAsAComment: a comment line
// that holds a marker as text, with its "#" or without, is a comment
// wherever a document holds it, head, line, foot or end comment, of a
// first document or a second: it is written as one, the stream reads back
// as the same documents with the same values, and is written the same
// again. Only an EndMarkerLine line is written as a marker.
func TestContractACommentThatReadsAsAMarkerIsWrittenAsAComment(t *testing.T) {
	t.Parallel()

	texts := []string{"...", "... x", "... x: y", "... #c", "--- a", "# ...", "# ... x", "# ... x: y", "# --- a"}

	set := map[string]func(*yaml.Node, string){
		"head": func(n *yaml.Node, c string) { n.HeadComment = c },
		"line": func(n *yaml.Node, c string) { n.LineComment = c },
		"foot": func(n *yaml.Node, c string) { n.FootComment = c },
		"end":  func(n *yaml.Node, c string) { n.EndComment = c },
		"end2": func(n *yaml.Node, c string) { n.EndComment = "#e\n" + c },
	}

	for _, text := range texts {
		for place, f := range set {
			for second := range 2 {
				documents := []*yaml.Node{markerTextDocument("a"), markerTextDocument("b")}
				f(documents[second], text)

				one := encodeMarkerText(t, documents)
				if !strings.Contains(one, "# "+strings.TrimPrefix(text, "# ")) {
					t.Errorf(
						"%q as the %s comment of document %d was written as %q, not as a comment",
						text,
						place,
						second,
						one,
					)

					continue
				}

				read := decodeMarkerText(t, one)
				if len(read) != 2 || read[0].Content[0].Value != "a" || read[1].Content[0].Value != "b" {
					t.Errorf(
						"%q as the %s comment of document %d: %q reads back as %d documents",
						text,
						place,
						second,
						one,
						len(read),
					)

					continue
				}

				if two := encodeMarkerText(t, read); two != one {
					t.Errorf(
						"%q as the %s comment of document %d: %q is written again as %q",
						text,
						place,
						second,
						one,
						two,
					)
				}
			}
		}
	}
}

// TestContractAnEndMarkerLineIsWrittenAsAMarker: an EndMarkerLine line of a
// document's head or end comment is written as the marker, with what
// followed it, and reads back as the same line.
func TestContractAnEndMarkerLineIsWrittenAsAMarker(t *testing.T) {
	t.Parallel()

	first := markerTextDocument("a")
	first.HeadComment = yaml.EndMarkerLine + "  #x"
	first.EndComment = "#e\n" + yaml.EndMarkerLine + " #f\n" + yaml.EndMarkerLine

	out := encodeMarkerText(t, []*yaml.Node{first, markerTextDocument("b")})

	const want = "... #x\na\n... #e\n... #f\n...\n---\nb\n"
	if out != want {
		t.Fatalf("written as %q, want %q", out, want)
	}

	read := decodeMarkerText(t, out)
	if len(read) != 2 {
		t.Fatalf("%q reads back as %d documents, want 2", out, len(read))
	}

	if read[0].HeadComment != yaml.EndMarkerLine+" #x" ||
		read[0].EndComment != "#e\n"+yaml.EndMarkerLine+" #f\n"+yaml.EndMarkerLine {
		t.Errorf("%q reads back with the head %q and the end %q", out, read[0].HeadComment, read[0].EndComment)
	}
}

// TestContractAnEndMarkerLineThatHoldsTextIsWrittenAsAComment: an
// EndMarkerLine line with anything after the marker but blanks and a
// comment is written as a comment, wherever it stands: as a marker its
// text would be read as content. The stream reads back as the same
// documents with the same values, and is written the same again.
func TestContractAnEndMarkerLineThatHoldsTextIsWrittenAsAComment(t *testing.T) {
	t.Parallel()

	rests := []string{"x", " x", " {x: y}", " x: y", "#c", "\tx #c", " - x"}

	set := map[string]func(*yaml.Node, string){
		"head": func(n *yaml.Node, c string) { n.HeadComment = c },
		"end":  func(n *yaml.Node, c string) { n.EndComment = c },
		"end2": func(n *yaml.Node, c string) { n.EndComment = "#e\n" + c },
	}

	for _, rest := range rests {
		for place, f := range set {
			for second := range 2 {
				documents := []*yaml.Node{markerTextDocument("a"), markerTextDocument("b")}
				f(documents[second], yaml.EndMarkerLine+rest)

				one := encodeMarkerText(t, documents)
				if !strings.Contains(one, "# ..."+rest) {
					t.Errorf(
						"a marker line with %q as the %s comment of document %d was written as %q, not as a comment",
						rest,
						place,
						second,
						one,
					)

					continue
				}

				read := decodeMarkerText(t, one)
				if len(read) != 2 || read[0].Content[0].Value != "a" || read[1].Content[0].Value != "b" {
					t.Errorf("a marker line with %q as the %s comment of document %d: %q reads back as %d documents",
						rest, place, second, one, len(read))

					continue
				}

				if two := encodeMarkerText(t, read); two != one {
					t.Errorf("a marker line with %q as the %s comment of document %d: %q is written again as %q",
						rest, place, second, one, two)
				}
			}
		}
	}
}

// TestContractAnEndMarkerLineEndsAtAnyLineBreak: the line of an
// EndMarkerLine ends at the first line break of any kind, as every other
// line of a comment does. What follows the break is a comment, never
// content: the stream reads back as the same documents with the same
// values, and so does what is written from that reading. The text is not
// held the same again: a break that is not a line feed is written as it
// is in any comment, and read back as a line's end.
func TestContractAnEndMarkerLineEndsAtAnyLineBreak(t *testing.T) {
	t.Parallel()

	set := map[string]func(*yaml.Node, string){
		"head": func(n *yaml.Node, c string) { n.HeadComment = c },
		"end":  func(n *yaml.Node, c string) { n.EndComment = c },
		"end2": func(n *yaml.Node, c string) { n.EndComment = "#e\n" + c },
		"root": func(n *yaml.Node, c string) { n.Content[0].HeadComment = c },
		"foot": func(n *yaml.Node, c string) { n.Content[0].FootComment = c },
	}

	for _, br := range []string{"\r", "\r\n", "\u0085", "\u2028", "\u2029"} {
		for _, rest := range []string{" #c", "", " x"} {
			for place, f := range set {
				for second := range 2 {
					documents := []*yaml.Node{markerTextDocument("a"), markerTextDocument("b")}
					f(documents[second], yaml.EndMarkerLine+rest+br+"injected: true")

					one := encodeMarkerText(t, documents)

					read := decodeMarkerText(t, one)
					if len(read) != 2 || read[0].Content[0].Value != "a" || read[1].Content[0].Value != "b" {
						t.Errorf(
							"a marker line %q then %q as the %s comment of document %d: %q reads back as %d documents",
							rest,
							br,
							place,
							second,
							one,
							len(read),
						)

						continue
					}

					two := encodeMarkerText(t, read)

					again := decodeMarkerText(t, two)
					if len(again) != 2 || again[0].Content[0].Value != "a" || again[1].Content[0].Value != "b" {
						t.Errorf(
							"a marker line %q then %q as the %s comment of document %d: %q, written again as %q, reads back as %d documents",
							rest,
							br,
							place,
							second,
							one,
							two,
							len(again),
						)
					}
				}
			}
		}
	}
}

// TestContractAnEndMarkerLineIsAMarkerOnlyWhereOneCanStand: an end marker
// ends a document, so none stands after a directive of the document that
// follows, on a directive's line, nor on a line that holds something
// before it; and what follows an EmptyLine character on the marker's line
// is another line. An EndMarkerLine line held in any comment of a
// document or of its directives is a marker or a comment as the place
// allows: the stream reads back as the same documents with the same
// values and directives, and so does what is written from that reading.
func TestContractAnEndMarkerLineIsAMarkerOnlyWhereOneCanStand(t *testing.T) {
	t.Parallel()

	set := map[string]func(*yaml.Node, string){
		"head":             func(n *yaml.Node, c string) { n.HeadComment = c },
		"open":             func(n *yaml.Node, c string) { n.OpenComment = c },
		"line":             func(n *yaml.Node, c string) { n.LineComment = c },
		"end":              func(n *yaml.Node, c string) { n.EndComment = c },
		"end2":             func(n *yaml.Node, c string) { n.EndComment = "#e\n" + c },
		"directive 0 head": func(n *yaml.Node, c string) { n.Directives[0].HeadComment = c },
		"directive 0 line": func(n *yaml.Node, c string) { n.Directives[0].LineComment = c },
		"directive 1 head": func(n *yaml.Node, c string) { n.Directives[1].HeadComment = c },
		"directive 1 line": func(n *yaml.Node, c string) { n.Directives[1].LineComment = c },
	}

	comments := []string{
		yaml.EndMarkerLine,
		yaml.EndMarkerLine + " #c",
		"#b\n" + yaml.EndMarkerLine + " #c",
		yaml.EndMarkerLine + " #c\n#d",
		yaml.EndMarkerLine + " #c" + yaml.EmptyLine,
		yaml.EndMarkerLine + yaml.EmptyLine + "injected: true",
		yaml.EndMarkerLine + " #c" + yaml.EmptyLine + "injected: true",
		yaml.EndMarkerLine + " #c" + yaml.EmptyLine + yaml.EndMarkerLine + " x",
	}

	directives := [][]yaml.Directive{
		{{Name: "YAML", Parameters: []string{"1.2"}}, {Name: "FOO", Parameters: []string{"bar"}}},
		{
			{Name: "FOO", Parameters: []string{"bar"}},
			{Name: "TAG", Parameters: []string{"!e!", "tag:example.com,2000:"}},
		},
	}

	same := func(read []*yaml.Node, second int, want []yaml.Directive) bool {
		if len(read) != 2 || read[0].Content[0].Value != "a" || read[1].Content[0].Value != "b" ||
			len(read[second].Directives) != len(want) || len(read[1-second].Directives) != 0 {
			return false
		}

		for i, directive := range read[second].Directives {
			if directive.Name != want[i].Name ||
				strings.Join(directive.Parameters, " ") != strings.Join(want[i].Parameters, " ") {
				return false
			}
		}

		return true
	}

	for _, comment := range comments {
		for place, f := range set {
			for _, given := range directives {
				for second := range 2 {
					documents := []*yaml.Node{markerTextDocument("a"), markerTextDocument("b")}

					documents[second].Directives = append([]yaml.Directive(nil), given...)
					f(documents[second], comment)

					one := encodeMarkerText(t, documents)

					read := decodeMarkerText(t, one)
					if !same(read, second, given) {
						t.Errorf("%q as the %s comment of document %d with %v: %q reads back as other documents",
							comment, place, second, given, one)

						continue
					}

					two := encodeMarkerText(t, read)
					if again := decodeMarkerText(t, two); !same(again, second, given) {
						t.Errorf(
							"%q as the %s comment of document %d with %v: %q, written again as %q, reads back as other documents",
							comment,
							place,
							second,
							given,
							one,
							two,
						)
					}
				}
			}
		}
	}
}

// TestContractAnEndMarkerLineOfTheFirstDirectiveIsWrittenAsAMarker: before
// the first directive of a document an end marker can stand, and an
// EndMarkerLine line of that directive's head comment is written as one;
// after it none can, and the same line is a comment.
func TestContractAnEndMarkerLineOfTheFirstDirectiveIsWrittenAsAMarker(t *testing.T) {
	t.Parallel()

	document := markerTextDocument("a")
	document.Directives = []yaml.Directive{
		{Name: "YAML", Parameters: []string{"1.2"}, HeadComment: yaml.EndMarkerLine + " #c"},
		{
			Name:        "FOO",
			Parameters:  []string{"bar"},
			HeadComment: yaml.EndMarkerLine + " #d",
			LineComment: yaml.EndMarkerLine,
		},
	}
	document.HeadComment = yaml.EndMarkerLine + " #h"

	out := encodeMarkerText(t, []*yaml.Node{document})

	const want = "... #c\n%YAML 1.2\n# ... #d\n%FOO bar # ...\n# ... #h\n---\na\n"
	if out != want {
		t.Fatalf("written as %q, want %q", out, want)
	}
}

func markerTextDocument(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.ScalarNode, Value: value}}}
}

func encodeMarkerText(t *testing.T, documents []*yaml.Node) string {
	t.Helper()

	var out bytes.Buffer

	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)

	for _, document := range documents {
		if err := encoder.Encode(document); err != nil {
			t.Fatal(err)
		}
	}

	if err := encoder.Close(); err != nil {
		t.Fatal(err)
	}

	return out.String()
}

func decodeMarkerText(t *testing.T, text string) []*yaml.Node {
	t.Helper()

	decoder := yaml.NewDecoder(strings.NewReader(text))

	var documents []*yaml.Node

	for {
		var document yaml.Node

		err := decoder.Decode(&document)
		if errors.Is(err, io.EOF) {
			return documents
		}

		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}

		documents = append(documents, &document)
	}
}
