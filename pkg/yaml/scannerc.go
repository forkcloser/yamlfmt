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
	"bytes"
	"fmt"
	"slices"
)

// Introduction
// ************
//
// The following notes assume that you are familiar with the YAML specification
// (http://yaml.org/spec/1.2/spec.html).  We mostly follow it, although in
// some cases we are less restrictive that it requires.
//
// The process of transforming a YAML stream into a sequence of events is
// divided on two steps: Scanning and Parsing.
//
// The Scanner transforms the input stream into a sequence of tokens, while the
// parser transform the sequence of tokens produced by the Scanner into a
// sequence of parsing events.
//
// The Scanner is rather clever and complicated. The Parser, on the contrary,
// is a straightforward implementation of a recursive-descendant parser (or,
// LL(1) parser, as it is usually called).
//
// Actually there are two issues of Scanning that might be called "clever", the
// rest is quite straightforward.  The issues are "block collection start" and
// "simple keys".  Both issues are explained below in details.
//
// Here the Scanning step is explained and implemented.  We start with the list
// of all the tokens produced by the Scanner together with short descriptions.
//
// Now, tokens:
//
//      STREAM-START(encoding)          # The stream start.
//      STREAM-END                      # The stream end.
//      VERSION-DIRECTIVE(major,minor)  # The '%YAML' directive.
//      TAG-DIRECTIVE(handle,prefix)    # The '%TAG' directive.
//      DOCUMENT-START                  # '---'
//      DOCUMENT-END                    # '...'
//      BLOCK-SEQUENCE-START            # Indentation increase denoting a block
//      BLOCK-MAPPING-START             # sequence or a block mapping.
//      BLOCK-END                       # Indentation decrease.
//      FLOW-SEQUENCE-START             # '['
//      FLOW-SEQUENCE-END               # ']'
//      BLOCK-SEQUENCE-START            # '{'
//      BLOCK-SEQUENCE-END              # '}'
//      BLOCK-ENTRY                     # '-'
//      FLOW-ENTRY                      # ','
//      KEY                             # '?' or nothing (simple keys).
//      VALUE                           # ':'
//      ALIAS(anchor)                   # '*anchor'
//      ANCHOR(anchor)                  # '&anchor'
//      TAG(handle,suffix)              # '!handle!suffix'
//      SCALAR(value,style)             # A scalar.
//
// The following two tokens are "virtual" tokens denoting the beginning and the
// end of the stream:
//
//      STREAM-START(encoding)
//      STREAM-END
//
// We pass the information about the input stream encoding with the
// STREAM-START token.
//
// The next two tokens are responsible for tags:
//
//      VERSION-DIRECTIVE(major,minor)
//      TAG-DIRECTIVE(handle,prefix)
//
// Example:
//
//      %YAML   1.1
//      %TAG    !   !foo
//      %TAG    !yaml!  tag:yaml.org,2002:
//      ---
//
// The correspoding sequence of tokens:
//
//      STREAM-START(utf-8)
//      VERSION-DIRECTIVE(1,1)
//      TAG-DIRECTIVE("!","!foo")
//      TAG-DIRECTIVE("!yaml","tag:yaml.org,2002:")
//      DOCUMENT-START
//      STREAM-END
//
// Note that the VERSION-DIRECTIVE and TAG-DIRECTIVE tokens occupy a whole
// line.
//
// The document start and end indicators are represented by:
//
//      DOCUMENT-START
//      DOCUMENT-END
//
// Note that if a YAML stream contains an implicit document (without '---'
// and '...' indicators), no DOCUMENT-START and DOCUMENT-END tokens will be
// produced.
//
// In the following examples, we present whole documents together with the
// produced tokens.
//
//      1. An implicit document:
//
//          'a scalar'
//
//      Tokens:
//
//          STREAM-START(utf-8)
//          SCALAR("a scalar",single-quoted)
//          STREAM-END
//
//      2. An explicit document:
//
//          ---
//          'a scalar'
//          ...
//
//      Tokens:
//
//          STREAM-START(utf-8)
//          DOCUMENT-START
//          SCALAR("a scalar",single-quoted)
//          DOCUMENT-END
//          STREAM-END
//
//      3. Several documents in a stream:
//
//          'a scalar'
//          ---
//          'another scalar'
//          ---
//          'yet another scalar'
//
//      Tokens:
//
//          STREAM-START(utf-8)
//          SCALAR("a scalar",single-quoted)
//          DOCUMENT-START
//          SCALAR("another scalar",single-quoted)
//          DOCUMENT-START
//          SCALAR("yet another scalar",single-quoted)
//          STREAM-END
//
// We have already introduced the SCALAR token above.  The following tokens are
// used to describe aliases, anchors, tag, and scalars:
//
//      ALIAS(anchor)
//      ANCHOR(anchor)
//      TAG(handle,suffix)
//      SCALAR(value,style)
//
// The following series of examples illustrate the usage of these tokens:
//
//      1. A recursive sequence:
//
//          &A [ *A ]
//
//      Tokens:
//
//          STREAM-START(utf-8)
//          ANCHOR("A")
//          FLOW-SEQUENCE-START
//          ALIAS("A")
//          FLOW-SEQUENCE-END
//          STREAM-END
//
//      2. A tagged scalar:
//
//          !!float "3.14"  # A good approximation.
//
//      Tokens:
//
//          STREAM-START(utf-8)
//          TAG("!!","float")
//          SCALAR("3.14",double-quoted)
//          STREAM-END
//
//      3. Various scalar styles:
//
//          --- # Implicit empty plain scalars do not produce tokens.
//          --- a plain scalar
//          --- 'a single-quoted scalar'
//          --- "a double-quoted scalar"
//          --- |-
//            a literal scalar
//          --- >-
//            a folded
//            scalar
//
//      Tokens:
//
//          STREAM-START(utf-8)
//          DOCUMENT-START
//          DOCUMENT-START
//          SCALAR("a plain scalar",plain)
//          DOCUMENT-START
//          SCALAR("a single-quoted scalar",single-quoted)
//          DOCUMENT-START
//          SCALAR("a double-quoted scalar",double-quoted)
//          DOCUMENT-START
//          SCALAR("a literal scalar",literal)
//          DOCUMENT-START
//          SCALAR("a folded scalar",folded)
//          STREAM-END
//
// Now it's time to review collection-related tokens. We will start with
// flow collections:
//
//      FLOW-SEQUENCE-START
//      FLOW-SEQUENCE-END
//      FLOW-MAPPING-START
//      FLOW-MAPPING-END
//      FLOW-ENTRY
//      KEY
//      VALUE
//
// The tokens FLOW-SEQUENCE-START, FLOW-SEQUENCE-END, FLOW-MAPPING-START, and
// FLOW-MAPPING-END represent the indicators '[', ']', '{', and '}'
// correspondingly.  FLOW-ENTRY represent the ',' indicator.  Finally the
// indicators '?' and ':', which are used for denoting mapping keys and values,
// are represented by the KEY and VALUE tokens.
//
// The following examples show flow collections:
//
//      1. A flow sequence:
//
//          [item 1, item 2, item 3]
//
//      Tokens:
//
//          STREAM-START(utf-8)
//          FLOW-SEQUENCE-START
//          SCALAR("item 1",plain)
//          FLOW-ENTRY
//          SCALAR("item 2",plain)
//          FLOW-ENTRY
//          SCALAR("item 3",plain)
//          FLOW-SEQUENCE-END
//          STREAM-END
//
//      2. A flow mapping:
//
//          {
//              a simple key: a value,  # Note that the KEY token is produced.
//              ? a complex key: another value,
//          }
//
//      Tokens:
//
//          STREAM-START(utf-8)
//          FLOW-MAPPING-START
//          KEY
//          SCALAR("a simple key",plain)
//          VALUE
//          SCALAR("a value",plain)
//          FLOW-ENTRY
//          KEY
//          SCALAR("a complex key",plain)
//          VALUE
//          SCALAR("another value",plain)
//          FLOW-ENTRY
//          FLOW-MAPPING-END
//          STREAM-END
//
// A simple key is a key which is not denoted by the '?' indicator.  Note that
// the Scanner still produce the KEY token whenever it encounters a simple key.
//
// For scanning block collections, the following tokens are used (note that we
// repeat KEY and VALUE here):
//
//      BLOCK-SEQUENCE-START
//      BLOCK-MAPPING-START
//      BLOCK-END
//      BLOCK-ENTRY
//      KEY
//      VALUE
//
// The tokens BLOCK-SEQUENCE-START and BLOCK-MAPPING-START denote indentation
// increase that precedes a block collection (cf. the INDENT token in Python).
// The token BLOCK-END denote indentation decrease that ends a block collection
// (cf. the DEDENT token in Python).  However YAML has some syntax pecularities
// that makes detections of these tokens more complex.
//
// The tokens BLOCK-ENTRY, KEY, and VALUE are used to represent the indicators
// '-', '?', and ':' correspondingly.
//
// The following examples show how the tokens BLOCK-SEQUENCE-START,
// BLOCK-MAPPING-START, and BLOCK-END are emitted by the Scanner:
//
//      1. Block sequences:
//
//          - item 1
//          - item 2
//          -
//            - item 3.1
//            - item 3.2
//          -
//            key 1: value 1
//            key 2: value 2
//
//      Tokens:
//
//          STREAM-START(utf-8)
//          BLOCK-SEQUENCE-START
//          BLOCK-ENTRY
//          SCALAR("item 1",plain)
//          BLOCK-ENTRY
//          SCALAR("item 2",plain)
//          BLOCK-ENTRY
//          BLOCK-SEQUENCE-START
//          BLOCK-ENTRY
//          SCALAR("item 3.1",plain)
//          BLOCK-ENTRY
//          SCALAR("item 3.2",plain)
//          BLOCK-END
//          BLOCK-ENTRY
//          BLOCK-MAPPING-START
//          KEY
//          SCALAR("key 1",plain)
//          VALUE
//          SCALAR("value 1",plain)
//          KEY
//          SCALAR("key 2",plain)
//          VALUE
//          SCALAR("value 2",plain)
//          BLOCK-END
//          BLOCK-END
//          STREAM-END
//
//      2. Block mappings:
//
//          a simple key: a value   # The KEY token is produced here.
//          ? a complex key
//          : another value
//          a mapping:
//            key 1: value 1
//            key 2: value 2
//          a sequence:
//            - item 1
//            - item 2
//
//      Tokens:
//
//          STREAM-START(utf-8)
//          BLOCK-MAPPING-START
//          KEY
//          SCALAR("a simple key",plain)
//          VALUE
//          SCALAR("a value",plain)
//          KEY
//          SCALAR("a complex key",plain)
//          VALUE
//          SCALAR("another value",plain)
//          KEY
//          SCALAR("a mapping",plain)
//          BLOCK-MAPPING-START
//          KEY
//          SCALAR("key 1",plain)
//          VALUE
//          SCALAR("value 1",plain)
//          KEY
//          SCALAR("key 2",plain)
//          VALUE
//          SCALAR("value 2",plain)
//          BLOCK-END
//          KEY
//          SCALAR("a sequence",plain)
//          VALUE
//          BLOCK-SEQUENCE-START
//          BLOCK-ENTRY
//          SCALAR("item 1",plain)
//          BLOCK-ENTRY
//          SCALAR("item 2",plain)
//          BLOCK-END
//          BLOCK-END
//          STREAM-END
//
// YAML does not always require to start a new block collection from a new
// line.  If the current line contains only '-', '?', and ':' indicators, a new
// block collection may start at the current line.  The following examples
// illustrate this case:
//
//      1. Collections in a sequence:
//
//          - - item 1
//            - item 2
//          - key 1: value 1
//            key 2: value 2
//          - ? complex key
//            : complex value
//
//      Tokens:
//
//          STREAM-START(utf-8)
//          BLOCK-SEQUENCE-START
//          BLOCK-ENTRY
//          BLOCK-SEQUENCE-START
//          BLOCK-ENTRY
//          SCALAR("item 1",plain)
//          BLOCK-ENTRY
//          SCALAR("item 2",plain)
//          BLOCK-END
//          BLOCK-ENTRY
//          BLOCK-MAPPING-START
//          KEY
//          SCALAR("key 1",plain)
//          VALUE
//          SCALAR("value 1",plain)
//          KEY
//          SCALAR("key 2",plain)
//          VALUE
//          SCALAR("value 2",plain)
//          BLOCK-END
//          BLOCK-ENTRY
//          BLOCK-MAPPING-START
//          KEY
//          SCALAR("complex key")
//          VALUE
//          SCALAR("complex value")
//          BLOCK-END
//          BLOCK-END
//          STREAM-END
//
//      2. Collections in a mapping:
//
//          ? a sequence
//          : - item 1
//            - item 2
//          ? a mapping
//          : key 1: value 1
//            key 2: value 2
//
//      Tokens:
//
//          STREAM-START(utf-8)
//          BLOCK-MAPPING-START
//          KEY
//          SCALAR("a sequence",plain)
//          VALUE
//          BLOCK-SEQUENCE-START
//          BLOCK-ENTRY
//          SCALAR("item 1",plain)
//          BLOCK-ENTRY
//          SCALAR("item 2",plain)
//          BLOCK-END
//          KEY
//          SCALAR("a mapping",plain)
//          VALUE
//          BLOCK-MAPPING-START
//          KEY
//          SCALAR("key 1",plain)
//          VALUE
//          SCALAR("value 1",plain)
//          KEY
//          SCALAR("key 2",plain)
//          VALUE
//          SCALAR("value 2",plain)
//          BLOCK-END
//          BLOCK-END
//          STREAM-END
//
// YAML also permits non-indented sequences if they are included into a block
// mapping.  In this case, the token BLOCK-SEQUENCE-START is not produced:
//
//      key:
//      - item 1    # BLOCK-SEQUENCE-START is NOT produced here.
//      - item 2
//
// Tokens:
//
//      STREAM-START(utf-8)
//      BLOCK-MAPPING-START
//      KEY
//      SCALAR("key",plain)
//      VALUE
//      BLOCK-ENTRY
//      SCALAR("item 1",plain)
//      BLOCK-ENTRY
//      SCALAR("item 2",plain)
//      BLOCK-END
//

// Advance the buffer pointer.
func skip(parser *yaml_parser_t) {
	if !is_blank(parser.buffer, parser.buffer_pos) {
		parser.newlines = 0
	}

	parser.mark.index++
	parser.mark.column++
	parser.unread--
	parser.buffer_pos += width(parser.buffer[parser.buffer_pos])
}

func skip_line(parser *yaml_parser_t) {
	if is_crlf(parser.buffer, parser.buffer_pos) {
		parser.mark.index += 2
		parser.mark.column = 0
		parser.mark.line++
		parser.unread -= 2
		parser.buffer_pos += 2
		parser.newlines++
	} else if is_break(parser.buffer, parser.buffer_pos) {
		parser.mark.index++
		parser.mark.column = 0
		parser.mark.line++
		parser.unread--
		parser.buffer_pos += width(parser.buffer[parser.buffer_pos])
		parser.newlines++
	}
}

// Copy a character to a string buffer and advance pointers.
func read(parser *yaml_parser_t, s []byte) []byte {
	if !is_blank(parser.buffer, parser.buffer_pos) {
		parser.newlines = 0
	}

	w := width(parser.buffer[parser.buffer_pos])
	if w == 0 {
		panic("invalid character sequence")
	}

	if len(s) == 0 {
		s = make([]byte, 0, 32)
	}

	if w == 1 && len(s)+w <= cap(s) {
		s = s[:len(s)+1]
		s[len(s)-1] = parser.buffer[parser.buffer_pos]
		parser.buffer_pos++
	} else {
		s = append(s, parser.buffer[parser.buffer_pos:parser.buffer_pos+w]...)
		parser.buffer_pos += w
	}

	parser.mark.index++
	parser.mark.column++
	parser.unread--

	return s
}

