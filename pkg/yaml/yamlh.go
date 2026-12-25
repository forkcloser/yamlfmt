//
// Copyright (c) 2011-2019 Canonical Ltd
// Copyright (c) 2006-2010 Kirill Simonov
//
// Permission is hereby granted, free of charge, to any person obtaining a copy of
// this software and associated documentation files (the "Software"), to deal in
// the Software without restriction, including without limitation the rights to
// use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies
// of the Software, and to permit persons to whom the Software is furnished to do
// so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package yaml

import (
	"fmt"
	"io"
)

// The version directive data.
type yaml_version_directive_t struct {
	major int8 // The major version number.
	minor int8 // The minor version number.
}

// The tag directive data.
type yaml_tag_directive_t struct {
	handle []byte // The tag handle.
	prefix []byte // The tag prefix.
}

// A directive as its line is written: %YAML with a version, %TAG with a
// handle and a prefix, or a reserved one with its name and its parameters,
// and the comments over it and on its line.
type yaml_directive_t struct {
	version *yaml_version_directive_t // nil on any other directive
	tag     yaml_tag_directive_t

	name       []byte // nil but on a reserved directive
	parameters [][]byte

	head_comment        []byte
	line_comment        []byte
	line_comment_column int
}

type yaml_encoding_t int

// The stream encoding.
const (
	// Let the parser choose the encoding.
	yaml_ANY_ENCODING yaml_encoding_t = iota

	yaml_UTF8_ENCODING    // The default UTF-8 encoding.
	yaml_UTF16LE_ENCODING // The UTF-16-LE encoding with BOM.
	yaml_UTF16BE_ENCODING // The UTF-16-BE encoding with BOM.
)

type yaml_break_t int

// Line break types.
const (
	// Let the parser choose the break type.
	yaml_ANY_BREAK yaml_break_t = iota

	yaml_CR_BREAK   // Use CR for line breaks (Mac style).
	yaml_LN_BREAK   // Use LN for line breaks (Unix style).
	yaml_CRLN_BREAK // Use CR LN for line breaks (DOS style).
)

type yaml_error_type_t int

// Many bad things could happen with the parser and emitter.
const (
	// No error is produced.
	yaml_NO_ERROR yaml_error_type_t = iota

	yaml_MEMORY_ERROR   // Cannot allocate or reallocate a block of memory.
	yaml_READER_ERROR   // Cannot read or decode the input stream.
	yaml_SCANNER_ERROR  // Cannot scan the input stream.
	yaml_PARSER_ERROR   // Cannot parse the input stream.
	yaml_COMPOSER_ERROR // Cannot compose a YAML document.
	yaml_WRITER_ERROR   // Cannot write to the output stream.
	yaml_EMITTER_ERROR  // Cannot emit a YAML stream.
)

// The pointer position.
type yaml_mark_t struct {
	index  int // The position index.
	line   int // The position line.
	column int // The position column.
}

// Node Styles

type yaml_style_t int8

type yaml_scalar_style_t yaml_style_t

// Scalar styles.
const (
	// Let the emitter choose the style.
	yaml_ANY_SCALAR_STYLE yaml_scalar_style_t = 0

	yaml_PLAIN_SCALAR_STYLE         yaml_scalar_style_t = 1 << iota // The plain scalar style.
	yaml_SINGLE_QUOTED_SCALAR_STYLE                                 // The single-quoted scalar style.
	yaml_DOUBLE_QUOTED_SCALAR_STYLE                                 // The double-quoted scalar style.
	yaml_LITERAL_SCALAR_STYLE                                       // The literal scalar style.
	yaml_FOLDED_SCALAR_STYLE                                        // The folded scalar style.
)

type yaml_sequence_style_t yaml_style_t

// Sequence styles.
const (
	// Let the emitter choose the style.
	_ yaml_sequence_style_t = iota

	yaml_BLOCK_SEQUENCE_STYLE // The block sequence style.
	yaml_FLOW_SEQUENCE_STYLE  // The flow sequence style.
)

type yaml_mapping_style_t yaml_style_t

// Mapping styles.
const (
	// Let the emitter choose the style.
	_ yaml_mapping_style_t = iota

	yaml_BLOCK_MAPPING_STYLE // The block mapping style.
	yaml_FLOW_MAPPING_STYLE  // The flow mapping style.
)

// Tokens

type yaml_token_type_t int

// Token types.
const (
	// An empty token.
	yaml_NO_TOKEN yaml_token_type_t = iota

	yaml_STREAM_START_TOKEN // A STREAM-START token.
	yaml_STREAM_END_TOKEN   // A STREAM-END token.

	yaml_VERSION_DIRECTIVE_TOKEN  // A VERSION-DIRECTIVE token.
	yaml_TAG_DIRECTIVE_TOKEN      // A TAG-DIRECTIVE token.
	yaml_RESERVED_DIRECTIVE_TOKEN // A directive that is neither of them.
	yaml_DOCUMENT_START_TOKEN     // A DOCUMENT-START token.
	yaml_DOCUMENT_END_TOKEN       // A DOCUMENT-END token.

	yaml_BLOCK_SEQUENCE_START_TOKEN // A BLOCK-SEQUENCE-START token.
	yaml_BLOCK_MAPPING_START_TOKEN  // A BLOCK-SEQUENCE-END token.
	yaml_BLOCK_END_TOKEN            // A BLOCK-END token.

	yaml_FLOW_SEQUENCE_START_TOKEN // A FLOW-SEQUENCE-START token.
	yaml_FLOW_SEQUENCE_END_TOKEN   // A FLOW-SEQUENCE-END token.
	yaml_FLOW_MAPPING_START_TOKEN  // A FLOW-MAPPING-START token.
	yaml_FLOW_MAPPING_END_TOKEN    // A FLOW-MAPPING-END token.

	yaml_BLOCK_ENTRY_TOKEN // A BLOCK-ENTRY token.
	yaml_FLOW_ENTRY_TOKEN  // A FLOW-ENTRY token.
	yaml_KEY_TOKEN         // A KEY token.
	yaml_VALUE_TOKEN       // A VALUE token.

	yaml_ALIAS_TOKEN  // An ALIAS token.
	yaml_ANCHOR_TOKEN // An ANCHOR token.
	yaml_TAG_TOKEN    // A TAG token.
	yaml_SCALAR_TOKEN // A SCALAR token.
)

