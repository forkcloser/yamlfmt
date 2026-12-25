// Copyright 2022 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package basic

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/forkcloser/yamlfmt"
	yamlFeature "github.com/forkcloser/yamlfmt/formatters/basic/features"
	"github.com/forkcloser/yamlfmt/internal/configmap"
	"github.com/forkcloser/yamlfmt/internal/features"
	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

const BasicFormatterType string = "basic"

// utf8Mark is the byte order mark in UTF-8.
const utf8Mark = "\xef\xbb\xbf"

// endMarker is the line that ends a document.
const endMarker = "..."

type BasicFormatter struct {
	Config       *Config
	Features     yamlfmt.FeatureList
	YAMLFeatures yamlFeature.YAMLFeatureList
}

// yamlfmt.Formatter interface

func (f *BasicFormatter) Type() string {
	return BasicFormatterType
}

func (f *BasicFormatter) Format(input []byte) ([]byte, error) {
	// The features read UTF-8 and the encoder writes it, whatever the
	// encoding of the file: what is not text in its encoding is left to
	// the parser, which says why.
	decoded, isText := utf8Text(input)
	if !isText {
		if _, err := f.decode(input); err != nil {
			return nil, err
		}

		decoded = input
	}

	// Run all features with BeforeActions
	ctx := context.Background()

	ctx, yamlContent, err := f.Features.ApplyFeatures(ctx, decoded, yamlfmt.FeatureApplyBefore)
	if err != nil {
		return nil, err
	}

	// Format the yaml content
	documents, err := f.decode(yamlContent)
	if err != nil {
		return nil, err
	}

	// No document (empty, whitespace, or comments alone): nothing to encode,
	// but the features that act on the text still apply.
	if len(documents) == 0 {
		_, text, afterErr := f.Features.ApplyFeatures(
			ctx,
			f.trimText(f.keptLines(f.ended(yamlContent))),
			yamlfmt.FeatureApplyAfter,
		)
		if afterErr != nil {
			return nil, afterErr
		}

		return text, nil
	}

	f.trimComments(documents)

	// Run all YAML features.
	for _, d := range documents {
		if err = f.YAMLFeatures.ApplyFeatures(d); err != nil {
			return nil, err
		}
	}

	encoded, err := f.encodeDocuments(documents)
	if err != nil {
		return nil, err
	}

	// Run all features with AfterActions
	_, resultYaml, err := f.Features.ApplyFeatures(ctx, encoded, yamlfmt.FeatureApplyAfter)
	if err != nil {
		return nil, err
	}

	return resultYaml, nil
}

func (f *BasicFormatter) ConfigMap() (map[string]any, error) {
	configMap := configmap.Map(f.Config)
	configMap["type"] = BasicFormatterType

	return configMap, nil
}

// ended is the text of a file with no document, each of its lines ended as
// configured: it holds no scalar, so every line break of it is a line's end.
// A carriage return alone is a line break too; left in, it makes one with
// the line feed after it on the next pass.
func (f *BasicFormatter) ended(text []byte) []byte {
	lines := bytes.ReplaceAll(text, []byte("\r\n"), []byte("\n"))
	lines = bytes.ReplaceAll(lines, []byte("\r"), []byte("\n"))

	return bytes.ReplaceAll(lines, []byte("\n"), []byte(f.lineBreak()))
}

// trimText is the text of a file with no document as it is written. It
// starts with no byte order mark: the parser skips that character there,
// and written first it would be the output's own mark. It is trimmed when
// trimming is asked for: it holds no scalar, so every line of it may be.
func (f *BasicFormatter) trimText(text []byte) []byte {
	for marked := true; marked; {
		text, marked = bytes.CutPrefix(text, []byte(utf8Mark))
	}

	if !f.Config.TrimTrailingWhitespace {
		return text
	}

	return features.TrimTrailingWhitespace(text, f.lineBreak())
}

// trimComments trims the documents' comments when trimming is asked for.
// It is done on the nodes, where a comment is told from a scalar: the
// encoder writes no trailing space of its own, and a comment's are all that
// the parse keeps besides a scalar's, which are its content.
func (f *BasicFormatter) trimComments(documents []yaml.Node) {
	if !f.Config.TrimTrailingWhitespace {
		return
	}

	for i := range documents {
		trimNodeComments(&documents[i])
	}
}