// Copy a line break character to a string buffer and advance pointers.
func read_line(parser *yaml_parser_t, s []byte) []byte {
	buf := parser.buffer

	pos := parser.buffer_pos
	switch {
	case buf[pos] == '\r' && buf[pos+1] == '\n':
		// CR LF . LF
		s = append(s, '\n')
		parser.buffer_pos += 2
		parser.mark.index++
		parser.unread--
	case buf[pos] == '\r' || buf[pos] == '\n':
		// CR|LF . LF
		s = append(s, '\n')
		parser.buffer_pos += 1
	case buf[pos] == '\xC2' && buf[pos+1] == '\x85':
		// NEL . LF
		s = append(s, '\n')
		parser.buffer_pos += 2
	case buf[pos] == '\xE2' && buf[pos+1] == '\x80' && (buf[pos+2] == '\xA8' || buf[pos+2] == '\xA9'):
		// LS|PS . LS|PS
		s = append(s, buf[parser.buffer_pos:pos+3]...)
		parser.buffer_pos += 3
	default:
		return s
	}

	parser.mark.index++
	parser.mark.column = 0
	parser.mark.line++
	parser.unread--
	parser.newlines++

	return s
}

// Set the scanner error and return false.
func yaml_parser_set_scanner_error(
	parser *yaml_parser_t,
	context string,
	context_mark yaml_mark_t,
	problem string,
) bool {
	parser.error = yaml_SCANNER_ERROR
	parser.context = context
	parser.context_mark = context_mark
	parser.problem = problem
	parser.problem_mark = parser.mark

	return false
}

// yaml_parser_set_scanner_error_at is a scanner error whose problem is at
// the start of what was being read, mark, and not where the scanner stands:
// that is lines further when it gave up on a key or ran out of stream.
func yaml_parser_set_scanner_error_at(parser *yaml_parser_t, context string, mark yaml_mark_t, problem string) bool {
	yaml_parser_set_scanner_error(parser, context, mark, problem)
	parser.problem_mark = mark

	return false
}

func yaml_parser_set_scanner_tag_error(
	parser *yaml_parser_t,
	directive bool,
	context_mark yaml_mark_t,
	problem string,
) bool {
	context := "while parsing a tag"
	if directive {
		context = "while parsing a %TAG directive"
	}

	return yaml_parser_set_scanner_error(parser, context, context_mark, problem)
}

// Ensure that the tokens queue contains at least one token which can be
// returned to the Parser.
func yaml_parser_fetch_more_tokens(parser *yaml_parser_t) bool {
	// A scan that failed is over: asked again it went on from where it
	// stopped, and its next problem replaced the first.
	if parser.error != yaml_NO_ERROR {
		return false
	}

	// While we need more tokens to fetch, do it.
	for {
		// [Go] The comment parsing logic requires a lookahead of two tokens
		// so that foot comments may be parsed in time of associating them
		// with the tokens that are parsed before them, and also for line
		// comments to be transformed into head comments in some edge cases.
		if parser.tokens_head < len(parser.tokens)-2 {
			// If a potential simple key is at the head position, we need to fetch
			// the next token to disambiguate it.
			head_tok_idx, ok := parser.simple_keys_by_tok[parser.tokens_parsed]
			if !ok {
				break
			} else if valid, ok := yaml_simple_key_is_valid(parser, &parser.simple_keys[head_tok_idx]); !ok {
				return false
			} else if !valid {
				break
			}
		}
		// Fetch the next token. Every token but the stream's start and its
		// end takes input; one that took none would be fetched again at the
		// same place, and the queue would grow until memory ran out.
		started, index := parser.stream_start_produced, parser.mark.index

		if !yaml_parser_fetch_next_token(parser) {
			return false
		}

		if started && parser.mark.index == index && !is_z(parser.buffer, parser.buffer_pos) {
			return yaml_parser_set_scanner_error(parser, "while scanning for the next token", parser.mark,
				"found character that cannot start any token")
		}
	}

	parser.token_available = true

	return true
}

// The dispatcher for token fetchers.
func yaml_parser_fetch_next_token(parser *yaml_parser_t) (ok bool) {
	// Ensure that the buffer is initialized.
	if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
		return false
	}

	// Check if we just started scanning.  Fetch STREAM-START then.
	if !parser.stream_start_produced {
		return yaml_parser_fetch_stream_start(parser)
	}

	scan_mark := parser.mark

	// Eat whitespaces and comments until we reach the next token.
	if !yaml_parser_scan_to_next_token(parser) {
		return false
	}

	// [Go] While unrolling indents, transform the head comments of prior
	// indentation levels observed after scan_start into foot comments at
	// the respective indexes.

	// Check the indentation level against the current column.
	if !yaml_parser_unroll_indent(parser, parser.mark.column, scan_mark) {
		return false
	}

	// Ensure that the buffer contains at least 4 characters.  4 is the length
	// of the longest indicators ('--- ' and '... ').
	if parser.unread < 4 && !yaml_parser_update_buffer(parser, 4) {
		return false
	}

	// A byte order mark that the scan skipped inside a document started
	// one if a document marker follows it, or nothing does.
	marked := parser.marked
	parser.marked = false

	// Is it the end of the stream?
	if is_z(parser.buffer, parser.buffer_pos) {
		return yaml_parser_fetch_stream_end(parser)
	}

	// Is it a directive?
	if parser.mark.column == 0 && parser.buffer[parser.buffer_pos] == '%' && !marked {
		parser.in_directives = true

		return yaml_parser_fetch_directive(parser)
	}

	buf := parser.buffer
	pos := parser.buffer_pos

	// Is it the document start indicator?
	if parser.mark.column == 0 && buf[pos] == '-' && buf[pos+1] == '-' && buf[pos+2] == '-' && is_blankz(buf, pos+3) {
		parser.in_directives, parser.in_document = false, true

		return yaml_parser_fetch_document_indicator(parser, yaml_DOCUMENT_START_TOKEN)
	}

	// Is it the document end indicator?
	if parser.mark.column == 0 && buf[pos] == '.' && buf[pos+1] == '.' && buf[pos+2] == '.' && is_blankz(buf, pos+3) {
		parser.in_directives, parser.in_document = false, false

		return yaml_parser_fetch_document_indicator(parser, yaml_DOCUMENT_END_TOKEN)
	}

	if marked {
		yaml_parser_set_scanner_error(parser, "while scanning for the next token",
			parser.marked_at, "found a byte order mark inside a document")

		// The problem is the mark, not the token the scan stopped at.
		parser.problem_mark = parser.marked_at

		return false
	}

	parser.in_directives, parser.in_document = false, true

	comment_mark := parser.mark
	if len(parser.tokens) > 0 &&
		(buf[pos] == ':' && is_blankz(buf, pos+1) || parser.flow_level > 0 && buf[pos] == ',') {
		// Associate any following comments with the prior token. A colon
		// before anything but a blank starts a scalar, whose comment is
		// its own: `:0 # c`.
		comment_mark = parser.tokens[len(parser.tokens)-1].start_mark
	}

	// The value indicator that starts its line, an explicit key's: its
	// comment is the line's, for the value the indicator introduces. The
	// token queue does not tell what stands before it: it drops the
	// tokens the parser took.
	alone := parser.newlines > 0 && buf[pos] == ':' && len(parser.tokens) > 0 && (is_blankz(buf, pos+1) ||
		parser.flow_level > 0 && !yaml_parser_colon_starts_a_flow_scalar(parser))
	parser.value_alone = alone && parser.flow_level == 0
	parser.flow_value_alone = alone && parser.flow_level > 0

	// A comma that starts its line: the comment on it may be no comment of
	// the entry before, which has its own.
	comma := parser.flow_level > 0 && buf[pos] == ',' && parser.newlines > 0

	// A value indicator, which the token fetched may be.
	colon := buf[pos] == ':'

	defer func() {
		if !ok {
			return
		}

		parser.comma_lined = false

		if len(parser.tokens) > 0 {
			// A sequence indicator alone has no line comment: the comment
			// heads whatever follows. Nor has the bracket that opens a
			// flow collection: its comment is read with the ones under it,
			// by the scan for the next token.
			switch parser.tokens[len(parser.tokens)-1].typ { //nolint:exhaustive // the four that take none
			case yaml_BLOCK_ENTRY_TOKEN, yaml_FLOW_SEQUENCE_START_TOKEN, yaml_FLOW_MAPPING_START_TOKEN:
				return
			case yaml_KEY_TOKEN:
				// Nor has the indicator of an explicit block key, as the
				// sequence's.
				if parser.flow_level == 0 {
					return
				}
			}
		}

		queued := len(parser.comments)

		if !yaml_parser_scan_line_comment(parser, comment_mark) {
			ok = false
			return
		}

		// So does the comment of a flow value indicator on the line of a
		// complex key, which is no comment of the key's: it stands after
		// the indicator.
		complex := colon && parser.flow_level > 0 && parser.value_complex &&
			parser.tokens[len(parser.tokens)-1].typ == yaml_VALUE_TOKEN

		// And the comment of a flow collection's question mark, which
		// stands before the key: the key may start on a later line.
		question := parser.flow_level > 0 && parser.tokens[len(parser.tokens)-1].typ == yaml_KEY_TOKEN

		// It waits for the token after the indicator: the key is read
		// before it.
		if (alone || complex || question) && len(parser.comments) == queued+1 {
			comment := &parser.comments[queued]
			comment.indicator, comment.line, comment.indicated = comment.line, nil, true
			comment.token_mark = parser.tokens[len(parser.tokens)-1].end_mark
		}

		// The comment on the line of a comma that starts its line is the
		// comma's or its entry's line comment, as the entry's comments say:
		// it waits for the event that ends the entry.
		if comma && len(parser.comments) == queued+1 {
			comment := &parser.comments[queued]
			comment.comma, comment.line = comment.line, nil
			comment.comma_level = parser.flow_level
			parser.comma_lined = true
		}
	}()

	// Is it the flow sequence start indicator?
	if buf[pos] == '[' {
		return yaml_parser_fetch_flow_collection_start(parser, yaml_FLOW_SEQUENCE_START_TOKEN)
	}

	// Is it the flow mapping start indicator?
	if parser.buffer[parser.buffer_pos] == '{' {
		return yaml_parser_fetch_flow_collection_start(parser, yaml_FLOW_MAPPING_START_TOKEN)
	}

	// Is it the flow sequence end indicator?
	if parser.buffer[parser.buffer_pos] == ']' {
		return yaml_parser_fetch_flow_collection_end(parser,
			yaml_FLOW_SEQUENCE_END_TOKEN)
	}

	// Is it the flow mapping end indicator?
	if parser.buffer[parser.buffer_pos] == '}' {
		return yaml_parser_fetch_flow_collection_end(parser,
			yaml_FLOW_MAPPING_END_TOKEN)
	}

	// Is it the flow entry indicator?
	if parser.buffer[parser.buffer_pos] == ',' {
		return yaml_parser_fetch_flow_entry(parser)
	}

	// Is it the block entry indicator?
	if parser.buffer[parser.buffer_pos] == '-' && is_blankz(parser.buffer, parser.buffer_pos+1) {
		return yaml_parser_fetch_block_entry(parser)
	}

	// Is it the key indicator? In a flow collection as in a block one, only
	// before a blank: `[?x]` holds the scalar "?x".
	if parser.buffer[parser.buffer_pos] == '?' && is_blankz(parser.buffer, parser.buffer_pos+1) {
		return yaml_parser_fetch_key(parser)
	}

	// Is it the value indicator? Before a blank, always. In a flow
	// collection also right after the node it gives a value to, `{"a":b}`,
	// and before a flow indicator, the value of an empty key, `[:]`; where
	// a node starts and scalar content follows, it starts a scalar, `[:x]`.
	if parser.buffer[parser.buffer_pos] == ':' {
		if is_blankz(parser.buffer, parser.buffer_pos+1) ||
			(parser.flow_level > 0 && !yaml_parser_colon_starts_a_flow_scalar(parser)) {
			return yaml_parser_fetch_value(parser)
		}
	}

	// Is it an alias?
	if parser.buffer[parser.buffer_pos] == '*' {
		return yaml_parser_fetch_anchor(parser, yaml_ALIAS_TOKEN)
	}

	// Is it an anchor?
	if parser.buffer[parser.buffer_pos] == '&' {
		return yaml_parser_fetch_anchor(parser, yaml_ANCHOR_TOKEN)
	}

	// Is it a tag?
	if parser.buffer[parser.buffer_pos] == '!' {
		return yaml_parser_fetch_tag(parser)
	}

	// Is it a literal scalar?
	if parser.buffer[parser.buffer_pos] == '|' && parser.flow_level == 0 {
		return yaml_parser_fetch_block_scalar(parser, true)
	}

	// Is it a folded scalar?
	if parser.buffer[parser.buffer_pos] == '>' && parser.flow_level == 0 {
		return yaml_parser_fetch_block_scalar(parser, false)
	}

	// Is it a single-quoted scalar?
	if parser.buffer[parser.buffer_pos] == '\'' {
		return yaml_parser_fetch_flow_scalar(parser, true)
	}

	// Is it a double-quoted scalar?
	if parser.buffer[parser.buffer_pos] == '"' {
		return yaml_parser_fetch_flow_scalar(parser, false)
	}

	// Is it a plain scalar?
	//
	// A plain scalar may start with any non-blank characters except
	//
	//      '-', '?', ':', ',', '[', ']', '{', '}',
	//      '#', '&', '*', '!', '|', '>', '\'', '\"',
	//      '%', '@', '`'.
	//
	// In the block context (and, for the '-' indicator, in the flow context
	// too), it may also start with the characters
	//
	//      '-', '?', ':'
	//
	// if it is followed by a non-space character.
	//
	// The last rule is more restrictive than the specification requires.
	// [Go] TODO Make this logic more reasonable.
	//switch parser.buffer[parser.buffer_pos] {
	// case '-', '?', ':', ',', '?', '-', ',', ':', ']', '[', '}', '{', '&', '#', '!', '*', '>', '|', '"', '\'', '@',
	// '%', '-', '`':
	//}
	if !(is_blankz(parser.buffer, parser.buffer_pos) || parser.buffer[parser.buffer_pos] == '-' ||
		parser.buffer[parser.buffer_pos] == '?' || parser.buffer[parser.buffer_pos] == ':' ||
		parser.buffer[parser.buffer_pos] == ',' || parser.buffer[parser.buffer_pos] == '[' ||
		parser.buffer[parser.buffer_pos] == ']' || parser.buffer[parser.buffer_pos] == '{' ||
		parser.buffer[parser.buffer_pos] == '}' || parser.buffer[parser.buffer_pos] == '#' ||
		parser.buffer[parser.buffer_pos] == '&' || parser.buffer[parser.buffer_pos] == '*' ||
		parser.buffer[parser.buffer_pos] == '!' || parser.buffer[parser.buffer_pos] == '|' ||
		parser.buffer[parser.buffer_pos] == '>' || parser.buffer[parser.buffer_pos] == '\'' ||
		parser.buffer[parser.buffer_pos] == '"' || parser.buffer[parser.buffer_pos] == '%' ||
		parser.buffer[parser.buffer_pos] == '@' || parser.buffer[parser.buffer_pos] == '`') ||
		(parser.buffer[parser.buffer_pos] == '-' && !is_blank(parser.buffer, parser.buffer_pos+1)) ||
		((parser.buffer[parser.buffer_pos] == '?' || parser.buffer[parser.buffer_pos] == ':') &&
			!is_blankz(parser.buffer, parser.buffer_pos+1)) {
		return yaml_parser_fetch_plain_scalar(parser)
	}

	// If we don't determine the token type so far, it is an error.
	return yaml_parser_set_scanner_error(parser,
		"while scanning for the next token", parser.mark,
		"found character that cannot start any token")
}

