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
	"slices"
)

// The parser implements the following grammar:
//
// stream               ::= STREAM-START implicit_document? explicit_document* STREAM-END
// implicit_document    ::= block_node DOCUMENT-END*
// explicit_document    ::= DIRECTIVE* DOCUMENT-START block_node? DOCUMENT-END*
// block_node_or_indentless_sequence    ::=
//                          ALIAS
//                          | properties (block_content | indentless_block_sequence)?
//                          | block_content
//                          | indentless_block_sequence
// block_node           ::= ALIAS
//                          | properties block_content?
//                          | block_content
// flow_node            ::= ALIAS
//                          | properties flow_content?
//                          | flow_content
// properties           ::= TAG ANCHOR? | ANCHOR TAG?
// block_content        ::= block_collection | flow_collection | SCALAR
// flow_content         ::= flow_collection | SCALAR
// block_collection     ::= block_sequence | block_mapping
// flow_collection      ::= flow_sequence | flow_mapping
// block_sequence       ::= BLOCK-SEQUENCE-START (BLOCK-ENTRY block_node?)* BLOCK-END
// indentless_sequence  ::= (BLOCK-ENTRY block_node?)+
// block_mapping        ::= BLOCK-MAPPING_START
//                          ((KEY block_node_or_indentless_sequence?)?
//                          (VALUE block_node_or_indentless_sequence?)?)*
//                          BLOCK-END
// flow_sequence        ::= FLOW-SEQUENCE-START
//                          (flow_sequence_entry FLOW-ENTRY)*
//                          flow_sequence_entry?
//                          FLOW-SEQUENCE-END
// flow_sequence_entry  ::= flow_node | KEY flow_node? (VALUE flow_node?)?
// flow_mapping         ::= FLOW-MAPPING-START
//                          (flow_mapping_entry FLOW-ENTRY)*
//                          flow_mapping_entry?
//                          FLOW-MAPPING-END
// flow_mapping_entry   ::= flow_node | KEY flow_node? (VALUE flow_node?)?

// Peek the next token in the token queue.
func peek_token(parser *yaml_parser_t) *yaml_token_t {
	if parser.token_available || yaml_parser_fetch_more_tokens(parser) {
		token := &parser.tokens[parser.tokens_head]
		yaml_parser_unfold_comments(parser, token)

		return token
	}

	return nil
}

// yaml_parser_unfold_comments walks through the comments queue and joins all
// comments behind the position of the provided token into the respective
// top-level comment slices in the parser.
func yaml_parser_unfold_comments(parser *yaml_parser_t, token *yaml_token_t) {
	for parser.comments_head < len(parser.comments) && token.start_mark.index >= parser.comments[parser.comments_head].token_mark.index {
		comment := &parser.comments[parser.comments_head]
		if len(comment.head) > 0 {
			if token.typ == yaml_BLOCK_END_TOKEN {
				// No heads on ends, so keep comment.head for a follow up token.
				break
			}

			if len(parser.head_comment) > 0 {
				parser.head_comment = append(parser.head_comment, '\n')
			}

			parser.head_comment = append(parser.head_comment, comment.head...)
		}

		if len(comment.foot) > 0 {
			if len(parser.foot_comment) > 0 {
				parser.foot_comment = append(parser.foot_comment, '\n')
			}

			parser.foot_comment_marks = append(parser.foot_comment_marks, yaml_foot_mark_t{
				offset: len(parser.foot_comment),
				mark:   comment.token_mark,
				line:   comment.start_mark.line,
				column: comment.start_mark.column,
			})
			parser.foot_comment = append(parser.foot_comment, comment.foot...)
		}

		if len(comment.line) > 0 {
			if len(parser.line_comment) > 0 {
				parser.line_comment = append(parser.line_comment, '\n')
			} else {
				// Remember the column of the first '#' so the emitter can
				// restore the author's alignment.
				parser.line_comment_column = comment.start_mark.column
			}

			// And every comment's line, for the node whose properties line
			// it may be on.
			parser.line_comment_lines = append(parser.line_comment_lines, comment.start_mark.line)
			parser.line_comment_columns = append(parser.line_comment_columns, comment.start_mark.column)

			parser.line_comment = append(parser.line_comment, comment.line...)
			if comment.apart {
				parser.line_comment_apart = append(parser.line_comment_apart, comment.start_mark.line)
			}
		}

		if len(comment.comma) > 0 {
			if len(parser.comma_comment) == 0 && comment.comma[0] != '\n' {
				parser.comma_comment_column = comment.start_mark.column
			}

			parser.comma_comment = append(parser.comma_comment, comment.comma...)
			parser.comma_level = comment.comma_level
		}

		// The first mark of an indicator's place stands: the comments
		// under its line are queued after it.
		if comment.indicated && !parser.indicated {
			parser.indicated = true
			parser.indicator_comment = comment.indicator
			parser.indicator_column = comment.start_mark.column
			parser.indicator_head = append([]byte{}, parser.head_comment...)
		}

		*comment = yaml_comment_t{}
		parser.comments_head++
	}

	// The comments unfolded are dropped, or the queue holds one for each
	// comment of the stream. The scanner still looks at the last one
	// queued, unfolded or not, and at those of the run it read last.
	drop := min(parser.comments_head, parser.comments_run, len(parser.comments)-1)
	if drop >= yaml_COMMENTS_DROPPED && drop >= len(parser.comments)/2 {
		kept := copy(parser.comments, parser.comments[drop:])
		clear(parser.comments[kept:])
		parser.comments = parser.comments[:kept]
		parser.comments_head -= drop
		parser.comments_run -= drop
	}
}

// yaml_COMMENTS_DROPPED is how many unfolded comments the queue holds before
// it drops them.
const yaml_COMMENTS_DROPPED = 32

// Remove the next token from the queue (must be called after peek_token).
func skip_token(parser *yaml_parser_t) {
	parser.token_available = false
	parser.tokens_parsed++
	parser.stream_end_produced = parser.tokens[parser.tokens_head].typ == yaml_STREAM_END_TOKEN
	parser.skipped_index = parser.tokens[parser.tokens_head].start_mark.index
	parser.tokens_head++
}

// Get the next event.
func yaml_parser_parse(parser *yaml_parser_t, event *yaml_event_t) bool {
	// Erase the event object.
	*event = yaml_event_t{}

	// No events after the end of the stream or error.
	if parser.stream_end_produced || parser.error != yaml_NO_ERROR || parser.state == yaml_PARSE_END_STATE {
		return true
	}

	parser.taken_line, parser.taken_foot_line, parser.taken_foot_offset = -1, -1, 0

	// Generate the next event.
	if !yaml_parser_state_machine(parser, event) {
		return false
	}

	yaml_parser_count_brackets(parser, event)

	if !yaml_parser_hold_pair_comments(parser, event) {
		return false
	}

	yaml_parser_take_comma_comment(parser, event)

	switch parser.state {
	case yaml_PARSE_FLOW_MAPPING_EMPTY_VALUE_STATE, yaml_PARSE_FLOW_MAPPING_VALUE_STATE,
		yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_VALUE_STATE:
		parser.key_foot = len(event.foot_comment) > 0
	default:
		parser.key_foot = false
	}

	return true
}

// yaml_parser_hold_pair_comments takes from event, the last of a pair
// without braces in a flow sequence, the comments it took that stand after
// the comma that ends the pair: the comment at the end of the comma's line,
// and the ones on the lines under it. They are the pair's, whose mapping
// has no token to end it: the event that ends it takes them, as the closing
// brace of a pair written with braces does.
func yaml_parser_hold_pair_comments(parser *yaml_parser_t, event *yaml_event_t) bool {
	switch parser.state {
	case yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_VALUE_STATE, yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_END_STATE:
	default:
		return true
	}

	lined := len(event.line_comment) > 0 && parser.taken_line >= 0
	footed := len(event.foot_comment) > 0 && parser.taken_foot_line >= 0

	if !lined && !footed {
		return true
	}

	token := peek_token(parser)
	if token == nil {
		return false
	}

	if token.typ != yaml_FLOW_ENTRY_TOKEN {
		return true
	}

	if lined && parser.taken_line == token.start_mark.line {
		parser.pair_line_comment, parser.pair_line_comment_column = event.line_comment, event.line_comment_column
		event.line_comment, event.line_comment_column = nil, 0
	}

	if footed && parser.taken_foot_line > token.start_mark.line {
		// A copy: the event's foot may grow over what follows it.
		parser.pair_foot_comment = append([]byte(nil), event.foot_comment[parser.taken_foot_offset:]...)
		event.foot_comment = bytes.TrimRight(event.foot_comment[:parser.taken_foot_offset], "\n")
	}

	return true
}

// yaml_parser_count_brackets keeps the number of brackets event stands in,
// after it: a pair in a flow sequence has a mapping and no braces.
func yaml_parser_count_brackets(parser *yaml_parser_t, event *yaml_event_t) {
	switch event.typ {
	case yaml_SEQUENCE_START_EVENT, yaml_MAPPING_START_EVENT:
		bracketed := event.style == yaml_style_t(yaml_FLOW_SEQUENCE_STYLE) && event.typ == yaml_SEQUENCE_START_EVENT ||
			event.style == yaml_style_t(yaml_FLOW_MAPPING_STYLE) && event.typ == yaml_MAPPING_START_EVENT &&
				parser.state != yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_KEY_STATE
		parser.bracketed = append(parser.bracketed, bracketed)

		if bracketed {
			parser.brackets++
		}
	case yaml_SEQUENCE_END_EVENT, yaml_MAPPING_END_EVENT:
		if last := len(parser.bracketed) - 1; last >= 0 {
			if parser.bracketed[last] {
				parser.brackets--
			}

			parser.bracketed = parser.bracketed[:last]
		}
	default:
	}
}

// yaml_parser_take_comma_comment gives event, when it ends an entry of a
// flow collection, the comments of the comma after the entry, read with the
// entry's last token. The comment on the comma's line is the entry's line
// comment, as it is when the comma is written after the entry, when the
// node the event ends has no comment of its own between itself and the
// comma, a line comment or a foot, its own or, for the empty value of a
// key with no value indicator, the key's; the lines after it, before a closing
// bracket, are then its foot. Otherwise they are the comma's, for its line.
// A key is ended by its value, which the comma ends: its event leaves them
// pending for the value's. The entry is the one of the collection the comma
// stands in: a node that ends deeper, the last of a collection in the entry
// or the value of a pair without braces, leaves them pending for the end
// of that collection, or of the pair's mapping, the entry of a sequence.
func yaml_parser_take_comma_comment(parser *yaml_parser_t, event *yaml_event_t) {
	if len(parser.comma_comment) == 0 {
		return
	}

	switch parser.state {
	case yaml_PARSE_FLOW_SEQUENCE_ENTRY_STATE, yaml_PARSE_FLOW_MAPPING_KEY_STATE:
	default:
		return
	}

	switch event.typ {
	case yaml_SCALAR_EVENT, yaml_ALIAS_EVENT, yaml_SEQUENCE_END_EVENT, yaml_MAPPING_END_EVENT:
	default:
		return
	}

	if parser.brackets != parser.comma_level {
		return
	}

	comment, column := parser.comma_comment, parser.comma_comment_column
	parser.comma_comment, parser.comma_comment_column = nil, 0

	empty := event.typ == yaml_SCALAR_EVENT && len(event.value) == 0 && event.implicit &&
		event.start_mark.index == event.end_mark.index

	if (parser.key_foot && empty || len(event.line_comment)+len(event.foot_comment) > 0) && comment[0] != '\n' {
		event.comma_comment, event.comma_comment_column = comment, column

		return
	}

	line, rest, _ := bytes.Cut(comment, []byte{'\n'})

	if len(line) > 0 {
		event.line_comment, event.line_comment_column = line, column
	}

	// A foot starts on the line under the one it follows: an empty line
	// between the two is no line of it, and is not read back.
	if rest = bytes.TrimLeft(rest, "\n"); len(rest) > 0 {
		event.foot_comment = yaml_parser_join_comment(event.foot_comment, rest, "\n")
	}
}

// Set parser error.
func yaml_parser_set_parser_error(parser *yaml_parser_t, problem string, problem_mark yaml_mark_t) bool {
	parser.error = yaml_PARSER_ERROR
	parser.problem = problem
	parser.problem_mark = problem_mark

	return false
}