func (tt yaml_token_type_t) String() string {
	switch tt {
	case yaml_NO_TOKEN:
		return "yaml_NO_TOKEN"
	case yaml_STREAM_START_TOKEN:
		return "yaml_STREAM_START_TOKEN"
	case yaml_STREAM_END_TOKEN:
		return "yaml_STREAM_END_TOKEN"
	case yaml_VERSION_DIRECTIVE_TOKEN:
		return "yaml_VERSION_DIRECTIVE_TOKEN"
	case yaml_TAG_DIRECTIVE_TOKEN:
		return "yaml_TAG_DIRECTIVE_TOKEN"
	case yaml_RESERVED_DIRECTIVE_TOKEN:
		return "yaml_RESERVED_DIRECTIVE_TOKEN"
	case yaml_DOCUMENT_START_TOKEN:
		return "yaml_DOCUMENT_START_TOKEN"
	case yaml_DOCUMENT_END_TOKEN:
		return "yaml_DOCUMENT_END_TOKEN"
	case yaml_BLOCK_SEQUENCE_START_TOKEN:
		return "yaml_BLOCK_SEQUENCE_START_TOKEN"
	case yaml_BLOCK_MAPPING_START_TOKEN:
		return "yaml_BLOCK_MAPPING_START_TOKEN"
	case yaml_BLOCK_END_TOKEN:
		return "yaml_BLOCK_END_TOKEN"
	case yaml_FLOW_SEQUENCE_START_TOKEN:
		return "yaml_FLOW_SEQUENCE_START_TOKEN"
	case yaml_FLOW_SEQUENCE_END_TOKEN:
		return "yaml_FLOW_SEQUENCE_END_TOKEN"
	case yaml_FLOW_MAPPING_START_TOKEN:
		return "yaml_FLOW_MAPPING_START_TOKEN"
	case yaml_FLOW_MAPPING_END_TOKEN:
		return "yaml_FLOW_MAPPING_END_TOKEN"
	case yaml_BLOCK_ENTRY_TOKEN:
		return "yaml_BLOCK_ENTRY_TOKEN"
	case yaml_FLOW_ENTRY_TOKEN:
		return "yaml_FLOW_ENTRY_TOKEN"
	case yaml_KEY_TOKEN:
		return "yaml_KEY_TOKEN"
	case yaml_VALUE_TOKEN:
		return "yaml_VALUE_TOKEN"
	case yaml_ALIAS_TOKEN:
		return "yaml_ALIAS_TOKEN"
	case yaml_ANCHOR_TOKEN:
		return "yaml_ANCHOR_TOKEN"
	case yaml_TAG_TOKEN:
		return "yaml_TAG_TOKEN"
	case yaml_SCALAR_TOKEN:
		return "yaml_SCALAR_TOKEN"
	}

	return "<unknown token>"
}

// The token structure.
type yaml_token_t struct {
	// The token type.
	typ yaml_token_type_t

	// The start/end of the token.
	start_mark, end_mark yaml_mark_t

	// The stream encoding (for yaml_STREAM_START_TOKEN).
	encoding yaml_encoding_t

	// The alias/anchor/scalar value, tag/tag directive handle or reserved
	// directive name (for yaml_ALIAS_TOKEN, yaml_ANCHOR_TOKEN,
	// yaml_SCALAR_TOKEN, yaml_TAG_TOKEN, yaml_TAG_DIRECTIVE_TOKEN,
	// yaml_RESERVED_DIRECTIVE_TOKEN).
	value []byte

	// The parameters of a reserved directive (for yaml_RESERVED_DIRECTIVE_TOKEN).
	parameters [][]byte

	// The tag suffix (for yaml_TAG_TOKEN).
	suffix []byte

	// The tag directive prefix (for yaml_TAG_DIRECTIVE_TOKEN).
	prefix []byte

	// The scalar style (for yaml_SCALAR_TOKEN).
	style yaml_scalar_style_t

	// The version directive major/minor (for yaml_VERSION_DIRECTIVE_TOKEN).
	major, minor int8

	// open_comment is the comments between the bracket that opens a flow
	// collection and the token after it (for yaml_FLOW_SEQUENCE_START_TOKEN
	// and yaml_FLOW_MAPPING_START_TOKEN): its first line the one at the end
	// of the bracket's line, empty when there is none, the others those on
	// lines of their own under it. open_comment_column is the source column
	// of the '#' of that first line.
	open_comment        []byte
	open_comment_column int
}

// Whether the token is a directive's.
func (t *yaml_token_t) directive() bool {
	return t.typ == yaml_VERSION_DIRECTIVE_TOKEN || t.typ == yaml_TAG_DIRECTIVE_TOKEN ||
		t.typ == yaml_RESERVED_DIRECTIVE_TOKEN
}

// Events

type yaml_event_type_t int8