// Check if the colon at the current position, in a flow collection and not
// before a blank, starts a plain scalar rather than standing for a value:
// it does where a node starts, after a collection's start, an entry's
// separator or a key or value indicator, unless a flow indicator follows
// it. A scalar started before one would hold no character.
func yaml_parser_colon_starts_a_flow_scalar(parser *yaml_parser_t) bool {
	if len(parser.tokens) == 0 || is_flow_indicator(parser.buffer, parser.buffer_pos+1) {
		return false
	}

	last := parser.tokens[len(parser.tokens)-1].typ

	return last == yaml_FLOW_SEQUENCE_START_TOKEN || last == yaml_FLOW_MAPPING_START_TOKEN ||
		last == yaml_FLOW_ENTRY_TOKEN || last == yaml_KEY_TOKEN || last == yaml_VALUE_TOKEN
}

// Check if the character at the specified position is a flow indicator.
func is_flow_indicator(b []byte, i int) bool {
	return b[i] == ',' || b[i] == '[' || b[i] == ']' || b[i] == '{' || b[i] == '}'
}

func yaml_simple_key_is_valid(parser *yaml_parser_t, simple_key *yaml_simple_key_t) (valid, ok bool) {
	if !simple_key.possible {
		return false, true
	}

	// The 1.2 specification says:
	//
	//     "If the ? indicator is omitted, parsing needs to see past the
	//     implicit key to recognize it as such. To limit the amount of
	//     lookahead required, the “:” indicator must appear at most 1024
	//     Unicode characters beyond the start of the key. In addition, the key
	//     is restricted to a single line."
	//
	if simple_key.mark.line < parser.mark.line || simple_key.mark.index+1024 < parser.mark.index {
		// Check if the potential simple key to be removed is required.
		if simple_key.required {
			return false, yaml_parser_set_scanner_error_at(parser,
				"while scanning a simple key", simple_key.mark,
				"could not find expected ':'")
		}

		simple_key.possible = false

		// Its entry is of no use, and would stay for the whole stream. The
		// one at its token number is another level's when this one never
		// had a key of its own.
		if level, held := parser.simple_keys_by_tok[simple_key.token_number]; held &&
			&parser.simple_keys[level] == simple_key {
			delete(parser.simple_keys_by_tok, simple_key.token_number)
		}

		return false, true
	}

	return true, true
}

// Check if a simple key may start at the current position and add it if
// needed.
func yaml_parser_save_simple_key(parser *yaml_parser_t) bool {
	// A simple key is required at the current position if the scanner is in
	// the block context and the current column coincides with the indentation
	// level.
	required := parser.flow_level == 0 && parser.indent == parser.mark.column

	//
	// If the current position may start a simple key, save it.
	//
	if parser.simple_key_allowed {
		simple_key := yaml_simple_key_t{
			possible:     true,
			required:     required,
			token_number: parser.tokens_parsed + (len(parser.tokens) - parser.tokens_head),
			mark:         parser.mark,
		}

		if !yaml_parser_remove_simple_key(parser) {
			return false
		}

		parser.simple_keys[len(parser.simple_keys)-1] = simple_key
		parser.simple_keys_by_tok[simple_key.token_number] = len(parser.simple_keys) - 1
	}

	return true
}

// Remove a potential simple key at the current flow level.
func yaml_parser_remove_simple_key(parser *yaml_parser_t) bool {
	i := len(parser.simple_keys) - 1
	if parser.simple_keys[i].possible {
		// If the key is required, it is an error.
		if parser.simple_keys[i].required {
			return yaml_parser_set_scanner_error_at(parser,
				"while scanning a simple key", parser.simple_keys[i].mark,
				"could not find expected ':'")
		}
		// Remove the key from the stack.
		parser.simple_keys[i].possible = false
		delete(parser.simple_keys_by_tok, parser.simple_keys[i].token_number)
	}

	return true
}

// max_flow_level limits the flow_level.
const max_flow_level = 10000

// Increase the flow level and resize the simple key list if needed.
func yaml_parser_increase_flow_level(parser *yaml_parser_t) bool {
	// Reset the simple key on the next level.
	parser.simple_keys = append(parser.simple_keys, yaml_simple_key_t{
		possible:     false,
		required:     false,
		token_number: parser.tokens_parsed + (len(parser.tokens) - parser.tokens_head),
		mark:         parser.mark,
	})

	// Increase the flow level.
	parser.flow_level++
	if parser.flow_level > max_flow_level {
		return yaml_parser_set_scanner_error(parser,
			"while increasing flow level", parser.simple_keys[len(parser.simple_keys)-1].mark,
			fmt.Sprintf("exceeded max depth of %d", max_flow_level))
	}

	return true
}

// Decrease the flow level.
func yaml_parser_decrease_flow_level(parser *yaml_parser_t) bool {
	if parser.flow_level > 0 {
		parser.flow_level--

		// The entry of simple_keys_by_tok at the level's token number is
		// the level's own only when it names the level: a level that never
		// had a key still holds the number it opened at, which is the
		// number of the key the collection itself may be, a level under.
		last := len(parser.simple_keys) - 1
		if level, held := parser.simple_keys_by_tok[parser.simple_keys[last].token_number]; held && level == last {
			delete(parser.simple_keys_by_tok, parser.simple_keys[last].token_number)
		}

		parser.simple_keys = parser.simple_keys[:last]
	}

	return true
}

// max_indents limits the indents stack size.
const max_indents = 10000

// Push the current indentation level to the stack and set the new level
// the current column is greater than the indentation level.  In this case,
// append or insert the specified token into the token queue.
func yaml_parser_roll_indent(parser *yaml_parser_t, column, number int, typ yaml_token_type_t, mark yaml_mark_t) bool {
	// In the flow context, do nothing.
	if parser.flow_level > 0 {
		return true
	}

	if parser.indent < column {
		// Push the current indentation level to the stack and set the new
		// indentation level.
		parser.indents = append(parser.indents, parser.indent)

		parser.indent = column
		if len(parser.indents) > max_indents {
			return yaml_parser_set_scanner_error(parser,
				"while increasing indent level", parser.simple_keys[len(parser.simple_keys)-1].mark,
				fmt.Sprintf("exceeded max depth of %d", max_indents))
		}

		// Create a token and insert it into the queue.
		token := yaml_token_t{
			typ:        typ,
			start_mark: mark,
			end_mark:   mark,
		}

		if number > -1 {
			number -= parser.tokens_parsed
		}

		yaml_insert_token(parser, number, &token)
	}

	return true
}

// Pop indentation levels from the indents stack until the current level
// becomes less or equal to the column.  For each indentation level, append
// the BLOCK-END token.
func yaml_parser_unroll_indent(parser *yaml_parser_t, column int, scan_mark yaml_mark_t) bool {
	// In the flow context, do nothing.
	if parser.flow_level > 0 {
		return true
	}

	block_mark := scan_mark
	block_mark.index--

	// The comments read on the way to this token unfold with the tokens at
	// or after them. A block's end stands before all of them, but for the
	// foot that closes with the block: at that one, which unfolds with it.
	run := parser.comments[min(parser.comments_run, len(parser.comments)):]
	if len(run) > 0 && run[0].start_mark.index <= block_mark.index {
		block_mark = run[0].start_mark
		block_mark.index--
	}

	// Loop through the indentation levels in the stack.
	for parser.indent > column {
		for i := range run {
			if run[i].leveled && run[i].level == parser.indent {
				block_mark = run[i].start_mark
			}
		}

		// Create a token and append it to the queue.
		token := yaml_token_t{
			typ:        yaml_BLOCK_END_TOKEN,
			start_mark: block_mark,
			end_mark:   block_mark,
		}
		yaml_insert_token(parser, -1, &token)

		// Pop the indentation level.
		parser.indent = parser.indents[len(parser.indents)-1]
		parser.indents = parser.indents[:len(parser.indents)-1]
	}

	return true
}

// Initialize the scanner and produce the STREAM-START token.
func yaml_parser_fetch_stream_start(parser *yaml_parser_t) bool {
	// Set the initial indentation.
	parser.indent = -1

	// Initialize the simple key stack.
	parser.simple_keys = append(parser.simple_keys, yaml_simple_key_t{})

	parser.simple_keys_by_tok = make(map[int]int)

	// A simple key is allowed at the beginning of the stream.
	parser.simple_key_allowed = true

	// We have started.
	parser.stream_start_produced = true

	// Create the STREAM-START token and append it to the queue.
	token := yaml_token_t{
		typ:        yaml_STREAM_START_TOKEN,
		start_mark: parser.mark,
		end_mark:   parser.mark,
		encoding:   parser.encoding,
	}
	yaml_insert_token(parser, -1, &token)

	return true
}

// Produce the STREAM-END token and shut down the scanner.
func yaml_parser_fetch_stream_end(parser *yaml_parser_t) bool {
	// The stream ends here, on its last line when that one has no break:
	// the line forced below is not one of the input's.
	end_mark := parser.mark

	// Force new line.
	if parser.mark.column != 0 {
		parser.mark.column = 0
		parser.mark.line++
	}

	// Reset the indentation level.
	if !yaml_parser_unroll_indent(parser, -1, parser.mark) {
		return false
	}

	// Reset simple keys.
	if !yaml_parser_remove_simple_key(parser) {
		return false
	}

	parser.simple_key_allowed = false

	// Create the STREAM-END token and append it to the queue.
	token := yaml_token_t{
		typ:        yaml_STREAM_END_TOKEN,
		start_mark: end_mark,
		end_mark:   end_mark,
	}
	yaml_insert_token(parser, -1, &token)

	return true
}

// yaml_parser_no_mark refuses a byte order mark at the scanner's position,
// where a character of a document stands: none is one outside a quoted
// scalar.
func yaml_parser_no_mark(parser *yaml_parser_t, context string) bool {
	if !is_bom(parser.buffer, parser.buffer_pos) {
		return true
	}

	return yaml_parser_set_scanner_error(parser, context, parser.mark, "found a byte order mark inside a document")
}

// Produce a VERSION-DIRECTIVE or TAG-DIRECTIVE token.
func yaml_parser_fetch_directive(parser *yaml_parser_t) bool {
	// Reset the indentation level.
	if !yaml_parser_unroll_indent(parser, -1, parser.mark) {
		return false
	}

	// Reset simple keys.
	if !yaml_parser_remove_simple_key(parser) {
		return false
	}

	parser.simple_key_allowed = false

	// Create the YAML-DIRECTIVE or TAG-DIRECTIVE token.
	token := yaml_token_t{}
	if !yaml_parser_scan_directive(parser, &token) {
		return false
	}
	// Append the token to the queue.
	yaml_insert_token(parser, -1, &token)

	return true
}

// Produce the DOCUMENT-START or DOCUMENT-END token.
func yaml_parser_fetch_document_indicator(parser *yaml_parser_t, typ yaml_token_type_t) bool {
	// Reset the indentation level.
	if !yaml_parser_unroll_indent(parser, -1, parser.mark) {
		return false
	}

	// Reset simple keys.
	if !yaml_parser_remove_simple_key(parser) {
		return false
	}

	parser.simple_key_allowed = false

	// Consume the token.
	start_mark := parser.mark

	skip(parser)
	skip(parser)
	skip(parser)

	end_mark := parser.mark

	// Create the DOCUMENT-START or DOCUMENT-END token.
	token := yaml_token_t{
		typ:        typ,
		start_mark: start_mark,
		end_mark:   end_mark,
	}
	// Append the token to the queue.
	yaml_insert_token(parser, -1, &token)

	// The comment on an end marker's line is the marker's: left to the
	// scan for the next token, it heads that token, and at the end of the
	// stream there is none.
	if typ == yaml_DOCUMENT_END_TOKEN {
		return yaml_parser_scan_line_comment(parser, start_mark)
	}

	return true
}

// Produce the FLOW-SEQUENCE-START or FLOW-MAPPING-START token.
func yaml_parser_fetch_flow_collection_start(parser *yaml_parser_t, typ yaml_token_type_t) bool {
	// The indicators '[' and '{' may start a simple key.
	if !yaml_parser_save_simple_key(parser) {
		return false
	}

	// Increase the flow level.
	if !yaml_parser_increase_flow_level(parser) {
		return false
	}

	// A simple key may follow the indicators '[' and '{'.
	parser.simple_key_allowed = true

	// Consume the token.
	start_mark := parser.mark
	skip(parser)
	end_mark := parser.mark

	// Create the FLOW-SEQUENCE-START of FLOW-MAPPING-START token.
	token := yaml_token_t{
		typ:        typ,
		start_mark: start_mark,
		end_mark:   end_mark,
	}
	// Append the token to the queue.
	yaml_insert_token(parser, -1, &token)

	return true
}

// Produce the FLOW-SEQUENCE-END or FLOW-MAPPING-END token.
func yaml_parser_fetch_flow_collection_end(parser *yaml_parser_t, typ yaml_token_type_t) bool {
	// Reset any potential simple key on the current flow level.
	if !yaml_parser_remove_simple_key(parser) {
		return false
	}

	// Decrease the flow level.
	if !yaml_parser_decrease_flow_level(parser) {
		return false
	}

	// No simple keys after the indicators ']' and '}'.
	parser.simple_key_allowed = false

	// Consume the token.

	start_mark := parser.mark
	skip(parser)
	end_mark := parser.mark

	// Create the FLOW-SEQUENCE-END of FLOW-MAPPING-END token.
	token := yaml_token_t{
		typ:        typ,
		start_mark: start_mark,
		end_mark:   end_mark,
	}
	// Append the token to the queue.
	yaml_insert_token(parser, -1, &token)

	return true
}

// Produce the FLOW-ENTRY token.
func yaml_parser_fetch_flow_entry(parser *yaml_parser_t) bool {
	// Reset any potential simple keys on the current flow level.
	if !yaml_parser_remove_simple_key(parser) {
		return false
	}

	// Simple keys are allowed after ','.
	parser.simple_key_allowed = true

	// Consume the token.
	start_mark := parser.mark
	skip(parser)
	end_mark := parser.mark

	// Create the FLOW-ENTRY token and append it to the queue.
	token := yaml_token_t{
		typ:        yaml_FLOW_ENTRY_TOKEN,
		start_mark: start_mark,
		end_mark:   end_mark,
	}
	yaml_insert_token(parser, -1, &token)

	return true
}

// yaml_parser_set_context_error refuses a token the block context does not
// allow where it stands. After a tab that separates the content of its line
// from the indentation, the tab is what bars it.
func yaml_parser_set_context_error(parser *yaml_parser_t, problem string) bool {
	if parser.tabbed && parser.tab_mark.line == parser.mark.line {
		return yaml_parser_set_scanner_error(parser, "", parser.tab_mark,
			"found a tab character that violates indentation")
	}

	return yaml_parser_set_scanner_error(parser, "", parser.mark, problem)
}

// Produce the BLOCK-ENTRY token.
func yaml_parser_fetch_block_entry(parser *yaml_parser_t) bool {
	// Check if the scanner is in the block context.
	if parser.flow_level == 0 {
		// Check if we are allowed to start a new entry.
		if !parser.simple_key_allowed {
			return yaml_parser_set_context_error(parser, "block sequence entries are not allowed in this context")
		}
		// Add the BLOCK-SEQUENCE-START token if needed.
		if !yaml_parser_roll_indent(parser, parser.mark.column, -1, yaml_BLOCK_SEQUENCE_START_TOKEN, parser.mark) {
			return false
		}
	}
	// A '-' in the flow context is an error the parser reports, since it can
	// point to the context.

	// Reset any potential simple keys on the current flow level.
	if !yaml_parser_remove_simple_key(parser) {
		return false
	}

	// Simple keys are allowed after '-'.
	parser.simple_key_allowed = true

	// Consume the token.
	start_mark := parser.mark
	skip(parser)
	end_mark := parser.mark

	// Create the BLOCK-ENTRY token and append it to the queue.
	token := yaml_token_t{
		typ:        yaml_BLOCK_ENTRY_TOKEN,
		start_mark: start_mark,
		end_mark:   end_mark,
	}
	yaml_insert_token(parser, -1, &token)

	return true
}

