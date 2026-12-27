//
// Copyright (c) 2011-2019 Canonical Ltd
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package yaml implements YAML support for the Go language.
//
// Source code and other details for the project are available at GitHub:
//
//	https://github.com/go-yaml/yaml
package yaml

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"sync"
	"unicode/utf8"
)

// The Unmarshaler interface may be implemented by types to customize their
// behavior when being unmarshaled from a YAML document.
type Unmarshaler interface {
	UnmarshalYAML(value *Node) error
}

type obsoleteUnmarshaler interface {
	UnmarshalYAML(unmarshal func(interface{}) error) error
}

// The Marshaler interface may be implemented by types to customize their
// behavior when being marshaled into a YAML document. The returned value
// is marshaled in place of the original value implementing Marshaler.
//
// If an error is returned by MarshalYAML, the marshaling procedure stops
// and returns with the provided error.
type Marshaler interface {
	MarshalYAML() (interface{}, error)
}

// Unmarshal decodes the first document found within the in byte slice
// and assigns decoded values into the out value.
//
// Maps and pointers (to a struct, string, int, etc) are accepted as out
// values. If an internal pointer within a struct is not initialized,
// the yaml package will initialize it if necessary for unmarshalling
// the provided data. The out parameter must not be nil.
//
// The type of the decoded values should be compatible with the respective
// values in out. If one or more values cannot be decoded due to a type
// mismatches, decoding continues partially until the end of the YAML
// content, and a *yaml.TypeError is returned with details for all
// missed values.
//
// Struct fields are only unmarshalled if they are exported (have an
// upper case first letter), and are unmarshalled using the field name
// lowercased as the default key. Custom keys may be defined via the
// "yaml" name in the field tag: the content preceding the first comma
// is used as the key, and the following comma-separated options are
// used to tweak the marshalling process (see Marshal).
// Conflicting names result in a runtime error.
//
// For example:
//
//	type T struct {
//	    F int `yaml:"a,omitempty"`
//	    B int
//	}
//	var t T
//	yaml.Unmarshal([]byte("a: 1\nb: 2"), &t)
//
// See the documentation of Marshal for the format of tags and a list of
// supported tag options.
func Unmarshal(in []byte, out interface{}) (err error) {
	return unmarshal(in, out, false)
}

// A Decoder reads and decodes YAML values from an input stream.
type Decoder struct {
	parser      *parser
	knownFields bool
}

// NewDecoder returns a new decoder that reads from r.
//
// The decoder introduces its own buffering and may read
// data from r beyond the YAML values requested.
func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{
		parser: newParserFromReader(r),
	}
}

// KnownFields ensures that the keys in decoded mappings to
// exist as fields in the struct being decoded into.
func (dec *Decoder) KnownFields(enable bool) {
	dec.knownFields = enable
}

func (dec *Decoder) SetScanBlockScalarAsLiteral(scanLiteral bool) {
	yaml_parser_set_scan_folded_as_literal(&dec.parser.parser, scanLiteral)
}

// EmptyLine is the line of a comment that stands for an empty line: the
// decoder makes one for each empty line it retains, and the encoder
// writes each as an empty line. No input holds its character.
const EmptyLine = "\x00"

// EndMarkerLine starts the line of a comment that stands for an end marker
// that ends no document: EmptyLine's character, then the marker, then what
// stood after it on its line as read, the blanks and the comment, or
// nothing: "\x00..." or "\x00...  # c". The decoder makes one for each such
// marker it keeps in a comment, and the encoder writes it as the marker,
// with its comment at the end of the line as a line comment, where an end
// marker can stand: on a line of its own outside a document's content and
// before the first directive of the document that follows. That is under
// the first line of a document's EndComment, in the HeadComment of a
// document that has no directive, and in the HeadComment of a document's
// first directive. Elsewhere it is written as a comment, and so is one
// with anything after the marker but blanks and a comment, which a marker
// would turn into content. What follows a line break of any kind or an
// EmptyLine character is another line of the comment. A comment line that
// holds a marker as text, with no such character, is a comment like any
// other, written with its "#".
const EndMarkerLine = EmptyLine + "..."

// SetRetainEmptyLines keeps the empty lines between the tokens of the input
// as lines of the comments around them, each one EmptyLine. An empty line
// of a scalar is its content, and no comment's.
func (dec *Decoder) SetRetainEmptyLines(retain bool) {
	yaml_parser_set_retain_lines(&dec.parser.parser, retain)
}

// Decode reads the next YAML-encoded value from its input
// and stores it in the value pointed to by v.
//
// See the documentation for Unmarshal for details about the
// conversion of YAML into a Go value.
func (dec *Decoder) Decode(v interface{}) (err error) {
	d := newDecoder()
	d.knownFields = dec.knownFields

	defer handleErr(&err)

	node := dec.parser.parse()
	if node == nil {
		return io.EOF
	}

	out := reflect.ValueOf(v)
	if out.Kind() == reflect.Pointer && !out.IsNil() {
		out = out.Elem()
	}

	d.unmarshal(node, out)

	if len(d.terrors) > 0 {
		return &TypeError{d.terrors}
	}

	return nil
}