func yaml_parser_set_parser_error_context(
	parser *yaml_parser_t,
	context string,
	context_mark yaml_mark_t,
	problem string,
	problem_mark yaml_mark_t,
) bool {
	parser.error = yaml_PARSER_ERROR
	parser.context = context
	parser.context_mark = context_mark
	parser.problem = problem
	parser.problem_mark = problem_mark

	return false
}

// State dispatcher.
func yaml_parser_state_machine(parser *yaml_parser_t, event *yaml_event_t) bool {
	//trace("yaml_parser_state_machine", "state:", parser.state.String())
	switch parser.state {
	case yaml_PARSE_STREAM_START_STATE:
		return yaml_parser_parse_stream_start(parser, event)

	case yaml_PARSE_IMPLICIT_DOCUMENT_START_STATE:
		return yaml_parser_parse_document_start(parser, event, true)

	case yaml_PARSE_DOCUMENT_START_STATE:
		return yaml_parser_parse_document_start(parser, event, false)

	case yaml_PARSE_DOCUMENT_CONTENT_STATE:
		return yaml_parser_parse_document_content(parser, event)

	case yaml_PARSE_DOCUMENT_END_STATE:
		return yaml_parser_parse_document_end(parser, event)

	case yaml_PARSE_BLOCK_NODE_STATE:
		return yaml_parser_parse_node(parser, event, true, false)

	case yaml_PARSE_BLOCK_NODE_OR_INDENTLESS_SEQUENCE_STATE:
		return yaml_parser_parse_node(parser, event, true, true)

	case yaml_PARSE_FLOW_NODE_STATE:
		return yaml_parser_parse_node(parser, event, false, false)

	case yaml_PARSE_BLOCK_SEQUENCE_FIRST_ENTRY_STATE:
		return yaml_parser_parse_block_sequence_entry(parser, event, true)

	case yaml_PARSE_BLOCK_SEQUENCE_ENTRY_STATE:
		return yaml_parser_parse_block_sequence_entry(parser, event, false)

	case yaml_PARSE_INDENTLESS_SEQUENCE_ENTRY_STATE:
		return yaml_parser_parse_indentless_sequence_entry(parser, event)

	case yaml_PARSE_BLOCK_MAPPING_FIRST_KEY_STATE:
		return yaml_parser_parse_block_mapping_key(parser, event, true)

	case yaml_PARSE_BLOCK_MAPPING_KEY_STATE:
		return yaml_parser_parse_block_mapping_key(parser, event, false)

	case yaml_PARSE_BLOCK_MAPPING_VALUE_STATE:
		return yaml_parser_parse_block_mapping_value(parser, event)

	case yaml_PARSE_FLOW_SEQUENCE_FIRST_ENTRY_STATE:
		return yaml_parser_parse_flow_sequence_entry(parser, event, true)

	case yaml_PARSE_FLOW_SEQUENCE_ENTRY_STATE:
		return yaml_parser_parse_flow_sequence_entry(parser, event, false)

	case yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_KEY_STATE:
		return yaml_parser_parse_flow_sequence_entry_mapping_key(parser, event)

	case yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_VALUE_STATE:
		return yaml_parser_parse_flow_sequence_entry_mapping_value(parser, event)

	case yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_END_STATE:
		return yaml_parser_parse_flow_sequence_entry_mapping_end(parser, event)

	case yaml_PARSE_FLOW_MAPPING_FIRST_KEY_STATE:
		return yaml_parser_parse_flow_mapping_key(parser, event, true)

	case yaml_PARSE_FLOW_MAPPING_KEY_STATE:
		return yaml_parser_parse_flow_mapping_key(parser, event, false)

	case yaml_PARSE_FLOW_MAPPING_VALUE_STATE:
		return yaml_parser_parse_flow_mapping_value(parser, event, false)

	case yaml_PARSE_FLOW_MAPPING_EMPTY_VALUE_STATE:
		return yaml_parser_parse_flow_mapping_value(parser, event, true)

	default:
		panic("invalid parser state")
	}
}

// Parse the production:
// stream   ::= STREAM-START implicit_document? explicit_document* STREAM-END
//
//	************
func yaml_parser_parse_stream_start(parser *yaml_parser_t, event *yaml_event_t) bool {
	token := peek_token(parser)
	if token == nil {
		return false
	}

	if token.typ != yaml_STREAM_START_TOKEN {
		return yaml_parser_set_parser_error(parser, "did not find expected <stream-start>", token.start_mark)
	}

	parser.state = yaml_PARSE_IMPLICIT_DOCUMENT_START_STATE
	*event = yaml_event_t{
		typ:        yaml_STREAM_START_EVENT,
		start_mark: token.start_mark,
		end_mark:   token.end_mark,
		encoding:   token.encoding,
	}

	skip_token(parser)

	return true
}

// Parse the productions:
// implicit_document    ::= block_node DOCUMENT-END*
//
//	*
//
// explicit_document    ::= DIRECTIVE* DOCUMENT-START block_node? DOCUMENT-END*
//
//	*************************
func yaml_parser_parse_document_start(parser *yaml_parser_t, event *yaml_event_t, implicit bool) bool {
	token := peek_token(parser)
	if token == nil {
		return false
	}

	// A marker that ends no document, at the start of the stream: the
	// comments around it head what follows, in the order they are written,
	// and so does the marker when a comment stands on its line, as a line
	// of the head written as read. Lead is the length of the head up to the
	// last such line: the document's, which no node may hold.
	lead := 0

	for token.typ == yaml_DOCUMENT_END_TOKEN {
		before, own, column := yaml_parser_split_marker_comment(parser, token.start_mark.line)
		head := yaml_parser_join_comment(parser.head_comment, before, "\n")

		if len(own) > 0 {
			head = yaml_parser_join_comment(head, yaml_parser_marker_line(own, column), "\n")
			lead = len(head)

			if yaml_parser_take_apart(parser, token.start_mark.line) {
				head = append(head, '\n')
			}
		}

		parser.head_comment = nil
		parser.line_comment = nil
		parser.line_comment_lines = nil
		parser.line_comment_columns = nil

		skip_token(parser)

		token = peek_token(parser)
		if token == nil {
			return false
		}

		// The comments an empty line ends were scanned as the marker's
		// foot; in a head, the break at their end is that empty line.
		foot := yaml_parser_take_prior_foot_comment(parser, token.start_mark.index)
		if len(foot) > 0 {
			head = append(yaml_parser_join_comment(head, foot, "\n"), '\n')
		}

		parser.head_comment = yaml_parser_join_comment(head, parser.head_comment, "\n")
	}

	if implicit && !token.directive() &&
		token.typ != yaml_DOCUMENT_START_TOKEN &&
		token.typ != yaml_STREAM_END_TOKEN {
		// Parse an implicit document.
		if !yaml_parser_process_directives(parser, nil) {
			return false
		}

		parser.states = append(parser.states, yaml_PARSE_DOCUMENT_END_STATE)
		parser.state = yaml_PARSE_BLOCK_NODE_STATE

		var head_comment []byte

		full := parser.head_comment
		if len(parser.head_comment) > 0 {
			// [Go] Scan the header comment backwards, and if an empty line is found, break
			//      the header so the part before the last empty line goes into the
			//      document header, while the bottom of it goes into a follow up event.
			for i := len(parser.head_comment) - 1; i > 0; i-- {
				if parser.head_comment[i] == '\n' {
					if i == len(parser.head_comment)-1 {
						head_comment = parser.head_comment[:i]
						parser.head_comment = parser.head_comment[i+1:]

						break
					} else if parser.head_comment[i-1] == '\n' {
						head_comment = parser.head_comment[:i-1]
						parser.head_comment = parser.head_comment[i+1:]

						break
					}
				}
			}

			// A marker read with the head stands at no indent, before the
			// document's start: a node's head is written at the node's.
			if len(head_comment) < lead {
				head_comment = full[:lead]
				parser.head_comment = bytes.TrimLeft(full[lead:], "\n")
			}
		}

		*event = yaml_event_t{
			typ:        yaml_DOCUMENT_START_EVENT,
			start_mark: token.start_mark,
			end_mark:   token.end_mark,

			head_comment: head_comment,
		}
	} else if token.typ != yaml_STREAM_END_TOKEN {
		// Parse an explicit document.
		var directives []yaml_directive_t

		start_mark := token.start_mark

		// Without a marker to end the document before, a line that
		// starts with "%" is no directive, and nothing else either.
		if parser.open_ended && token.directive() {
			yaml_parser_set_parser_error(parser,
				"found a directive after a document with no end marker", start_mark)

			return false
		}

		if !yaml_parser_process_directives(parser, &directives) {
			return false
		}

		token = peek_token(parser)
		if token == nil {
			return false
		}

		if token.typ != yaml_DOCUMENT_START_TOKEN {
			yaml_parser_set_parser_error(parser,
				"did not find expected <document start>", token.start_mark)

			return false
		}

		parser.states = append(parser.states, yaml_PARSE_DOCUMENT_END_STATE)
		parser.state = yaml_PARSE_DOCUMENT_CONTENT_STATE
		end_mark := token.end_mark

		*event = yaml_event_t{
			typ:        yaml_DOCUMENT_START_EVENT,
			start_mark: start_mark,
			end_mark:   end_mark,
			directives: directives,
			implicit:   false,

			// braydonk: Fixing head comments for explicit document start
			head_comment: parser.head_comment,
		}
		parser.head_comment = []byte{}
		skip_token(parser)

		// The comment on the marker's line is scanned with the token after
		// the marker. After content on that line it is the content's.
		next := peek_token(parser)
		if next == nil {
			return false
		}

		if next.start_mark.line > end_mark.line || next.typ == yaml_STREAM_END_TOKEN {
			yaml_parser_take_properties_line_comment(parser, event, true, end_mark.line)

			// As a head does, it keeps the break of the empty line after it.
			// A comment left pending is a later line's, an end marker's
			// when nothing stands between, and keeps its own.
			if len(event.line_comment) > 0 && yaml_parser_take_apart(parser, end_mark.line) {
				event.line_comment = append(event.line_comment, '\n')
			}
		}
	} else {
		// Parse the stream end.
		parser.state = yaml_PARSE_END_STATE
		*event = yaml_event_t{
			typ:        yaml_STREAM_END_EVENT,
			start_mark: token.start_mark,
			end_mark:   token.end_mark,
		}

		skip_token(parser)
	}

	return true
}