// Produce the KEY token.
func yaml_parser_fetch_key(parser *yaml_parser_t) bool {
	// In the block context, additional checks are required.
	if parser.flow_level == 0 {
		// Check if we are allowed to start a new key (not nessesary simple).
		if !parser.simple_key_allowed {
			return yaml_parser_set_context_error(parser, "mapping keys are not allowed in this context")
		}
		// Add the BLOCK-MAPPING-START token if needed.
		if !yaml_parser_roll_indent(parser, parser.mark.column, -1, yaml_BLOCK_MAPPING_START_TOKEN, parser.mark) {
			return false
		}
	}

	// Reset any potential simple keys on the current flow level.
	if !yaml_parser_remove_simple_key(parser) {
		return false
	}

	// Simple keys are allowed after '?' in the block context.
	parser.simple_key_allowed = parser.flow_level == 0

	// Consume the token.
	start_mark := parser.mark
	skip(parser)
	end_mark := parser.mark

	// Create the KEY token and append it to the queue.
	token := yaml_token_t{
		typ:        yaml_KEY_TOKEN,
		start_mark: start_mark,
		end_mark:   end_mark,
	}
	yaml_insert_token(parser, -1, &token)

	return true
}

// Produce the VALUE token.
func yaml_parser_fetch_value(parser *yaml_parser_t) bool {
	simple_key := &parser.simple_keys[len(parser.simple_keys)-1]

	// Have we found a simple key?
	if valid, ok := yaml_simple_key_is_valid(parser, simple_key); !ok {
		return false
	} else if valid {
		// Create the KEY token and insert it into the queue.
		token := yaml_token_t{
			typ:        yaml_KEY_TOKEN,
			start_mark: simple_key.mark,
			end_mark:   simple_key.mark,
		}
		yaml_insert_token(parser, simple_key.token_number-parser.tokens_parsed, &token)

		// In the block context, we may need to add the BLOCK-MAPPING-START token.
		if !yaml_parser_roll_indent(parser, simple_key.mark.column,
			simple_key.token_number,
			yaml_BLOCK_MAPPING_START_TOKEN, simple_key.mark) {
			return false
		}

		// Remove the simple key.
		simple_key.possible = false
		delete(parser.simple_keys_by_tok, simple_key.token_number)

		// A simple key cannot follow another simple key.
		parser.simple_key_allowed = false
		parser.value_complex = false
	} else {
		// The ':' indicator follows a complex key.
		parser.value_complex = true

		// In the block context, extra checks are required.
		if parser.flow_level == 0 {
			// Check if we are allowed to start a complex value.
			if !parser.simple_key_allowed {
				return yaml_parser_set_context_error(parser, "mapping values are not allowed in this context")
			}

			// Add the BLOCK-MAPPING-START token if needed.
			if !yaml_parser_roll_indent(parser, parser.mark.column, -1, yaml_BLOCK_MAPPING_START_TOKEN, parser.mark) {
				return false
			}
		}

		// Simple keys after ':' are allowed in the block context.
		parser.simple_key_allowed = parser.flow_level == 0
	}

	// Consume the token.
	start_mark := parser.mark
	skip(parser)
	end_mark := parser.mark

	// Create the VALUE token and append it to the queue.
	token := yaml_token_t{
		typ:        yaml_VALUE_TOKEN,
		start_mark: start_mark,
		end_mark:   end_mark,
	}
	yaml_insert_token(parser, -1, &token)

	return true
}

// Produce the ALIAS or ANCHOR token.
func yaml_parser_fetch_anchor(parser *yaml_parser_t, typ yaml_token_type_t) bool {
	// An anchor or an alias could be a simple key.
	if !yaml_parser_save_simple_key(parser) {
		return false
	}

	// A simple key cannot follow an anchor or an alias.
	parser.simple_key_allowed = false

	// Create the ALIAS or ANCHOR token and append it to the queue.
	var token yaml_token_t
	if !yaml_parser_scan_anchor(parser, &token, typ) {
		return false
	}

	yaml_insert_token(parser, -1, &token)

	return true
}

// Produce the TAG token.
func yaml_parser_fetch_tag(parser *yaml_parser_t) bool {
	// A tag could be a simple key.
	if !yaml_parser_save_simple_key(parser) {
		return false
	}

	// A simple key cannot follow a tag.
	parser.simple_key_allowed = false

	// Create the TAG token and append it to the queue.
	var token yaml_token_t
	if !yaml_parser_scan_tag(parser, &token) {
		return false
	}

	yaml_insert_token(parser, -1, &token)

	return true
}

// Produce the SCALAR(...,literal) or SCALAR(...,folded) tokens.
func yaml_parser_fetch_block_scalar(parser *yaml_parser_t, literal bool) bool {
	// Remove any potential simple keys.
	if !yaml_parser_remove_simple_key(parser) {
		return false
	}

	// A simple key may follow a block scalar.
	parser.simple_key_allowed = true

	// Create the SCALAR token and append it to the queue.
	var token yaml_token_t
	if !yaml_parser_scan_block_scalar(parser, &token, literal) {
		return false
	}

	yaml_insert_token(parser, -1, &token)

	return true
}

// Produce the SCALAR(...,single-quoted) or SCALAR(...,double-quoted) tokens.
func yaml_parser_fetch_flow_scalar(parser *yaml_parser_t, single bool) bool {
	// A plain scalar could be a simple key.
	if !yaml_parser_save_simple_key(parser) {
		return false
	}

	// A simple key cannot follow a flow scalar.
	parser.simple_key_allowed = false

	// Create the SCALAR token and append it to the queue.
	var token yaml_token_t
	if !yaml_parser_scan_flow_scalar(parser, &token, single) {
		return false
	}

	yaml_insert_token(parser, -1, &token)

	return true
}

// Produce the SCALAR(...,plain) token.
func yaml_parser_fetch_plain_scalar(parser *yaml_parser_t) bool {
	// A plain scalar could be a simple key.
	if !yaml_parser_save_simple_key(parser) {
		return false
	}

	// A simple key cannot follow a flow scalar.
	parser.simple_key_allowed = false

	// Create the SCALAR token and append it to the queue.
	var token yaml_token_t
	if !yaml_parser_scan_plain_scalar(parser, &token) {
		return false
	}

	yaml_insert_token(parser, -1, &token)

	return true
}

// Eat whitespaces and comments until the next token is found.
func yaml_parser_scan_to_next_token(parser *yaml_parser_t) bool {
	scan_mark := parser.mark
	fresh := parser.mark.column == 0
	parser.comments_run = len(parser.comments)

	// Until the next token is not found.
	for {
		// Allow the BOM mark to start a line.
		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}

		// The mark is no column of its line: what follows it starts the line.
		// It starts a document: none starts between a directive and its
		// marker, and after content the next token tells whether one does.
		for parser.mark.column == 0 && is_bom(parser.buffer, parser.buffer_pos) {
			if parser.in_directives {
				return yaml_parser_set_scanner_error(parser, "while scanning for the next token",
					parser.mark, "found a byte order mark that starts no document")
			}

			if parser.in_document {
				parser.marked, parser.marked_at = true, parser.mark
			}

			parser.mark.index++
			parser.unread--
			parser.buffer_pos += 3

			if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
				return false
			}
		}

		// Eat whitespaces.
		// Tabs are allowed:
		//  - in the flow context
		//  - in the block context, but not at the beginning of the line or
		//  after '-', '?', or ':' (complex value).
		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}

		for parser.buffer[parser.buffer_pos] == ' ' || ((parser.flow_level > 0 || !parser.simple_key_allowed) && parser.buffer[parser.buffer_pos] == '\t') {
			skip(parser)

			if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
				return false
			}
		}

		// A tab separates and indents nothing. A line of blanks alone, or of
		// blanks and a comment, holds nothing to indent. Before a token the
		// spaces ahead of the tab are the whole indentation, and the token
		// is no key and no entry of a block collection, which only spaces
		// indent.
		if parser.buffer[parser.buffer_pos] == '\t' {
			tab_mark := parser.mark

			for is_blank(parser.buffer, parser.buffer_pos) {
				skip(parser)

				if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
					return false
				}
			}

			if !is_breakz(parser.buffer, parser.buffer_pos) && parser.buffer[parser.buffer_pos] != '#' {
				if tab_mark.column <= parser.indent {
					return yaml_parser_set_scanner_error(parser,
						"while scanning for the next token", tab_mark,
						"found a tab character that violates indentation")
				}

				parser.simple_key_allowed = false
				parser.tabbed, parser.tab_mark = true, tab_mark
			}
		}

		// Check if we just had a line comment under a sequence entry that
		// looks more like a header to the following content. Similar to this:
		//
		// - # The comment
		//   - Some data
		//
		// If so, transform the line comment to a head comment and reposition.
		if len(parser.comments) > 0 && len(parser.tokens) > 1 {
			tokenA := parser.tokens[len(parser.tokens)-2]
			tokenB := parser.tokens[len(parser.tokens)-1]

			comment := &parser.comments[len(parser.comments)-1]
			if tokenA.typ == yaml_BLOCK_SEQUENCE_START_TOKEN && tokenB.typ == yaml_BLOCK_ENTRY_TOKEN &&
				len(comment.line) > 0 && comment.token_mark != tokenB.start_mark &&
				comment.start_mark.index > tokenB.start_mark.index &&
				!is_break(parser.buffer, parser.buffer_pos) {
				// If it was in the prior line, reposition so it becomes a
				// header of the follow up token. Otherwise, keep it in place
				// so it becomes a header of the former.
				comment.head = comment.line

				comment.line = nil
				if comment.start_mark.line == parser.mark.line-1 {
					comment.token_mark = parser.mark
				}
			}
		}

		// Eat a comment until a line break. With retained lines an empty
		// line is a line of a comment: those eaten so far, here or by the
		// scalar before, are counted, and one that starts the scan is not
		// eaten here, where its break would count as the end of a line.
		empty := parser.retain_lines && (parser.newlines > 1 ||
			fresh && is_break(parser.buffer, parser.buffer_pos))

		if parser.buffer[parser.buffer_pos] == '#' || empty {
			if !yaml_parser_scan_comments(parser, scan_mark) {
				return false
			}

			// The scan took the empty lines it kept: the line after them is
			// read from its start, as any line.
			if parser.mark.column == 0 {
				continue
			}
		}

		// If it is a line break, eat it.
		if is_break(parser.buffer, parser.buffer_pos) {
			if parser.unread < 2 && !yaml_parser_update_buffer(parser, 2) {
				return false
			}

			skip_line(parser)

			// In the block context, a new line may start a simple key.
			if parser.flow_level == 0 {
				parser.simple_key_allowed = true
			}
		} else {
			break // We have found a token.
		}
	}

	return true
}

// Scan a YAML-DIRECTIVE, TAG-DIRECTIVE or RESERVED-DIRECTIVE token.
//
// Scope:
//
//	%YAML    1.1    # a comment \n
//	^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
//	%TAG    !yaml!  tag:yaml.org,2002:  \n
//	^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
//	%FOO    bar baz # a comment \n
//	^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
func yaml_parser_scan_directive(parser *yaml_parser_t, token *yaml_token_t) bool {
	// Eat '%'.
	start_mark := parser.mark
	skip(parser)

	// Scan the directive name.
	var name []byte
	if !yaml_parser_scan_directive_name(parser, start_mark, &name) {
		return false
	}

	// Is it a YAML directive?
	if bytes.Equal(name, []byte("YAML")) {
		// Scan the VERSION directive value.
		var major, minor int8
		if !yaml_parser_scan_version_directive_value(parser, start_mark, &major, &minor) {
			return false
		}

		end_mark := parser.mark

		// Create a VERSION-DIRECTIVE token.
		*token = yaml_token_t{
			typ:        yaml_VERSION_DIRECTIVE_TOKEN,
			start_mark: start_mark,
			end_mark:   end_mark,
			major:      major,
			minor:      minor,
		}

		// Is it a TAG directive?
	} else if bytes.Equal(name, []byte("TAG")) {
		// Scan the TAG directive value.
		var handle, prefix []byte
		if !yaml_parser_scan_tag_directive_value(parser, start_mark, &handle, &prefix) {
			return false
		}

		end_mark := parser.mark

		// Create a TAG-DIRECTIVE token.
		*token = yaml_token_t{
			typ:        yaml_TAG_DIRECTIVE_TOKEN,
			start_mark: start_mark,
			end_mark:   end_mark,
			value:      handle,
			prefix:     prefix,
		}

		// A reserved directive: it is kept and means nothing here.
	} else {
		var parameters [][]byte
		if !yaml_parser_scan_reserved_directive_parameters(parser, &parameters) {
			return false
		}

		*token = yaml_token_t{
			typ:        yaml_RESERVED_DIRECTIVE_TOKEN,
			start_mark: start_mark,
			end_mark:   parser.mark,
			value:      name,
			parameters: parameters,
		}
	}

	// Eat the rest of the line including any comments.
	if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
		return false
	}

	for is_blank(parser.buffer, parser.buffer_pos) {
		skip(parser)

		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}
	}

	if parser.buffer[parser.buffer_pos] == '#' {
		if !yaml_parser_scan_line_comment(parser, start_mark) {
			return false
		}
	}

	// Check if we are at the end of the line.
	if !is_breakz(parser.buffer, parser.buffer_pos) {
		yaml_parser_set_scanner_error(parser, "while scanning a directive",
			start_mark, "did not find expected comment or line break")

		return false
	}

	// Eat a line break.
	if is_break(parser.buffer, parser.buffer_pos) {
		if parser.unread < 2 && !yaml_parser_update_buffer(parser, 2) {
			return false
		}

		skip_line(parser)
	}

	return true
}

// Scan the directive name.
//
// Scope:
//
//	%YAML   1.1     # a comment \n
//	 ^^^^
//	%TAG    !yaml!  tag:yaml.org,2002:  \n
//	 ^^^
func yaml_parser_scan_directive_name(parser *yaml_parser_t, start_mark yaml_mark_t, name *[]byte) bool {
	// The name is every character up to white space: a reserved directive
	// is named with any of them, and "YAML:1.0" is one.
	var s []byte
	if !yaml_parser_scan_directive_word(parser, &s) {
		return false
	}

	// Check if the name is empty.
	if len(s) == 0 {
		yaml_parser_set_scanner_error(parser, "while scanning a directive",
			start_mark, "could not find expected directive name")

		return false
	}

	*name = s

	return true
}

// Scan the characters up to white space or the end of the line.
func yaml_parser_scan_directive_word(parser *yaml_parser_t, word *[]byte) bool {
	if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
		return false
	}

	for !is_blankz(parser.buffer, parser.buffer_pos) {
		if !yaml_parser_no_mark(parser, "while scanning a directive") {
			return false
		}

		*word = read(parser, *word)
		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}
	}

	return true
}

// Scan the parameters of a reserved directive.
//
// Scope:
//
//	%FOO    bar baz # a comment \n
//	    ^^^^^^^^^^^
func yaml_parser_scan_reserved_directive_parameters(parser *yaml_parser_t, parameters *[][]byte) bool {
	for {
		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}

		for is_blank(parser.buffer, parser.buffer_pos) {
			skip(parser)

			if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
				return false
			}
		}

		// After white space a "#" starts the line's comment.
		if is_breakz(parser.buffer, parser.buffer_pos) || parser.buffer[parser.buffer_pos] == '#' {
			return true
		}

		var parameter []byte
		if !yaml_parser_scan_directive_word(parser, &parameter) {
			return false
		}

		*parameters = append(*parameters, parameter)
	}
}