// Decode decodes the node and stores its data into the value pointed to by v.
//
// See the documentation for Unmarshal for details about the
// conversion of YAML into a Go value.
func (n *Node) Decode(v interface{}) (err error) {
	d := newDecoder()

	defer handleErr(&err)

	out := reflect.ValueOf(v)
	if out.Kind() == reflect.Pointer && !out.IsNil() {
		out = out.Elem()
	}

	d.unmarshal(n, out)

	if len(d.terrors) > 0 {
		return &TypeError{d.terrors}
	}

	return nil
}

func unmarshal(in []byte, out interface{}, strict bool) (err error) {
	defer handleErr(&err)

	d := newDecoder()

	p := newParser(in)
	defer p.destroy()

	node := p.parse()
	if node != nil {
		// A document that no marker ends is over where something stands
		// that is not its own: until the start of the next document is
		// read, that may be text no stream holds. After an end marker the
		// document is over whatever follows.
		if p.unended {
			p.peek()
		}

		v := reflect.ValueOf(out)
		if v.Kind() == reflect.Pointer && !v.IsNil() {
			v = v.Elem()
		}

		d.unmarshal(node, v)
	}

	if len(d.terrors) > 0 {
		return &TypeError{d.terrors}
	}

	return nil
}

// Marshal serializes the value provided into a YAML document. The structure
// of the generated document will reflect the structure of the value itself.
// Maps and pointers (to struct, string, int, etc) are accepted as the in value.
//
// Struct fields are only marshalled if they are exported (have an upper case
// first letter), and are marshalled using the field name lowercased as the
// default key. Custom keys may be defined via the "yaml" name in the field
// tag: the content preceding the first comma is used as the key, and the
// following comma-separated options are used to tweak the marshalling process.
// Conflicting names result in a runtime error.
//
// The field tag format accepted is:
//
//	`(...) yaml:"[<key>][,<flag1>[,<flag2>]]" (...)`
//
// The following flags are currently supported:
//
//	omitempty    Only include the field if it's not set to the zero
//	             value for the type or to empty slices or maps.
//	             Zero valued structs will be omitted if all their public
//	             fields are zero, unless they implement an IsZero
//	             method (see the IsZeroer interface type), in which
//	             case the field will be excluded if IsZero returns true.
//
//	flow         Marshal using a flow style (useful for structs,
//	             sequences and maps).
//
//	inline       Inline the field, which must be a struct or a map,
//	             causing all of its fields or keys to be processed as if
//	             they were part of the outer struct. For maps, keys must
//	             not conflict with the yaml keys of other struct fields.
//
// In addition, if the key is "-", the field is ignored.
//
// For example:
//
//	type T struct {
//	    F int `yaml:"a,omitempty"`
//	    B int
//	}
//	yaml.Marshal(&T{B: 2}) // Returns "b: 2\n"
//	yaml.Marshal(&T{F: 1}} // Returns "a: 1\nb: 0\n"
func Marshal(in interface{}) (out []byte, err error) {
	defer handleErr(&err)

	e := newEncoder()
	defer e.destroy()

	e.marshalDoc("", reflect.ValueOf(in))
	e.finish()
	out = e.out

	return out, err
}

// An Encoder writes YAML values to an output stream.
type Encoder struct {
	encoder *encoder
}

// NewEncoder returns a new encoder that writes to w.
// The Encoder should be closed after use to flush all data
// to w.
func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{
		encoder: newEncoderWithWriter(w),
	}
}

// Encode writes the YAML encoding of v to the stream.
// If multiple items are encoded to the stream, the
// second and subsequent document will be preceded
// with a "---" document separator, but the first will not.
//
// See the documentation for Marshal for details about the conversion of Go
// values to YAML.
func (e *Encoder) Encode(v interface{}) (err error) {
	defer handleErr(&err)

	e.encoder.marshalDoc("", reflect.ValueOf(v))

	return nil
}

// Encode encodes value v and stores its representation in n.
//
// See the documentation for Marshal for details about the
// conversion of Go values into YAML.
func (n *Node) Encode(v interface{}) (err error) {
	defer handleErr(&err)

	e := newEncoder()
	defer e.destroy()

	e.marshalDoc("", reflect.ValueOf(v))
	e.finish()
	p := newParser(e.out)

	p.textless = true
	defer p.destroy()

	doc := p.parse()
	*n = *doc.Content[0]

	return nil
}

// SetIndent changes the used indentation used when encoding.
func (e *Encoder) SetIndent(spaces int) {
	if spaces < 0 {
		panic("yaml: cannot indent to a negative number of spaces")
	}

	e.encoder.indent = spaces
}