// yaml_parser_gather_end_comments takes the comments around the marker that
// ends a document, the token the parser is at: the ones before it are the
// document's foot, the one on its line the first line of its end comment.
// The ones after it, up to the last marker of those in a row, are more lines
// of that comment, and so is each marker more with a comment on its line,
// written as read: it ends nothing. The ones after the last marker are more
// lines of it at the end of the stream, where none has anything to head;
// before another document those an empty line sets apart from it stay
// pending, and head it, and the comment ends with the break of that line.
func yaml_parser_gather_end_comments(parser *yaml_parser_t, event *yaml_event_t) bool {
	var foot, line, after []byte

	last := -1

	for marker := true; ; marker = false {
		// The comments after a marker are scanned with the token after it,
		// which may have been scanned already: the marks tell the comments
		// under the marker before from the ones under this token.
		token := peek_token(parser)
		if token == nil {
			return false
		}

		prior := yaml_parser_take_prior_foot_comment(parser, token.start_mark.index)

		// The comments an empty line ends were scanned as the foot of the
		// token before; after a marker, the break at their end is that line.
		under := prior
		if !marker && len(prior) > 0 {
			under = append(prior, '\n')
		}

		if token.typ != yaml_DOCUMENT_END_TOKEN && token.typ != yaml_STREAM_END_TOKEN {
			after = yaml_parser_join_comment(after, under, "\n")

			// Those that start under the last marker, up to an empty line,
			// were scanned with the ones that head the document; a break at
			// their end is that empty line, with nothing after it.
			split := bytes.Index(parser.head_comment, []byte("\n\n"))
			if split < 0 && bytes.HasSuffix(parser.head_comment, []byte{'\n'}) {
				split = len(parser.head_comment) - 1
			}

			if yaml_parser_take_line(&parser.under_marker, last) && len(prior) == 0 && split > 0 {
				after = append(yaml_parser_join_comment(after, parser.head_comment[:split], "\n"), '\n')
				parser.head_comment = parser.head_comment[min(split+2, len(parser.head_comment)):]
			}

			break
		}

		last = token.start_mark.line

		pending := yaml_parser_join_comment(under, parser.head_comment, "\n\n")

		// A line comment pending from before the marker is on a line of its
		// own: the marker's line holds the last one.
		before, own, column := parser.line_comment, []byte(nil), 0
		if token.typ == yaml_DOCUMENT_END_TOKEN {
			before, own, column = yaml_parser_split_marker_comment(parser, token.start_mark.line)
		}

		// The empty line after it is between it and what follows.
		apart := len(own) > 0 && yaml_parser_take_apart(parser, token.start_mark.line)

		// The one under a marker with no comment on its line is taken
		// whatever the marker: a first marker's is of no use, and stays
		// for the whole stream otherwise.
		bare := yaml_parser_take_line(&parser.marker_apart, token.start_mark.line)

		if marker {
			foot = yaml_parser_join_comment(pending, before, "\n")
			line = own
			event.end_comment_column = column

			if apart {
				line = append(line, '\n')
			}
		} else {
			after = yaml_parser_join_comment(after, pending, "\n")
			after = yaml_parser_join_comment(after, before, "\n")

			// The comments before it, the first marker's own included, are
			// read as the end comment's for it: without it they would head
			// what follows. An empty line is no comment.
			if len(own) > 0 ||
				(yaml_holds_comment(line) || yaml_holds_comment(after)) && token.typ == yaml_DOCUMENT_END_TOKEN {
				after = yaml_parser_join_comment(after, yaml_parser_marker_line(own, column), "\n")

				// So is the one after a marker written with no comment on
				// its line: under it, what follows would read as its own.
				apart = apart || len(own) == 0 && bare
			}

			if apart {
				after = append(after, '\n')
			}
		}

		parser.head_comment = nil
		parser.line_comment = nil
		parser.line_comment_lines = nil
		parser.line_comment_columns = nil

		if token.typ == yaml_STREAM_END_TOKEN {
			break
		}

		skip_token(parser)
	}

	event.foot_comment = bytes.TrimRight(foot, "\n")

	token := peek_token(parser)
	if token == nil {
		return false
	}

	// An empty first line is a marker's line that holds no comment.
	end := line

	switch {
	case len(after) == 0:
	case len(line) == 0:
		end = append([]byte{'\n'}, after...)
	default:
		end = yaml_parser_join_comment(line, after, "\n")
	}

	// The break of an empty line at its end stays only before a comment
	// another document has, which it is written before.
	if !yaml_parser_heads_document(parser, token) {
		end = bytes.TrimRight(end, "\n")
	}

	event.end_comment = end

	return true
}

// yaml_parser_heads_document reports whether the comments pending before
// the token head the document it starts, or its first directive, and not its
// first node: before a marker or a directive they do, and before content
// the part of them an empty line ends.
func yaml_parser_heads_document(parser *yaml_parser_t, token *yaml_token_t) bool {
	switch {
	case len(parser.head_comment) == 0 || token.typ == yaml_STREAM_END_TOKEN:
		return false
	case token.typ == yaml_DOCUMENT_START_TOKEN || token.directive():
		return true
	}

	return bytes.HasSuffix(parser.head_comment, []byte{'\n'}) || bytes.Contains(parser.head_comment[1:], []byte("\n\n"))
}

// yaml_parser_marker_line is the line of an end marker that ends nothing,
// with the comment on it at its column, as it is held in a comment: an
// EndMarkerLine.
func yaml_parser_marker_line(comment []byte, column int) []byte {
	line := []byte{yaml_EMPTY_LINE, '.', '.', '.'}
	if len(comment) == 0 {
		return line
	}

	line = append(line, ' ')
	for range column - len("... ") {
		line = append(line, ' ')
	}

	return append(line, comment...)
}

// yaml_parser_take_apart reports whether an empty line follows the pending
// line comment on the given line, a marker's, and forgets it.
func yaml_parser_take_apart(parser *yaml_parser_t, line int) bool {
	return yaml_parser_take_line(&parser.line_comment_apart, line)
}

// yaml_parser_take_line reports whether lines holds line, and takes it out
// with every line before it: those are of markers the parser has passed.
func yaml_parser_take_line(lines *[]int, line int) bool {
	found := false
	kept := (*lines)[:0]

	for _, l := range *lines {
		switch {
		case l == line:
			found = true
		case l > line:
			kept = append(kept, l)
		}
	}

	*lines = kept

	return found
}

// yaml_parser_split_marker_comment is the pending line comment split at the
// comment on the given line, a marker's: the comments before that one, that
// comment, and its column.
func yaml_parser_split_marker_comment(parser *yaml_parser_t, line int) ([]byte, []byte, int) {
	comments := bytes.Split(parser.line_comment, []byte{'\n'})
	if len(comments) != len(parser.line_comment_lines) {
		return parser.line_comment, nil, 0
	}

	last := len(comments) - 1
	if last < 0 || parser.line_comment_lines[last] != line {
		return parser.line_comment, nil, 0
	}

	column := parser.line_comment_column
	if last < len(parser.line_comment_columns) {
		column = parser.line_comment_columns[last]
	}

	return bytes.Join(comments[:last], []byte{'\n'}), comments[last], column
}

// yaml_parser_join_comment is comment with more after it, separator between
// them. A head comment ends with the break of the empty line after it, when
// there is one: that line is then what separates the two, and not one line
// more, which the next pass did not read.
func yaml_parser_join_comment(comment, more []byte, separator string) []byte {
	if len(more) == 0 {
		return comment
	}

	if len(comment) == 0 {
		return append([]byte(nil), more...)
	}

	if text := bytes.TrimRight(comment, "\n"); len(text) < len(comment) {
		comment, separator = text, "\n\n"
	}

	return append(append(comment, separator...), more...)
}

// Parse the productions:
// explicit_document    ::= DIRECTIVE* DOCUMENT-START block_node? DOCUMENT-END*
//
//	***********
func yaml_parser_parse_document_content(parser *yaml_parser_t, event *yaml_event_t) bool {
	token := peek_token(parser)
	if token == nil {
		return false
	}

	if token.directive() ||
		token.typ == yaml_DOCUMENT_START_TOKEN ||
		token.typ == yaml_DOCUMENT_END_TOKEN ||
		token.typ == yaml_STREAM_END_TOKEN {
		parser.state = parser.states[len(parser.states)-1]
		parser.states = parser.states[:len(parser.states)-1]

		return yaml_parser_process_empty_scalar(parser, event,
			token.start_mark)
	}

	return yaml_parser_parse_node(parser, event, true, false)
}

// Parse the productions:
// implicit_document    ::= block_node DOCUMENT-END*
//
//	*************
//
// explicit_document    ::= DIRECTIVE* DOCUMENT-START block_node? DOCUMENT-END*.
func yaml_parser_parse_document_end(parser *yaml_parser_t, event *yaml_event_t) bool {
	token := peek_token(parser)
	if token == nil {
		return false
	}

	start_mark := token.start_mark
	end_mark := token.start_mark

	parser.tag_directives = parser.tag_directives[:0]
	parser.state = yaml_PARSE_DOCUMENT_START_STATE

	parser.open_ended = token.typ != yaml_DOCUMENT_END_TOKEN

	if token.typ == yaml_DOCUMENT_END_TOKEN {
		// After a marker the next document needs no marker of its own.
		parser.state = yaml_PARSE_IMPLICIT_DOCUMENT_START_STATE

		*event = yaml_event_t{
			typ:        yaml_DOCUMENT_END_EVENT,
			start_mark: start_mark,
			end_mark:   token.end_mark,
		}

		return yaml_parser_gather_end_comments(parser, event)
	}

	*event = yaml_event_t{
		typ:        yaml_DOCUMENT_END_EVENT,
		start_mark: start_mark,
		end_mark:   end_mark,
		implicit:   true,
	}
	yaml_parser_set_event_comments(parser, event)

	// A head comment pending at the document's end has nothing to head: it
	// is the document's foot. After a foot already there, the one on the
	// foot line, it is the block an empty line separated from that one,
	// and follows it with the line between; it was dropped.
	if len(event.head_comment) > 0 {
		// The break an empty line after the block added, read by nothing
		// once the block is a foot, goes: written it was an empty line of
		// its own.
		head := bytes.TrimRight(event.head_comment, "\n")

		if len(event.foot_comment) == 0 {
			event.foot_comment = head
		} else {
			event.foot_comment = append(append(event.foot_comment, '\n', '\n'), head...)
		}

		event.head_comment = nil
	}

	return true
}

// yaml_parser_take_prior_head_comment gives event the head comments that
// were pending before the parser looked past it, the first prior_head_len
// bytes; what a later peek unfolded behind them stays pending for the token
// it precedes.
func yaml_parser_take_prior_head_comment(parser *yaml_parser_t, event *yaml_event_t, prior_head_len int) {
	if prior_head_len == 0 {
		return
	}

	event.head_comment = parser.head_comment[:prior_head_len]
	if prior_head_len < len(parser.head_comment) {
		parser.head_comment = append([]byte(nil), parser.head_comment[prior_head_len+1:]...)
	} else {
		parser.head_comment = nil
	}
}

// yaml_parser_take_empty_flow_node_foot gives event, an empty node of a flow
// collection, the pending foot comments stamped with the token skipped
// last, the last of the node or of its pair, or before it. A node takes its
// comments with its content token, and an empty node has none: its foot,
// left pending, went to the next entry, written after it, or to the
// collection, written after the closing bracket. A foot stamped later, the
// block an empty line parts from the node's before a closing bracket, is
// the collection's and stays.
func yaml_parser_take_empty_flow_node_foot(parser *yaml_parser_t, event *yaml_event_t) {
	first := -1
	if len(parser.foot_comment_marks) > 0 {
		first = parser.foot_comment_marks[0].line
	}

	event.foot_comment = yaml_parser_take_prior_foot_comment(parser, parser.skipped_index+1)
	if len(event.foot_comment) > 0 {
		parser.taken_foot_line = first
	}
}

// yaml_parser_take_properties_line_comment gives event the pending line
// comment on line, the node's properties line, when the node has
// properties, an anchor or a tag, written on a line of their own before a
// block collection or alone for an empty node: the comment on that line is
// the node's. A later line comment unfolded behind it, the first key's
// own, stays pending for that key. Without properties the line is another
// token's and the comment stays pending for it.
func yaml_parser_take_properties_line_comment(parser *yaml_parser_t, event *yaml_event_t, properties bool, line int) {
	if !properties {
		return
	}

	own, column := yaml_parser_take_first_line_comment(parser, line)
	if len(own) == 0 {
		return
	}

	event.line_comment = own
	event.line_comment_column = column
	parser.taken_line = line
}

// yaml_parser_take_heads_over_properties gives event, the start of a block
// collection with properties, an anchor or a tag, the comments pending
// before them, the first over_head_len bytes of the heads: they stand
// above the properties line. Left pending they went to the collection's
// first entry, written under that line.
func yaml_parser_take_heads_over_properties(parser *yaml_parser_t, event *yaml_event_t, over_head_len int) {
	if over_head_len == 0 {
		return
	}

	event.head_comment = yaml_parser_join_comment(event.head_comment, parser.head_comment[:over_head_len], "\n")

	rest := parser.head_comment[over_head_len:]
	if len(rest) > 0 {
		// The break that joined them to the comments before.
		rest = rest[1:]
	}

	parser.head_comment = append([]byte(nil), rest...)
}

// yaml_parser_take_first_line_comment removes and returns the first pending
// line comment when it starts on line, with the column of its '#', and
// nothing otherwise. The rest keeps its lines and its columns: the first
// one left is the pending comment's.
func yaml_parser_take_first_line_comment(parser *yaml_parser_t, line int) (own []byte, column int) {
	if len(parser.line_comment) == 0 || len(parser.line_comment_lines) == 0 || parser.line_comment_lines[0] != line {
		return nil, 0
	}

	own, rest, more := bytes.Cut(parser.line_comment, []byte{'\n'})
	own = append([]byte(nil), own...)
	column = parser.line_comment_column

	parser.line_comment = nil
	parser.line_comment_column = 0

	if !more {
		parser.line_comment_lines, parser.line_comment_columns = nil, nil

		return own, column
	}

	parser.line_comment = append([]byte(nil), rest...)
	yaml_parser_drop_line_comment_marks(parser, 1)

	return own, column
}