// Scan the value of VERSION-DIRECTIVE.
//
// Scope:
//
//	%YAML   1.1     # a comment \n
//	     ^^^^^^
func yaml_parser_scan_version_directive_value(parser *yaml_parser_t, start_mark yaml_mark_t, major, minor *int8) bool {
	// Eat whitespaces.
	if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
		return false
	}

	for is_blank(parser.buffer, parser.buffer_pos) {
		skip(parser)

		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}
	}

	// Consume the major version number.
	if !yaml_parser_scan_version_directive_number(parser, start_mark, major) {
		return false
	}

	// Eat '.'.
	if parser.buffer[parser.buffer_pos] != '.' {
		return yaml_parser_set_scanner_error(parser, "while scanning a %YAML directive",
			start_mark, "did not find expected digit or '.' character")
	}

	skip(parser)

	// Consume the minor version number.
	if !yaml_parser_scan_version_directive_number(parser, start_mark, minor) {
		return false
	}

	// White space or a line break ends the version: a "#" right after it
	// starts no comment.
	if !is_blankz(parser.buffer, parser.buffer_pos) {
		return yaml_parser_set_scanner_error(parser, "while scanning a %YAML directive",
			start_mark, "did not find expected whitespace or line break")
	}

	return true
}

const max_number_length = 2

// Scan the version number of VERSION-DIRECTIVE.
//
// Scope:
//
//	%YAML   1.1     # a comment \n
//	        ^
//	%YAML   1.1     # a comment \n
//	          ^
func yaml_parser_scan_version_directive_number(parser *yaml_parser_t, start_mark yaml_mark_t, number *int8) bool {
	// Repeat while the next character is digit.
	if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
		return false
	}

	var value, length int8
	for is_digit(parser.buffer, parser.buffer_pos) {
		// Check if the number is too long.
		length++
		if length > max_number_length {
			return yaml_parser_set_scanner_error(parser, "while scanning a %YAML directive",
				start_mark, "found extremely long version number")
		}

		value = value*10 + int8(as_digit(parser.buffer, parser.buffer_pos))
		skip(parser)

		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}
	}

	// Check if the number was present.
	if length == 0 {
		return yaml_parser_set_scanner_error(parser, "while scanning a %YAML directive",
			start_mark, "did not find expected version number")
	}

	*number = value

	return true
}

// Scan the value of a TAG-DIRECTIVE token.
//
// Scope:
//
//	%TAG    !yaml!  tag:yaml.org,2002:  \n
//	    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
func yaml_parser_scan_tag_directive_value(parser *yaml_parser_t, start_mark yaml_mark_t, handle, prefix *[]byte) bool {
	var handle_value, prefix_value []byte

	// Eat whitespaces.
	if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
		return false
	}

	for is_blank(parser.buffer, parser.buffer_pos) {
		skip(parser)

		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}
	}

	// Scan a handle.
	if !yaml_parser_scan_tag_handle(parser, true, start_mark, &handle_value) {
		return false
	}

	// Expect a whitespace.
	if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
		return false
	}

	if !is_blank(parser.buffer, parser.buffer_pos) {
		yaml_parser_set_scanner_error(parser, "while scanning a %TAG directive",
			start_mark, "did not find expected whitespace")

		return false
	}

	// Eat whitespaces.
	for is_blank(parser.buffer, parser.buffer_pos) {
		skip(parser)

		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}
	}

	// Scan a prefix.
	if !yaml_parser_scan_tag_uri(parser, true, true, nil, start_mark, &prefix_value) {
		return false
	}

	// Expect a whitespace or line break.
	if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
		return false
	}

	if !is_blankz(parser.buffer, parser.buffer_pos) {
		yaml_parser_set_scanner_error(parser, "while scanning a %TAG directive",
			start_mark, "did not find expected whitespace or line break")

		return false
	}

	*handle = handle_value
	*prefix = prefix_value

	return true
}

func yaml_parser_scan_anchor(parser *yaml_parser_t, token *yaml_token_t, typ yaml_token_type_t) bool {
	var s []byte

	// Eat the indicator character.
	start_mark := parser.mark
	skip(parser)

	// Consume the value.
	if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
		return false
	}

	for is_anchor_char(parser.buffer, parser.buffer_pos) {
		if parser.buffer[parser.buffer_pos] == ':' {
			// Colons are the name's only before more of the name: left
			// where they end it, the colon of `*a: 1` stays the value
			// indicator.
			run := 1

			for {
				if parser.unread <= run {
					// Room for the run and the reader's next chunk after it.
					if cap(parser.buffer) < run+input_buffer_size {
						buffer := make([]byte, len(parser.buffer), 2*(run+input_buffer_size))
						copy(buffer, parser.buffer)
						parser.buffer = buffer
					}

					if !yaml_parser_update_buffer(parser, run+1) {
						return false
					}
				}

				if parser.buffer[parser.buffer_pos+run] != ':' {
					break
				}

				run++
			}

			if !is_anchor_char(parser.buffer, parser.buffer_pos+run) {
				break
			}

			for ; run > 0; run-- {
				s = read(parser, s)
			}
		}

		s = read(parser, s)
		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}
	}

	end_mark := parser.mark

	/*
	 * Check if length of the anchor is greater than 0 and it is followed by
	 * a whitespace character or one of the indicators:
	 *
	 *      '?', ':', ',', ']', '}', '%', '@', '`'.
	 */

	if len(s) == 0 ||
		!(is_blankz(parser.buffer, parser.buffer_pos) || parser.buffer[parser.buffer_pos] == '?' ||
			parser.buffer[parser.buffer_pos] == ':' || parser.buffer[parser.buffer_pos] == ',' ||
			parser.buffer[parser.buffer_pos] == ']' || parser.buffer[parser.buffer_pos] == '}' ||
			parser.buffer[parser.buffer_pos] == '%' || parser.buffer[parser.buffer_pos] == '@' ||
			parser.buffer[parser.buffer_pos] == '`') {
		context := "while scanning an alias"
		if typ == yaml_ANCHOR_TOKEN {
			context = "while scanning an anchor"
		}

		yaml_parser_set_scanner_error(parser, context, start_mark,
			"did not find expected alphabetic or numeric character")

		return false
	}

	// Create a token.
	*token = yaml_token_t{
		typ:        typ,
		start_mark: start_mark,
		end_mark:   end_mark,
		value:      s,
	}

	return true
}

/*
 * Scan a TAG token.
 */

func yaml_parser_scan_tag(parser *yaml_parser_t, token *yaml_token_t) bool {
	var handle, suffix []byte

	start_mark := parser.mark

	// Check if the tag is in the canonical form.
	if parser.unread < 2 && !yaml_parser_update_buffer(parser, 2) {
		return false
	}

	if parser.buffer[parser.buffer_pos+1] == '<' {
		// Keep the handle as ''

		// Eat '!<'
		skip(parser)
		skip(parser)

		// Consume the tag value.
		if !yaml_parser_scan_tag_uri(parser, false, true, nil, start_mark, &suffix) {
			return false
		}

		// Check for '>' and eat it.
		if parser.buffer[parser.buffer_pos] != '>' {
			yaml_parser_set_scanner_error(parser, "while scanning a tag",
				start_mark, "did not find the expected '>'")

			return false
		}

		skip(parser)
	} else {
		// The tag has either the '!suffix' or the '!handle!suffix' form.

		// First, try to scan a handle.
		if !yaml_parser_scan_tag_handle(parser, false, start_mark, &handle) {
			return false
		}

		// Check if it is, indeed, handle.
		if handle[0] == '!' && len(handle) > 1 && handle[len(handle)-1] == '!' {
			// Scan the suffix now.
			if !yaml_parser_scan_tag_uri(parser, false, false, nil, start_mark, &suffix) {
				return false
			}
		} else {
			// It wasn't a handle after all.  Scan the rest of the tag.
			if !yaml_parser_scan_tag_uri(parser, false, false, handle, start_mark, &suffix) {
				return false
			}

			// Set the handle to '!'.
			handle = []byte{'!'}

			// A special case: the '!' tag.  Set the handle to '' and the
			// suffix to '!'.
			if len(suffix) == 0 {
				handle, suffix = suffix, handle
			}
		}
	}

	// Check the character which ends the tag.
	if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
		return false
	}

	// In a flow collection the tagged node may be empty, and the indicator
	// that ends it then ends the tag: `[!t, a]`.
	if !is_blankz(parser.buffer, parser.buffer_pos) &&
		!(parser.flow_level > 0 && (parser.buffer[parser.buffer_pos] == ',' ||
			parser.buffer[parser.buffer_pos] == ']' || parser.buffer[parser.buffer_pos] == '}')) {
		yaml_parser_set_scanner_error(parser, "while scanning a tag",
			start_mark, "did not find expected whitespace or line break")

		return false
	}

	end_mark := parser.mark

	// Create a token.
	*token = yaml_token_t{
		typ:        yaml_TAG_TOKEN,
		start_mark: start_mark,
		end_mark:   end_mark,
		value:      handle,
		suffix:     suffix,
	}

	return true
}

// Scan a tag handle.
func yaml_parser_scan_tag_handle(parser *yaml_parser_t, directive bool, start_mark yaml_mark_t, handle *[]byte) bool {
	// Check the initial '!' character.
	if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
		return false
	}

	if parser.buffer[parser.buffer_pos] != '!' {
		yaml_parser_set_scanner_tag_error(parser, directive,
			start_mark, "did not find expected '!'")

		return false
	}

	var s []byte

	// Copy the '!' character.
	s = read(parser, s)

	// Copy all subsequent alphabetical and numerical characters.
	if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
		return false
	}

	for is_alpha(parser.buffer, parser.buffer_pos) {
		s = read(parser, s)
		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}
	}

	// Check if the trailing character is '!' and copy it.
	if parser.buffer[parser.buffer_pos] == '!' {
		s = read(parser, s)
	} else {
		// It's either the '!' tag or not really a tag handle.  If it's a %TAG
		// directive, it's an error.  If it's a tag token, it must be a part of URI.
		if directive && string(s) != "!" {
			yaml_parser_set_scanner_tag_error(parser, directive,
				start_mark, "did not find expected '!'")

			return false
		}
	}

	*handle = s

	return true
}

// Scan a tag.
func yaml_parser_scan_tag_uri(
	parser *yaml_parser_t,
	directive bool,
	verbatim bool,
	head []byte,
	start_mark yaml_mark_t,
	uri *[]byte,
) bool {
	// size_t length = head ? strlen((char *)head) : 0
	var s []byte

	hasTag := len(head) > 0

	// Copy the head if needed.
	//
	// Note that we don't copy the leading '!' character.
	if len(head) > 1 {
		s = append(s, head[1:]...)
	}

	// Scan the tag.
	if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
		return false
	}

	// The set of characters that may appear in URI is as follows:
	//
	//      '0'-'9', 'A'-'Z', 'a'-'z', '_', '-', '#', ';', '/', '?', ':', '@',
	//      '&', '=', '+', '$', ',', '.', '!', '~', '*', '\'', '(', ')', '[',
	//      ']', '%'.
	//
	// The flow indicators among them, ',', '[' and ']', only in a verbatim
	// tag or a directive's prefix: a shorthand's suffix ends at one, which
	// in `[!t,a]` is the entry's separator and no part of the tag.
	// [Go] TODO Convert this into more reasonable logic.
	for is_alpha(parser.buffer, parser.buffer_pos) || parser.buffer[parser.buffer_pos] == '#' ||
		parser.buffer[parser.buffer_pos] == ';' ||
		parser.buffer[parser.buffer_pos] == '/' || parser.buffer[parser.buffer_pos] == '?' ||
		parser.buffer[parser.buffer_pos] == ':' || parser.buffer[parser.buffer_pos] == '@' ||
		parser.buffer[parser.buffer_pos] == '&' || parser.buffer[parser.buffer_pos] == '=' ||
		parser.buffer[parser.buffer_pos] == '+' || parser.buffer[parser.buffer_pos] == '$' ||
		parser.buffer[parser.buffer_pos] == '.' ||
		parser.buffer[parser.buffer_pos] == '!' || parser.buffer[parser.buffer_pos] == '~' ||
		parser.buffer[parser.buffer_pos] == '*' || parser.buffer[parser.buffer_pos] == '\'' ||
		parser.buffer[parser.buffer_pos] == '(' || parser.buffer[parser.buffer_pos] == ')' ||
		parser.buffer[parser.buffer_pos] == '%' ||
		(verbatim && (parser.buffer[parser.buffer_pos] == ',' ||
			parser.buffer[parser.buffer_pos] == '[' || parser.buffer[parser.buffer_pos] == ']')) {
		// Check if it is a URI-escape sequence.
		if parser.buffer[parser.buffer_pos] == '%' {
			if !yaml_parser_scan_uri_escapes(parser, directive, start_mark, &s) {
				return false
			}
		} else {
			s = read(parser, s)
		}

		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}

		hasTag = true
	}

	if !hasTag {
		yaml_parser_set_scanner_tag_error(parser, directive,
			start_mark, "did not find expected tag URI")

		return false
	}

	*uri = s

	return true
}

// Decode an URI-escape sequence corresponding to a single UTF-8 character.
func yaml_parser_scan_uri_escapes(parser *yaml_parser_t, directive bool, start_mark yaml_mark_t, s *[]byte) bool {
	// Decode the required number of characters.
	w := 1024
	for w > 0 {
		// Check for a URI-escaped octet.
		if parser.unread < 3 && !yaml_parser_update_buffer(parser, 3) {
			return false
		}

		if !(parser.buffer[parser.buffer_pos] == '%' &&
			is_hex(parser.buffer, parser.buffer_pos+1) &&
			is_hex(parser.buffer, parser.buffer_pos+2)) {
			return yaml_parser_set_scanner_tag_error(parser, directive,
				start_mark, "did not find URI escaped octet")
		}

		// Get the octet.
		octet := byte((as_hex(parser.buffer, parser.buffer_pos+1) << 4) + as_hex(parser.buffer, parser.buffer_pos+2))

		// If it is the leading octet, determine the length of the UTF-8 sequence.
		if w == 1024 {
			w = width(octet)
			if w == 0 {
				return yaml_parser_set_scanner_tag_error(parser, directive,
					start_mark, "found an incorrect leading UTF-8 octet")
			}
		} else {
			// Check if the trailing octet is correct.
			if octet&0xC0 != 0x80 {
				return yaml_parser_set_scanner_tag_error(parser, directive,
					start_mark, "found an incorrect trailing UTF-8 octet")
			}
		}

		// Copy the octet and move the pointers.
		*s = append(*s, octet)

		skip(parser)
		skip(parser)
		skip(parser)

		w--
	}

	return true
}