// Event types.
const (
	// An empty event.
	yaml_NO_EVENT yaml_event_type_t = iota

	yaml_STREAM_START_EVENT   // A STREAM-START event.
	yaml_STREAM_END_EVENT     // A STREAM-END event.
	yaml_DOCUMENT_START_EVENT // A DOCUMENT-START event.
	yaml_DOCUMENT_END_EVENT   // A DOCUMENT-END event.
	yaml_ALIAS_EVENT          // An ALIAS event.
	yaml_SCALAR_EVENT         // A SCALAR event.
	yaml_SEQUENCE_START_EVENT // A SEQUENCE-START event.
	yaml_SEQUENCE_END_EVENT   // A SEQUENCE-END event.
	yaml_MAPPING_START_EVENT  // A MAPPING-START event.
	yaml_MAPPING_END_EVENT    // A MAPPING-END event.
	yaml_TAIL_COMMENT_EVENT
)

var eventStrings = []string{
	yaml_NO_EVENT:             "none",
	yaml_STREAM_START_EVENT:   "stream start",
	yaml_STREAM_END_EVENT:     "stream end",
	yaml_DOCUMENT_START_EVENT: "document start",
	yaml_DOCUMENT_END_EVENT:   "document end",
	yaml_ALIAS_EVENT:          "alias",
	yaml_SCALAR_EVENT:         "scalar",
	yaml_SEQUENCE_START_EVENT: "sequence start",
	yaml_SEQUENCE_END_EVENT:   "sequence end",
	yaml_MAPPING_START_EVENT:  "mapping start",
	yaml_MAPPING_END_EVENT:    "mapping end",
	yaml_TAIL_COMMENT_EVENT:   "tail comment",
}

func (e yaml_event_type_t) String() string {
	if e < 0 || int(e) >= len(eventStrings) {
		return fmt.Sprintf("unknown event %d", e)
	}

	return eventStrings[e]
}

// The event structure.
type yaml_event_t struct {
	// The event type.
	typ yaml_event_type_t

	// The start and end of the event.
	start_mark, end_mark yaml_mark_t

	// The document encoding (for yaml_STREAM_START_EVENT).
	encoding yaml_encoding_t

	// The directives, in their order (for yaml_DOCUMENT_START_EVENT).
	directives []yaml_directive_t

	// The comments
	head_comment []byte
	line_comment []byte
	foot_comment []byte
	tail_comment []byte

	// indicator_comment is the comments between the indicator that
	// introduces the node and the node, which starts on a later line: its
	// first line the one at the end of the indicator's line, empty when
	// there is none, the others those on lines of their own under it.
	// indicator_comment_column is the source column of the '#' of that
	// first line, as line_comment_column is for line_comment.
	indicator_comment        []byte
	indicator_comment_column int

	// indicator_head_comment is the comments on lines of their own between
	// the node's key and its value indicator, which starts its line.
	indicator_head_comment []byte

	// properties_comment is the comments between the node's properties,
	// its anchor and its tag, and its content, which starts on a later
	// line: its first line the one at the end of the properties' line,
	// empty when there is none, the others those on lines of their own
	// under it. properties_comment_column is the source column of the '#'
	// of that first line, as line_comment_column is of line_comment.
	properties_comment        []byte
	properties_comment_column int

	// open_comment is the comments between the bracket that opens the flow
	// collection the event starts and the token after it: its first line
	// the one at the end of the bracket's line, empty when there is none,
	// the others those on lines of their own under it. open_comment_column
	// is the source column of the '#' of that first line, as
	// line_comment_column is of line_comment.
	open_comment        []byte
	open_comment_column int

	// end_comment is the comments of the end marker of the document the
	// event ends: its first line the one at the end of the marker's line,
	// empty when there is none, the others those on lines of their own
	// after it at the end of the stream. end_comment_column is the source
	// column of the '#' of that first line, as line_comment_column is of
	// line_comment.
	end_comment        []byte
	end_comment_column int

	// comma_comment is the comments between the comma that ends the node, an
	// entry of a flow collection, and what follows it, when the comma stands
	// on a line of its own after a comment of the node: its first line the
	// one at the end of the comma's line, the others those on lines of their
	// own under it, before the closing bracket. comma_comment_column is the
	// source column of the '#' of that first line. On the event that ends
	// the node: a scalar's, an alias's, or a collection's end.
	comma_comment        []byte
	comma_comment_column int

	// joined is whether the flow sequence the event starts is written with
	// its brackets against those of its items, which are collections: the
	// items add no indent and take no line of their own.
	joined bool

	// line_comment_column is the source column of the '#' of line_comment,
	// carried so the emitter can restore manual comment alignment (see
	// preserve_comment_indents on the emitter). Zero when unknown.
	line_comment_column int

	// The anchor (for yaml_SCALAR_EVENT, yaml_SEQUENCE_START_EVENT, yaml_MAPPING_START_EVENT, yaml_ALIAS_EVENT).
	anchor []byte

	// The tag (for yaml_SCALAR_EVENT, yaml_SEQUENCE_START_EVENT, yaml_MAPPING_START_EVENT).
	tag []byte

	// The scalar value (for yaml_SCALAR_EVENT).
	value []byte

	// Is the document start/end indicator implicit, or the tag optional?
	// (for yaml_DOCUMENT_START_EVENT, yaml_DOCUMENT_END_EVENT, yaml_SEQUENCE_START_EVENT, yaml_MAPPING_START_EVENT,
	// yaml_SCALAR_EVENT).
	implicit bool

	// Is the tag optional for any non-plain style? (for yaml_SCALAR_EVENT).
	quoted_implicit bool

	// The style (for yaml_SCALAR_EVENT, yaml_SEQUENCE_START_EVENT, yaml_MAPPING_START_EVENT).
	style yaml_style_t
}