// trimNodeComments removes the spaces that end the lines of every comment
// of node, of its directives and of the nodes under it.
func trimNodeComments(node *yaml.Node) {
	comments := []*string{
		&node.HeadComment, &node.LineComment, &node.IndicatorComment, &node.IndicatorHeadComment,
		&node.PropertiesComment, &node.OpenComment, &node.CommaComment, &node.FootComment, &node.EndComment,
	}
	for i := range node.Directives {
		comments = append(comments, &node.Directives[i].HeadComment, &node.Directives[i].LineComment)
	}

	for _, comment := range comments {
		if !strings.Contains(*comment, " ") {
			continue
		}

		lines := strings.Split(*comment, "\n")
		for i, line := range lines {
			lines[i] = strings.TrimRight(line, " ")
		}

		*comment = strings.Join(lines, "\n")
	}

	for _, child := range node.Content {
		trimNodeComments(child)
	}
}

// utf8Text is input as the parser reads it, in UTF-8 with no byte order
// mark, and whether it is text: an input in UTF-16, which is one that
// starts with its mark, may hold half a unit or half a pair.
func utf8Text(input []byte) ([]byte, bool) {
	if text, marked := bytes.CutPrefix(input, []byte(utf8Mark)); marked {
		// Bytes that are a UTF-16 mark are no UTF-8, and first, with the
		// mark before them cut, they would have the rest read as UTF-16.
		if bytes.HasPrefix(text, []byte("\xff\xfe")) || bytes.HasPrefix(text, []byte("\xfe\xff")) {
			return nil, false
		}

		return text, true
	}

	if encoded, marked := bytes.CutPrefix(input, []byte("\xff\xfe")); marked {
		return fromUTF16(encoded, binary.LittleEndian)
	}

	if encoded, marked := bytes.CutPrefix(input, []byte("\xfe\xff")); marked {
		return fromUTF16(encoded, binary.BigEndian)
	}

	return input, true
}

// fromUTF16 is encoded in UTF-8, and whether it was UTF-16 in that order.
func fromUTF16(encoded []byte, order binary.ByteOrder) ([]byte, bool) {
	if len(encoded)%2 != 0 {
		return nil, false
	}

	units := make([]uint16, len(encoded)/2)
	for i := range units {
		units[i] = order.Uint16(encoded[2*i:])
	}

	// Half a pair decodes to the replacement character, which encodes to
	// itself and not to what was read.
	runes := utf16.Decode(units)
	if !slices.Equal(utf16.Encode(runes), units) {
		return nil, false
	}

	return []byte(string(runes)), true
}

// decode reads every document of text.
func (f *BasicFormatter) decode(text []byte) ([]yaml.Node, error) {
	decoder := f.getNewDecoder(bytes.NewReader(text))
	documents := []yaml.Node{}

	for {
		var docNode yaml.Node

		if err := decoder.Decode(&docNode); err != nil {
			if errors.Is(err, io.EOF) {
				return documents, nil
			}

			return nil, err
		}

		documents = append(documents, docNode)
	}
}

// foldedAsLiteral is whether a folded scalar is read as its lines and
// written as them. ScanFoldedAsLiteral keeps the lines of a folded scalar
// as they are written; with QuoteStrings no string is written as one, and
// its lines in quotes would be another text than the one they fold to.
func (f *BasicFormatter) foldedAsLiteral() bool {
	return f.Config.ScanFoldedAsLiteral && !f.Config.QuoteStrings
}

func (f *BasicFormatter) getNewDecoder(reader io.Reader) *yaml.Decoder {
	d := yaml.NewDecoder(reader)
	if f.foldedAsLiteral() {
		d.SetScanBlockScalarAsLiteral(true)
	}

	d.SetRetainEmptyLines(f.retains())

	return d
}

// encodeDocuments writes the documents in order. An empty document decodes
// to a null scalar with no text and encodes to nothing, and nothing between
// two markers is one document, not two: its marker is its only form, so it
// is written here, and a document encoded after one opens with a marker of
// its own, as the encoder does from its second document on.
func (f *BasicFormatter) encodeDocuments(documents []yaml.Node) ([]byte, error) {
	var b bytes.Buffer

	e := f.getNewEncoder(&b)
	encoded, markers := 0, 0
	// ended is whether the document written last was written with its end
	// marker, which a later one needs no second time.
	ended := false

	for i, doc := range documents {
		if isEmptyDocument(&doc) {
			if err := f.writeEmptyDocument(e, &doc, i == 0 || ended, headed(documents[i+1:])); err != nil {
				return nil, err
			}

			markers++
			ended = hasEndComment(&doc)

			continue
		}

		if encoded == 0 && markers > 0 {
			if err := f.afterEmptyDocuments(e, &doc, ended); err != nil {
				return nil, err
			}
		}

		if err := e.Encode(&doc); err != nil {
			return nil, err
		}

		encoded++
		ended = hasEndComment(&doc)
	}

	return b.Bytes(), nil
}