// Scan a block scalar.
func yaml_parser_scan_block_scalar(parser *yaml_parser_t, token *yaml_token_t, literal bool) bool {
	// Scan as literal override
	scan_as_literal := parser.scan_folded_as_literal || literal

	// Eat the indicator '|' or '>'.
	start_mark := parser.mark
	skip(parser)

	// Scan the additional block scalar indicators.
	if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
		return false
	}

	// Check for a chomping indicator.
	var chomping, increment int

	if parser.buffer[parser.buffer_pos] == '+' || parser.buffer[parser.buffer_pos] == '-' {
		// Set the chomping method and eat the indicator.
		if parser.buffer[parser.buffer_pos] == '+' {
			chomping = +1
		} else {
			chomping = -1
		}

		skip(parser)

		// Check for an indentation indicator.
		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}

		if is_digit(parser.buffer, parser.buffer_pos) {
			// Check that the indentation is greater than 0.
			if parser.buffer[parser.buffer_pos] == '0' {
				yaml_parser_set_scanner_error(parser, "while scanning a block scalar",
					start_mark, "found an indentation indicator equal to 0")

				return false
			}

			// Get the indentation level and eat the indicator.
			increment = as_digit(parser.buffer, parser.buffer_pos)
			skip(parser)
		}
	} else if is_digit(parser.buffer, parser.buffer_pos) {
		// Do the same as above, but in the opposite order.
		if parser.buffer[parser.buffer_pos] == '0' {
			yaml_parser_set_scanner_error(parser, "while scanning a block scalar",
				start_mark, "found an indentation indicator equal to 0")

			return false
		}

		increment = as_digit(parser.buffer, parser.buffer_pos)
		skip(parser)

		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}

		if parser.buffer[parser.buffer_pos] == '+' || parser.buffer[parser.buffer_pos] == '-' {
			if parser.buffer[parser.buffer_pos] == '+' {
				chomping = +1
			} else {
				chomping = -1
			}

			skip(parser)
		}
	}

	// Eat whitespaces and comments to the end of the line.
	if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
		return false
	}

	for is_blank(parser.buffer, parser.buffer_pos) {
		skip(parser)

		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}
	}

	if parser.buffer[parser.buffer_pos] == '#' {
		if !yaml_parser_scan_line_comment(parser, start_mark) {
			return false
		}

		for !is_breakz(parser.buffer, parser.buffer_pos) {
			skip(parser)

			if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
				return false
			}
		}
	}

	// Check if we are at the end of the line.
	if !is_breakz(parser.buffer, parser.buffer_pos) {
		yaml_parser_set_scanner_error(parser, "while scanning a block scalar",
			start_mark, "did not find expected comment or line break")

		return false
	}

	// Eat a line break.
	if is_break(parser.buffer, parser.buffer_pos) {
		if parser.unread < 2 && !yaml_parser_update_buffer(parser, 2) {
			return false
		}

		skip_line(parser)
	}

	end_mark := parser.mark
	tail_line := parser.mark.line

	// Set the indentation level if it was specified. Zero is a level, the
	// one a document's own scalar may have, so whether the level is still
	// to be detected is said apart from it.
	var indent int

	detect := true

	if increment > 0 {
		detect = false

		if parser.indent >= 0 {
			indent = parser.indent + increment
		} else {
			indent = increment
		}
	}

	// Scan the leading line breaks and determine the indentation level if needed.
	var s, leading_break, trailing_breaks []byte
	if !yaml_parser_scan_block_scalar_breaks(parser, &indent, &detect, &trailing_breaks, start_mark, &end_mark) {
		return false
	}

	// Scan the block scalar content.
	if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
		return false
	}

	var leading_blank, trailing_blank bool

	for parser.mark.column == indent && !is_z(parser.buffer, parser.buffer_pos) {
		// We are at the beginning of a non-empty line.

		// At the document's own level a marker is not content: it ends the
		// scalar as it ends any node.
		if indent == 0 {
			if parser.unread < 4 && !yaml_parser_update_buffer(parser, 4) {
				return false
			}

			if is_document_indicator(parser.buffer, parser.buffer_pos) {
				break
			}
		}

		// Is it a trailing whitespace?
		trailing_blank = is_blank(parser.buffer, parser.buffer_pos)

		// Check if we need to fold the leading line break.
		if !scan_as_literal && !leading_blank && !trailing_blank && len(leading_break) > 0 && leading_break[0] == '\n' {
			// Do we need to join the lines by space?
			if len(trailing_breaks) == 0 {
				s = append(s, ' ')
			}
		} else {
			s = append(s, leading_break...)
		}

		leading_break = leading_break[:0]

		// Append the remaining line breaks.
		s = append(s, trailing_breaks...)
		trailing_breaks = trailing_breaks[:0]

		// Is it a leading whitespace?
		leading_blank = is_blank(parser.buffer, parser.buffer_pos)

		// Consume the current line.
		line_start := len(s)

		for !is_breakz(parser.buffer, parser.buffer_pos) {
			if !yaml_parser_no_mark(parser, "while scanning a block scalar") {
				return false
			}

			s = read(parser, s)
			if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
				return false
			}
		}

		// Consume the line break.
		if parser.unread < 2 && !yaml_parser_update_buffer(parser, 2) {
			return false
		}

		// A last line of blanks the input ends without breaking is a line
		// all the same, and has its break: `|\n x\n  ` is "x\n \n".
		if is_z(parser.buffer, parser.buffer_pos) && len(bytes.Trim(s[line_start:], " \t")) == 0 {
			leading_break = append(leading_break, '\n')
		} else {
			leading_break = read_line(parser, leading_break)
		}

		tail_line = parser.mark.line

		// Eat the following indentation spaces and line breaks.
		if !yaml_parser_scan_block_scalar_breaks(parser, &indent, &detect, &trailing_breaks, start_mark, &end_mark) {
			return false
		}
	}

	// Chomp the tail.
	if chomping != -1 {
		s = append(s, leading_break...)
	}

	if chomping == 1 {
		s = append(s, trailing_breaks...)
	}

	// The empty lines after the content are the scalar's when it keeps
	// them, and lines between tokens otherwise. Blanks of the content are
	// no part of the count.
	if parser.newlines > 0 {
		parser.newlines = 1
		if chomping != 1 {
			parser.newlines += parser.mark.line - tail_line
		}
	}

	// Create a token.
	*token = yaml_token_t{
		typ:        yaml_SCALAR_TOKEN,
		start_mark: start_mark,
		end_mark:   end_mark,
		value:      s,
		style:      yaml_LITERAL_SCALAR_STYLE,
	}
	if !literal {
		token.style = yaml_FOLDED_SCALAR_STYLE
	}

	return true
}

// Scan indentation spaces and line breaks for a block scalar.  Determine the
// indentation level if needed.
func yaml_parser_scan_block_scalar_breaks(
	parser *yaml_parser_t,
	indent *int,
	detect *bool,
	breaks *[]byte,
	start_mark yaml_mark_t,
	end_mark *yaml_mark_t,
) bool {
	*end_mark = parser.mark

	// Eat the indentation spaces and line breaks.
	max_indent := 0

	for {
		// Eat the indentation spaces.
		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}

		for (*detect || parser.mark.column < *indent) && is_space(parser.buffer, parser.buffer_pos) {
			skip(parser)

			if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
				return false
			}
		}

		if parser.mark.column > max_indent {
			max_indent = parser.mark.column
		}

		// Check for a tab character messing the indentation. With the level
		// to detect, the spaces ahead of a tab are the level, and the tab is
		// the text's, unless they are too few to indent it at all.
		short := parser.mark.column < *indent
		if *detect {
			short = parser.mark.column <= parser.indent
		}

		if short && is_tab(parser.buffer, parser.buffer_pos) {
			return yaml_parser_set_scanner_error(parser, "while scanning a block scalar",
				start_mark, "found a tab character where an indentation space is expected")
		}

		// Have we found a non-empty line?
		if !is_break(parser.buffer, parser.buffer_pos) {
			break
		}

		// Consume the line break.
		if parser.unread < 2 && !yaml_parser_update_buffer(parser, 2) {
			return false
		}
		// [Go] Should really be returning breaks instead.
		*breaks = read_line(parser, *breaks)
		*end_mark = parser.mark
	}

	// The same for a last line of indentation alone: an empty line, with
	// its break, which keep chomping keeps.
	if is_z(parser.buffer, parser.buffer_pos) && parser.mark.line > start_mark.line && parser.mark.column > 0 &&
		(*detect || parser.mark.column <= *indent) {
		*breaks = append(*breaks, '\n')
	}

	// Determine the indentation level if needed: the first non-empty line's,
	// and deeper than the enclosing collection's. A document's own scalar
	// has none enclosing it, so its content may start at column 0, where a
	// floor of 1 read a `#` line as a comment and lost it from the scalar.
	if *detect {
		*detect = false

		*indent = max_indent
		if *indent < parser.indent+1 {
			*indent = parser.indent + 1
		}
	}

	return true
}

// Check if the buffer at pos, the start of a line, holds a document marker:
// `---` or `...` and then a blank, a break or the end of the stream. The
// caller has four characters buffered.
func is_document_indicator(b []byte, pos int) bool {
	return ((b[pos] == '-' && b[pos+1] == '-' && b[pos+2] == '-') ||
		(b[pos] == '.' && b[pos+1] == '.' && b[pos+2] == '.')) &&
		is_blankz(b, pos+3)
}

// Scan a quoted scalar.
func yaml_parser_scan_flow_scalar(parser *yaml_parser_t, token *yaml_token_t, single bool) bool {
	// Eat the left quote.
	start_mark := parser.mark
	skip(parser)

	// Consume the content of the quoted scalar.
	var s, leading_break, trailing_breaks, whitespaces []byte

	for {
		// Check that there are no document indicators at the beginning of the line.
		if parser.unread < 4 && !yaml_parser_update_buffer(parser, 4) {
			return false
		}

		if parser.mark.column == 0 &&
			((parser.buffer[parser.buffer_pos+0] == '-' &&
				parser.buffer[parser.buffer_pos+1] == '-' &&
				parser.buffer[parser.buffer_pos+2] == '-') ||
				(parser.buffer[parser.buffer_pos+0] == '.' &&
					parser.buffer[parser.buffer_pos+1] == '.' &&
					parser.buffer[parser.buffer_pos+2] == '.')) &&
			is_blankz(parser.buffer, parser.buffer_pos+3) {
			yaml_parser_set_scanner_error(parser, "while scanning a quoted scalar",
				start_mark, "found unexpected document indicator")

			return false
		}

		// Check for EOF.
		if is_z(parser.buffer, parser.buffer_pos) {
			yaml_parser_set_scanner_error_at(parser, "while scanning a quoted scalar",
				start_mark, "found unexpected end of stream")

			return false
		}

		// Consume non-blank characters.
		leading_blanks := false

		for !is_blankz(parser.buffer, parser.buffer_pos) {
			if single && parser.buffer[parser.buffer_pos] == '\'' && parser.buffer[parser.buffer_pos+1] == '\'' {
				// Is is an escaped single quote.
				s = append(s, '\'')

				skip(parser)
				skip(parser)
			} else if single && parser.buffer[parser.buffer_pos] == '\'' {
				// It is a right single quote.
				break
			} else if !single && parser.buffer[parser.buffer_pos] == '"' {
				// It is a right double quote.
				break
			} else if !single && parser.buffer[parser.buffer_pos] == '\\' && is_break(parser.buffer, parser.buffer_pos+1) {
				// It is an escaped line break.
				if parser.unread < 3 && !yaml_parser_update_buffer(parser, 3) {
					return false
				}

				skip(parser)
				skip_line(parser)

				leading_blanks = true

				break
			} else if !single && parser.buffer[parser.buffer_pos] == '\\' {
				// It is an escape sequence.
				code_length := 0

				// Check the escape character.
				switch parser.buffer[parser.buffer_pos+1] {
				case '0':
					s = append(s, 0)
				case 'a':
					s = append(s, '\x07')
				case 'b':
					s = append(s, '\x08')
				case 't', '\t':
					s = append(s, '\x09')
				case 'n':
					s = append(s, '\x0A')
				case 'v':
					s = append(s, '\x0B')
				case 'f':
					s = append(s, '\x0C')
				case 'r':
					s = append(s, '\x0D')
				case 'e':
					s = append(s, '\x1B')
				case ' ':
					s = append(s, '\x20')
				case '"':
					s = append(s, '"')
				case '\'':
					s = append(s, '\'')
				case '\\':
					s = append(s, '\\')
				case 'N': // NEL (#x85)
					s = append(s, '\xC2')
					s = append(s, '\x85')
				case '_': // #xA0
					s = append(s, '\xC2')
					s = append(s, '\xA0')
				case 'L': // LS (#x2028)
					s = append(s, '\xE2')
					s = append(s, '\x80')
					s = append(s, '\xA8')
				case 'P': // PS (#x2029)
					s = append(s, '\xE2')
					s = append(s, '\x80')
					s = append(s, '\xA9')
				case 'x':
					code_length = 2
				case 'u':
					code_length = 4
				case 'U':
					code_length = 8
				default:
					yaml_parser_set_scanner_error(parser, "while parsing a quoted scalar",
						start_mark, "found unknown escape character")

					return false
				}

				skip(parser)
				skip(parser)

				// Consume an arbitrary escape code.
				if code_length > 0 {
					var value int

					// Scan the character value.
					if parser.unread < code_length && !yaml_parser_update_buffer(parser, code_length) {
						return false
					}

					for k := 0; k < code_length; k++ {
						if !is_hex(parser.buffer, parser.buffer_pos+k) {
							yaml_parser_set_scanner_error(parser, "while parsing a quoted scalar",
								start_mark, "did not find expected hexdecimal number")

							return false
						}

						value = (value << 4) + as_hex(parser.buffer, parser.buffer_pos+k)
					}

					// Check the value and write the character.
					if (value >= 0xD800 && value <= 0xDFFF) || value > 0x10FFFF {
						yaml_parser_set_scanner_error(parser, "while parsing a quoted scalar",
							start_mark, "found invalid Unicode character escape code")

						return false
					}

					if value <= 0x7F {
						s = append(s, byte(value))
					} else if value <= 0x7FF {
						s = append(s, byte(0xC0+(value>>6)))
						s = append(s, byte(0x80+(value&0x3F)))
					} else if value <= 0xFFFF {
						s = append(s, byte(0xE0+(value>>12)))
						s = append(s, byte(0x80+((value>>6)&0x3F)))
						s = append(s, byte(0x80+(value&0x3F)))
					} else {
						s = append(s, byte(0xF0+(value>>18)))
						s = append(s, byte(0x80+((value>>12)&0x3F)))
						s = append(s, byte(0x80+((value>>6)&0x3F)))
						s = append(s, byte(0x80+(value&0x3F)))
					}

					// Advance the pointer.
					for k := 0; k < code_length; k++ {
						skip(parser)
					}
				}
			} else {
				// It is a non-escaped non-blank character.
				s = read(parser, s)
			}

			if parser.unread < 2 && !yaml_parser_update_buffer(parser, 2) {
				return false
			}
		}

		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}

		// Check if we are at the end of the scalar.
		if single {
			if parser.buffer[parser.buffer_pos] == '\'' {
				break
			}
		} else {
			if parser.buffer[parser.buffer_pos] == '"' {
				break
			}
		}

		// Consume blank characters.
		for is_blank(parser.buffer, parser.buffer_pos) || is_break(parser.buffer, parser.buffer_pos) {
			if is_blank(parser.buffer, parser.buffer_pos) {
				// Consume a space or a tab character.
				if !leading_blanks {
					whitespaces = read(parser, whitespaces)
				} else {
					skip(parser)
				}
			} else {
				if parser.unread < 2 && !yaml_parser_update_buffer(parser, 2) {
					return false
				}

				// Check if it is a first line break.
				if !leading_blanks {
					whitespaces = whitespaces[:0]
					leading_break = read_line(parser, leading_break)
					leading_blanks = true
				} else {
					trailing_breaks = read_line(parser, trailing_breaks)
				}
			}

			if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
				return false
			}
		}

		// Join the whitespaces or fold line breaks.
		if leading_blanks {
			// Do we need to fold line breaks?
			if len(leading_break) > 0 && leading_break[0] == '\n' {
				if len(trailing_breaks) == 0 {
					s = append(s, ' ')
				} else {
					s = append(s, trailing_breaks...)
				}
			} else {
				s = append(s, leading_break...)
				s = append(s, trailing_breaks...)
			}

			trailing_breaks = trailing_breaks[:0]
			leading_break = leading_break[:0]
		} else {
			s = append(s, whitespaces...)
			whitespaces = whitespaces[:0]
		}
	}

	// Eat the right quote.
	skip(parser)
	end_mark := parser.mark

	// Create a token.
	*token = yaml_token_t{
		typ:        yaml_SCALAR_TOKEN,
		start_mark: start_mark,
		end_mark:   end_mark,
		value:      s,
		style:      yaml_SINGLE_QUOTED_SCALAR_STYLE,
	}
	if !single {
		token.style = yaml_DOUBLE_QUOTED_SCALAR_STYLE
	}

	return true
}