// yaml_parser_drop_line_comment_marks forgets the lines and the columns of
// the first count pending line comments, taken: the column of the pending
// line comment is the one of the first left.
func yaml_parser_drop_line_comment_marks(parser *yaml_parser_t, count int) {
	columns := parser.line_comment_columns
	if len(columns) != len(parser.line_comment_lines) {
		columns = nil
	}

	parser.line_comment_lines = parser.line_comment_lines[count:]
	parser.line_comment_column, parser.line_comment_columns = 0, nil

	if len(columns) > count {
		parser.line_comment_columns = columns[count:]
		parser.line_comment_column = columns[count]
	}
}

func yaml_parser_set_event_comments(parser *yaml_parser_t, event *yaml_event_t) {
	// The pending line comments are one a line, as many as their lines.
	if last := bytes.Count(parser.line_comment, []byte{'\n'}); len(parser.line_comment) > 0 &&
		last < len(parser.line_comment_lines) {
		parser.taken_line = parser.line_comment_lines[last]
	}

	if len(parser.foot_comment) > 0 && len(parser.foot_comment_marks) > 0 {
		parser.taken_foot_line = parser.foot_comment_marks[0].line
	}

	// The pending line comments are one, on one line: on lines of their
	// own, those after the first are read back as a foot.
	for i, c := range parser.line_comment {
		if c == '\n' {
			parser.line_comment[i] = ' '
		}
	}

	event.head_comment = parser.head_comment
	event.line_comment = parser.line_comment
	event.line_comment_column = parser.line_comment_column
	event.foot_comment = parser.foot_comment
	parser.head_comment = nil
	parser.line_comment = nil
	parser.line_comment_column = 0
	parser.line_comment_lines = nil
	parser.line_comment_columns = nil
	parser.foot_comment = nil
	parser.foot_comment_marks = nil
	parser.tail_comment = nil
	parser.stem_comment = nil
}

// yaml_parser_set_flow_end_comments gives the event that ends a flow
// collection, at line, the pending comments. A line comment pending from a
// later line is not the collection's: the one of the value indicator of
// the key the collection ends, scanned with the bracket, stays pending for
// that key. Inside a flow collection the later line is the one of the
// comma after the collection, whose comment is the collection's.
func yaml_parser_set_flow_end_comments(parser *yaml_parser_t, event *yaml_event_t, line int) {
	lines := parser.line_comment_lines

	first := len(lines)
	if !yaml_parser_state_in_flow(parser.state) {
		first = 0
		for first < len(lines) && lines[first] <= line {
			first++
		}
	}

	if first == len(lines) {
		yaml_parser_set_event_comments(parser, event)

		return
	}

	// The comments pending are one a line, as many as their lines.
	comments := bytes.SplitN(parser.line_comment, []byte{'\n'}, first+1)
	later := append([]byte(nil), comments[first]...)
	column, columns := parser.line_comment_column, parser.line_comment_columns

	parser.line_comment = bytes.Join(comments[:first], []byte{'\n'})
	if first == 0 {
		parser.line_comment_column = 0
	}

	yaml_parser_set_event_comments(parser, event)

	parser.line_comment, parser.line_comment_lines, parser.line_comment_columns = later, lines, columns
	yaml_parser_drop_line_comment_marks(parser, first)

	if first == 0 {
		parser.line_comment_column = column
	}
}

// yaml_parser_state_in_flow is whether the state is one inside a flow
// collection.
func yaml_parser_state_in_flow(state yaml_parser_state_t) bool {
	switch state {
	case yaml_PARSE_FLOW_SEQUENCE_FIRST_ENTRY_STATE,
		yaml_PARSE_FLOW_SEQUENCE_ENTRY_STATE,
		yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_KEY_STATE,
		yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_VALUE_STATE,
		yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_END_STATE,
		yaml_PARSE_FLOW_MAPPING_FIRST_KEY_STATE,
		yaml_PARSE_FLOW_MAPPING_KEY_STATE,
		yaml_PARSE_FLOW_MAPPING_VALUE_STATE,
		yaml_PARSE_FLOW_MAPPING_EMPTY_VALUE_STATE:
		return true
	default:
		return false
	}
}

// yaml_parser_ends_last is whether the block end token at the head of the
// queue is the last of the ones its indicator scanned: the token after it,
// queued with them, is no block end.
func yaml_parser_ends_last(parser *yaml_parser_t) bool {
	next := parser.tokens_head + 1

	return next >= len(parser.tokens) || parser.tokens[next].typ != yaml_BLOCK_END_TOKEN
}

// yaml_parser_take_foot_where removes from the pending foot comments the
// ones whose mark satisfies take, and returns them as one; the rest stay
// pending, in order.
func yaml_parser_take_foot_where(parser *yaml_parser_t, take func(yaml_foot_mark_t) bool) []byte {
	if len(parser.foot_comment_marks) == 0 {
		return nil
	}

	var (
		taken, kept []byte
		marks       []yaml_foot_mark_t
	)

	for i, mark := range parser.foot_comment_marks {
		end := len(parser.foot_comment)
		if i+1 < len(parser.foot_comment_marks) {
			end = parser.foot_comment_marks[i+1].offset - 1
		}

		segment := parser.foot_comment[mark.offset:end]

		if take(mark) {
			if len(taken) > 0 {
				taken = append(taken, '\n')
			}

			taken = append(taken, segment...)

			continue
		}

		if len(kept) > 0 {
			kept = append(kept, '\n')
		}

		mark.offset = len(kept)
		marks = append(marks, mark)
		kept = append(kept, segment...)
	}

	if len(taken) == 0 {
		return nil
	}

	parser.foot_comment = kept
	parser.foot_comment_marks = marks

	return taken
}

// yaml_parser_first_entry_foot_is_head makes a foot comment pending at a
// block collection's first entry and stamped before the entry's token the
// entry's head: the collection has no prior entry to own a foot, and the
// comment is the one on the line after the collection's tag or anchor line,
// which the scanner stamps as that line's foot. As a foot it ended on the
// first key, written after it, and moved there on the next pass. A foot
// stamped with the entry's own token, the comment after a bare `?` or `-`,
// stays the entry's, as does one unfolded with it by the peek past. The
// head after an empty line, when there is one, follows with the line.
func yaml_parser_first_entry_foot_is_head(parser *yaml_parser_t, first bool, token *yaml_token_t) {
	if !first {
		return
	}

	prior := yaml_parser_take_prior_foot_comment(parser, token.start_mark.index)
	if len(prior) == 0 {
		return
	}

	if len(parser.head_comment) > 0 {
		prior = append(append(prior, '\n', '\n'), parser.head_comment...)
	}

	parser.head_comment = prior
}

// yaml_parser_take_properties_comment gives event, a scalar or a
// collection with properties whose content starts on line content, the
// comments between the first of those properties and that content: the
// pending line comment of line first, the first property's, then the heads
// unfolded since, on lines of their own. The first over_head_len bytes of
// the heads were pending before the properties and stay the node's head.
// When the properties are on two lines, the second one last, the first
// line_head_len bytes of the heads were pending before the second: its
// comment follows them, on a line of its own, since the properties are
// written back on one line, which carries one comment; with nothing before
// it that one is the line's. A later line comment unfolded behind them, the
// content's own, stays pending for it. The comment of a properties line
// keeps the empty line under it when comments follow that one.
func yaml_parser_take_properties_comment(
	parser *yaml_parser_t, event *yaml_event_t, first, last, content, over_head_len, line_head_len int,
) {
	if first >= content {
		return
	}

	text, column := yaml_parser_take_first_line_comment(parser, first)
	lined := len(text) > 0

	// apart is whether the comment last taken is a properties line's, with
	// an empty line under it.
	apart := lined && slices.Contains(parser.properties_apart, first)

	under := func(lines []byte, pending int) {
		// The break that joined them to the heads pending before.
		if pending > 0 && len(lines) > 0 {
			lines = lines[1:]
		}

		if len(lines) == 0 {
			return
		}

		if apart {
			text = append(text, '\n')
		}

		text, apart = append(append(text, '\n'), lines...), false
	}

	under(parser.head_comment[over_head_len:line_head_len], over_head_len)

	if first < last && last < content {
		apart = false

		second, second_column := yaml_parser_take_first_line_comment(parser, last)
		if len(text) == 0 {
			text, lined, column = second, len(second) > 0, second_column
		} else {
			under(second, 0)
		}

		apart = len(second) > 0 && slices.Contains(parser.properties_apart, last)
	}

	under(parser.head_comment[line_head_len:], line_head_len)

	// The break that sets a head apart from its node says nothing here:
	// the content is written under the last comment.
	text = bytes.TrimSuffix(text, []byte{'\n'})

	if len(text) == 0 {
		return
	}

	event.properties_comment = text

	if lined {
		event.properties_comment_column = column
	}

	parser.head_comment = parser.head_comment[:over_head_len:over_head_len]
	if over_head_len == 0 {
		parser.head_comment = nil
	}
}

// yaml_parser_take_prior_foot_comment returns the pending foot comments
// stamped before index, the start of the token the parser is at, and leaves
// the rest pending: a peek past an entry unfolds the next entry's own foot
// behind the prior entry's, and only the prior entry's is a tail.
func yaml_parser_take_prior_foot_comment(parser *yaml_parser_t, index int) []byte {
	if len(parser.foot_comment) == 0 || len(parser.foot_comment_marks) == 0 ||
		parser.foot_comment_marks[0].mark.index >= index {
		return nil
	}

	split := len(parser.foot_comment_marks)
	for i, m := range parser.foot_comment_marks {
		if m.mark.index >= index {
			split = i

			break
		}
	}

	if split == len(parser.foot_comment_marks) {
		prior := parser.foot_comment
		parser.foot_comment = nil
		parser.foot_comment_marks = nil

		return prior
	}

	offset := parser.foot_comment_marks[split].offset
	prior := append([]byte(nil), parser.foot_comment[:offset-1]...)
	parser.foot_comment = append([]byte(nil), parser.foot_comment[offset:]...)

	rest := parser.foot_comment_marks[split:]
	for i := range rest {
		rest[i].offset -= offset
	}

	parser.foot_comment_marks = append([]yaml_foot_mark_t(nil), rest...)

	return prior
}