// afterEmptyDocuments tells the encoder, before its first document, of the
// empty ones written before it, of which it knows nothing; ended is whether
// the last of them was written with its end marker.
func (f *BasicFormatter) afterEmptyDocuments(e *yaml.Encoder, doc *yaml.Node, ended bool) error {
	// The end marker the encoder writes from its second document on: before
	// a head comment, or before a directive, which needs the document
	// before it ended and stands between the marker and the comment.
	end := endBefore(doc.HeadComment, false)
	if len(doc.Directives) > 0 {
		end = []string{endMarker}
	}

	if ended {
		end = nil
	}

	if len(end) > 0 {
		if err := e.WriteOutside(strings.Join(end, "\n")); err != nil {
			return err
		}
	}

	// The encoder's first document starts implicitly unless explicit starts
	// were asked for, and would merge with a marker before it: the encoder
	// is asked for the marker, so that it knows a marker precedes its first
	// content and sets a head comment apart from it, as it does for its
	// later documents.
	if !f.Config.IncludeDocumentStart {
		e.SetExplicitDocumentStart(true)
	}

	return nil
}

// endBefore is the lines that end the document before a later one with that
// head comment: a comment before a marker is read as the foot of the
// document before it unless that one's end is marked, and so is what comes
// before an empty line in a comment that starts on the line after the end
// marker. The encoder writes no empty line for one a comment ends with; an
// empty document's comment is written with it.
func endBefore(head string, empty bool) []string {
	if head == "" {
		return nil
	}

	if strings.Contains(head, "\n\n") || empty && strings.HasSuffix(head, "\n") {
		return []string{endMarker, ""}
	}

	return []string{endMarker}
}

// writeEmptyDocument writes an empty document: its comments before the
// marker stay before it, the marker with the comment read on its line,
// then the comments after it, each comment block as the lines it holds,
// and its end marker with its comments when it has some. Opening is
// whether nothing before it needs ending: it opens the stream, or follows
// an end marker; headed whether the document after it has a head comment,
// which a break at the end of its end comment sets apart from it.
func (f *BasicFormatter) writeEmptyDocument(e *yaml.Encoder, doc *yaml.Node, opening, headed bool) error {
	var lines []string

	if !opening {
		lines = append(lines, endBefore(doc.HeadComment, true)...)
	}

	if doc.HeadComment != "" {
		lines = append(lines, strings.Split(doc.HeadComment, "\n")...)
	}

	lines = append(lines, markerLine("---", strings.TrimRight(doc.LineComment, "\n"), doc.LineCommentColumn))

	scalar := doc.Content[0]
	// The empty line read after the marker's comment stays between it and
	// the comments under it.
	apart := strings.HasSuffix(doc.LineComment, "\n")

	for _, comment := range []string{scalar.HeadComment, scalar.LineComment, scalar.FootComment, doc.FootComment} {
		// A head keeps the break an empty line after it added to its text,
		// for the parser's own reading of it; here it would be an empty
		// line of its own, which the next pass does not read as comment.
		comment = strings.TrimRight(comment, "\n")
		if comment == "" {
			continue
		}

		if apart {
			lines = append(lines, "")
			apart = false
		}

		lines = append(lines, strings.Split(comment, "\n")...)
	}

	// The end marker's comments have no place but the marker, and a break
	// at their end is the empty line before the next document's head, when
	// it has one. Empty lines alone are no comment, and follow no marker.
	first, rest, _ := strings.Cut(doc.EndComment, "\n")
	ended := hasEndComment(doc)

	if ended {
		lines = append(lines, markerLine(endMarker, first, doc.EndCommentColumn))
	}

	if rest = strings.Trim(rest, "\n"); rest != "" {
		lines = append(lines, strings.Split(rest, "\n")...)
	}

	if ended && headed && strings.HasSuffix(doc.EndComment, "\n") {
		lines = append(lines, "")
	}

	// Through the encoder, which knows what line an empty one would follow.
	return e.WriteOutside(strings.Join(lines, "\n"))
}

// markerLine is the line of a marker with the comment read on it at that
// column, the blanks between as read: the encoder pads the comment as it
// does a line comment, under pad_line_comments and preserve_comment_indents.
func markerLine(marker, comment string, column int) string {
	if comment == "" {
		return marker
	}

	return marker + strings.Repeat(" ", max(1, column-len(marker))) + comment
}

// retains is whether the empty lines of the input are kept, and no other
// written.
func (f *BasicFormatter) retains() bool {
	return f.Config.RetainLineBreaks || f.Config.RetainLineBreaksSingle
}