func (e *yaml_event_t) scalar_style() yaml_scalar_style_t { return yaml_scalar_style_t(e.style) }

func (e *yaml_event_t) sequence_style() yaml_sequence_style_t { return yaml_sequence_style_t(e.style) }

func (e *yaml_event_t) mapping_style() yaml_mapping_style_t { return yaml_mapping_style_t(e.style) }

// The prototype of a read handler.
//
// The read handler is called when the parser needs to read more bytes from the
// source. The handler should write not more than size bytes to the buffer.
// The number of written bytes should be set to the size_read variable.
//
// [in,out]   data        A pointer to an application data specified by
//
//	yaml_parser_set_input().
//
// [out]      buffer      The buffer to write the data from the source.
// [in]       size        The size of the buffer.
// [out]      size_read   The actual number of bytes read from the source.
//
// On success, the handler should return 1.  If the handler failed,
// the returned value should be 0. On EOF, the handler should set the
// size_read to 0 and return 1.
type yaml_read_handler_t func(parser *yaml_parser_t, buffer []byte) (n int, err error)

// This structure holds information about a potential simple key.
type yaml_simple_key_t struct {
	possible     bool        // Is a simple key possible?
	required     bool        // Is a simple key required?
	token_number int         // The number of the token.
	mark         yaml_mark_t // The position mark.
}

// The states of the parser.
type yaml_parser_state_t int

const (
	yaml_PARSE_STREAM_START_STATE yaml_parser_state_t = iota

	yaml_PARSE_IMPLICIT_DOCUMENT_START_STATE           // Expect the beginning of an implicit document.
	yaml_PARSE_DOCUMENT_START_STATE                    // Expect DOCUMENT-START.
	yaml_PARSE_DOCUMENT_CONTENT_STATE                  // Expect the content of a document.
	yaml_PARSE_DOCUMENT_END_STATE                      // Expect DOCUMENT-END.
	yaml_PARSE_BLOCK_NODE_STATE                        // Expect a block node.
	yaml_PARSE_BLOCK_NODE_OR_INDENTLESS_SEQUENCE_STATE // Expect a block node or indentless sequence.
	yaml_PARSE_FLOW_NODE_STATE                         // Expect a flow node.
	yaml_PARSE_BLOCK_SEQUENCE_FIRST_ENTRY_STATE        // Expect the first entry of a block sequence.
	yaml_PARSE_BLOCK_SEQUENCE_ENTRY_STATE              // Expect an entry of a block sequence.
	yaml_PARSE_INDENTLESS_SEQUENCE_ENTRY_STATE         // Expect an entry of an indentless sequence.
	yaml_PARSE_BLOCK_MAPPING_FIRST_KEY_STATE           // Expect the first key of a block mapping.
	yaml_PARSE_BLOCK_MAPPING_KEY_STATE                 // Expect a block mapping key.
	yaml_PARSE_BLOCK_MAPPING_VALUE_STATE               // Expect a block mapping value.
	yaml_PARSE_FLOW_SEQUENCE_FIRST_ENTRY_STATE         // Expect the first entry of a flow sequence.
	yaml_PARSE_FLOW_SEQUENCE_ENTRY_STATE               // Expect an entry of a flow sequence.
	yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_KEY_STATE   // Expect a key of an ordered mapping.
	yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_VALUE_STATE // Expect a value of an ordered mapping.
	yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_END_STATE   // Expect the and of an ordered mapping entry.
	yaml_PARSE_FLOW_MAPPING_FIRST_KEY_STATE            // Expect the first key of a flow mapping.
	yaml_PARSE_FLOW_MAPPING_KEY_STATE                  // Expect a key of a flow mapping.
	yaml_PARSE_FLOW_MAPPING_VALUE_STATE                // Expect a value of a flow mapping.
	yaml_PARSE_FLOW_MAPPING_EMPTY_VALUE_STATE          // Expect an empty value of a flow mapping.
	yaml_PARSE_END_STATE                               // Expect nothing.
)