// Parse the productions:
// block_node_or_indentless_sequence    ::=
//
//	ALIAS
//	*****
//	| properties (block_content | indentless_block_sequence)?
//	  **********  *
//	| block_content | indentless_block_sequence
//	  *
//
// block_node           ::= ALIAS
//
//	*****
//	| properties block_content?
//	  ********** *
//	| block_content
//	  *
//
// flow_node            ::= ALIAS
//
//	*****
//	| properties flow_content?
//	  ********** *
//	| flow_content
//	  *
//
// properties           ::= TAG ANCHOR? | ANCHOR TAG?
//
//	*************************
//
// block_content        ::= block_collection | flow_collection | SCALAR
//
//	******
//
// flow_content         ::= flow_collection | SCALAR
//
//	******
func yaml_parser_parse_node(parser *yaml_parser_t, event *yaml_event_t, block, indentless_sequence bool) bool {
	if peek_token(parser) == nil {
		return false
	}

	indicated, indicator, before := parser.indicated, parser.indicator_comment, parser.indicator_head
	parser.indicated, parser.indicator_comment, parser.indicator_head = false, nil, nil

	column := 0
	if len(indicator) > 0 {
		column = parser.indicator_column
	}

	// The comments before the node's first token: those before the
	// indicator, then those under its line.
	pending := append([]byte(nil), parser.head_comment...)

	if !yaml_parser_parse_node_content(parser, event, block, indentless_sequence) {
		return false
	}

	if !indicated {
		return true
	}

	event.indicator_comment, event.indicator_comment_column = indicator, column

	// The comments under the indicator's line stand between it and the
	// node: written as a head comment they would stand before the
	// indicator. A node takes the pending comments as its head comment
	// with its content token, which a block collection has none of: it
	// has taken those before its anchor or tag, after the comments
	// before an explicit key, which are its own, and left any others to
	// its first entry, with the comments read past its first token
	// behind them.
	head, own := event.head_comment, true

	if event.typ == yaml_SEQUENCE_START_EVENT && event.sequence_style() != yaml_FLOW_SEQUENCE_STYLE ||
		event.typ == yaml_MAPPING_START_EVENT && event.mapping_style() != yaml_FLOW_MAPPING_STYLE {
		if own = len(event.anchor)+len(event.tag) > 0; !own {
			if !bytes.HasPrefix(parser.head_comment, pending) {
				return true
			}

			head = pending
		} else if len(pending) == 0 || !bytes.HasSuffix(head, pending) {
			return true
		} else {
			head = pending
		}
	}

	if !bytes.HasPrefix(head, before) || len(head) > len(before) && len(before) > 0 && head[len(before)] != '\n' {
		return true
	}

	// With the break that joins them to the comments before the indicator.
	taken := len(head) - len(before)

	under := head[len(before):]
	if len(before) > 0 && len(under) > 0 {
		under = under[1:]
	}

	// The break that sets a head apart from its node says nothing here:
	// the node is written under the last comment.
	under = bytes.TrimSuffix(under, []byte{'\n'})

	if len(under) > 0 {
		event.indicator_comment = append(append(append([]byte{}, indicator...), '\n'), under...)
	}

	if own {
		kept := event.head_comment[:len(event.head_comment)-taken]
		if len(before) == 0 {
			// The break that joined them to an explicit key's comments.
			kept = bytes.TrimSuffix(kept, []byte{'\n'})
		}

		event.head_comment = kept

		return true
	}

	// The comments that stood before a value indicator are the
	// collection's own, written before the indicator: left to the first
	// entry they would be written under it, after those of its line.
	rest := bytes.TrimPrefix(parser.head_comment[len(pending):], []byte{'\n'})

	switch {
	case len(before) == 0:
	case len(event.head_comment) == 0:
		event.head_comment = before
	default:
		event.head_comment = append(append(event.head_comment, '\n'), before...)
	}

	parser.head_comment = append([]byte(nil), rest...)

	return true
}

// yaml_parser_take_indicator_comment_as_line gives event, a node that reads
// as nothing, the pending comment of the line of the indicator that
// introduces it: it has no later line, and the comment is its line's.
func yaml_parser_take_indicator_comment_as_line(parser *yaml_parser_t, event *yaml_event_t) {
	// A line comment is one line: the break that set it apart from the
	// comments under it is none of it.
	parser.indicator_comment = bytes.TrimSuffix(parser.indicator_comment, []byte{'\n'})

	switch {
	case len(parser.indicator_comment) == 0:
	case len(event.line_comment) > 0:
		event.line_comment = append(append(event.line_comment, ' '), parser.indicator_comment...)
	default:
		event.line_comment, event.line_comment_column = parser.indicator_comment, parser.indicator_column
	}

	parser.indicated, parser.indicator_comment, parser.indicator_head = false, nil, nil
}

func yaml_parser_parse_node_content(parser *yaml_parser_t, event *yaml_event_t, block, indentless_sequence bool) bool {
	token := peek_token(parser)
	if token == nil {
		return false
	}

	if token.typ == yaml_ALIAS_TOKEN {
		parser.state = parser.states[len(parser.states)-1]
		parser.states = parser.states[:len(parser.states)-1]
		*event = yaml_event_t{
			typ:        yaml_ALIAS_EVENT,
			start_mark: token.start_mark,
			end_mark:   token.end_mark,
			anchor:     token.value,
		}
		yaml_parser_set_event_comments(parser, event)
		skip_token(parser)

		return true
	}

	start_mark := token.start_mark
	end_mark := token.start_mark

	// The head comments pending here precede the node; the peeks past its
	// properties below may unfold the next token's behind them, which are
	// not this node's when it has no content token to take them with.
	prior_head_len := len(parser.head_comment)

	// The head comments pending before the properties: they stand above
	// their line.
	over_head_len := prior_head_len

	// The head comments pending before the line the properties end on: when
	// a tag and an anchor are on two lines, the comments between the two
	// stand before the comment on the second line.
	line_head_len := prior_head_len

	var (
		tag_token                      bool
		tag_handle, tag_suffix, anchor []byte
		tag_mark                       yaml_mark_t
	)

	switch token.typ {
	case yaml_ANCHOR_TOKEN:
		anchor = token.value
		start_mark = token.start_mark
		end_mark = token.end_mark

		skip_token(parser)

		token = peek_token(parser)
		if token == nil {
			return false
		}

		if token.typ == yaml_TAG_TOKEN {
			// A comment on a line of its own between the two properties
			// precedes the node's content as those before them do.
			prior_head_len = len(parser.head_comment)
			tag_token = true
			tag_handle = token.value
			tag_suffix = token.suffix
			tag_mark = token.start_mark
			end_mark = token.end_mark
			line_head_len = len(parser.head_comment)

			skip_token(parser)

			token = peek_token(parser)
			if token == nil {
				return false
			}
		}
	case yaml_TAG_TOKEN:
		tag_token = true
		tag_handle = token.value
		tag_suffix = token.suffix
		start_mark = token.start_mark
		tag_mark = token.start_mark
		end_mark = token.end_mark

		skip_token(parser)

		token = peek_token(parser)
		if token == nil {
			return false
		}

		if token.typ == yaml_ANCHOR_TOKEN {
			prior_head_len = len(parser.head_comment)
			anchor = token.value
			end_mark = token.end_mark
			line_head_len = len(parser.head_comment)

			skip_token(parser)

			token = peek_token(parser)
			if token == nil {
				return false
			}
		}
	}

	// The line the properties end on, where their line comment is; the
	// content branches below move end_mark to the content token.
	properties_line := end_mark.line

	var tag []byte

	if tag_token {
		if len(tag_handle) == 0 {
			tag = tag_suffix
		} else {
			for i := range parser.tag_directives {
				if bytes.Equal(parser.tag_directives[i].handle, tag_handle) {
					tag = append([]byte(nil), parser.tag_directives[i].prefix...)
					tag = append(tag, tag_suffix...)

					break
				}
			}

			if len(tag) == 0 {
				yaml_parser_set_parser_error_context(parser,
					"while parsing a node", start_mark,
					"found undefined tag handle", tag_mark)

				return false
			}
		}
	}

	implicit := len(tag) == 0

	if indentless_sequence && token.typ == yaml_BLOCK_ENTRY_TOKEN {
		end_mark = token.end_mark
		parser.state = yaml_PARSE_INDENTLESS_SEQUENCE_ENTRY_STATE
		parser.indentless_first = true

		*event = yaml_event_t{
			typ:        yaml_SEQUENCE_START_EVENT,
			start_mark: start_mark,
			end_mark:   end_mark,
			anchor:     anchor,
			tag:        tag,
			implicit:   implicit,
			style:      yaml_style_t(yaml_BLOCK_SEQUENCE_STYLE),
		}
		if parser.stem_comment != nil {
			event.head_comment = parser.stem_comment
			parser.stem_comment = nil
		}

		if tag_token || len(anchor) > 0 {
			yaml_parser_take_properties_comment(
				parser, event, start_mark.line, properties_line, token.start_mark.line, over_head_len, line_head_len,
			)
			yaml_parser_take_heads_over_properties(parser, event, over_head_len)
		}

		return true
	}

	if token.typ == yaml_SCALAR_TOKEN {
		var plain_implicit, quoted_implicit bool

		end_mark = token.end_mark
		if (len(tag) == 0 && token.style == yaml_PLAIN_SCALAR_STYLE) || (len(tag) == 1 && tag[0] == '!') {
			plain_implicit = true
		} else if len(tag) == 0 {
			quoted_implicit = true
		}

		parser.state = parser.states[len(parser.states)-1]
		parser.states = parser.states[:len(parser.states)-1]

		*event = yaml_event_t{
			typ:             yaml_SCALAR_EVENT,
			start_mark:      start_mark,
			end_mark:        end_mark,
			anchor:          anchor,
			tag:             tag,
			value:           token.value,
			implicit:        plain_implicit,
			quoted_implicit: quoted_implicit,
			style:           yaml_style_t(token.style),
		}

		if tag_token || len(anchor) > 0 {
			yaml_parser_take_properties_comment(
				parser, event, start_mark.line, properties_line, token.start_mark.line, over_head_len, line_head_len,
			)
		}

		yaml_parser_set_event_comments(parser, event)
		skip_token(parser)

		return true
	}

	if token.typ == yaml_FLOW_SEQUENCE_START_TOKEN {
		// [Go] Some of the events below can be merged as they differ only on style.
		end_mark = token.end_mark
		parser.state = yaml_PARSE_FLOW_SEQUENCE_FIRST_ENTRY_STATE
		*event = yaml_event_t{
			typ:        yaml_SEQUENCE_START_EVENT,
			start_mark: start_mark,
			end_mark:   end_mark,
			anchor:     anchor,
			tag:        tag,
			implicit:   implicit,
			style:      yaml_style_t(yaml_FLOW_SEQUENCE_STYLE),
		}

		if tag_token || len(anchor) > 0 {
			yaml_parser_take_properties_comment(
				parser, event, start_mark.line, properties_line, token.start_mark.line, over_head_len, line_head_len,
			)
		}

		yaml_parser_set_event_comments(parser, event)

		event.open_comment, event.open_comment_column = token.open_comment, token.open_comment_column

		return true
	}

	if token.typ == yaml_FLOW_MAPPING_START_TOKEN {
		end_mark = token.end_mark
		parser.state = yaml_PARSE_FLOW_MAPPING_FIRST_KEY_STATE
		*event = yaml_event_t{
			typ:        yaml_MAPPING_START_EVENT,
			start_mark: start_mark,
			end_mark:   end_mark,
			anchor:     anchor,
			tag:        tag,
			implicit:   implicit,
			style:      yaml_style_t(yaml_FLOW_MAPPING_STYLE),
		}

		if tag_token || len(anchor) > 0 {
			yaml_parser_take_properties_comment(
				parser, event, start_mark.line, properties_line, token.start_mark.line, over_head_len, line_head_len,
			)
		}

		yaml_parser_set_event_comments(parser, event)

		event.open_comment, event.open_comment_column = token.open_comment, token.open_comment_column

		return true
	}

	if block && token.typ == yaml_BLOCK_SEQUENCE_START_TOKEN {
		end_mark = token.end_mark
		parser.state = yaml_PARSE_BLOCK_SEQUENCE_FIRST_ENTRY_STATE

		*event = yaml_event_t{
			typ:        yaml_SEQUENCE_START_EVENT,
			start_mark: start_mark,
			end_mark:   end_mark,
			anchor:     anchor,
			tag:        tag,
			implicit:   implicit,
			style:      yaml_style_t(yaml_BLOCK_SEQUENCE_STYLE),
		}
		if parser.stem_comment != nil {
			event.head_comment = parser.stem_comment
			parser.stem_comment = nil
		}

		if tag_token || len(anchor) > 0 {
			yaml_parser_take_properties_comment(
				parser, event, start_mark.line, properties_line, token.start_mark.line, over_head_len, line_head_len,
			)
			yaml_parser_take_heads_over_properties(parser, event, over_head_len)
		}

		return true
	}

	if block && token.typ == yaml_BLOCK_MAPPING_START_TOKEN {
		end_mark = token.end_mark
		parser.state = yaml_PARSE_BLOCK_MAPPING_FIRST_KEY_STATE

		*event = yaml_event_t{
			typ:        yaml_MAPPING_START_EVENT,
			start_mark: start_mark,
			end_mark:   end_mark,
			anchor:     anchor,
			tag:        tag,
			implicit:   implicit,
			style:      yaml_style_t(yaml_BLOCK_MAPPING_STYLE),
		}
		if parser.stem_comment != nil {
			event.head_comment = parser.stem_comment
			parser.stem_comment = nil
		}

		if tag_token || len(anchor) > 0 {
			yaml_parser_take_properties_comment(
				parser, event, start_mark.line, properties_line, token.start_mark.line, over_head_len, line_head_len,
			)
			yaml_parser_take_heads_over_properties(parser, event, over_head_len)
		}

		return true
	}

	if len(anchor) > 0 || len(tag) > 0 {
		parser.state = parser.states[len(parser.states)-1]
		parser.states = parser.states[:len(parser.states)-1]

		*event = yaml_event_t{
			typ:             yaml_SCALAR_EVENT,
			start_mark:      start_mark,
			end_mark:        end_mark,
			anchor:          anchor,
			tag:             tag,
			implicit:        implicit,
			quoted_implicit: false,
			style:           yaml_style_t(yaml_PLAIN_SCALAR_STYLE),
		}

		// An empty node with properties has no content token to take its
		// comments with: the heads before it and the line comment after
		// its properties are its, as a scalar's would be. Left pending, the
		// head became the document's foot and the line comment the
		// enclosing mapping's, which is not written.
		yaml_parser_take_prior_head_comment(parser, event, prior_head_len)

		if !yaml_parser_closes_on(token, start_mark.line) &&
			(block || !yaml_parser_value_ends_on(parser, token, start_mark.line)) {
			yaml_parser_take_properties_line_comment(parser, event, true, start_mark.line)
		}

		// Properties on two lines are written back on one, which carries
		// one comment: the second line's follows the first line's on it.
		switch {
		case yaml_parser_closes_on(token, properties_line):
		case !block && yaml_parser_value_ends_on(parser, token, properties_line):
		case len(event.line_comment) == 0:
			yaml_parser_take_properties_line_comment(parser, event, true, properties_line)
		default:
			if second, _ := yaml_parser_take_first_line_comment(parser, properties_line); len(second) > 0 {
				event.line_comment = append(append(event.line_comment, ' '), second...)
			}
		}

		if !block {
			yaml_parser_take_empty_flow_node_foot(parser, event)

			// The comment on the line of the comma that ends it is its
			// own, as it is a scalar's: left pending, it went to the entry
			// after it, written past that entry.
			if len(event.line_comment) == 0 && token.typ == yaml_FLOW_ENTRY_TOKEN {
				yaml_parser_take_properties_line_comment(parser, event, true, token.start_mark.line)
			}
		}

		return true
	}

	context := "while parsing a flow node"
	if block {
		context = "while parsing a block node"
	}

	yaml_parser_set_parser_error_context(parser, context, start_mark,
		"did not find expected node content", token.start_mark)

	return false
}