// keptLines is the text of a file with no document, with the empty lines
// the configuration keeps: a line of blanks alone as an empty line, and one
// for a run of them when one is kept for a run. The text holds no scalar,
// so every line break of it ends a line, and is written as configured.
func (f *BasicFormatter) keptLines(text []byte) []byte {
	if !f.retains() {
		return text
	}

	breaks := strings.NewReplacer("\r\n", "\n", "\r", "\n")
	lines := strings.Split(breaks.Replace(string(text)), "\n")
	kept := make([]string, 0, len(lines))
	empty := false

	// What follows the last break is no line unless it holds text.
	for i, line := range lines {
		if strings.Trim(line, " \t") != "" {
			kept, empty = append(kept, line), false

			continue
		}

		if i < len(lines)-1 && (!empty || !f.Config.RetainLineBreaksSingle) {
			kept, empty = append(kept, ""), true
		}
	}

	if len(kept) > 0 && strings.Trim(lines[len(lines)-1], " \t") == "" {
		kept = append(kept, "")
	}

	return []byte(strings.Join(kept, f.lineBreak()))
}

// hasEndComment reports a document written with its end marker: one with
// comments at that marker, which have no other place. An empty line is no
// comment.
func hasEndComment(doc *yaml.Node) bool {
	for line := range strings.SplitSeq(doc.EndComment, "\n") {
		if line != "" && line != yaml.EmptyLine {
			return true
		}
	}

	return false
}

// headed reports whether the first of documents has a comment written before
// anything of it, its head or its first directive's.
func headed(documents []yaml.Node) bool {
	if len(documents) == 0 {
		return false
	}

	doc := &documents[0]

	return doc.HeadComment != "" || len(doc.Directives) > 0 && doc.Directives[0].HeadComment != ""
}

// isEmptyDocument reports a document with no text at all: a null scalar
// the decoder made for it, as against an explicit `null` or `~`, or an
// anchored one, whose anchor is text the marker alone would lose, as it
// would the directives of a document that has some.
func isEmptyDocument(doc *yaml.Node) bool {
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || len(doc.Directives) > 0 {
		return false
	}

	c := doc.Content[0]

	return c.Kind == yaml.ScalarNode && c.Tag == "!!null" && c.Value == "" && c.Anchor == ""
}

// lineBreak is the configured line terminator.
func (f *BasicFormatter) lineBreak() string {
	if f.Config.LineEnding == yamlfmt.LineBreakStyleCRLF {
		return "\r\n"
	}

	return "\n"
}

func (f *BasicFormatter) getNewEncoder(buf *bytes.Buffer) *yaml.Encoder {
	e := yaml.NewEncoder(buf)
	// A negative indent is outside what the encoder writes, as 1 is, and
	// is written as 1 is: it is the one indent the encoder panics on. Not
	// as 0, which is the encoder's "not set".
	indent := f.Config.Indent
	if indent < 0 {
		indent = 1
	}

	e.SetIndent(indent)

	if f.Config.LineLength > 0 {
		e.SetWidth(f.Config.LineLength)
	}

	if f.Config.LineEnding == yamlfmt.LineBreakStyleCRLF {
		e.SetLineBreakStyle(yaml.LineBreakStyleCRLF)
	}

	e.SetExplicitDocumentStart(f.Config.IncludeDocumentStart)
	e.SetAssumeBlockAsLiteral(f.foldedAsLiteral())
	e.SetRetainEmptyLines(f.retains(), f.Config.RetainLineBreaksSingle)
	e.SetIndentlessBlockSequence(f.Config.IndentlessArrays)
	e.SetDropMergeTag(f.Config.DropMergeTag)
	e.SetPadLineComments(f.Config.PadLineComments)
	e.SetPreserveCommentIndents(f.Config.PreserveCommentIndents)
	e.SetExpandFlow(f.Config.ExpandFlow)
	e.SetSplitQuotedLines(f.Config.SplitQuotedLines)

	switch f.Config.ForceQuoteStyle {
	case yamlFeature.SingleQuoteStyle:
		e.SetQuoteStyle(yaml.SingleQuotedStyle)
	case yamlFeature.DoubleQuoteStyle:
		e.SetQuoteStyle(yaml.DoubleQuotedStyle)
	}

	if f.Config.ArrayIndent > 0 {
		e.SetArrayIndent(f.Config.ArrayIndent)
	}

	e.SetIndentRootArray(f.Config.IndentRootArray)

	// Yes I know I could SetCorrectAliasKeys(!f.Config.DisableAliasKeyCorrection)
	// but I know myself and I know I'll get confused and have to go look up
	// the source again next time I look and forget.
	if !f.Config.DisableAliasKeyCorrection {
		e.SetCorrectAliasKeys(true)
	}

	return e
}