// SetArrayIndent changes the used indentation specifically for
// block sequences.
func (e *Encoder) SetArrayIndent(spaces int) {
	if spaces < 0 {
		panic("yaml: cannot indent to a negative number of spaces")
	}

	e.encoder.array_indent = spaces
}

// SetIndentRootArray changes whether arrays at the root of the document
// should be indented as if they were children.
func (e *Encoder) SetIndentRootArray(indent_root_array bool) {
	e.encoder.indent_root_array = indent_root_array
}

// SetWidth sets the intended line length.
func (e *Encoder) SetWidth(width int) {
	yaml_emitter_set_width(&e.encoder.emitter, width)
}

type LineBreakStyle int

const (
	LineBreakStyleLF LineBreakStyle = 1 << iota
	LineBreakStyleCRLF
)

// SetLineBreakStyle changes the line endings used when encoding.
func (e *Encoder) SetLineBreakStyle(style LineBreakStyle) {
	switch style {
	case LineBreakStyleLF:
		yaml_emitter_set_break(&e.encoder.emitter, yaml_LN_BREAK)
	case LineBreakStyleCRLF:
		yaml_emitter_set_break(&e.encoder.emitter, yaml_CRLN_BREAK)
	}
}

// SetExplicitDocumentStart forces the document start token
// (---) to always be written.
func (e *Encoder) SetExplicitDocumentStart(documentStart bool) {
	yaml_emitter_set_explicit_document_start(&e.encoder.emitter, documentStart)
}

// SetRetainEmptyLines writes no empty line outside a scalar but for an
// EmptyLine of a comment, and with single, one for a run of them. None is
// written right after a block scalar that keeps its trailing lines, where
// it would be read as one more of them.
func (e *Encoder) SetRetainEmptyLines(retain, single bool) {
	yaml_emitter_set_retain_lines(&e.encoder.emitter, retain, retain && single)
}

// SetAssumeBlockAsLiteral is a workaround to allow block literals
// to retain their scanned form in the resulting marshalled document.
func (e *Encoder) SetAssumeBlockAsLiteral(assumeLiteralBlock bool) {
	yaml_emitter_set_assume_folded_as_literal(&e.encoder.emitter, assumeLiteralBlock)
}

// SetIndentlessBlockSequence forces block sequence items not to be indented.
func (e *Encoder) SetIndentlessBlockSequence(indentlessBlockSequence bool) {
	yaml_emitter_set_indentless_block_sequence(&e.encoder.emitter, indentlessBlockSequence)
}

// SetDropMergeTag sets optDropMergeTag on the encoder.
func (e *Encoder) SetDropMergeTag(dropMergeTag bool) {
	e.encoder.optDropMergeTag = dropMergeTag
}

// SetPadLineComments changes the number of padding spaces before line comments.
func (e *Encoder) SetPadLineComments(padLineComments int) {
	yaml_emitter_set_pad_line_comments(&e.encoder.emitter, padLineComments)
}

// SetPreserveCommentIndents controls whether each line comment is kept at the
// column it had in the source (Node.LineCommentColumn, and for the comment on
// an indicator's line Node.IndicatorCommentColumn), padding to reach it so
// manually aligned comments stay so. When the reformatted content reaches,
// passes, or comes within SetPadLineComments of that column, the comment can't
// sit there without colliding, so it falls back to the SetPadLineComments spacing.
func (e *Encoder) SetPreserveCommentIndents(preserve bool) {
	yaml_emitter_set_preserve_comment_indents(&e.encoder.emitter, preserve)
}

// SetExpandFlow sets whether a flow collection that holds anything is
// written over lines: each entry on a line of its own, a comma after the
// last one too, and the closing bracket on the line after it. A sequence
// whose items are all collections, none with a comment before or after it,
// is written against them instead: its brackets on the lines of theirs,
// and its items with no line or indent of their own.
func (e *Encoder) SetExpandFlow(expand bool) {
	yaml_emitter_set_expand_flow(&e.encoder.emitter, expand)
}

// SetSplitQuotedLines sets whether a double-quoted scalar that holds line
// feeds is written over lines: each line of the text on one of its own,
// ended by its escaped line feed, under the opening quote and over the
// closing one, and with no break at the width inside a line. A key that
// holds a line break, whatever its style, is written in double quotes on
// one line, where it is otherwise written after a question mark; a key of
// more than 128 bytes is written after one whatever is set, and over lines
// as a value is.
func (e *Encoder) SetSplitQuotedLines(split bool) {
	yaml_emitter_set_split_quoted(&e.encoder.emitter, split)
}

// SetQuoteStyle sets the quotes of a scalar that cannot be written in the
// style it has: SingleQuotedStyle, where single quotes can hold the value,
// or DoubleQuotedStyle. With any other style, a scalar that had no quotes
// gets single ones and a block scalar double ones.
func (e *Encoder) SetQuoteStyle(style Style) {
	quotes := yaml_ANY_SCALAR_STYLE

	switch style {
	case SingleQuotedStyle:
		quotes = yaml_SINGLE_QUOTED_SCALAR_STYLE
	case DoubleQuotedStyle:
		quotes = yaml_DOUBLE_QUOTED_SCALAR_STYLE
	}

	yaml_emitter_set_quote_style(&e.encoder.emitter, quotes)
}