// Parse the productions:
// block_sequence ::= BLOCK-SEQUENCE-START (BLOCK-ENTRY block_node?)* BLOCK-END
//
//	********************  *********** *             *********
func yaml_parser_parse_block_sequence_entry(parser *yaml_parser_t, event *yaml_event_t, first bool) bool {
	if first {
		token := peek_token(parser)
		if token == nil {
			return false
		}

		parser.marks = append(parser.marks, token.start_mark)
		skip_token(parser)
	}

	token := peek_token(parser)
	if token == nil {
		return false
	}

	yaml_parser_first_entry_foot_is_head(parser, first, token)

	// As at a mapping key: a foot pending at a later entry and stamped
	// before it is the prior entry's, and goes to it as a tail; left
	// pending it drifted to the document's end.
	if !first && token.typ == yaml_BLOCK_ENTRY_TOKEN {
		if prior := yaml_parser_take_prior_foot_comment(parser, token.start_mark.index); len(prior) > 0 {
			*event = yaml_event_t{
				typ:          yaml_TAIL_COMMENT_EVENT,
				start_mark:   token.start_mark,
				end_mark:     token.end_mark,
				foot_comment: prior,
			}

			return true
		}
	}

	if token.typ == yaml_BLOCK_ENTRY_TOKEN {
		mark := token.end_mark
		prior_head_len := len(parser.head_comment)
		skip_token(parser)
		yaml_parser_split_stem_comment(parser, prior_head_len, false)

		token = peek_token(parser)
		if token == nil {
			return false
		}

		if token.typ != yaml_BLOCK_ENTRY_TOKEN && token.typ != yaml_BLOCK_END_TOKEN {
			parser.states = append(parser.states, yaml_PARSE_BLOCK_SEQUENCE_ENTRY_STATE)
			return yaml_parser_parse_node(parser, event, true, false)
		} else {
			parser.state = yaml_PARSE_BLOCK_SEQUENCE_ENTRY_STATE
			if !yaml_parser_process_empty_scalar(parser, event, mark) {
				return false
			}

			// The comments before the entry head it, as they head an entry
			// with a node; left pending they would be the document's foot.
			// The peek above may have unfolded the next token's comments
			// behind them, which stay pending.
			yaml_parser_take_prior_head_comment(parser, event, prior_head_len)
			yaml_parser_take_properties_line_comment(parser, event, true, mark.line)
			yaml_parser_take_indicator_comment_as_line(parser, event)

			return true
		}
	}

	if token.typ == yaml_BLOCK_END_TOKEN {
		dashes := parser.marks[len(parser.marks)-1].column

		parser.state = parser.states[len(parser.states)-1]
		parser.states = parser.states[:len(parser.states)-1]
		parser.marks = parser.marks[:len(parser.marks)-1]

		*event = yaml_event_t{
			typ:        yaml_SEQUENCE_END_EVENT,
			start_mark: token.start_mark,
			end_mark:   token.end_mark,
		}

		// A foot pending at the end that starts at or past the dashes'
		// column is the last entry's, as a mapping's end takes the last
		// key's; the decoder hands it down. One dedented below the dashes
		// is the enclosing collection's, at its column, and stays pending
		// for it: taken here it moved to the entry on the next pass.
		event.foot_comment = yaml_parser_take_foot_where(parser, func(m yaml_foot_mark_t) bool {
			return m.column-1 >= dashes
		})

		// The line comment pending at the end is that of the indicator
		// that ends the sequence, a key's value indicator: it is the
		// key's, as a mapping's end takes it, and not the value's.
		if yaml_parser_ends_last(parser) {
			event.line_comment, event.line_comment_column = parser.line_comment, parser.line_comment_column
			parser.line_comment, parser.line_comment_column = nil, 0
			parser.line_comment_lines, parser.line_comment_columns = nil, nil
		}

		skip_token(parser)

		return true
	}

	context_mark := parser.marks[len(parser.marks)-1]
	parser.marks = parser.marks[:len(parser.marks)-1]

	return yaml_parser_set_parser_error_context(parser,
		"while parsing a block collection", context_mark,
		"did not find expected '-' indicator", token.start_mark)
}

// Parse the productions:
// indentless_sequence  ::= (BLOCK-ENTRY block_node?)+
//
//	*********** *
func yaml_parser_parse_indentless_sequence_entry(parser *yaml_parser_t, event *yaml_event_t) bool {
	token := peek_token(parser)
	if token == nil {
		return false
	}

	first := parser.indentless_first
	parser.indentless_first = false

	// As in a block sequence: a foot pending at a later entry and stamped
	// before it is the prior entry's.
	if !first && token.typ == yaml_BLOCK_ENTRY_TOKEN {
		if prior := yaml_parser_take_prior_foot_comment(parser, token.start_mark.index); len(prior) > 0 {
			*event = yaml_event_t{
				typ:          yaml_TAIL_COMMENT_EVENT,
				start_mark:   token.start_mark,
				end_mark:     token.end_mark,
				foot_comment: prior,
			}

			return true
		}
	}

	if token.typ == yaml_BLOCK_ENTRY_TOKEN {
		mark := token.end_mark
		prior_head_len := len(parser.head_comment)
		skip_token(parser)
		yaml_parser_split_stem_comment(parser, prior_head_len, false)

		token = peek_token(parser)
		if token == nil {
			return false
		}

		if token.typ != yaml_BLOCK_ENTRY_TOKEN &&
			token.typ != yaml_KEY_TOKEN &&
			token.typ != yaml_VALUE_TOKEN &&
			token.typ != yaml_BLOCK_END_TOKEN {
			parser.states = append(parser.states, yaml_PARSE_INDENTLESS_SEQUENCE_ENTRY_STATE)
			return yaml_parser_parse_node(parser, event, true, false)
		}

		parser.state = yaml_PARSE_INDENTLESS_SEQUENCE_ENTRY_STATE

		if !yaml_parser_process_empty_scalar(parser, event, mark) {
			return false
		}

		// As in a block sequence: the comments before the entry head it,
		// where left pending they were lost with the enclosing mapping's
		// end.
		yaml_parser_take_prior_head_comment(parser, event, prior_head_len)
		yaml_parser_take_properties_line_comment(parser, event, true, mark.line)
		yaml_parser_take_indicator_comment_as_line(parser, event)

		return true
	}

	parser.state = parser.states[len(parser.states)-1]
	parser.states = parser.states[:len(parser.states)-1]

	*event = yaml_event_t{
		typ:        yaml_SEQUENCE_END_EVENT,
		start_mark: token.start_mark,
		end_mark:   token.start_mark, // [Go] Shouldn't this be token.end_mark?
	}

	return true
}

// Split stem comment from head comment.
//
// When a sequence or map is found under a sequence entry, the former head comment
// is assigned to the underlying sequence or map as a whole, not the individual
// sequence or map entry as would be expected otherwise. To handle this case the
// previous head comment is moved aside as the stem comment.
//
// After a `?`, indentless says a sequence may start with no token of its
// own, at its first dash: after a dash that token is the next entry.
func yaml_parser_split_stem_comment(parser *yaml_parser_t, stem_len int, indentless bool) bool {
	if stem_len == 0 {
		return false
	}

	token := peek_token(parser)
	if token == nil || token.typ != yaml_BLOCK_SEQUENCE_START_TOKEN && token.typ != yaml_BLOCK_MAPPING_START_TOKEN &&
		(!indentless || token.typ != yaml_BLOCK_ENTRY_TOKEN) {
		return false
	}

	// They are the comments before the indicator, if it has a mark: none
	// of them is pending before it any more.
	parser.indicator_head = nil

	parser.stem_comment = parser.head_comment[:stem_len]
	if len(parser.head_comment) == stem_len {
		parser.head_comment = nil
	} else {
		// Copy suffix to prevent very strange bugs if someone ever appends
		// further bytes to the prefix in the stem_comment slice above.
		parser.head_comment = append([]byte(nil), parser.head_comment[stem_len+1:]...)
	}

	return true
}