func (ps yaml_parser_state_t) String() string {
	switch ps {
	case yaml_PARSE_STREAM_START_STATE:
		return "yaml_PARSE_STREAM_START_STATE"
	case yaml_PARSE_IMPLICIT_DOCUMENT_START_STATE:
		return "yaml_PARSE_IMPLICIT_DOCUMENT_START_STATE"
	case yaml_PARSE_DOCUMENT_START_STATE:
		return "yaml_PARSE_DOCUMENT_START_STATE"
	case yaml_PARSE_DOCUMENT_CONTENT_STATE:
		return "yaml_PARSE_DOCUMENT_CONTENT_STATE"
	case yaml_PARSE_DOCUMENT_END_STATE:
		return "yaml_PARSE_DOCUMENT_END_STATE"
	case yaml_PARSE_BLOCK_NODE_STATE:
		return "yaml_PARSE_BLOCK_NODE_STATE"
	case yaml_PARSE_BLOCK_NODE_OR_INDENTLESS_SEQUENCE_STATE:
		return "yaml_PARSE_BLOCK_NODE_OR_INDENTLESS_SEQUENCE_STATE"
	case yaml_PARSE_FLOW_NODE_STATE:
		return "yaml_PARSE_FLOW_NODE_STATE"
	case yaml_PARSE_BLOCK_SEQUENCE_FIRST_ENTRY_STATE:
		return "yaml_PARSE_BLOCK_SEQUENCE_FIRST_ENTRY_STATE"
	case yaml_PARSE_BLOCK_SEQUENCE_ENTRY_STATE:
		return "yaml_PARSE_BLOCK_SEQUENCE_ENTRY_STATE"
	case yaml_PARSE_INDENTLESS_SEQUENCE_ENTRY_STATE:
		return "yaml_PARSE_INDENTLESS_SEQUENCE_ENTRY_STATE"
	case yaml_PARSE_BLOCK_MAPPING_FIRST_KEY_STATE:
		return "yaml_PARSE_BLOCK_MAPPING_FIRST_KEY_STATE"
	case yaml_PARSE_BLOCK_MAPPING_KEY_STATE:
		return "yaml_PARSE_BLOCK_MAPPING_KEY_STATE"
	case yaml_PARSE_BLOCK_MAPPING_VALUE_STATE:
		return "yaml_PARSE_BLOCK_MAPPING_VALUE_STATE"
	case yaml_PARSE_FLOW_SEQUENCE_FIRST_ENTRY_STATE:
		return "yaml_PARSE_FLOW_SEQUENCE_FIRST_ENTRY_STATE"
	case yaml_PARSE_FLOW_SEQUENCE_ENTRY_STATE:
		return "yaml_PARSE_FLOW_SEQUENCE_ENTRY_STATE"
	case yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_KEY_STATE:
		return "yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_KEY_STATE"
	case yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_VALUE_STATE:
		return "yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_VALUE_STATE"
	case yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_END_STATE:
		return "yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_END_STATE"
	case yaml_PARSE_FLOW_MAPPING_FIRST_KEY_STATE:
		return "yaml_PARSE_FLOW_MAPPING_FIRST_KEY_STATE"
	case yaml_PARSE_FLOW_MAPPING_KEY_STATE:
		return "yaml_PARSE_FLOW_MAPPING_KEY_STATE"
	case yaml_PARSE_FLOW_MAPPING_VALUE_STATE:
		return "yaml_PARSE_FLOW_MAPPING_VALUE_STATE"
	case yaml_PARSE_FLOW_MAPPING_EMPTY_VALUE_STATE:
		return "yaml_PARSE_FLOW_MAPPING_EMPTY_VALUE_STATE"
	case yaml_PARSE_END_STATE:
		return "yaml_PARSE_END_STATE"
	}

	return "<unknown parser state>"
}