// SetCorrectAliasKeys enables alias key syntax correction.
func (e *Encoder) SetCorrectAliasKeys(correctAliasKeys bool) {
	yaml_emitter_set_correct_alias_keys(&e.encoder.emitter, correctAliasKeys)
}

// WriteOutside writes lines between two documents as they are, each ended
// as the encoder ends its own: what a caller writes for a document the
// encoder writes nothing for. An EmptyLine line, and an EndMarkerLine one,
// are written as they are in a comment. A line that is a marker, "---" or
// "...", with a comment after it has that comment padded as a line
// comment, the blanks given before it taken as read.
func (e *Encoder) WriteOutside(lines string) (err error) {
	defer handleErr(&err)

	e.encoder.init()
	e.encoder.must(yaml_emitter_write_outside(&e.encoder.emitter, []byte(lines)))

	return nil
}

// Close closes the encoder by writing any remaining data.
// It does not write a stream terminating string "...".
func (e *Encoder) Close() (err error) {
	defer handleErr(&err)

	e.encoder.finish()

	return nil
}

func handleErr(err *error) {
	if v := recover(); v != nil {
		if e, ok := v.(yamlError); ok {
			*err = e.err
		} else {
			panic(v)
		}
	}
}

type yamlError struct {
	err error
}

func fail(err error) {
	panic(yamlError{err})
}

func failf(format string, args ...interface{}) {
	panic(yamlError{fmt.Errorf("yaml: "+format, args...)})
}

// A TypeError is returned by Unmarshal when one or more fields in
// the YAML document cannot be properly decoded into the requested
// types. When this error is returned, the value is still
// unmarshaled partially.
type TypeError struct {
	Errors []string
}

func (e *TypeError) Error() string {
	return "yaml: unmarshal errors:\n  " + strings.Join(e.Errors, "\n  ")
}

type Kind uint32

const (
	DocumentNode Kind = 1 << iota
	SequenceNode
	MappingNode
	ScalarNode
	AliasNode
)

type Style uint32

const (
	TaggedStyle Style = 1 << iota
	DoubleQuotedStyle
	SingleQuotedStyle
	LiteralStyle
	FoldedStyle
	FlowStyle
)