// Scan a plain scalar.
func yaml_parser_scan_plain_scalar(parser *yaml_parser_t, token *yaml_token_t) bool {
	var (
		s, leading_break, trailing_breaks, whitespaces []byte
		leading_blanks, tab_line                       bool
		indent                                         = parser.indent + 1
	)

	start_mark := parser.mark
	end_mark := parser.mark

	// Consume the content of the plain scalar.
	for {
		// Check for a document indicator.
		if parser.unread < 4 && !yaml_parser_update_buffer(parser, 4) {
			return false
		}

		if parser.mark.column == 0 &&
			((parser.buffer[parser.buffer_pos+0] == '-' &&
				parser.buffer[parser.buffer_pos+1] == '-' &&
				parser.buffer[parser.buffer_pos+2] == '-') ||
				(parser.buffer[parser.buffer_pos+0] == '.' &&
					parser.buffer[parser.buffer_pos+1] == '.' &&
					parser.buffer[parser.buffer_pos+2] == '.')) &&
			is_blankz(parser.buffer, parser.buffer_pos+3) {
			break
		}

		// A byte order mark that starts a line may start a document: the
		// scan to the next token tells.
		if parser.mark.column == 0 && is_bom(parser.buffer, parser.buffer_pos) {
			break
		}

		// Check for a comment.
		if parser.buffer[parser.buffer_pos] == '#' {
			break
		}

		// Consume non-blank characters.
		for !is_blankz(parser.buffer, parser.buffer_pos) {
			if !yaml_parser_no_mark(parser, "while scanning a plain scalar") {
				return false
			}

			// Check for indicators that may end a plain scalar: a colon
			// before a blank and, in a flow collection, a flow indicator
			// or a colon before one. `[a:]` is a pair with the key "a",
			// and a `?` inside a scalar is content.
			if (parser.buffer[parser.buffer_pos] == ':' && is_blankz(parser.buffer, parser.buffer_pos+1)) ||
				(parser.flow_level > 0 &&
					(is_flow_indicator(parser.buffer, parser.buffer_pos) ||
						(parser.buffer[parser.buffer_pos] == ':' &&
							(parser.buffer[parser.buffer_pos+1] == ',' ||
								parser.buffer[parser.buffer_pos+1] == ']' ||
								parser.buffer[parser.buffer_pos+1] == '}')))) {
				break
			}

			// Check if we need to join whitespaces and breaks.
			if leading_blanks || len(whitespaces) > 0 {
				if leading_blanks {
					// A line of blanks with a tab before the indent is no
					// line of the scalar: it is a comment line, which ends
					// the scalar, so no line of it follows.
					if tab_line {
						yaml_parser_set_scanner_error(parser, "while scanning a plain scalar",
							start_mark, "found a tab character that violates indentation")

						return false
					}

					// Do we need to fold line breaks?
					if leading_break[0] == '\n' {
						if len(trailing_breaks) == 0 {
							s = append(s, ' ')
						} else {
							s = append(s, trailing_breaks...)
						}
					} else {
						s = append(s, leading_break...)
						s = append(s, trailing_breaks...)
					}

					trailing_breaks = trailing_breaks[:0]
					leading_break = leading_break[:0]
					leading_blanks = false
				} else {
					s = append(s, whitespaces...)
					whitespaces = whitespaces[:0]
				}
			}

			// Copy the character.
			s = read(parser, s)

			end_mark = parser.mark
			if parser.unread < 2 && !yaml_parser_update_buffer(parser, 2) {
				return false
			}
		}

		// Is it the end?
		if !(is_blank(parser.buffer, parser.buffer_pos) || is_break(parser.buffer, parser.buffer_pos)) {
			break
		}

		// Consume blank characters.
		if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
			return false
		}

		// A tab before the scalar's indent abuses indentation where it
		// indents something: not on a line of blanks alone, nor before a
		// comment.
		tabbed := false

		for is_blank(parser.buffer, parser.buffer_pos) || is_break(parser.buffer, parser.buffer_pos) {
			if is_blank(parser.buffer, parser.buffer_pos) {
				if leading_blanks && parser.mark.column < indent && is_tab(parser.buffer, parser.buffer_pos) {
					tabbed = true
				}

				// Consume a space or a tab character.
				if !leading_blanks {
					whitespaces = read(parser, whitespaces)
				} else {
					skip(parser)
				}
			} else {
				if parser.unread < 2 && !yaml_parser_update_buffer(parser, 2) {
					return false
				}

				// Check if it is a first line break.
				if !leading_blanks {
					whitespaces = whitespaces[:0]
					leading_break = read_line(parser, leading_break)
					leading_blanks = true
				} else {
					trailing_breaks = read_line(parser, trailing_breaks)
				}

				tab_line, tabbed = tab_line || tabbed, false
			}

			if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
				return false
			}
		}

		if tabbed && !is_z(parser.buffer, parser.buffer_pos) && parser.buffer[parser.buffer_pos] != '#' {
			yaml_parser_set_scanner_error(parser, "while scanning a plain scalar",
				start_mark, "found a tab character that violates indentation")

			return false
		}

		// Check indentation level.
		if parser.flow_level == 0 && parser.mark.column < indent {
			break
		}
	}

	// Create a token.
	*token = yaml_token_t{
		typ:        yaml_SCALAR_TOKEN,
		start_mark: start_mark,
		end_mark:   end_mark,
		value:      s,
		style:      yaml_PLAIN_SCALAR_STYLE,
	}

	// Note that we change the 'simple_key_allowed' flag.
	if leading_blanks {
		parser.simple_key_allowed = true
	}

	return true
}

func yaml_parser_scan_line_comment(parser *yaml_parser_t, token_mark yaml_mark_t) bool {
	if parser.newlines > 0 {
		return true
	}

	var (
		start_mark yaml_mark_t
		text       []byte
	)

	// However far the comment is: it is the line's at any distance.
	for peek := 0; ; peek++ {
		if parser.unread < peek+1 {
			// Room for the blanks and the reader's next chunk after them.
			if cap(parser.buffer) < peek+input_buffer_size {
				buffer := make([]byte, len(parser.buffer), 2*(peek+input_buffer_size))
				copy(buffer, parser.buffer)
				parser.buffer = buffer
			}

			if !yaml_parser_update_buffer(parser, peek+1) {
				break
			}
		}

		if is_blank(parser.buffer, parser.buffer_pos+peek) {
			continue
		}

		if parser.buffer[parser.buffer_pos+peek] == '#' {
			seen := parser.mark.index + peek
			for {
				if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
					return false
				}

				if is_breakz(parser.buffer, parser.buffer_pos) {
					if parser.mark.index >= seen {
						break
					}

					if parser.unread < 2 && !yaml_parser_update_buffer(parser, 2) {
						return false
					}

					skip_line(parser)
				} else if parser.mark.index >= seen {
					if !yaml_parser_no_mark(parser, "while scanning a comment") {
						return false
					}

					if len(text) == 0 {
						start_mark = parser.mark
					}

					text = read(parser, text)
				} else {
					skip(parser)
				}
			}
		}

		break
	}

	if len(text) > 0 {
		parser.comments = append(parser.comments, yaml_comment_t{
			token_mark: token_mark,
			start_mark: start_mark,
			line:       text,
		})
	}

	return true
}

// yaml_parser_comment_block_apart is where the comments that start at
// line from, with no empty line before them, end as the foot of the entry
// before them: at the last empty line of the run. It is zero when no empty
// line follows them, or one precedes them.
func yaml_parser_comment_block_apart(lines []yaml_comment_line_t, from int) int {
	if from > 0 && lines[from-1].text == nil {
		return 0
	}

	for i := len(lines) - 1; i > from; i-- {
		if lines[i].text == nil {
			return i
		}
	}

	return 0
}

// yaml_comment_line_t is a line of a run of comments: a comment, or an
// empty line, which has no text.
type yaml_comment_line_t struct {
	mark yaml_mark_t
	text []byte
}

// yaml_comment_run_t is the comments and the empty lines between two tokens.
type yaml_comment_run_t struct {
	lines []yaml_comment_line_t
	// eaten is whether a line ended in the run.
	eaten bool
	// ended is whether the stream ends after the run.
	ended bool
	// tabbed is whether a tab stands before the content after the run, on
	// its line, at tab_mark.
	tabbed   bool
	tab_mark yaml_mark_t
}

// yaml_parser_read_comment_run reads the comments and the empty lines up
// to the content after them, or the end of the stream, however far that is.
func yaml_parser_read_comment_run(parser *yaml_parser_t, run *yaml_comment_run_t) bool {
	// The empty lines the scan has passed, or the scalar before took.
	for before := parser.newlines - 1; before > 0; before-- {
		run.lines = append(run.lines, yaml_comment_line_t{
			mark: yaml_mark_t{parser.mark.index, parser.mark.line - before, 0},
		})
	}

	for {
		run.tabbed, run.tab_mark = false, parser.mark

		for {
			if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
				return false
			}

			if !is_blank(parser.buffer, parser.buffer_pos) {
				break
			}

			if is_tab(parser.buffer, parser.buffer_pos) && !run.tabbed {
				run.tabbed, run.tab_mark = true, parser.mark
			}

			skip(parser)
		}

		if is_z(parser.buffer, parser.buffer_pos) {
			run.ended = true

			return true
		}

		if is_break(parser.buffer, parser.buffer_pos) {
			run.lines = append(run.lines, yaml_comment_line_t{mark: parser.mark})

			if parser.unread < 2 && !yaml_parser_update_buffer(parser, 2) {
				return false
			}

			skip_line(parser)

			run.eaten = true

			continue
		}

		if parser.buffer[parser.buffer_pos] != '#' {
			return true
		}

		line := yaml_comment_line_t{mark: parser.mark, text: []byte{}}

		for {
			if parser.unread < 1 && !yaml_parser_update_buffer(parser, 1) {
				return false
			}

			if is_breakz(parser.buffer, parser.buffer_pos) {
				break
			}

			if !yaml_parser_no_mark(parser, "while scanning a comment") {
				return false
			}

			line.text = read(parser, line.text)
		}

		run.lines = append(run.lines, line)

		if is_break(parser.buffer, parser.buffer_pos) {
			if parser.unread < 2 && !yaml_parser_update_buffer(parser, 2) {
				return false
			}

			skip_line(parser)

			run.eaten = true
		}
	}
}

// yaml_parser_add_comment appends lines as one comment: a head, or a foot,
// which closes with the block collection at level, or is no collection's
// when level is negative. Without retained lines the empty lines that start
// it are none of its text, nor those that end a foot; the ones that end a
// head are one break after it. It reports whether there was any text.
func yaml_parser_add_comment(
	parser *yaml_parser_t,
	scan_mark yaml_mark_t,
	lines []yaml_comment_line_t,
	foot bool,
	level int,
) bool {
	retain := parser.retain_lines

	for !retain && len(lines) > 0 && lines[0].text == nil {
		lines = lines[1:]
	}

	apart := false

	for !retain && len(lines) > 0 && lines[len(lines)-1].text == nil {
		lines, apart = lines[:len(lines)-1], true
	}

	if len(lines) == 0 {
		return false
	}

	var text []byte

	for i, line := range lines {
		if i > 0 {
			// Without retained lines the empty lines between two
			// comments are one.
			if !retain && line.text == nil && lines[i-1].text == nil {
				continue
			}

			text = append(text, '\n')
		}

		if line.text == nil && retain {
			text = append(text, yaml_EMPTY_LINE)
		}

		text = append(text, line.text...)
	}

	// The marks' columns count from one, as those of the flow context.
	start_mark := lines[0].mark
	start_mark.column++

	comment := yaml_comment_t{
		scan_mark:  scan_mark,
		token_mark: start_mark,
		start_mark: start_mark,
		end_mark:   parser.mark,
	}

	switch {
	case foot && level < 0:
		comment.foot = text
	case foot:
		comment.foot, comment.leveled, comment.level = text, true, level
		comment.start_mark.column = level + 1
	default:
		if apart {
			text = append(text, '\n')
		}

		comment.head = text
	}

	parser.comments = append(parser.comments, comment)

	return true
}

// yaml_parser_mark_properties_apart records the line of the anchor or the
// tag before lines, the run of comments read after it, when the line under
// it is empty and comments follow that one.
func yaml_parser_mark_properties_apart(parser *yaml_parser_t, lines []yaml_comment_line_t) {
	if parser.retain_lines || len(parser.tokens) == 0 {
		return
	}

	token := &parser.tokens[len(parser.tokens)-1]
	if token.typ != yaml_TAG_TOKEN && token.typ != yaml_ANCHOR_TOKEN {
		return
	}

	for i, line := range lines {
		if line.text != nil || line.mark.line != token.end_mark.line+1 {
			continue
		}

		if slices.ContainsFunc(lines[i+1:], func(under yaml_comment_line_t) bool { return under.text != nil }) {
			parser.properties_apart = append(parser.properties_apart, token.end_mark.line)
			parser.properties_apart = parser.properties_apart[max(len(parser.properties_apart)-4, 0):]
		}

		return
	}
}