// The parser structure.
//
// All members are internal. Manage the structure using the
// yaml_parser_ family of functions.
type yaml_parser_t struct {
	// Option

	scan_folded_as_literal bool
	retain_lines           bool // Keep the empty lines between tokens as lines of the comments around them.

	// Error handling

	error yaml_error_type_t // Error type.

	problem string // Error description.

	// The byte about which the problem occurred.
	problem_offset int
	problem_value  int
	problem_mark   yaml_mark_t

	// The error context.
	context      string
	context_mark yaml_mark_t

	// Reader stuff

	read_handler yaml_read_handler_t // Read handler.

	input_reader io.Reader // File input data.
	input        []byte    // String input data.
	input_pos    int

	eof bool // EOF flag

	buffer     []byte // The working buffer.
	buffer_pos int    // The current position of the buffer.

	unread int // The number of unread characters in the buffer.

	newlines int // The number of line breaks since last non-break/non-blank character

	raw_buffer     []byte // The raw buffer.
	raw_buffer_pos int    // The current position of the buffer.

	encoding yaml_encoding_t // The input encoding.

	offset int         // The offset of the current position (in bytes).
	mark   yaml_mark_t // The mark of the current position.

	// Comments

	head_comment []byte // The current head comments
	line_comment []byte // The current line comments
	foot_comment []byte // The current foot comments
	// foot_comment_marks are, for each foot comment unfolded into
	// foot_comment, where its text starts there and its token mark: the
	// token it is the foot of, or the comment's own start when dedented. A
	// peek past an entry unfolds the next entry's foot with the prior one's,
	// and the marks tell them apart.
	foot_comment_marks []yaml_foot_mark_t
	tail_comment       []byte // Foot comment that happens at the end of a block.
	stem_comment       []byte // Comment in item preceding a nested structure (list inside list item, etc)

	line_comment_column int // Source column of the '#' of line_comment (see the field of the same name on the event).
	// line_comment_lines are the lines the current line comments start on,
	// one per comment unfolded into line_comment, in order: they tell a
	// comment on a node's properties line, or an explicit key's `?` line,
	// from a later one unfolded with it.
	line_comment_lines []int
	// line_comment_columns are the source columns of their '#', as many:
	// the comment left pending when the ones before it are taken keeps
	// its own.
	line_comment_columns []int

	// line_comment_apart are the lines of the pending line comments of a
	// start or an end marker that an empty line follows, where empty lines
	// are not retained: the two may be pending at once.
	// under_marker are the lines of the end markers a comment starts
	// under, on the next line, where empty lines are not retained.
	// marker_apart are the lines of the end markers with no comment on
	// their line that an empty line sets apart from the comments under
	// them, where empty lines are not retained.
	under_marker       []int
	line_comment_apart []int
	marker_apart       []int

	// properties_apart are the lines of the last anchors and tags scanned
	// that an empty line follows, with comments under it before the content,
	// where empty lines are not retained: the comment on such a line keeps
	// that empty line after it, as a head does. The scan may be a node ahead
	// of the parser, and a node has two such lines at most.
	properties_apart []int

	// indicated is whether an indicator whose node starts on a later line
	// was read, with comments between the two. indicator_comment is the
	// one on the indicator's line, if any, for that node, and
	// indicator_column its column; indicator_head is the head comments
	// that were pending before the indicator's: the ones after them stand
	// under the indicator.
	indicated         bool
	indicator_comment []byte
	indicator_column  int
	indicator_head    []byte

	// value_alone is whether the last token is a value indicator that
	// starts its line, in a block mapping; flow_value_alone, in a flow
	// collection.
	value_alone      bool
	flow_value_alone bool

	// value_complex is whether the last value indicator scanned follows a
	// complex key: one after a question mark, or one that a later line's
	// indicator ends.
	value_complex bool

	// comma_comment is the comments of the comma that ends the entry being
	// parsed, read with the entry's last token and taken by the event that
	// ends the entry; comma_comment_column the column of its first line.
	// comma_lined is whether the last token is a comma that starts its line
	// with a comment on it.
	comma_comment        []byte
	comma_comment_column int
	comma_lined          bool

	// key_foot is whether the last event is a key with a foot: that foot
	// stands between the pair's empty value and the comma that ends it.
	key_foot bool

	// key_line is the line of the last key indicator of a flow collection,
	// whose comment is the line comment of an empty key after it.
	key_line int

	// comma_level is the number of brackets the comma of comma_comment
	// stands in, and brackets the number the last event stands in, with
	// bracketed whether each collection open around it has brackets: an
	// entry ends at its comma's level, and the nodes deeper in it, a pair's
	// mapping without braces among them, end before the comma.
	comma_level int
	brackets    int
	bracketed   []bool

	// taken_line and taken_foot_line are the lines of the last line comment
	// and of the first foot the event being made took from the pending
	// ones, or -1, and taken_foot_offset where that foot starts in the
	// event's. pair_line_comment and pair_foot_comment are those of them
	// that stand after the comma that ends a pair without braces in a flow
	// sequence, held for the event that ends the pair's mapping.
	taken_line               int
	taken_foot_line          int
	taken_foot_offset        int
	pair_line_comment        []byte
	pair_line_comment_column int
	pair_foot_comment        []byte

	comments      []yaml_comment_t // The folded comments for all parsed tokens
	comments_head int
	comments_run  int // The first of the comments the scan for the next token read.

	// indicator is the type of the last token scanned that is no property
	// of a node, no tag and no anchor.
	indicator yaml_token_type_t

	// indentless_first is whether the next entry of an indentless sequence
	// is its first.
	indentless_first bool

	// Scanner stuff

	stream_start_produced bool // Have we started to scan the input stream?
	stream_end_produced   bool // Have we reached the end of the input stream?

	// A byte order mark starts a document and stands nowhere else outside a
	// quoted scalar.
	in_directives bool        // The last token is a directive, which its document's marker follows.
	in_document   bool        // A document started and no marker ended it: only a marker or the end follows a mark.
	marked        bool        // A mark at the start of a line was skipped inside a document.
	marked_at     yaml_mark_t // Where that mark is.

	flow_level int // The number of unclosed '[' and '{' indicators.

	tokens          []yaml_token_t // The tokens queue.
	tokens_head     int            // The head of the tokens queue.
	tokens_parsed   int            // The number of tokens fetched from the queue.
	skipped_index   int            // The index in the input of the token fetched last.
	token_available bool           // Does the tokens queue contain a token ready for dequeueing.

	indent  int   // The current indentation level.
	indents []int // The indentation levels stack.

	simple_key_allowed bool                // May a simple key occur at the current position?
	tabbed             bool                // Did a tab separate the content of a line of the block context from its indentation?
	tab_mark           yaml_mark_t         // The last such tab.
	simple_keys        []yaml_simple_key_t // The stack of simple keys.
	simple_keys_by_tok map[int]int         // possible simple_key indexes indexed by token_number

	// Parser stuff

	state          yaml_parser_state_t    // The current parser state.
	states         []yaml_parser_state_t  // The parser states stack.
	marks          []yaml_mark_t          // The stack of marks.
	tag_directives []yaml_tag_directive_t // The list of TAG directives.

	// Whether the last document ended without a marker: no directive may
	// follow it.
	open_ended bool
}

// yaml_foot_mark_t is one unfolded foot comment's place in the parser's
// foot_comment, its token mark, and the line and column its text starts on
// (the column counted from one, as the scanner counts it).
type yaml_foot_mark_t struct {
	offset int
	mark   yaml_mark_t
	line   int
	column int
}

type yaml_comment_t struct {
	scan_mark  yaml_mark_t // Position where scanning for comments started
	token_mark yaml_mark_t // Position after which tokens will be associated with this comment
	start_mark yaml_mark_t // Position of '#' comment mark
	end_mark   yaml_mark_t // Position where comment terminated

	head []byte
	line []byte
	foot []byte

	// indicated marks the place of a dash, a question mark or a value
	// indicator that starts its line, whose node starts on a later line:
	// the comments queued after it, up to the node, stand under the
	// indicator. indicator is the comment at the end of its line, if any.
	indicated bool
	indicator []byte

	// leveled says level is set: the column of the block collection a foot
	// closes with, the one whose end takes it.
	leveled bool
	level   int

	// apart says an empty line follows the line comment of a start marker.
	apart bool

	// comma is a comment of a comma that starts its line: the one at the end
	// of that line, or, starting with a line break, those on lines of their
	// own after a trailing comma whose line has one, before the closing
	// bracket. Whose they are, the comma's or its entry's, is told by the
	// entry's comments: see yaml_parser_take_comma_comment.
	comma []byte
	// comma_level is the number of brackets the comma stands in.
	comma_level int
}

// Emitter Definitions

// The prototype of a write handler.
//
// The write handler is called when the emitter needs to flush the accumulated
// characters to the output.  The handler should write @a size bytes of the
// @a buffer to the output.
//
// @param[in,out]   data        A pointer to an application data specified by
//
//	yaml_emitter_set_output().
//
// @param[in]       buffer      The buffer with bytes to be written.
// @param[in]       size        The size of the buffer.
//
// @returns On success, the handler should return @c 1.  If the handler failed,
// the returned value should be @c 0.
type yaml_write_handler_t func(emitter *yaml_emitter_t, buffer []byte) error