// Parse the productions:
// block_mapping        ::= BLOCK-MAPPING_START
//
//	*******************
//	((KEY block_node_or_indentless_sequence?)?
//	  *** *
//	(VALUE block_node_or_indentless_sequence?)?)*
//
//	BLOCK-END
//	*********
func yaml_parser_parse_block_mapping_key(parser *yaml_parser_t, event *yaml_event_t, first bool) bool {
	if first {
		token := peek_token(parser)
		if token == nil {
			return false
		}

		parser.marks = append(parser.marks, token.start_mark)
		skip_token(parser)
	}

	token := peek_token(parser)
	if token == nil {
		return false
	}

	yaml_parser_first_entry_foot_is_head(parser, first, token)

	// A foot comment pending at a key and stamped before it is the prior
	// entry's: the comment after the prior value, dedented or on its foot
	// line, unfolded with this key's token. It goes to that entry as a tail,
	// where attached to this key the decoder had to move it back, and moved
	// the key's own foot with it, the one after an explicit key with no
	// value. A foot stamped with this key's own token, the comment on the
	// line after a bare `?`, stays the key's.
	if !first && token.typ == yaml_KEY_TOKEN {
		if prior := yaml_parser_take_prior_foot_comment(parser, token.start_mark.index); len(prior) > 0 {
			parser.tail_comment = prior
		}
	}

	// [Go] A tail comment was left from the prior mapping value processed. Emit an event
	//      as it needs to be processed with that value and not the following key.
	if len(parser.tail_comment) > 0 {
		*event = yaml_event_t{
			typ:          yaml_TAIL_COMMENT_EVENT,
			start_mark:   token.start_mark,
			end_mark:     token.end_mark,
			foot_comment: parser.tail_comment,
		}
		parser.tail_comment = nil

		return true
	}

	switch token.typ {
	case yaml_KEY_TOKEN:
		mark := token.end_mark
		key_line := token.start_mark.line
		prior_head_len := len(parser.head_comment)

		skip_token(parser)

		// The comments before an explicit key that is a block collection
		// head the collection, above its `?`: left pending they went to
		// its first entry, written after the `?`.
		yaml_parser_split_stem_comment(parser, prior_head_len, true)

		token = peek_token(parser)
		if token == nil {
			return false
		}

		if token.typ != yaml_KEY_TOKEN &&
			token.typ != yaml_VALUE_TOKEN &&
			token.typ != yaml_BLOCK_END_TOKEN {
			parser.states = append(parser.states, yaml_PARSE_BLOCK_MAPPING_VALUE_STATE)

			return yaml_parser_parse_node(parser, event, true, true)
		}

		parser.state = yaml_PARSE_BLOCK_MAPPING_VALUE_STATE

		if !yaml_parser_process_empty_scalar(parser, event, mark) {
			return false
		}

		// The comments before an explicit null key head it, as they head
		// a key with a node, and the line comment on its own line is its;
		// left pending they were lost with the mapping's end, or written
		// into the next document.
		yaml_parser_take_prior_head_comment(parser, event, prior_head_len)
		yaml_parser_take_properties_line_comment(parser, event, true, key_line)
		yaml_parser_take_indicator_comment_as_line(parser, event)

		return true
	case yaml_BLOCK_END_TOKEN:
		parser.state = parser.states[len(parser.states)-1]
		parser.states = parser.states[:len(parser.states)-1]
		parser.marks = parser.marks[:len(parser.marks)-1]
		*event = yaml_event_t{
			typ:        yaml_MAPPING_END_EVENT,
			start_mark: token.start_mark,
			end_mark:   token.end_mark,
		}

		// As at a sequence's end: the line comment of the indicator that
		// ends several collections is the outermost one's, the key's.
		line, column, lines := parser.line_comment, parser.line_comment_column, parser.line_comment_lines

		columns := parser.line_comment_columns
		if !yaml_parser_ends_last(parser) {
			parser.line_comment, parser.line_comment_column = nil, 0
		}

		yaml_parser_set_event_comments(parser, event)

		if !yaml_parser_ends_last(parser) {
			parser.line_comment, parser.line_comment_column, parser.line_comment_lines = line, column, lines
			parser.line_comment_columns = columns
		}

		skip_token(parser)

		return true
	}

	context_mark := parser.marks[len(parser.marks)-1]
	parser.marks = parser.marks[:len(parser.marks)-1]

	return yaml_parser_set_parser_error_context(parser,
		"while parsing a block mapping", context_mark,
		"did not find expected key", token.start_mark)
}

// Parse the productions:
// block_mapping        ::= BLOCK-MAPPING_START
//
//	((KEY block_node_or_indentless_sequence?)?
//
//	(VALUE block_node_or_indentless_sequence?)?)*
//	 ***** *
//	BLOCK-END
func yaml_parser_parse_block_mapping_value(parser *yaml_parser_t, event *yaml_event_t) bool {
	token := peek_token(parser)
	if token == nil {
		return false
	}

	if token.typ == yaml_VALUE_TOKEN {
		mark := token.end_mark
		index := token.start_mark.index
		prior_head_len := len(parser.head_comment)

		skip_token(parser)

		token = peek_token(parser)
		if token == nil {
			return false
		}

		if token.typ != yaml_KEY_TOKEN &&
			token.typ != yaml_VALUE_TOKEN &&
			token.typ != yaml_BLOCK_END_TOKEN {
			before := yaml_parser_take_indicator_head(parser, prior_head_len)

			parser.states = append(parser.states, yaml_PARSE_BLOCK_MAPPING_KEY_STATE)

			if !yaml_parser_parse_node(parser, event, true, true) {
				return false
			}

			event.indicator_head_comment = before

			return true
		}

		parser.state = yaml_PARSE_BLOCK_MAPPING_KEY_STATE

		if !yaml_parser_process_empty_scalar(parser, event, mark) {
			return false
		}

		yaml_parser_take_comments_before_indicator(parser, event, index, prior_head_len)
		yaml_parser_take_indicator_comment_as_line(parser, event)

		return true
	}

	parser.state = yaml_PARSE_BLOCK_MAPPING_KEY_STATE

	return yaml_parser_process_empty_scalar(parser, event, token.start_mark)
}

// Parse the productions:
// flow_sequence        ::= FLOW-SEQUENCE-START
//
//	*******************
//	(flow_sequence_entry FLOW-ENTRY)*
//	 *                   **********
//	flow_sequence_entry?
//	*
//	FLOW-SEQUENCE-END
//	*****************
//
// flow_sequence_entry  ::= flow_node | KEY flow_node? (VALUE flow_node?)?
//
//	*
func yaml_parser_parse_flow_sequence_entry(parser *yaml_parser_t, event *yaml_event_t, first bool) bool {
	if first {
		token := peek_token(parser)
		if token == nil {
			return false
		}

		parser.marks = append(parser.marks, token.start_mark)
		skip_token(parser)
	}

	token := peek_token(parser)
	if token == nil {
		return false
	}

	if token.typ != yaml_FLOW_SEQUENCE_END_TOKEN {
		if !first {
			if token.typ == yaml_FLOW_ENTRY_TOKEN {
				skip_token(parser)

				token = peek_token(parser)
				if token == nil {
					return false
				}
			} else {
				context_mark := parser.marks[len(parser.marks)-1]
				parser.marks = parser.marks[:len(parser.marks)-1]

				return yaml_parser_set_parser_error_context(parser,
					"while parsing a flow sequence", context_mark,
					"did not find expected ',' or ']'", token.start_mark)
			}
		}

		// A pair opens with its key indicator or, its key being empty, with
		// its value indicator, which stays for the state that reads values.
		if token.typ == yaml_KEY_TOKEN || token.typ == yaml_VALUE_TOKEN {
			parser.state = yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_KEY_STATE
			*event = yaml_event_t{
				typ:        yaml_MAPPING_START_EVENT,
				start_mark: token.start_mark,
				end_mark:   token.end_mark,
				implicit:   true,
				style:      yaml_style_t(yaml_FLOW_MAPPING_STYLE),
			}

			// The comments before the pair are the pair's: left to its
			// key, they are written inside the braces the pair is written
			// in, after the brace.
			event.head_comment, parser.head_comment = parser.head_comment, nil

			// A pair its value indicator opens has no key indicator, and no
			// line of one for its empty key to take the comment of.
			parser.key_line = -1

			if token.typ == yaml_KEY_TOKEN {
				parser.key_line = token.start_mark.line
				skip_token(parser)
			}

			return true
		} else if token.typ != yaml_FLOW_SEQUENCE_END_TOKEN {
			parser.states = append(parser.states, yaml_PARSE_FLOW_SEQUENCE_ENTRY_STATE)
			return yaml_parser_parse_node(parser, event, false, false)
		}
	}

	parser.state = parser.states[len(parser.states)-1]
	parser.states = parser.states[:len(parser.states)-1]
	parser.marks = parser.marks[:len(parser.marks)-1]

	*event = yaml_event_t{
		typ:        yaml_SEQUENCE_END_EVENT,
		start_mark: token.start_mark,
		end_mark:   token.end_mark,
	}
	yaml_parser_set_flow_end_comments(parser, event, token.start_mark.line)

	skip_token(parser)

	return true
}

// Parse the productions:
// flow_sequence_entry  ::= flow_node | KEY flow_node? (VALUE flow_node?)?
//
//	*** *
func yaml_parser_parse_flow_sequence_entry_mapping_key(parser *yaml_parser_t, event *yaml_event_t) bool {
	token := peek_token(parser)
	if token == nil {
		return false
	}

	if token.typ != yaml_VALUE_TOKEN &&
		token.typ != yaml_FLOW_ENTRY_TOKEN &&
		token.typ != yaml_FLOW_SEQUENCE_END_TOKEN {
		parser.states = append(parser.states, yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_VALUE_STATE)
		return yaml_parser_parse_node(parser, event, false, false)
	}

	// The key is empty. The token that says so, the value indicator or the
	// entry's end, is not the key's to take: skipped here, `[? : x]` lost
	// its indicator and `[? ]` its bracket.
	parser.state = yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_VALUE_STATE

	// The comments before the pair went to the mapping that holds it.
	return yaml_parser_process_empty_flow_key(parser, event, token, 0)
}

// yaml_parser_process_empty_flow_key generates the empty key after a key
// indicator of a flow collection, token following it. The key is the
// entry's first node: the head comments pending before the indicator, the
// first prior_head_len bytes, are its, as in a block mapping, and the
// comment on the indicator's line is its line comment. Left pending, the
// head went to the value, written after the indicator or the entry, and
// the line comment past the collection's closing bracket.
func yaml_parser_process_empty_flow_key(
	parser *yaml_parser_t,
	event *yaml_event_t,
	token *yaml_token_t,
	prior_head_len int,
) bool {
	if !yaml_parser_process_empty_scalar(parser, event, token.start_mark) {
		return false
	}

	yaml_parser_take_prior_head_comment(parser, event, prior_head_len)

	if !yaml_parser_closes_on(token, parser.key_line) && !yaml_parser_value_ends_on(parser, token, parser.key_line) {
		yaml_parser_take_properties_line_comment(parser, event, true, parser.key_line)
	}

	// The comment of the question mark's line is the key's own line's: it
	// has no later line.
	yaml_parser_take_indicator_comment_as_line(parser, event)

	return true
}

// yaml_parser_value_ends_on is whether token, the one after an empty key of
// a flow collection, is a value indicator on line with another token after
// it on that line: the comment at the end of the line stands after that
// one, the comma that ends the entry, and is not the key's.
func yaml_parser_value_ends_on(parser *yaml_parser_t, token *yaml_token_t, line int) bool {
	if token.typ != yaml_VALUE_TOKEN || token.start_mark.line != line {
		return false
	}

	// A comment is read after the token before it: with one pending on
	// line, every token of the line is in the queue.
	next := parser.tokens_head + 1

	return next < len(parser.tokens) && parser.tokens[next].start_mark.line == line
}

// yaml_parser_closes_on is whether token, the one after an empty node, is
// a closing bracket on line: the comment at the end of that line stands
// after the bracket and is the collection's, not the node's.
func yaml_parser_closes_on(token *yaml_token_t, line int) bool {
	return (token.typ == yaml_FLOW_SEQUENCE_END_TOKEN || token.typ == yaml_FLOW_MAPPING_END_TOKEN) &&
		token.start_mark.line == line
}

// Parse the productions:
// flow_sequence_entry  ::= flow_node | KEY flow_node? (VALUE flow_node?)?
//
//	***** *
func yaml_parser_parse_flow_sequence_entry_mapping_value(parser *yaml_parser_t, event *yaml_event_t) bool {
	token := peek_token(parser)
	if token == nil {
		return false
	}

	index, prior_head_len := 0, 0

	if token.typ == yaml_VALUE_TOKEN {
		index, prior_head_len = token.start_mark.index, len(parser.head_comment)

		skip_token(parser)

		token = peek_token(parser)
		if token == nil {
			return false
		}

		if token.typ != yaml_FLOW_ENTRY_TOKEN && token.typ != yaml_FLOW_SEQUENCE_END_TOKEN {
			before := yaml_parser_take_indicator_head(parser, prior_head_len)

			parser.states = append(parser.states, yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_END_STATE)

			if !yaml_parser_parse_node(parser, event, false, false) {
				return false
			}

			event.indicator_head_comment = before

			return true
		}
	}

	parser.state = yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_END_STATE

	return yaml_parser_process_empty_flow_value(parser, event, token, index, prior_head_len)
}

// Parse the productions:
// flow_sequence_entry  ::= flow_node | KEY flow_node? (VALUE flow_node?)?
//
//	*
func yaml_parser_parse_flow_sequence_entry_mapping_end(parser *yaml_parser_t, event *yaml_event_t) bool {
	token := peek_token(parser)
	if token == nil {
		return false
	}

	parser.state = yaml_PARSE_FLOW_SEQUENCE_ENTRY_STATE
	*event = yaml_event_t{
		typ:        yaml_MAPPING_END_EVENT,
		start_mark: token.start_mark,
		end_mark:   token.start_mark, // [Go] Shouldn't this be end_mark?

		line_comment:        parser.pair_line_comment,
		line_comment_column: parser.pair_line_comment_column,
		foot_comment:        parser.pair_foot_comment,
	}

	parser.pair_line_comment, parser.pair_line_comment_column, parser.pair_foot_comment = nil, 0, nil

	return true
}