// Node represents an element in the YAML document hierarchy. While documents
// are typically encoded and decoded into higher level types, such as structs
// and maps, Node is an intermediate representation that allows detailed
// control over the content being decoded or encoded.
//
// It's worth noting that although Node offers access into details such as
// line numbers, colums, and comments, the content when re-encoded will not
// have its original textual representation preserved. An effort is made to
// render the data plesantly, and to preserve comments near the data they
// describe, though.
//
// Values that make use of the Node type interact with the yaml package in the
// same way any other type would do, by encoding and decoding yaml data
// directly or indirectly into them.
//
// For example:
//
//	var person struct {
//	        Name    string
//	        Address yaml.Node
//	}
//	err := yaml.Unmarshal(data, &person)
//
// Or by itself:
//
//	var person Node
//	err := yaml.Unmarshal(data, &person)
type Node struct {
	// Kind defines whether the node is a document, a mapping, a sequence,
	// a scalar value, or an alias to another node. The specific data type of
	// scalar nodes may be obtained via the ShortTag and LongTag methods.
	Kind Kind

	// Style allows customizing the appearance of the node in the tree.
	Style Style

	// Tag holds the YAML tag defining the data type for the value.
	// When decoding, this field will always be set to the resolved tag,
	// even when it wasn't explicitly provided in the YAML content.
	// When encoding, if this field is unset the value type will be
	// implied from the node properties, and if it is set, it will only
	// be serialized into the representation if TaggedStyle is used or
	// the implicit tag diverges from the provided one.
	Tag string

	// Value holds the unescaped and unquoted representation of the value.
	Value string

	// Anchor holds the anchor name for this node, which allows aliases to point to it.
	Anchor string

	// Alias holds the node that this alias points to. Only valid when Kind is AliasNode.
	Alias *Node

	// Content holds contained nodes for documents, mappings, and sequences.
	Content []*Node

	// HeadComment holds any comments in the lines preceding the node and
	// not separated by an empty line. A document's holds, as an
	// EndMarkerLine line, an end marker before the first document with a
	// comment on its line, and the comments around it.
	HeadComment string

	// LineComment holds any comments at the end of the line where the node is in.
	// A document's is the one on the line of its start marker; it ends with
	// a line break when an empty line follows it and lines are not retained.
	// A document with one is written with its start marker, the comment
	// on the marker's line.
	LineComment string

	// LineCommentColumn holds the source column (0-based) of the '#' of
	// LineComment, letting an encoder restore manual comment alignment via
	// Encoder.SetPreserveCommentIndents. Zero when unknown. Only meaningful
	// together with LineComment.
	LineCommentColumn int

	// IndicatorComment holds the comments between the indicator that
	// introduces the node and the node, when the indicator's line holds
	// nothing else and the node starts on a later line: the dash of a
	// block sequence entry, the question mark of an explicit key, the
	// value indicator that starts its line, after an explicit key.
	//
	// Its first line is the comment at the end of the indicator's line,
	// and is empty when there is none. Each line after it is a comment on
	// a line of its own between the indicator and the node's first token,
	// written at the node's indent, an empty line between two of them
	// kept as an empty one: "- #c", "  a" is read as "#c"; "-", "  #c",
	// "  a" as "\n#c"; "- #c", "  #d", "  a" as "#c\n#d". So it is for
	// every kind of node, a block collection included, with a tag or an
	// anchor on a line of its own or with none: its first entry's
	// HeadComment holds the comments past the collection's first token,
	// unless that is its anchor or its tag, which has them as the
	// collection's PropertiesComment, and those before a collection that
	// has no such indicator, the value under its key's line or the root
	// of a document.
	//
	// A node with one is written under its indicator's line: a key after
	// a question mark, and a value after a value indicator that starts
	// its line, its key after a question mark, with its HeadComment
	// under them. So is a key of a flow mapping, which has one when its
	// question mark's line has a comment: with none on that line the
	// comments under it are the key's HeadComment. Where no indicator is
	// written before the node, at the root of a document, for an entry of
	// a flow sequence and for a key of a flow mapping whose comment has
	// no first line, its lines are written before the node, after its
	// HeadComment. A node that reads as nothing has no later line:
	// the comment on its indicator's line is its LineComment. A value
	// written as nothing that has a LineComment has it on the line of its
	// value indicator, its key after a question mark: after a key written
	// without one the comment is read as the key's.
	IndicatorComment string
	// IndicatorCommentColumn holds the source column (0-based) of the '#'
	// of the first line of IndicatorComment, as LineCommentColumn does for
	// LineComment. Zero when unknown.
	IndicatorCommentColumn int

	// IndicatorHeadComment holds the comments on lines of their own
	// between a mapping's key and the value indicator that introduces the
	// node, its value, when that indicator starts its line: "? k", "#c",
	// ": v" is read as "#c" on "v", and so is "{k", "#c", ": v}". So it is
	// whatever the value, a block collection and a node that reads as
	// nothing included, an empty line between two of them kept as an
	// empty one. The comments after the indicator are the node's
	// IndicatorComment, and no HeadComment of its.
	//
	// A node with one is written after a value indicator that starts its
	// line, its key after a question mark, whatever the key: the comments
	// before the indicator, at its column. The form without a question
	// mark has no such place. Where no value indicator is written before
	// the node, at the root of a document, on an entry of a sequence and
	// on a key, its lines are written before the node, before its
	// HeadComment.
	IndicatorHeadComment string

	// PropertiesComment holds the comments between the node's properties,
	// its anchor and its tag, and its content, when the content starts on
	// a line after them.
	//
	// Its first line is the comment at the end of the properties' line,
	// and is empty when there is none. Each line after it is a comment on
	// a line of its own between the properties and the content, written
	// at the node's indent: "- !t #c", "  a" is read as "#c"; "a: &x",
	// "  #c", "  b" as "\n#c"; "- !t #c", "  #d", "  a" as "#c\n#d". The
	// node may be of any kind: the comments between the properties of a
	// block collection and its first entry are the collection's, and that
	// entry has no HeadComment of them: "!t", "#c", "- a" is read as the
	// sequence's "\n#c". An empty line under the comment of the
	// properties' line, with comments after it, is one more line break
	// after that comment, where empty lines are not retained: "- !t #c",
	// "", "  #d", "  a" is read as "#c\n\n#d". When the anchor and the tag
	// are on two lines, the comment of the first one's line, and those
	// between the two, come first, and the comment of the second one's
	// line takes a line of its own after them.
	//
	// A node with one is written as its properties, the comment, then its
	// content on the line under the comment's last, and a key with one as
	// an explicit key. A node written with no anchor and no tag has its
	// lines written before it, after its HeadComment. A node that reads
	// as nothing has no later line: the comment on its properties' line
	// is its LineComment.
	PropertiesComment string

	// PropertiesCommentColumn holds the source column (0-based) of the
	// '#' of the first line of PropertiesComment, as LineCommentColumn
	// does for LineComment. Zero when unknown.
	PropertiesCommentColumn int

	// OpenComment holds the comments between the bracket that opens a flow
	// collection, a sequence's or a mapping's, and what follows it: the
	// collection's first entry, or its closing bracket.
	//
	// Its first line is the comment at the end of the opening bracket's
	// line, and is empty when there is none. Each line after it is a
	// comment on a line of its own between the bracket and what follows
	// it, written at the indent of the entries: "[ #c", "  a ]" is read as
	// "#c"; "[", "  #c", "]" as "\n#c"; "[ #c", "  #d", "  a ]" as
	// "#c\n#d". They are the collection's whether it has entries or not:
	// its first entry has a HeadComment only when it is given one. An
	// empty line between two of the comments is one more line break,
	// where empty lines are not retained: "[ #c", "", "  #d", "  a ]" is
	// read as "#c\n\n#d".
	//
	// A collection with one is written as its opening bracket, the
	// comment, then its entries from the line under the comment's last,
	// or with no entry its closing bracket on that line; one that is a
	// key is written as an explicit key. What its first entry has before
	// it, a HeadComment and the comments written with it, stands between
	// the bracket and that entry: it is written as more lines of this
	// comment, after its own, and is read back as this comment. A
	// collection written in block style has no bracket: its lines are
	// written before its first entry, each on a line of its own, with
	// that entry's HeadComment and before it. Those of a node that is no
	// collection are written before the node, after its HeadComment.
	OpenComment string

	// OpenCommentColumn holds the source column (0-based) of the '#' of the
	// first line of OpenComment, as LineCommentColumn does for LineComment.
	// Zero when unknown.
	OpenCommentColumn int

	// CommaComment holds the comments of the comma that ends the node, an
	// entry of a flow collection, when that comma stands on a line of its
	// own after a comment of the node: its LineComment, or its FootComment,
	// the comments on lines of their own between the node and the comma.
	// In a mapping the comma ends the value, which holds it, as a pair in a
	// sequence: the node written before the comma.
	//
	// Its first line is the comment at the end of the comma's line: "[a #c",
	// ", #d", "b]" is read as the CommaComment "#d" of "a". After the last entry's comma, the
	// lines after it are the comments on lines of their own between the
	// comma and the closing bracket; after any other comma those are the
	// HeadComment of the next entry. Where the node has no such comment, the
	// one on the comma's line is the node's LineComment, as it is when the
	// comma follows the node on its line: "[a", ", #d", "b]" is read as a
	// LineComment "#d", and the lines after it as its FootComment.
	//
	// A node with one is written with its LineComment and its FootComment,
	// then the comma on a line of its own, then this comment; the lines past
	// the first of a node before another entry are written as that entry's
	// HeadComment, before it. A node with none of the two comments has the
	// first line written as its LineComment, after the comma, and the
	// others as its FootComment. A node that no comma ends, the root or an
	// entry of a block collection, has its lines written after it, each on
	// a line of its own, after its FootComment; a key, after its value.
	CommaComment string

	// CommaCommentColumn holds the source column (0-based) of the '#' of
	// the first line of CommaComment, as LineCommentColumn does for
	// LineComment. Zero when unknown.
	CommaCommentColumn int

	// FootComment holds any comments following the node and before empty lines.
	FootComment string

	// EndComment holds the comments of a document's end marker, "...".
	//
	// Its first line is the comment at the end of the marker's line, and
	// is empty when there is none. The lines after it are the comments on
	// lines of their own after the marker, an empty line between two of
	// them kept as an empty one, up to the last end marker of those in a
	// row: each marker more is a line of it, an EndMarkerLine, when a
	// comment stands on its line or before it, since it ends nothing. At
	// the end of the stream the comments after the last marker are lines
	// of it too: "a", "... #e" is read as "#e"; "a", "...", "#n" as
	// "\n#n"; "a", "... #e", "... #f" as "#e\n\x00... #f".
	//
	// Before another document, the comments that start on the line right
	// under the last marker's line, up to the first empty line, are lines
	// of it, and it then ends with a line break for that empty line, which
	// is written only before a head comment of the next document; the
	// comments after the empty line are that document's HeadComment.
	// Those comments with no empty line under them are the next
	// document's HeadComment, the one exception: "a", "...", "#c", "---",
	// "b" reads "#c" as the head of "b"'s document. So "a", "...", "#c",
	// "", "#h", "---", "b" reads this as "\n#c\n" and the head as "#h", and
	// "a", "...", "#c", "", "---", "b" reads this as "\n#c", written with
	// no empty line under it, after which it reads as the head. It ends
	// with that line break too when the empty line stands right under
	// its last line, the comment of the marker's line or a marker more:
	// "a", "... #e", "...", "", "#h", "---" reads this as "#e\n\x00...\n"
	// and the head as "#h".
	//
	// A document with one is written with its end marker, the first line
	// on the marker's line, padded as a line comment, and the others under
	// it; empty lines alone, EmptyLine, are no comment, and are written
	// with no marker. A node that is no document has its lines written
	// after it, after its FootComment.
	EndComment string

	// EndCommentColumn holds the source column (0-based) of the '#' of the
	// first line of EndComment, as LineCommentColumn does for LineComment.
	// Zero when unknown.
	EndCommentColumn int

	// Line and Column hold the node position in the decoded YAML text.
	// These fields are not respected when encoding the node.
	Line   int
	Column int

	// Directives holds the directives of a document, in their order. Only
	// a DocumentNode has them.
	Directives []Directive
}