type yaml_emitter_state_t int

// The emitter states.
const (
	// Expect STREAM-START.
	yaml_EMIT_STREAM_START_STATE yaml_emitter_state_t = iota

	yaml_EMIT_FIRST_DOCUMENT_START_STATE       // Expect the first DOCUMENT-START or STREAM-END.
	yaml_EMIT_DOCUMENT_START_STATE             // Expect DOCUMENT-START or STREAM-END.
	yaml_EMIT_DOCUMENT_CONTENT_STATE           // Expect the content of a document.
	yaml_EMIT_DOCUMENT_END_STATE               // Expect DOCUMENT-END.
	yaml_EMIT_FLOW_SEQUENCE_FIRST_ITEM_STATE   // Expect the first item of a flow sequence.
	yaml_EMIT_FLOW_SEQUENCE_TRAIL_ITEM_STATE   // Expect the next item of a flow sequence, with the comma already written out
	yaml_EMIT_FLOW_SEQUENCE_ITEM_STATE         // Expect an item of a flow sequence.
	yaml_EMIT_FLOW_MAPPING_FIRST_KEY_STATE     // Expect the first key of a flow mapping.
	yaml_EMIT_FLOW_MAPPING_TRAIL_KEY_STATE     // Expect the next key of a flow mapping, with the comma already written out
	yaml_EMIT_FLOW_MAPPING_KEY_STATE           // Expect a key of a flow mapping.
	yaml_EMIT_FLOW_MAPPING_SIMPLE_VALUE_STATE  // Expect a value for a simple key of a flow mapping.
	yaml_EMIT_FLOW_MAPPING_VALUE_STATE         // Expect a value of a flow mapping.
	yaml_EMIT_BLOCK_SEQUENCE_FIRST_ITEM_STATE  // Expect the first item of a block sequence.
	yaml_EMIT_BLOCK_SEQUENCE_ITEM_STATE        // Expect an item of a block sequence.
	yaml_EMIT_BLOCK_MAPPING_FIRST_KEY_STATE    // Expect the first key of a block mapping.
	yaml_EMIT_BLOCK_MAPPING_KEY_STATE          // Expect the key of a block mapping.
	yaml_EMIT_BLOCK_MAPPING_SIMPLE_VALUE_STATE // Expect a value for a simple key of a block mapping.
	yaml_EMIT_BLOCK_MAPPING_VALUE_STATE        // Expect a value of a block mapping.
	yaml_EMIT_END_STATE                        // Expect nothing.
)

// yaml_key_comment_t is the line comment of a key that is a block
// collection, the column it was read at, and the indent of the key's
// entries, which it is written at.
type yaml_key_comment_t struct {
	text   []byte
	column int
	indent int
}