// Parse the productions:
// flow_mapping         ::= FLOW-MAPPING-START
//
//	******************
//	(flow_mapping_entry FLOW-ENTRY)*
//	 *                  **********
//	flow_mapping_entry?
//	******************
//	FLOW-MAPPING-END
//	****************
//
// flow_mapping_entry   ::= flow_node | KEY flow_node? (VALUE flow_node?)?
//   - *** *
func yaml_parser_parse_flow_mapping_key(parser *yaml_parser_t, event *yaml_event_t, first bool) bool {
	if first {
		token := peek_token(parser)
		parser.marks = append(parser.marks, token.start_mark)
		skip_token(parser)
	}

	token := peek_token(parser)
	if token == nil {
		return false
	}

	if token.typ != yaml_FLOW_MAPPING_END_TOKEN {
		if !first {
			if token.typ == yaml_FLOW_ENTRY_TOKEN {
				skip_token(parser)

				token = peek_token(parser)
				if token == nil {
					return false
				}
			} else {
				context_mark := parser.marks[len(parser.marks)-1]
				parser.marks = parser.marks[:len(parser.marks)-1]

				return yaml_parser_set_parser_error_context(parser,
					"while parsing a flow mapping", context_mark,
					"did not find expected ',' or '}'", token.start_mark)
			}
		}

		// A value indicator where a key would start: the key is empty.
		if token.typ == yaml_VALUE_TOKEN {
			parser.state = yaml_PARSE_FLOW_MAPPING_VALUE_STATE
			return yaml_parser_process_empty_scalar(parser, event, token.start_mark)
		}

		if token.typ == yaml_KEY_TOKEN {
			parser.key_line = token.start_mark.line
			prior_head_len := len(parser.head_comment)

			skip_token(parser)

			token = peek_token(parser)
			if token == nil {
				return false
			}

			if token.typ != yaml_VALUE_TOKEN &&
				token.typ != yaml_FLOW_ENTRY_TOKEN &&
				token.typ != yaml_FLOW_MAPPING_END_TOKEN {
				parser.states = append(parser.states, yaml_PARSE_FLOW_MAPPING_VALUE_STATE)
				return yaml_parser_parse_node(parser, event, false, false)
			}

			parser.state = yaml_PARSE_FLOW_MAPPING_VALUE_STATE

			return yaml_parser_process_empty_flow_key(parser, event, token, prior_head_len)
		} else if token.typ != yaml_FLOW_MAPPING_END_TOKEN {
			parser.states = append(parser.states, yaml_PARSE_FLOW_MAPPING_EMPTY_VALUE_STATE)
			return yaml_parser_parse_node(parser, event, false, false)
		}
	}

	parser.state = parser.states[len(parser.states)-1]
	parser.states = parser.states[:len(parser.states)-1]
	parser.marks = parser.marks[:len(parser.marks)-1]
	*event = yaml_event_t{
		typ:        yaml_MAPPING_END_EVENT,
		start_mark: token.start_mark,
		end_mark:   token.end_mark,
	}
	yaml_parser_set_flow_end_comments(parser, event, token.start_mark.line)
	skip_token(parser)

	return true
}

// Parse the productions:
// flow_mapping_entry   ::= flow_node | KEY flow_node? (VALUE flow_node?)?
//   - ***** *
func yaml_parser_parse_flow_mapping_value(parser *yaml_parser_t, event *yaml_event_t, empty bool) bool {
	token := peek_token(parser)
	if token == nil {
		return false
	}

	// A key that no KEY token announced has a value all the same when a
	// value indicator follows it: on a later line than the key, or after a
	// key of several lines, the indicator makes no simple key of it.
	if empty && token.typ != yaml_VALUE_TOKEN {
		parser.state = yaml_PARSE_FLOW_MAPPING_KEY_STATE
		return yaml_parser_process_empty_scalar(parser, event, token.start_mark)
	}

	index, prior_head_len := 0, 0

	if token.typ == yaml_VALUE_TOKEN {
		index, prior_head_len = token.start_mark.index, len(parser.head_comment)

		skip_token(parser)

		token = peek_token(parser)
		if token == nil {
			return false
		}

		if token.typ != yaml_FLOW_ENTRY_TOKEN && token.typ != yaml_FLOW_MAPPING_END_TOKEN {
			before := yaml_parser_take_indicator_head(parser, prior_head_len)

			parser.states = append(parser.states, yaml_PARSE_FLOW_MAPPING_KEY_STATE)

			if !yaml_parser_parse_node(parser, event, false, false) {
				return false
			}

			event.indicator_head_comment = before

			return true
		}
	}

	parser.state = yaml_PARSE_FLOW_MAPPING_KEY_STATE

	return yaml_parser_process_empty_flow_value(parser, event, token, index, prior_head_len)
}

// Generate an empty scalar event.
func yaml_parser_process_empty_scalar(parser *yaml_parser_t, event *yaml_event_t, mark yaml_mark_t) bool {
	*event = yaml_event_t{
		typ:        yaml_SCALAR_EVENT,
		start_mark: mark,
		end_mark:   mark,
		value:      nil, // Empty
		implicit:   true,
		style:      yaml_style_t(yaml_PLAIN_SCALAR_STYLE),
	}

	return true
}

// Generate an empty scalar event for the value of a flow collection's pair,
// with the foot of the pair: token follows the pair. The comments before
// the pair's value indicator, at index, come first.
func yaml_parser_process_empty_flow_value(
	parser *yaml_parser_t, event *yaml_event_t, token *yaml_token_t, index, prior_head_len int,
) bool {
	if !yaml_parser_process_empty_scalar(parser, event, token.start_mark) {
		return false
	}

	// The comment of a value indicator that starts its line is the empty
	// value's line comment. The line comments still pending stand after
	// it: the closing bracket's, on a later line.
	yaml_parser_take_indicator_comment_as_line(parser, event)

	// So is the comment on the line of the comma that ends it: left
	// pending, it went to the next entry, written after that one.
	if len(event.line_comment) == 0 && token.typ == yaml_FLOW_ENTRY_TOKEN {
		yaml_parser_take_properties_line_comment(parser, event, true, token.start_mark.line)
	}

	// With no value indicator there is no such place.
	if index > 0 {
		yaml_parser_take_comments_before_indicator(parser, event, index, prior_head_len)
	}

	first := -1
	if len(parser.foot_comment_marks) > 0 {
		first = parser.foot_comment_marks[0].line
	}

	if after := yaml_parser_take_prior_foot_comment(parser, parser.skipped_index+1); len(after) > 0 {
		parser.taken_foot_line = first

		if len(event.foot_comment) > 0 {
			parser.taken_foot_offset = len(event.foot_comment) + 1
			event.foot_comment = append(append(event.foot_comment, '\n'), after...)
		} else {
			event.foot_comment = after
		}
	}

	return true
}

// yaml_parser_take_indicator_head takes the comments that were pending
// when a value indicator was met, the first prior_head_len bytes of the head
// comments: they stand on lines of their own between the key and the
// indicator, which starts its line, and are the value's, apart from its
// head comment, which stands after the indicator.
func yaml_parser_take_indicator_head(parser *yaml_parser_t, prior_head_len int) []byte {
	if prior_head_len == 0 {
		return nil
	}

	before := append([]byte(nil), parser.head_comment[:prior_head_len]...)

	if prior_head_len < len(parser.head_comment) {
		parser.head_comment = append([]byte(nil), parser.head_comment[prior_head_len+1:]...)
	} else {
		parser.head_comment = nil
	}

	// So they are no part of the comments before the indicator's own.
	if rest, found := bytes.CutPrefix(parser.indicator_head, before); found {
		parser.indicator_head = bytes.TrimPrefix(rest, []byte{'\n'})
	}

	return before
}

// yaml_parser_take_comments_before_indicator gives event, an empty value,
// the comments between its key and its value indicator, at index: the foot
// comments pending that are stamped before the indicator, then the first
// prior_head_len bytes of the head comments, an empty line between two of
// them kept. An empty value takes no pending comment: they went to the next
// key or were lost with the mapping's end.
func yaml_parser_take_comments_before_indicator(
	parser *yaml_parser_t, event *yaml_event_t, index, prior_head_len int,
) {
	before := yaml_parser_take_prior_foot_comment(parser, index)

	// An empty line that ends the pending foot stands between the two.
	empty := false

	for line := range bytes.SplitSeq(yaml_parser_take_indicator_head(parser, prior_head_len), []byte{'\n'}) {
		if len(line) == 0 {
			empty = len(before) > 0

			continue
		}

		if empty {
			before = append(before, '\n')
			empty = false
		}

		if len(before) > 0 {
			before = append(before, '\n')
		}

		before = append(before, line...)
	}

	event.indicator_head_comment = before
}

var default_tag_directives = []yaml_tag_directive_t{
	{[]byte("!"), []byte("!")},
	{[]byte("!!"), []byte("tag:yaml.org,2002:")},
}

// Parse directives.
func yaml_parser_process_directives(parser *yaml_parser_t, directives_ref *[]yaml_directive_t) bool {
	var (
		version_directive *yaml_version_directive_t
		directives        []yaml_directive_t
	)

	token := peek_token(parser)
	if token == nil {
		return false
	}

	for token.directive() {
		switch token.typ {
		case yaml_VERSION_DIRECTIVE_TOKEN:
			if version_directive != nil {
				yaml_parser_set_parser_error(parser,
					"found duplicate %YAML directive", token.start_mark)

				return false
			}

			// A minor version above this parser's is read as this one's
			// (YAML 1.2.2, 6.8.1); another major version is another
			// language, and so is 1.0.
			if token.major != 1 || token.minor < 1 {
				yaml_parser_set_parser_error(parser,
					"found incompatible YAML document", token.start_mark)

				return false
			}

			version_directive = &yaml_version_directive_t{
				major: token.major,
				minor: token.minor,
			}
			directives = append(directives, yaml_directive_t{version: version_directive})
		case yaml_TAG_DIRECTIVE_TOKEN:
			value := yaml_tag_directive_t{
				handle: token.value,
				prefix: token.prefix,
			}
			if !yaml_parser_append_tag_directive(parser, value, false, token.start_mark) {
				return false
			}

			directives = append(directives, yaml_directive_t{tag: value})
		case yaml_RESERVED_DIRECTIVE_TOKEN:
			directives = append(directives, yaml_directive_t{name: token.value, parameters: token.parameters})
		}

		// The comments unfolded up to a directive's token are the ones
		// over its line and the one on it: they are the directive's, and
		// left pending they would all be read as the document's head.
		directive := &directives[len(directives)-1]
		directive.head_comment = parser.head_comment
		directive.line_comment = parser.line_comment
		directive.line_comment_column = parser.line_comment_column
		parser.head_comment = nil
		parser.line_comment = nil
		parser.line_comment_column = 0
		parser.line_comment_lines = nil
		parser.line_comment_columns = nil

		skip_token(parser)

		token = peek_token(parser)
		if token == nil {
			return false
		}
	}

	for i := range default_tag_directives {
		if !yaml_parser_append_tag_directive(parser, default_tag_directives[i], true, token.start_mark) {
			return false
		}
	}

	if directives_ref != nil {
		*directives_ref = directives
	}

	return true
}

// Append a tag directive to the directives stack.
func yaml_parser_append_tag_directive(
	parser *yaml_parser_t,
	value yaml_tag_directive_t,
	allow_duplicates bool,
	mark yaml_mark_t,
) bool {
	for i := range parser.tag_directives {
		if bytes.Equal(value.handle, parser.tag_directives[i].handle) {
			if allow_duplicates {
				return true
			}

			return yaml_parser_set_parser_error(parser, "found duplicate %TAG directive", mark)
		}
	}

	// [Go] I suspect the copy is unnecessary. This was likely done
	// because there was no way to track ownership of the data.
	value_copy := yaml_tag_directive_t{
		handle: make([]byte, len(value.handle)),
		prefix: make([]byte, len(value.prefix)),
	}
	copy(value_copy.handle, value.handle)
	copy(value_copy.prefix, value.prefix)
	parser.tag_directives = append(parser.tag_directives, value_copy)

	return true
}