// Directive is a directive of a document: a line that starts with % before
// the document's start marker.
type Directive struct {
	// Name is YAML, TAG, or the name of a reserved directive: one this
	// version of YAML gives no meaning to, which is kept and has no effect.
	Name string

	// Parameters holds what follows the name: the version of a %YAML
	// directive, such as 1.2, the handle and the prefix of a %TAG
	// directive, or the words of a reserved one. When encoding, a tag that
	// starts with the prefix of a %TAG directive is written with its
	// handle. A version above 1.2 in its minor number is read as 1.2.
	Parameters []string

	// HeadComment holds any comments in the lines preceding the directive.
	HeadComment string

	// LineComment holds any comment at the end of the directive's line, and
	// LineCommentColumn its column, as on a Node.
	LineComment       string
	LineCommentColumn int
}

// IsZero returns whether the node has all of its fields unset.
func (n *Node) IsZero() bool {
	return n.Kind == 0 && n.Style == 0 && n.Tag == "" && n.Value == "" && n.Anchor == "" && n.Alias == nil &&
		n.Content == nil &&
		n.HeadComment == "" &&
		n.LineComment == "" &&
		n.LineCommentColumn == 0 &&
		n.IndicatorComment == "" &&
		n.IndicatorCommentColumn == 0 &&
		n.IndicatorHeadComment == "" &&
		n.PropertiesComment == "" &&
		n.PropertiesCommentColumn == 0 &&
		n.OpenComment == "" &&
		n.OpenCommentColumn == 0 &&
		n.CommaComment == "" &&
		n.CommaCommentColumn == 0 &&
		n.FootComment == "" &&
		n.EndComment == "" &&
		n.EndCommentColumn == 0 &&
		n.Line == 0 &&
		n.Column == 0 &&
		n.Directives == nil
}