// The emitter structure.
//
// All members are internal.  Manage the structure using the @c yaml_emitter_
// family of functions.
type yaml_emitter_t struct {
	// Error handling

	error   yaml_error_type_t // Error type.
	problem string            // Error description.

	// Writer stuff

	write_handler yaml_write_handler_t // Write handler.

	output_buffer *[]byte   // String output data.
	output_writer io.Writer // File output data.

	buffer     []byte // The working buffer.
	buffer_pos int    // The current position of the buffer.

	raw_buffer []byte // The raw buffer.

	encoding yaml_encoding_t // The stream encoding.

	// Emitter stuff

	canonical                 bool                // If the output is in the canonical style?
	best_width                int                 // The preferred width of the output lines.
	best_indent               int                 // The number of indentation spaces.
	best_array_indent         int                 // The number of indentation spaces to use for arrays
	indent_root_array         bool                // Indent a root-level array as if it were a child?
	indentless_block_sequence bool                // Do not indent block sequences
	unicode                   bool                // Allow unescaped non-ASCII characters?
	line_break                yaml_break_t        // The preferred line break.
	explicit_document_start   bool                // Force an explicit document start
	assume_folded_as_literal  bool                // Assume blocks were scanned as literals
	retain_lines              bool                // Write no empty line but one a comment holds, or a scalar.
	retain_one_line           bool                // Write one empty line for a run of them in comments.
	own_break                 bool                // The break being written is a scalar's, or an empty line a comment holds.
	kept_line                 int                 // One past the line after a scalar that keeps its trailing lines, where an empty line is its content.
	empty_line                int                 // One past the line after an empty line a comment held.
	pad_line_comments         int                 // The number of spaces to insert before line comments.
	preserve_comment_indents  bool                // Restore each line comment to its original source column when possible.
	correct_alias_keys        bool                // Whether to correct alias nodes used as map keys.
	quote_style               yaml_scalar_style_t // The quotes of a scalar that cannot be written in its own style, when single or double.
	expand_flow               bool                // Each entry of a flow collection takes a line, the last one a comma.
	split_quoted              bool                // A double-quoted scalar that holds line feeds takes a line for each of its own.

	state  yaml_emitter_state_t   // The current emitter state.
	states []yaml_emitter_state_t // The stack of states.

	events      []yaml_event_t // The event queue.
	events_head int            // The head of the event queue.

	indents []int // The stack of indentation levels.

	tag_directives []yaml_tag_directive_t // The list of tag directives.

	indent int // The current indentation level.

	flow_level int // The current flow level.

	// joined is, for each open flow sequence, whether it is written with
	// its brackets against those of its items.
	joined []bool

	root_context       bool // Is it the document root context?
	sequence_context   bool // Is it a sequence context?
	mapping_context    bool // Is it a mapping context?
	simple_key_context bool // Is it a simple mapping key context?

	line       int  // The current line.
	column     int  // The current column.
	whitespace bool // If the last character was a whitespace?
	indention  bool // If the last character was an indentation character (' ', '-', '?', ':')?
	open_ended bool // If an explicit document end is required?

	// unended is whether the last document was written without its end
	// marker, which a directive after it needs: without one the directive
	// reads as the document's content.
	unended bool

	space_above bool // Is there's an empty line above?
	foot_indent int  // The indent used to write the foot comment above, or -1 if none.
	// keep_chomped says the last node written was a block scalar with the
	// keep chomping indicator: an empty line after it is its content, so no
	// comment is set apart from it by one.
	keep_chomped bool
	// root_block_mapping is whether the document's root node is a block
	// mapping, the one root whose document foot is written apart from it:
	// adjacent, it would read back as the last key's. After any other root
	// the node's foot and the document's read back as one another, and are
	// written alike, adjacent.
	root_block_mapping bool
	// bare_start is whether the current document opened with no marker and
	// no anchor or tag of a root collection is written on a line of its own.
	bare_start bool
	// start_apart is whether an empty line follows the comment on the
	// line of the start marker; end_apart whether one follows the end
	// comment written last, before the next head: whatever writes that
	// head, a document's start or lines outside a document, takes it.
	start_apart bool
	end_apart   bool
	// outside is whether the comment being written stands outside any
	// document's content, where a line that is an end marker is written as
	// one: it ends nothing, and was read with the comments around it.
	outside bool
	// directed is whether a directive is written of a document whose start
	// is not: no end marker can stand between the two. marker_end is the
	// line after the end marker a comment held that was written last.
	directed   bool
	marker_end int
	// explicit_value_open is whether the last thing written is the value
	// indicator of an explicit key, `? key` then `:` on its own line, which
	// counts as indentation so a value follows on its line; a head comment
	// there would read back as a line comment, and takes a line of its own.
	explicit_value_open bool

	// value_apart is whether the node being written is a mapping value on
	// a line of its own under its comment, one indent past its key's line.
	value_apart bool
	// leaf_depth is the nesting of the last scalar or alias written, the
	// number of indents open at it: none at the root, one for a root
	// collection's own entry, more below. A document foot adjacent to a leaf
	// deeper than a root collection's entry would read back as that leaf's
	// collection's, at its indent.
	leaf_depth int
	// leaf_indicated says a dash, or the question mark or the value
	// indicator of an explicit key, was written after that leaf, and no
	// flow collection since, which may hold no leaf: a comment written
	// next stands under the indicator, not next to the leaf's block.
	leaf_indicated bool
	// ended_foot is the foot comment of a block collection that ended below
	// the root, until the next entry or the end of the collection that
	// holds it, at whose indent it is written.
	ended_foot []byte
	// empty_value says the last thing written was an empty plain scalar, a
	// key's value written as nothing: the lines under it are its key's foot.
	empty_value bool
	// value_tail is the lines under the line of a mapping's value written
	// as nothing, for the next event: its key's foot comment on reading.
	value_tail []byte

	// Anchor analysis.
	anchor_data struct {
		anchor []byte // The anchor value.
		alias  bool   // Is it an alias?
	}

	// Tag analysis.
	tag_data struct {
		handle []byte // The tag handle.
		suffix []byte // The tag suffix.
	}

	// Scalar analysis.
	scalar_data struct {
		value                 []byte              // The scalar value.
		multiline             bool                // Does the scalar contain line breaks?
		flow_plain_allowed    bool                // Can the scalar be expessed in the flow plain style?
		flow_plain_but_colons bool                // Could it be, but for colons that the text goes on after?
		block_plain_allowed   bool                // Can the scalar be expressed in the block plain style?
		single_quoted_allowed bool                // Can the scalar be expressed in the single quoted style?
		block_allowed         bool                // Can the scalar be expressed in the literal or folded styles?
		folded                bool                // Is the value the text of a folded scalar's lines?
		style                 yaml_scalar_style_t // The output style.
	}

	// Comments
	head_comment []byte
	line_comment []byte
	foot_comment []byte
	tail_comment []byte

	key_line_comment []byte

	// indicator_comment is the comments between the indicator that
	// introduces the node being written and the node, and
	// indicator_comment_column the source column of its first line.
	indicator_comment        []byte
	indicator_comment_column int

	// properties_comment is the comments between the properties of the
	// node being written and its content, and properties_comment_column
	// the source column of its first line.
	properties_comment        []byte
	properties_comment_column int

	// open_comment is the comments after the opening bracket of the flow
	// collection that starts, until its first item's state writes that
	// bracket, and open_comment_column the source column of its first line.
	open_comment        []byte
	open_comment_column int

	// comma_comment is the comments of the comma that ends the entry being
	// written, a flow collection's, to be written after it on a line of its
	// own, and comma_comment_column the source column of its first line.
	comma_comment        []byte
	comma_comment_column int

	// comma_held is the comma of an entry with a foot, held with the
	// entry's line comment and foot, held_line, held_line_column and
	// held_foot, until the next event tells whether another entry follows:
	// then the comments are written, and the comma on a line of its own
	// after them; before the closing bracket the comma follows the entry
	// on its line, and the comments it.
	comma_held       bool
	held_line        []byte
	held_line_column int
	held_foot        []byte

	// explicit_key_comments holds the line comment of each explicit key
	// being written, the innermost last: a key that is a collection has
	// keys of its own before its value indicator, where it is written.
	explicit_key_comments []yaml_key_comment_t

	// Source columns of the '#' for line_comment / key_line_comment, used by
	// preserve_comment_indents to restore the original alignment. 0 when unknown.
	line_comment_column     int
	key_line_comment_column int
}