// yaml_parser_scan_block_comments reads the comments and the empty lines
// between two tokens of the block context, up to the line of the next
// token, and gives each comment its place by its column alone.
//
// A comment stands in the innermost open block collection that starts at
// or before its column, and no deeper than the comment before it. When
// the content after the run leaves that collection, the comment closes
// with it: it is a foot, taken by the collection's end. The first comment
// that stands in a collection the content after it is in, or opens, heads
// that content, with all that follows it. No empty line moves a comment to
// another collection, or past another comment: one only says, of comments
// between two entries of one collection, which are written under the first.
func yaml_parser_scan_block_comments(parser *yaml_parser_t, scan_mark yaml_mark_t) bool {
	var (
		run    yaml_comment_run_t
		retain = parser.retain_lines
		// beside is whether the first comment is on the line of the token
		// before: it is that line's, whatever its column.
		beside = parser.newlines == 0 && (scan_mark.line > 0 || scan_mark.column > 0)
		// adjacent is whether the run starts on the line after content.
		adjacent = parser.newlines <= 1 && (scan_mark.line > 0 || scan_mark.column > 0)
		next     = -1 // The column of the content after the run; -1 where the document ends.
	)

	if !yaml_parser_read_comment_run(parser, &run) {
		return false
	}

	lines, ended, eaten := run.lines, run.ended, run.eaten

	yaml_parser_mark_properties_apart(parser, lines)

	if !ended {
		// A tab indents nothing: the spaces ahead of it are the whole
		// indentation of the content after it.
		if run.tabbed && eaten && run.tab_mark.column <= parser.indent {
			return yaml_parser_set_scanner_error(parser,
				"while scanning for the next token", run.tab_mark,
				"found a tab character that violates indentation")
		}

		next = parser.mark.column

		if next == 0 {
			if parser.unread < 4 && !yaml_parser_update_buffer(parser, 4) {
				return false
			}

			if is_document_indicator(parser.buffer, parser.buffer_pos) {
				next = -1
			}
		}
	}

	// A line has ended: the next one may start a simple key, unless a tab
	// stands before its content, which then indents no block collection.
	if eaten {
		parser.simple_key_allowed = !run.tabbed

		if run.tabbed && !ended {
			parser.tabbed, parser.tab_mark = true, run.tab_mark
		}
	}

	parser.newlines = 1

	add := func(lines []yaml_comment_line_t, foot bool, level int) {
		yaml_parser_add_comment(parser, scan_mark, lines, foot, level)
	}

	// headed is whether the comment on the line of the token before heads
	// the content after the run: none under it is a foot, written before it.
	headed := false

	// indicated is whether the token before is a dash, a question mark or
	// a value indicator that starts its line, and the content after the
	// run its node: the comments of the run stand between the two.
	indicated := false

	if len(parser.tokens) > 0 && next >= 0 {
		last := parser.tokens[len(parser.tokens)-1].typ

		switch {
		case last != yaml_BLOCK_ENTRY_TOKEN && last != yaml_KEY_TOKEN && (last != yaml_VALUE_TOKEN || !parser.value_alone):
		case next > parser.indent:
			indicated = true
		case next == parser.indent && last != yaml_BLOCK_ENTRY_TOKEN:
			// A sequence may start at the column of the key it is, or is
			// under.
			if parser.unread < 2 && !yaml_parser_update_buffer(parser, 2) {
				return false
			}

			indicated = parser.buffer[parser.buffer_pos] == '-' && is_blankz(parser.buffer, parser.buffer_pos+1)
		}
	}

	first := slices.IndexFunc(lines, func(line yaml_comment_line_t) bool { return line.text != nil })

	// Comments that start on the line under an end marker are the
	// marker's up to the first empty line, whatever follows them.
	if last := len(parser.tokens) - 1; !retain && first >= 0 && last >= 0 &&
		parser.tokens[last].typ == yaml_DOCUMENT_END_TOKEN &&
		lines[first].mark.line == parser.tokens[last].start_mark.line+1 {
		parser.under_marker = append(parser.under_marker, parser.tokens[last].start_mark.line)
	}

	// An end marker's comment was scanned with it: the empty lines that
	// set it apart from the comments under it are one break after it. The
	// parser may have taken it already, when it peeked the marker.
	if last := len(parser.tokens) - 1; !retain && first >= 0 && last >= 0 &&
		parser.tokens[last].typ == yaml_DOCUMENT_END_TOKEN &&
		lines[first].mark.line > parser.tokens[last].start_mark.line+1 {
		marker := parser.tokens[last].start_mark
		queued := len(parser.comments) - 1
		taken := len(parser.line_comment_lines) - 1

		switch {
		case queued >= 0 && len(parser.comments[queued].line) > 0 &&
			parser.comments[queued].token_mark.index == marker.index:
			parser.comments[queued].apart = true
		case taken >= 0 && parser.line_comment_lines[taken] == marker.line:
			parser.line_comment_apart = append(parser.line_comment_apart, marker.line)
		default:
			parser.marker_apart = append(parser.marker_apart, marker.line)
		}
	}

	// The comment on the line of a value indicator was scanned with it,
	// and the run starts on the next line: the empty lines that set it
	// apart from the comments under it are one break after it, as after
	// a dash's. The last comment queued is another indicator's when this
	// one's line has none.
	if queued := len(parser.comments); indicated && !beside && !retain && first > 0 && queued > 0 {
		last, comment := &parser.tokens[len(parser.tokens)-1], &parser.comments[queued-1]
		if last.typ == yaml_VALUE_TOKEN && len(comment.indicator) > 0 &&
			comment.token_mark.index == last.end_mark.index {
			comment.indicator = append(comment.indicator, '\n')
		}
	}

	// With no comment on the indicator's line, the first one under it
	// marks the place.
	if indicated && first >= 0 && (first > 0 || !beside) {
		parser.comments = append(parser.comments, yaml_comment_t{
			token_mark: lines[first].mark,
			start_mark: lines[first].mark,
			indicated:  true,
		})
	}

	// The empty lines after it are its own: they set it apart from the
	// comments under it.
	if beside && len(lines) > 0 && lines[0].text != nil {
		end := 1
		for end < len(lines) && lines[end].text == nil {
			end++
		}

		// A dash with no node after it has no line for that node: the
		// comment is its null entry's own, and stays on the dash's line. A
		// start marker's line is the document's.
		bare := len(parser.tokens) > 0 && parser.tokens[len(parser.tokens)-1].typ == yaml_DOCUMENT_START_TOKEN

		if len(parser.tokens) > 0 && next <= parser.indent {
			switch parser.tokens[len(parser.tokens)-1].typ { //nolint:exhaustive // the two indicators a node follows
			case yaml_BLOCK_ENTRY_TOKEN:
				bare = true
			case yaml_KEY_TOKEN:
				// A sequence may start at the column of the key it is.
				if next == parser.indent && parser.unread < 2 && !yaml_parser_update_buffer(parser, 2) {
					return false
				}

				bare = next < parser.indent ||
					parser.buffer[parser.buffer_pos] != '-' || !is_blankz(parser.buffer, parser.buffer_pos+1)
			}
		}

		if bare {
			token_mark := parser.tokens[len(parser.tokens)-1].start_mark
			marker := parser.tokens[len(parser.tokens)-1].typ == yaml_DOCUMENT_START_TOKEN

			// The marker may be peeked before it starts its document, as
			// what ends the one before: its comment waits for the token
			// after it.
			if marker {
				token_mark = parser.tokens[len(parser.tokens)-1].end_mark
			}

			parser.comments = append(parser.comments, yaml_comment_t{
				token_mark: token_mark,
				start_mark: lines[0].mark,
				line:       lines[0].text,
				apart:      marker && !retain && end > 1,
			})

			if retain {
				end = 1
			}
		} else if len(parser.tokens) > 0 && (parser.tokens[len(parser.tokens)-1].typ == yaml_BLOCK_ENTRY_TOKEN ||
			parser.tokens[len(parser.tokens)-1].typ == yaml_KEY_TOKEN) {
			// A dash or a question mark whose node starts on a later line:
			// the comment is the indicator's line's, for that node. The
			// empty lines that set it apart from the comments under it are
			// one break after it, as after a head.
			text := lines[0].text
			if !retain && end > 1 && end < len(lines) {
				text = append(append([]byte{}, text...), '\n')
			}

			parser.comments = append(parser.comments, yaml_comment_t{
				token_mark: lines[0].mark,
				start_mark: lines[0].mark,
				indicated:  true,
				indicator:  text,
			})

			if retain {
				end = 1
			}

			headed = true
		} else {
			add(lines[:end], false, 0)

			headed = true
		}

		lines = lines[end:]
		adjacent = adjacent && end == 1 && parser.indicator != yaml_DOCUMENT_START_TOKEN
	}

	// awaited is whether the content after the run is that of the node the
	// token before began: no comment between the two follows an entry.
	awaited := false

	if len(parser.tokens) > 0 && next >= 0 {
		if parser.unread < 2 && !yaml_parser_update_buffer(parser, 2) {
			return false
		}

		indicator := func(c byte) bool {
			return parser.buffer[parser.buffer_pos] == c && is_blankz(parser.buffer, parser.buffer_pos+1)
		}

		last := parser.tokens[len(parser.tokens)-1].typ
		deeper := last == yaml_BLOCK_ENTRY_TOKEN || last == yaml_TAG_TOKEN || last == yaml_ANCHOR_TOKEN ||
			parser.indicator == yaml_VALUE_TOKEN || parser.indicator == yaml_KEY_TOKEN

		// A sequence may start at the column of the key it is under.
		under := (parser.indicator == yaml_VALUE_TOKEN || parser.indicator == yaml_KEY_TOKEN) &&
			next == parser.indent && indicator('-')

		// The value of an explicit key is awaited whatever closes before
		// its indicator: a foot of the key's entry is written after it.
		awaited = last == yaml_DOCUMENT_START_TOKEN || deeper && next > parser.indent || under || indicator(':')
	}

	// A directive ends no content: what is under it precedes the document.
	if parser.indicator == yaml_VERSION_DIRECTIVE_TOKEN || parser.indicator == yaml_TAG_DIRECTIVE_TOKEN ||
		parser.indicator == yaml_RESERVED_DIRECTIVE_TOKEN || parser.indicator == yaml_DOCUMENT_END_TOKEN {
		awaited = true
	}

	// The open block collections, the innermost last.
	open := append(append([]int(nil), parser.indents...), parser.indent)

	level_of := func(column int) int {
		level := -1

		for _, indent := range open {
			if indent <= column {
				level = max(level, indent)
			}
		}

		return level
	}

	// The root collection's column: what stands there, or before it, stands
	// in no collection below it.
	root := -1
	if len(open) > 1 {
		root = open[1]
	}

	var (
		level = parser.indent
		from  = 0
	)

	for i, line := range lines {
		if line.text == nil {
			continue
		}

		// Where the document ends, a block at the root's column that an
		// empty line sets apart from the content is the document's, not the
		// last entry's: it is written apart again.
		apart := !retain && next < 0 && (i > 0 && lines[i-1].text == nil || i == 0 && !adjacent)

		stands := min(level_of(line.mark.column), level)
		heads := stands <= next || apart && stands <= root

		// Where the stream ends under a root that is no block collection, the
		// comments right under the content are the foot of the token before
		// them, up to an empty line.
		if i == 0 && ended && adjacent && parser.indent < 0 && parser.indicator != yaml_DOCUMENT_START_TOKEN {
			end := 1
			for end < len(lines) && (retain || lines[end].text != nil) {
				end++
			}

			add(lines[:end], true, -1)

			parser.comments[len(parser.comments)-1].token_mark = parser.tokens[len(parser.tokens)-1].start_mark

			if end < len(lines) {
				add(lines[end:], false, 0)
			}

			return true
		}

		if !heads && stands == level {
			continue
		}

		// The comments before it close with a deeper collection. The
		// empty lines before a comment are that comment's.
		first := i
		for first > from && lines[first-1].text == nil {
			first--
		}

		if first > from {
			add(lines[from:first], true, level)

			from = first
		}

		if heads {
			// The comments right under the content before them, up to the
			// last empty line of the run, are the foot of the entry they
			// follow: after a foot the empty line is written again. They
			// stand where a head does.
			if end := yaml_parser_comment_block_apart(lines, i); end > 0 && !retain && !awaited && !headed &&
				(i > 0 || adjacent) {
				add(lines[i:end], true, -1)

				from = end
			}

			// It heads the content after it, with all that follows.
			add(lines[from:], false, 0)

			return true
		}

		level = stands
	}

	// Comments left are a foot. Retained, the empty lines after the last are
	// its own; with no comment at all they head the content after them, or
	// end the collection the document ends in.
	last := len(lines)
	for last > from && lines[last-1].text == nil {
		last--
	}

	switch {
	case last > from || ended && level >= 0:
		add(lines[from:], true, level)
	case retain:
		add(lines[from:], false, 0)
	}

	return true
}

// yaml_parser_set_open_comment gives token, the bracket that opens a flow
// collection, the run of comments read after it, when there is a comment in
// it, and reports whether there is: lines with none are no comment of the
// bracket's. beside is whether the run starts on the bracket's line. Without
// retained lines the empty lines that end the run are none of its text, nor
// those under a bracket's line that has no comment, and those between two
// comments are one.
func yaml_parser_set_open_comment(
	parser *yaml_parser_t, token *yaml_token_t, lines []yaml_comment_line_t, beside bool,
) bool {
	if !slices.ContainsFunc(lines, func(line yaml_comment_line_t) bool { return line.text != nil }) {
		return false
	}

	var (
		retain = parser.retain_lines
		text   = []byte{}
	)

	if beside && lines[0].text != nil {
		text = append(text, lines[0].text...)
		token.open_comment_column = lines[0].mark.column
		lines = lines[1:]
	}

	for !retain && len(lines) > 0 && lines[len(lines)-1].text == nil {
		lines = lines[:len(lines)-1]
	}

	for !retain && len(text) == 0 && len(lines) > 0 && lines[0].text == nil {
		lines = lines[1:]
	}

	for i, line := range lines {
		if !retain && line.text == nil && i > 0 && lines[i-1].text == nil {
			continue
		}

		text = append(text, '\n')

		if line.text == nil && retain {
			text = append(text, yaml_EMPTY_LINE)
		}

		text = append(text, line.text...)
	}

	token.open_comment = text

	return true
}

// yaml_parser_add_comma_lines queues lines, the comments between a trailing
// comma and the closing bracket, as more lines of the comment on the comma's
// line, for the entry whose token starts at token_mark: they go where that
// one goes, as the comma's lines or as the entry's foot.
func yaml_parser_add_comma_lines(parser *yaml_parser_t, token_mark yaml_mark_t, lines []yaml_comment_line_t) {
	// An empty line under the comma's is one more line break after it, as
	// one between two of the comments.
	apart := !parser.retain_lines && len(lines) > 0 && lines[0].text == nil

	if !yaml_parser_add_comment(parser, token_mark, lines, true, -1) {
		return
	}

	comment := &parser.comments[len(parser.comments)-1]
	comment.comma = append([]byte{'\n'}, comment.foot...)

	if apart {
		comment.comma = append([]byte{'\n'}, comment.comma...)
	}

	comment.foot, comment.token_mark, comment.comma_level = nil, token_mark, parser.flow_level
}

// yaml_parser_scan_comments reads the comments and the empty lines between
// two tokens, and gives each comment its place.
func yaml_parser_scan_comments(parser *yaml_parser_t, scan_mark yaml_mark_t) bool {
	if parser.flow_level == 0 {
		return yaml_parser_scan_block_comments(parser, scan_mark)
	}

	return yaml_parser_scan_flow_comments(parser, scan_mark)
}

// yaml_parser_scan_flow_comments reads the comments and the empty lines
// between two tokens of a flow collection, and gives each comment its place
// by the tokens around it: after the bracket that opens a collection they
// are that bracket's, all of them, whatever follows; before the bracket
// that closes the collection they are the foot of its last entry, all of
// them; anywhere else they head the content after them. No empty line
// decides, nor how far the content is.
func yaml_parser_scan_flow_comments(parser *yaml_parser_t, scan_mark yaml_mark_t) bool {
	var (
		run    yaml_comment_run_t
		beside = parser.newlines == 0
	)

	if !yaml_parser_read_comment_run(parser, &run) {
		return false
	}

	parser.newlines = 1

	lines := run.lines

	yaml_parser_mark_properties_apart(parser, lines)

	token := parser.tokens[len(parser.tokens)-1]
	opens := token.typ == yaml_FLOW_SEQUENCE_START_TOKEN || token.typ == yaml_FLOW_MAPPING_START_TOKEN

	if opens && yaml_parser_set_open_comment(parser, &parser.tokens[len(parser.tokens)-1], lines, beside) {
		return true
	}

	var next byte
	if !run.ended {
		next = parser.buffer[parser.buffer_pos]
	}

	// Before the comma of the entry they follow they are that entry's too:
	// the comma may be the last thing of the collection, and a head there
	// has nothing to head.
	comma := next == ',' && !opens && token.typ != yaml_FLOW_ENTRY_TOKEN

	if next != ']' && next != '}' && !comma {
		first := slices.IndexFunc(lines, func(line yaml_comment_line_t) bool { return line.text != nil })

		// The comment on an indicator's line was scanned with it: the empty
		// lines that set it apart from the comments under it are one break
		// after it, as in a block mapping.
		if queued := len(parser.comments); first > 0 && !beside && !parser.retain_lines && queued > 0 {
			if comment := &parser.comments[queued-1]; len(comment.indicator) > 0 &&
				comment.token_mark.index == token.end_mark.index {
				comment.indicator = append(comment.indicator, '\n')
			}
		}

		// After a value indicator that starts its line they stand between
		// it and the value, after it: the first one marks the place, as in
		// a block mapping. After one on its key's line they head the value.
		if first >= 0 && (first > 0 || !beside) && token.typ == yaml_VALUE_TOKEN && parser.flow_value_alone {
			parser.comments = append(parser.comments, yaml_comment_t{
				token_mark: lines[first].mark,
				start_mark: lines[first].mark,
				indicated:  true,
			})
		}

		yaml_parser_add_comment(parser, scan_mark, lines, false, 0)

		return true
	}

	// After a comma the entry is the one before it.
	if token.typ == yaml_FLOW_ENTRY_TOKEN && len(parser.tokens) > 1 {
		token = parser.tokens[len(parser.tokens)-2]

		// After the comment on the line of a comma that starts its line,
		// they go where that one goes.
		if parser.comma_lined {
			yaml_parser_add_comma_lines(parser, token.start_mark, lines)

			return true
		}
	}

	if yaml_parser_add_comment(parser, scan_mark, lines, true, -1) {
		parser.comments[len(parser.comments)-1].token_mark = token.start_mark
	}

	return true
}