// LongTag returns the long form of the tag that indicates the data type for
// the node. If the Tag field isn't explicitly defined, one will be computed
// based on the node properties.
func (n *Node) LongTag() string {
	return longTag(n.ShortTag())
}

// ShortTag returns the short form of the YAML tag that indicates data type for
// the node. If the Tag field isn't explicitly defined, one will be computed
// based on the node properties.
func (n *Node) ShortTag() string {
	if n.indicatedString() {
		return strTag
	}

	if n.Tag == "" || n.Tag == "!" {
		switch n.Kind {
		case MappingNode:
			return mapTag
		case SequenceNode:
			return seqTag
		case AliasNode:
			if n.Alias != nil {
				return n.Alias.ShortTag()
			}
		case ScalarNode:
			tag, _ := resolve("", n.Value)
			return tag
		case 0:
			// Special case to make the zero value convenient.
			if n.IsZero() {
				return nullTag
			}
		}

		return ""
	}

	return shortTag(n.Tag)
}

// SetString is a convenience function that sets the node to a string value
// and defines its style in a pleasant way depending on its content.
func (n *Node) SetString(s string) {
	n.Kind = ScalarNode
	if utf8.ValidString(s) {
		n.Value = s
		n.Tag = strTag
	} else {
		n.Value = encodeBase64(s)
		n.Tag = binaryTag
	}

	if strings.Contains(n.Value, "\n") {
		n.Style = LiteralStyle
	}
}

func (n *Node) indicatedString() bool {
	return n.Kind == ScalarNode &&
		(shortTag(n.Tag) == strTag || n.Tag == "!" ||
			n.Tag == "" && n.Style&(SingleQuotedStyle|DoubleQuotedStyle|LiteralStyle|FoldedStyle) != 0)
}

// --------------------------------------------------------------------------
// Maintain a mapping of keys to structure field indexes

// The code in this section was copied from mgo/bson.

// structInfo holds details for the serialization of fields of
// a given struct.
type structInfo struct {
	FieldsMap  map[string]fieldInfo
	FieldsList []fieldInfo

	// InlineMap is the number of the field in the struct that
	// contains an ,inline map, or -1 if there's none.
	InlineMap int

	// InlineUnmarshalers holds indexes to inlined fields that
	// contain unmarshaler values.
	InlineUnmarshalers [][]int
}

type fieldInfo struct {
	Key       string
	Num       int
	OmitEmpty bool
	Flow      bool
	// Id holds the unique field identifier, so we can cheaply
	// check for field duplicates without maintaining an extra map.
	Id int

	// Inline holds the field index if the field is part of an inlined struct.
	Inline []int
}

var (
	structMap       = make(map[reflect.Type]*structInfo)
	fieldMapMutex   sync.RWMutex
	unmarshalerType = reflect.TypeFor[Unmarshaler]()
)

func getStructInfo(st reflect.Type) (*structInfo, error) {
	fieldMapMutex.RLock()

	sinfo, found := structMap[st]

	fieldMapMutex.RUnlock()

	if found {
		return sinfo, nil
	}

	n := st.NumField()
	fieldsMap := make(map[string]fieldInfo)
	fieldsList := make([]fieldInfo, 0, n)
	inlineMap := -1
	inlineUnmarshalers := [][]int(nil)

	for i := 0; i != n; i++ {
		field := st.Field(i)
		if field.PkgPath != "" && !field.Anonymous {
			continue // Private field
		}

		info := fieldInfo{Num: i}

		tag := field.Tag.Get("yaml")
		if tag == "" && !strings.Contains(string(field.Tag), ":") {
			tag = string(field.Tag)
		}

		if tag == "-" {
			continue
		}

		inline := false

		fields := strings.Split(tag, ",")
		if len(fields) > 1 {
			for _, flag := range fields[1:] {
				switch flag {
				case "omitempty":
					info.OmitEmpty = true
				case "flow":
					info.Flow = true
				case "inline":
					inline = true
				default:
					return nil, fmt.Errorf("unsupported flag %q in tag %q of type %s", flag, tag, st)
				}
			}

			tag = fields[0]
		}

		if inline {
			switch field.Type.Kind() {
			case reflect.Map:
				if inlineMap >= 0 {
					return nil, errors.New("multiple ,inline maps in struct " + st.String())
				}

				if field.Type.Key() != reflect.TypeOf("") {
					return nil, errors.New("option ,inline needs a map with string keys in struct " + st.String())
				}

				inlineMap = info.Num
			case reflect.Struct, reflect.Pointer:
				ftype := field.Type
				for ftype.Kind() == reflect.Pointer {
					ftype = ftype.Elem()
				}

				if ftype.Kind() != reflect.Struct {
					return nil, errors.New("option ,inline may only be used on a struct or map field")
				}

				if reflect.PointerTo(ftype).Implements(unmarshalerType) {
					inlineUnmarshalers = append(inlineUnmarshalers, []int{i})
				} else {
					var err error

					sinfo, err = getStructInfo(ftype)
					if err != nil {
						return nil, err
					}

					for _, index := range sinfo.InlineUnmarshalers {
						inlineUnmarshalers = append(inlineUnmarshalers, append([]int{i}, index...))
					}

					for _, finfo := range sinfo.FieldsList {
						if _, found = fieldsMap[finfo.Key]; found {
							msg := "duplicated key '" + finfo.Key + "' in struct " + st.String()
							return nil, errors.New(msg)
						}

						if finfo.Inline == nil {
							finfo.Inline = []int{i, finfo.Num}
						} else {
							finfo.Inline = append([]int{i}, finfo.Inline...)
						}

						finfo.Id = len(fieldsList)
						fieldsMap[finfo.Key] = finfo
						fieldsList = append(fieldsList, finfo)
					}
				}
			default:
				return nil, errors.New("option ,inline may only be used on a struct or map field")
			}

			continue
		}

		if tag != "" {
			info.Key = tag
		} else {
			info.Key = strings.ToLower(field.Name)
		}

		if _, found = fieldsMap[info.Key]; found {
			msg := "duplicated key '" + info.Key + "' in struct " + st.String()
			return nil, errors.New(msg)
		}

		info.Id = len(fieldsList)
		fieldsList = append(fieldsList, info)
		fieldsMap[info.Key] = info
	}

	sinfo = &structInfo{
		FieldsMap:          fieldsMap,
		FieldsList:         fieldsList,
		InlineMap:          inlineMap,
		InlineUnmarshalers: inlineUnmarshalers,
	}

	fieldMapMutex.Lock()
	structMap[st] = sinfo
	fieldMapMutex.Unlock()

	return sinfo, nil
}

// IsZeroer is used to check whether an object is zero to
// determine whether it should be omitted when marshaling
// with the omitempty flag. One notable implementation
// is time.Time.
type IsZeroer interface {
	IsZero() bool
}

func isZero(v reflect.Value) bool {
	kind := v.Kind()
	if z, ok := v.Interface().(IsZeroer); ok {
		if (kind == reflect.Pointer || kind == reflect.Interface) && v.IsNil() {
			return true
		}

		return z.IsZero()
	}

	switch kind {
	case reflect.String:
		return len(v.String()) == 0
	case reflect.Interface, reflect.Pointer:
		return v.IsNil()
	case reflect.Slice:
		return v.Len() == 0
	case reflect.Map:
		return v.Len() == 0
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Struct:
		vt := v.Type()
		for i := v.NumField() - 1; i >= 0; i-- {
			if vt.Field(i).PkgPath != "" {
				continue // Private field
			}

			if !isZero(v.Field(i)) {
				return false
			}
		}

		return true
	}

	return false
}
