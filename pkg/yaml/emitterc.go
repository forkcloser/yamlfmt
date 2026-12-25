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
	"math"
	"strconv"
)

// Flush the buffer if needed.
func flush(emitter *yaml_emitter_t) bool {
	if emitter.buffer_pos+5 >= len(emitter.buffer) {
		return yaml_emitter_flush(emitter)
	}

	return true
}

// Put a character to the output buffer.
func put(emitter *yaml_emitter_t, value byte) bool {
	if emitter.buffer_pos+5 >= len(emitter.buffer) && !yaml_emitter_flush(emitter) {
		return false
	}

	emitter.buffer[emitter.buffer_pos] = value
	emitter.buffer_pos++
	emitter.column++

	return true
}

// Put a line break to the output buffer.
func put_break(emitter *yaml_emitter_t) bool {
	// With retained lines, a break on a line that holds nothing would be
	// an empty line of the emitter's own.
	if emitter.retain_lines && emitter.column == 0 && !emitter.own_break {
		return true
	}

	if emitter.buffer_pos+5 >= len(emitter.buffer) && !yaml_emitter_flush(emitter) {
		return false
	}

	switch emitter.line_break {
	case yaml_CR_BREAK:
		emitter.buffer[emitter.buffer_pos] = '\r'
		emitter.buffer_pos += 1
	case yaml_LN_BREAK:
		emitter.buffer[emitter.buffer_pos] = '\n'
		emitter.buffer_pos += 1
	case yaml_CRLN_BREAK:
		emitter.buffer[emitter.buffer_pos+0] = '\r'
		emitter.buffer[emitter.buffer_pos+1] = '\n'
		emitter.buffer_pos += 2
	default:
		panic("unknown line break setting")
	}

	if emitter.column == 0 {
		emitter.space_above = true
	}

	emitter.column = 0
	emitter.line++
	// [Go] Do this here and below and drop from everywhere else (see commented lines).
	emitter.indention = true

	return true
}

// Copy a character from a string into buffer.
func write(emitter *yaml_emitter_t, s []byte, i *int) bool {
	if emitter.buffer_pos+5 >= len(emitter.buffer) && !yaml_emitter_flush(emitter) {
		return false
	}

	p := emitter.buffer_pos

	w := width(s[*i])
	switch w {
	case 4:
		emitter.buffer[p+3] = s[*i+3]
		fallthrough
	case 3:
		emitter.buffer[p+2] = s[*i+2]
		fallthrough
	case 2:
		emitter.buffer[p+1] = s[*i+1]
		fallthrough
	case 1:
		emitter.buffer[p+0] = s[*i+0]
	default:
		panic("unknown character width")
	}

	emitter.column++
	emitter.buffer_pos += w
	*i += w

	return true
}

// Write a whole string into buffer.
func write_all(emitter *yaml_emitter_t, s []byte) bool {
	for i := 0; i < len(s); {
		if !write(emitter, s, &i) {
			return false
		}
	}

	return true
}

// Copy a line break character from a string into buffer.
func write_break(emitter *yaml_emitter_t, s []byte, i *int) bool {
	if s[*i] == '\n' {
		if !put_break(emitter) {
			return false
		}

		*i++
	} else {
		if !write(emitter, s, i) {
			return false
		}

		if emitter.column == 0 {
			emitter.space_above = true
		}

		emitter.column = 0
		emitter.line++
		// [Go] Do this here and above and drop from everywhere else (see commented lines).
		emitter.indention = true
	}

	return true
}

// Set an emitter error and return false.
func yaml_emitter_set_emitter_error(emitter *yaml_emitter_t, problem string) bool {
	emitter.error = yaml_EMITTER_ERROR
	emitter.problem = problem

	return false
}

// Emit an event.
func yaml_emitter_emit(emitter *yaml_emitter_t, event *yaml_event_t) bool {
	emitter.events = append(emitter.events, *event)
	for !yaml_emitter_need_more_events(emitter) {
		event := &emitter.events[emitter.events_head]
		if !yaml_emitter_analyze_event(emitter, event) {
			return false
		}

		if !yaml_emitter_state_machine(emitter, event) {
			return false
		}

		yaml_event_delete(event)

		emitter.events_head++
	}

	return true
}

// Check if we need to accumulate more events before emitting.
//
// We accumulate extra
//   - 1 event for DOCUMENT-START
//   - 2 events for SEQUENCE-START
//   - 3 events for MAPPING-START
func yaml_emitter_need_more_events(emitter *yaml_emitter_t) bool {
	if emitter.events_head == len(emitter.events) {
		return true
	}

	var accumulate int

	// A key is written by the comments its value has: the value's event
	// comes after a scalar or an alias, and after the end of a collection
	// with nothing in it, the one collection a key takes no question mark
	// for.
	key := emitter.state == yaml_EMIT_BLOCK_MAPPING_FIRST_KEY_STATE ||
		emitter.state == yaml_EMIT_BLOCK_MAPPING_KEY_STATE ||
		emitter.state == yaml_EMIT_FLOW_MAPPING_FIRST_KEY_STATE ||
		emitter.state == yaml_EMIT_FLOW_MAPPING_KEY_STATE ||
		emitter.state == yaml_EMIT_FLOW_MAPPING_TRAIL_KEY_STATE
	queued := len(emitter.events) - emitter.events_head

	switch emitter.events[emitter.events_head].typ {
	case yaml_DOCUMENT_START_EVENT:
		accumulate = 1
	case yaml_SEQUENCE_START_EVENT:
		accumulate = 2
	case yaml_MAPPING_START_EVENT:
		accumulate = 3
	case yaml_SCALAR_EVENT, yaml_ALIAS_EVENT:
		return key && queued < 2
	default:
		return false
	}

	if queued > accumulate {
		return false
	}

	if key && queued == 2 && (yaml_emitter_check_empty_sequence(emitter) || yaml_emitter_check_empty_mapping(emitter)) {
		return true
	}

	var level int

	for i := emitter.events_head; i < len(emitter.events); i++ {
		switch emitter.events[i].typ {
		case yaml_STREAM_START_EVENT, yaml_DOCUMENT_START_EVENT, yaml_SEQUENCE_START_EVENT, yaml_MAPPING_START_EVENT:
			level++
		case yaml_STREAM_END_EVENT, yaml_DOCUMENT_END_EVENT, yaml_SEQUENCE_END_EVENT, yaml_MAPPING_END_EVENT:
			level--
		}

		if level == 0 {
			return false
		}
	}

	return true
}

// Append a directive to the directives stack.
func yaml_emitter_append_tag_directive(
	emitter *yaml_emitter_t,
	value *yaml_tag_directive_t,
	allow_duplicates bool,
) bool {
	for i := 0; i < len(emitter.tag_directives); i++ {
		if bytes.Equal(value.handle, emitter.tag_directives[i].handle) {
			if allow_duplicates {
				return true
			}

			return yaml_emitter_set_emitter_error(emitter, "duplicate %TAG directive")
		}
	}

	// [Go] Do we actually need to copy this given garbage collection
	// and the lack of deallocating destructors?
	tag_copy := yaml_tag_directive_t{
		handle: make([]byte, len(value.handle)),
		prefix: make([]byte, len(value.prefix)),
	}
	copy(tag_copy.handle, value.handle)
	copy(tag_copy.prefix, value.prefix)
	emitter.tag_directives = append(emitter.tag_directives, tag_copy)

	return true
}

// Increase the indentation level.
func yaml_emitter_increase_indent(emitter *yaml_emitter_t, flow, indentless bool) bool {
	emitter.indents = append(emitter.indents, emitter.indent)
	if emitter.indent < 0 {
		if emitter.indent_root_array && emitter.state == yaml_EMIT_BLOCK_SEQUENCE_FIRST_ITEM_STATE {
			emitter.indent = emitter.best_array_indent
		} else if flow {
			emitter.indent = emitter.best_indent
		} else {
			emitter.indent = 0
		}
	} else if !indentless {
		// [Go] This was changed so that indentations are more regular.
		if emitter.states[len(emitter.states)-1] == yaml_EMIT_BLOCK_SEQUENCE_ITEM_STATE {
			emitter.indent += 2
		} else if emitter.state == yaml_EMIT_BLOCK_SEQUENCE_FIRST_ITEM_STATE {
			// Past the end of an int's range the sum is a negative indent,
			// which is written as none: items at column 0, under a key.
			if emitter.best_array_indent > math.MaxInt-emitter.indent {
				return yaml_emitter_set_emitter_error(emitter, "the array indent is too large to align a sequence to")
			}

			// [Go] Arrays align to the chosen indentation.
			emitter.indent = emitter.best_array_indent * ((emitter.indent + emitter.best_array_indent) / emitter.best_array_indent)
		} else {
			// Everything else aligns to the chosen indentation.
			emitter.indent = emitter.best_indent * ((emitter.indent + emitter.best_indent) / emitter.best_indent)
		}
	} else {
		if emitter.states[len(emitter.states)-1] == yaml_EMIT_BLOCK_SEQUENCE_ITEM_STATE {
			// Currently, we assume that indentless can be true for only block sequences
			// and this case is the first item of a nested indentless block sequence,
			// which means the item must be indented more.
			emitter.indent += 2
		}
	}

	return true
}

// State dispatcher.
func yaml_emitter_state_machine(emitter *yaml_emitter_t, event *yaml_event_t) bool {
	switch emitter.state {
	default:
	case yaml_EMIT_STREAM_START_STATE:
		return yaml_emitter_emit_stream_start(emitter, event)

	case yaml_EMIT_FIRST_DOCUMENT_START_STATE:
		return yaml_emitter_emit_document_start(emitter, event, true)

	case yaml_EMIT_DOCUMENT_START_STATE:
		return yaml_emitter_emit_document_start(emitter, event, false)

	case yaml_EMIT_DOCUMENT_CONTENT_STATE:
		return yaml_emitter_emit_document_content(emitter, event)

	case yaml_EMIT_DOCUMENT_END_STATE:
		return yaml_emitter_emit_document_end(emitter, event)

	case yaml_EMIT_FLOW_SEQUENCE_FIRST_ITEM_STATE:
		return yaml_emitter_emit_flow_sequence_item(emitter, event, true, false)

	case yaml_EMIT_FLOW_SEQUENCE_TRAIL_ITEM_STATE:
		return yaml_emitter_emit_flow_sequence_item(emitter, event, false, true)

	case yaml_EMIT_FLOW_SEQUENCE_ITEM_STATE:
		return yaml_emitter_emit_flow_sequence_item(emitter, event, false, false)

	case yaml_EMIT_FLOW_MAPPING_FIRST_KEY_STATE:
		return yaml_emitter_emit_flow_mapping_key(emitter, event, true, false)

	case yaml_EMIT_FLOW_MAPPING_TRAIL_KEY_STATE:
		return yaml_emitter_emit_flow_mapping_key(emitter, event, false, true)

	case yaml_EMIT_FLOW_MAPPING_KEY_STATE:
		return yaml_emitter_emit_flow_mapping_key(emitter, event, false, false)

	case yaml_EMIT_FLOW_MAPPING_SIMPLE_VALUE_STATE:
		return yaml_emitter_emit_flow_mapping_value(emitter, event, true)

	case yaml_EMIT_FLOW_MAPPING_VALUE_STATE:
		return yaml_emitter_emit_flow_mapping_value(emitter, event, false)

	case yaml_EMIT_BLOCK_SEQUENCE_FIRST_ITEM_STATE:
		return yaml_emitter_emit_block_sequence_item(emitter, event, true)

	case yaml_EMIT_BLOCK_SEQUENCE_ITEM_STATE:
		return yaml_emitter_emit_block_sequence_item(emitter, event, false)

	case yaml_EMIT_BLOCK_MAPPING_FIRST_KEY_STATE:
		return yaml_emitter_emit_block_mapping_key(emitter, event, true)

	case yaml_EMIT_BLOCK_MAPPING_KEY_STATE:
		return yaml_emitter_emit_block_mapping_key(emitter, event, false)

	case yaml_EMIT_BLOCK_MAPPING_SIMPLE_VALUE_STATE:
		return yaml_emitter_emit_block_mapping_value(emitter, event, true)

	case yaml_EMIT_BLOCK_MAPPING_VALUE_STATE:
		return yaml_emitter_emit_block_mapping_value(emitter, event, false)

	case yaml_EMIT_END_STATE:
		return yaml_emitter_set_emitter_error(emitter, "expected nothing after STREAM-END")
	}

	panic("invalid emitter state")
}

// Expect STREAM-START.
func yaml_emitter_emit_stream_start(emitter *yaml_emitter_t, event *yaml_event_t) bool {
	if event.typ != yaml_STREAM_START_EVENT {
		return yaml_emitter_set_emitter_error(emitter, "expected STREAM-START")
	}

	if emitter.encoding == yaml_ANY_ENCODING {
		emitter.encoding = event.encoding
		if emitter.encoding == yaml_ANY_ENCODING {
			emitter.encoding = yaml_UTF8_ENCODING
		}
	}

	if emitter.best_indent < 2 || emitter.best_indent > 9 {
		emitter.best_indent = 2
	}

	// An array indent that is not set is the indent as it is written, not
	// as it was asked for: set from that, sequences alone would be indented
	// by an indent outside 2 to 9.
	if emitter.best_array_indent < 1 {
		emitter.best_array_indent = emitter.best_indent
	}

	if emitter.best_width >= 0 && emitter.best_width <= emitter.best_indent*2 {
		emitter.best_width = 80
	}

	if emitter.best_width < 0 {
		emitter.best_width = 1<<31 - 1
	}

	if emitter.line_break == yaml_ANY_BREAK {
		emitter.line_break = yaml_LN_BREAK
	}

	emitter.indent = -1
	emitter.line = 0
	emitter.column = 0
	emitter.whitespace = true
	emitter.indention = true
	emitter.space_above = true
	emitter.foot_indent = -1

	if emitter.encoding != yaml_UTF8_ENCODING {
		if !yaml_emitter_write_bom(emitter) {
			return false
		}
	}

	emitter.state = yaml_EMIT_FIRST_DOCUMENT_START_STATE

	return true
}

// Expect DOCUMENT-START or STREAM-END.
func yaml_emitter_emit_document_start(emitter *yaml_emitter_t, event *yaml_event_t, first bool) bool {
	apart := emitter.end_apart
	emitter.end_apart = false

	if event.typ == yaml_DOCUMENT_START_EVENT {
		// Before a comment written first: none, and the line is not read.
		headed := len(emitter.head_comment) > 0 ||
			len(event.directives) > 0 && len(event.directives[0].head_comment) > 0
		if apart && headed && !put_break(emitter) {
			return false
		}

		if !yaml_emitter_analyze_directives(emitter, event.directives) {
			return false
		}

		for i := 0; i < len(default_tag_directives); i++ {
			tag_directive := &default_tag_directives[i]
			if !yaml_emitter_append_tag_directive(emitter, tag_directive, true) {
				return false
			}
		}

		implicit := event.implicit
		if emitter.explicit_document_start || !first || emitter.canonical {
			implicit = false
		}

		if len(event.directives) > 0 {
			implicit = false

			if emitter.unended {
				if !yaml_emitter_write_indicator(emitter, []byte("..."), true, false, false) {
					return false
				}

				if !yaml_emitter_write_indent(emitter) {
					return false
				}
			}

			emitter.outside = true
			written := yaml_emitter_write_directives(emitter, event.directives)
			emitter.outside = false

			if !written {
				return false
			}
		}

		// The comment on the marker's line has no other place: written
		// on a line of its own it reads back as the content's.
		if yaml_emitter_check_empty_document(emitter) || len(bytes.TrimRight(emitter.line_comment, "\n")) > 0 {
			implicit = false
		}

		// braydonk: This puts head comments above the document
		// start token, rather than the previous behaviour which
		// put them after the document start for some reason.
		//
		// A comment is the document's head, not the first node's, when an
		// empty line separates it from the content; written without one
		// before an implicit start it reads back as the node's, which moves
		// it on the next pass. The marker is that separation when written.
		if len(emitter.head_comment) > 0 {
			// After another document, a comment before the marker is that
			// document's foot unless its end is marked, and so is what comes
			// before an empty line in a comment that starts on the line
			// after the end marker. The comment's indent ends the line it
			// finds open, the marker's or an empty one. A directive has
			// ended the document already, and stands between the two.
			if !first && len(event.directives) == 0 && emitter.unended {
				if !yaml_emitter_write_indicator(emitter, []byte("..."), true, false, false) {
					return false
				}

				if bytes.Contains(emitter.head_comment, []byte("\n\n")) && !put_break(emitter) {
					return false
				}
			}

			emitter.outside = true
			written := yaml_emitter_process_head_comment(emitter)
			emitter.outside = false

			if !written {
				return false
			}

			// An end marker written last sets the head apart as well.
			marked := emitter.marker_end > 0 && emitter.marker_end == emitter.line

			if implicit && !marked && !put_break(emitter) {
				return false
			}
		}

		emitter.bare_start = implicit

		// The break of the empty line after the marker's comment is no
		// text of the comment.
		emitter.start_apart = bytes.HasSuffix(emitter.line_comment, []byte{'\n'})
		emitter.line_comment = bytes.TrimSuffix(emitter.line_comment, []byte{'\n'})

		// Nothing of the document before stands over this one's first
		// comment: the marker does.
		emitter.leaf_depth = 0

		if !implicit {
			if !yaml_emitter_write_indent(emitter) {
				return false
			}

			if !yaml_emitter_write_indicator(emitter, []byte("---"), true, false, false) {
				return false
			}

			if !yaml_emitter_process_line_comment(emitter) {
				return false
			}

			if emitter.canonical || true {
				if !yaml_emitter_write_indent(emitter) {
					return false
				}
			}
		}

		// braydonk: Yes I know leaving commented out code in source control
		// is cringe but if I am in a scenario where my fix breaks something
		// unexpectedly and I gotta hotfix it back I need to make it easy to
		// remember what the original setup was.
		/*
			if len(emitter.head_comment) > 0 {
				if !yaml_emitter_process_head_comment(emitter) {
					return false
				}
				if !put_break(emitter) {
					return false
				}
			}
		*/

		emitter.state = yaml_EMIT_DOCUMENT_CONTENT_STATE
		emitter.directed = false

		return true
	}

	if event.typ == yaml_STREAM_END_EVENT {
		if emitter.open_ended {
			if !yaml_emitter_write_indicator(emitter, []byte("..."), true, false, false) {
				return false
			}

			if !yaml_emitter_write_indent(emitter) {
				return false
			}
		}

		if !yaml_emitter_flush(emitter) {
			return false
		}

		emitter.state = yaml_EMIT_END_STATE

		return true
	}

	return yaml_emitter_set_emitter_error(emitter, "expected DOCUMENT-START or STREAM-END")
}

// Expect the root node.
func yaml_emitter_emit_document_content(emitter *yaml_emitter_t, event *yaml_event_t) bool {
	emitter.states = append(emitter.states, yaml_EMIT_DOCUMENT_END_STATE)
	emitter.root_block_mapping = event.typ == yaml_MAPPING_START_EVENT &&
		event.mapping_style() != yaml_FLOW_MAPPING_STYLE

	// The first line of a block collection with no head, tag or anchor is
	// its first entry's, and so is a comment over it: the entry places it.
	block := event.typ == yaml_SEQUENCE_START_EVENT && event.sequence_style() != yaml_FLOW_SEQUENCE_STYLE &&
		!yaml_emitter_check_empty_sequence(emitter) ||
		event.typ == yaml_MAPPING_START_EVENT && event.mapping_style() != yaml_FLOW_MAPPING_STYLE &&
			!yaml_emitter_check_empty_mapping(emitter)
	plain := len(event.anchor) == 0 && (len(event.tag) == 0 || event.implicit)

	// Those after the bracket the collection is written without stand
	// there too, after its head comment.
	if block {
		yaml_emitter_head_open_comment(emitter, event)
	}

	// So is the collection's own head comment: written here it stood at
	// no indent over entries that are indented, and read back as theirs.
	if block && plain && len(emitter.head_comment) > 0 {
		entry := &emitter.events[emitter.events_head+1]
		head := append([]byte(nil), bytes.TrimRight(emitter.head_comment, "\n")...)
		entry.head_comment = yaml_emitter_join_comments(head, entry.head_comment)
		emitter.head_comment = emitter.head_comment[:0]
	}

	bare := len(emitter.head_comment) == 0 && plain

	// A root written as nothing has no line: the empty line after the
	// marker's comment goes before the first comment written after it, the
	// root's own or else the document's foot, at the document's end.
	nothing := yaml_emitter_written_as_nothing(event) && len(emitter.head_comment) == 0 && emitter.start_apart

	switch {
	case nothing && len(emitter.line_comment)+len(emitter.foot_comment)+len(emitter.properties_comment) > 0:
		emitter.start_apart = false

		if !put_break(emitter) {
			return false
		}
	case nothing:
	case !(block && bare) && !yaml_emitter_place_start_comment(emitter):
		return false
	}

	if !yaml_emitter_set_head_apart_from_nested(emitter) {
		return false
	}

	if !yaml_emitter_process_head_comment(emitter) {
		return false
	}

	if !yaml_emitter_emit_node(emitter, event, true, false, false, false) {
		return false
	}

	if !yaml_emitter_process_line_comment(emitter) {
		return false
	}

	if !yaml_emitter_process_foot_comment(emitter) {
		return false
	}

	return true
}

// yaml_emitter_place_start_comment keeps the empty line that followed the
// comment on a written start marker's line, before the head of the node
// about to be written, the first of the document that has a line. It does
// so once a document.
func yaml_emitter_place_start_comment(emitter *yaml_emitter_t) bool {
	apart := emitter.start_apart
	emitter.start_apart = false

	return !apart || len(emitter.head_comment) == 0 || put_break(emitter)
}

// Expect DOCUMENT-END.
func yaml_emitter_emit_document_end(emitter *yaml_emitter_t, event *yaml_event_t) bool {
	if event.typ != yaml_DOCUMENT_END_EVENT {
		return yaml_emitter_set_emitter_error(emitter, "expected DOCUMENT-END")
	}
	// [Go] Force document foot separation after a block mapping, where an
	// adjacent comment would read back as the last key's, and after a leaf
	// nested below a root collection's own entry, where it would read back
	// as that leaf's collection's, at its indent; not when the document
	// ends with a keep-chomped block scalar, whose content the separating
	// empty line would join, one more line on every pass. After a root
	// scalar or a root sequence of leaves a comment is the node's foot or
	// the document's, read back as either by what follows, and written
	// alike, adjacent, it comes back the same; separated, it came back as
	// the document's where the node's was written adjacent.
	if !emitter.keep_chomped && (emitter.root_block_mapping || emitter.leaf_depth > 1) {
		emitter.foot_indent = 0
	}

	// A head comment still pending at the document's end has nothing left
	// to head, and is the document's foot, as the parser reads a comment
	// after the last node; the root mapping's end hands its own over the
	// same way, and any other root left it unwritten.
	if len(emitter.head_comment) > 0 {
		emitter.foot_comment = yaml_emitter_join_comments(emitter.foot_comment, emitter.head_comment)
		emitter.head_comment = emitter.head_comment[:0]
	}

	// Left by a root written as nothing.
	apart := emitter.start_apart && len(emitter.foot_comment) > 0
	emitter.start_apart = false

	if apart && !put_break(emitter) {
		return false
	}

	if !yaml_emitter_process_foot_comment(emitter) {
		return false
	}

	emitter.foot_indent = -1
	if !yaml_emitter_write_indent(emitter) {
		return false
	}

	// The comment on the marker's line, and those after it, have no place
	// but the marker: empty lines alone are no comment.
	ended := !event.implicit || yaml_holds_comment(event.end_comment)
	emitter.unended = !ended

	if ended {
		// [Go] Allocate the slice elsewhere.
		if !yaml_emitter_write_indicator(emitter, []byte("..."), true, false, false) {
			return false
		}

		emitter.open_ended = false
	}

	if !yaml_emitter_write_end_comment(emitter, event, ended) {
		return false
	}

	if !yaml_emitter_flush(emitter) {
		return false
	}

	emitter.state = yaml_EMIT_DOCUMENT_START_STATE
	emitter.tag_directives = emitter.tag_directives[:0]

	return true
}

// yaml_emitter_write_end_comment writes the comments of the end marker just
// written, when ended: the first line on the marker's line, the others under
// it. A break at its end is an empty line between it and the next document's
// head, written with that head, whichever path writes it: none ends the
// stream. Not ended, it holds empty lines alone, written as the lines they
// are.
func yaml_emitter_write_end_comment(emitter *yaml_emitter_t, event *yaml_event_t, ended bool) bool {
	line, rest, _ := bytes.Cut(event.end_comment, []byte{'\n'})

	if ended && len(line) > 0 {
		if !yaml_emitter_pad_line_comment(emitter, event.end_comment_column) ||
			!yaml_emitter_write_comment(emitter, line) {
			return false
		}
	}

	text := bytes.Trim(rest, "\n")

	emitter.outside = true
	defer func() { emitter.outside = false }()

	switch {
	case len(text) == 0:
	case ended && len(line) > 0 && bytes.HasPrefix(rest, []byte{'\n'}):
		// Under a first line, a break before the others is the empty line
		// that sets them apart from it.
		if !yaml_emitter_write_comment(emitter, append([]byte{'\n'}, text...)) {
			return false
		}
	default:
		if !yaml_emitter_write_comment_indent(emitter, text) || !yaml_emitter_write_comment(emitter, text) {
			return false
		}
	}

	emitter.end_apart = ended && bytes.HasSuffix(event.end_comment, []byte{'\n'})

	return !(ended || len(text) > 0) || yaml_emitter_write_indent(emitter)
}

// yaml_emitter_write_flow_end_indent starts the line of a flow collection's
// closing indicator, at the indent of what holds the collection. Inside a
// block collection every line of a flow one stands past that indent, the
// closing line too: it takes the indent of the entries.
func yaml_emitter_write_flow_end_indent(emitter *yaml_emitter_t, entries int) bool {
	if emitter.flow_level > 0 || emitter.indent < 0 {
		return yaml_emitter_write_indent(emitter)
	}

	// A comment written at that indent is the last entry's: no empty line
	// sets the closing line apart from it.
	outer := emitter.indent
	emitter.indent, emitter.foot_indent = entries, -1
	written := yaml_emitter_write_indent(emitter)
	emitter.indent = outer

	return written
}

// Expect a flow item node.
func yaml_emitter_emit_flow_sequence_item(emitter *yaml_emitter_t, event *yaml_event_t, first, trail bool) bool {
	// A sequence joined to its items is written as one that is not expanded,
	// and adds no indent: its items stand on its opening and closing lines.
	joined := emitter.joined[len(emitter.joined)-1]
	expand := emitter.canonical || emitter.expand_flow && !joined

	if first {
		if !yaml_emitter_write_indicator(emitter, []byte{'['}, true, true, false) {
			return false
		}

		if joined {
			emitter.indents = append(emitter.indents, emitter.indent)
		} else if !yaml_emitter_increase_indent(emitter, true, false) {
			return false
		}

		emitter.flow_level++

		if !yaml_emitter_process_open_comment(emitter, event) {
			return false
		}
	}

	if event.typ == yaml_SEQUENCE_END_EVENT {
		if !yaml_emitter_write_held_comma(emitter, true) {
			return false
		}

		if expand && !first && !trail {
			if !yaml_emitter_write_indicator(emitter, []byte{','}, false, false, false) {
				return false
			}
		}

		emitter.flow_level--
		emitter.joined = emitter.joined[:len(emitter.joined)-1]
		entries := emitter.indent
		emitter.indent = emitter.indents[len(emitter.indents)-1]

		emitter.indents = emitter.indents[:len(emitter.indents)-1]
		if emitter.column == 0 || expand && !first {
			if !yaml_emitter_write_flow_end_indent(emitter, entries) {
				return false
			}
		}

		if !yaml_emitter_write_indicator(emitter, []byte{']'}, false, false, false) {
			return false
		}

		yaml_emitter_hold_simple_key_line_comment(emitter)

		if !yaml_emitter_trail_nested_flow(emitter) {
			return false
		}

		emitter.state = emitter.states[len(emitter.states)-1]
		emitter.states = emitter.states[:len(emitter.states)-1]

		return true
	}

	if !first && !trail {
		if !yaml_emitter_write_indicator(emitter, []byte{','}, false, false, false) {
			return false
		}
	}

	if !yaml_emitter_write_held_comma(emitter, false) {
		return false
	}

	if !yaml_emitter_process_head_comment(emitter) {
		return false
	}

	if emitter.column == 0 {
		if !yaml_emitter_write_indent(emitter) {
			return false
		}
	}

	if expand || emitter.column > emitter.best_width {
		if !yaml_emitter_write_indent(emitter) {
			return false
		}
	}

	if len(emitter.line_comment)+len(emitter.foot_comment)+len(emitter.tail_comment)+len(emitter.comma_comment) > 0 {
		emitter.states = append(emitter.states, yaml_EMIT_FLOW_SEQUENCE_TRAIL_ITEM_STATE)
	} else {
		emitter.states = append(emitter.states, yaml_EMIT_FLOW_SEQUENCE_ITEM_STATE)
	}

	if !yaml_emitter_emit_node(emitter, event, false, true, false, false) {
		return false
	}

	return yaml_emitter_end_flow_entry(emitter, len(emitter.tail_comment) > 0)
}

// yaml_emitter_end_flow_entry writes the comma that ends the entry just
// written in a flow collection and the comments after the entry, when it has
// any, or a tail is pending: the next entry's state writes no comma then.
// The comma follows the entry on its line, with the entry's line comment
// after it, or, when the comma has comments of its own, stands on a line
// of its own after the entry's, with its own. An entry's foot is held with
// its comma for the next event: written after the comma, the foot of an
// entry another follows read back as that entry's head. A foot of empty
// lines alone holds no comma: no comment changes owner. One writer:
// the end of a nested collection's entry is written here too.
func yaml_emitter_end_flow_entry(emitter *yaml_emitter_t, tail bool) bool {
	if len(emitter.comma_comment) > 0 {
		return yaml_emitter_process_comma_comment(emitter)
	}

	if yaml_holds_comment(emitter.foot_comment) {
		emitter.comma_held = true
		emitter.held_line, emitter.held_line_column = emitter.line_comment, emitter.line_comment_column
		emitter.held_foot = emitter.foot_comment
		emitter.line_comment, emitter.line_comment_column, emitter.foot_comment = nil, 0, nil

		return true
	}

	if tail || len(emitter.line_comment)+len(emitter.foot_comment) > 0 {
		if !yaml_emitter_write_indicator(emitter, []byte{','}, false, false, false) {
			return false
		}
	}

	if !yaml_emitter_process_line_comment(emitter) {
		return false
	}

	return yaml_emitter_process_foot_comment(emitter)
}

// yaml_emitter_write_held_comma writes the comma held for the entry before
// and that entry's comments: before another entry, the comments, then the
// comma on a line of its own at the indent of the entries; before the
// closing bracket, last, the comma on the entry's line, then the comments.
// The comments of the event being written stay pending.
func yaml_emitter_write_held_comma(emitter *yaml_emitter_t, last bool) bool {
	if !emitter.comma_held {
		return true
	}

	line, column, foot := emitter.line_comment, emitter.line_comment_column, emitter.foot_comment
	emitter.line_comment, emitter.line_comment_column = emitter.held_line, emitter.held_line_column
	emitter.foot_comment = emitter.held_foot
	emitter.comma_held, emitter.held_line, emitter.held_line_column, emitter.held_foot = false, nil, 0, nil

	var written bool
	if last {
		written = yaml_emitter_write_indicator(emitter, []byte{','}, false, false, false) &&
			yaml_emitter_process_line_comment(emitter) && yaml_emitter_process_foot_comment(emitter)
	} else {
		written = yaml_emitter_process_line_comment(emitter) && yaml_emitter_process_foot_comment(emitter) &&
			yaml_emitter_write_indent(emitter) &&
			yaml_emitter_write_indicator(emitter, []byte{','}, false, false, false)
	}

	emitter.line_comment, emitter.line_comment_column, emitter.foot_comment = line, column, foot

	return written
}

// yaml_emitter_process_comma_comment writes the comments between the node
// just written and the comma that ends it, its line comment and its foot,
// then the comma on a line of its own, at the indent of the entries, with
// its comments: the first line at the end of the comma's line, the others
// under it.
func yaml_emitter_process_comma_comment(emitter *yaml_emitter_t) bool {
	comment, column := emitter.comma_comment, emitter.comma_comment_column
	emitter.comma_comment, emitter.comma_comment_column = nil, 0

	if !yaml_emitter_process_line_comment(emitter) || !yaml_emitter_process_foot_comment(emitter) {
		return false
	}

	if !yaml_emitter_write_indent(emitter) ||
		!yaml_emitter_write_indicator(emitter, []byte{','}, false, false, false) ||
		!yaml_emitter_pad_line_comment(emitter, column) {
		return false
	}

	return yaml_emitter_write_comment(emitter, comment)
}

// yaml_emitter_take_comma_comment keeps the comments of the comma that ends
// the node event ends, for the writer of the entry's end. With nothing
// written between the node and the comma, no line comment and no foot, the
// comma follows the node on its line, where the comment of the comma's line
// is read as the node's line comment, and the lines after it as its foot:
// it is moved to those places, whose writers write it.
func yaml_emitter_take_comma_comment(emitter *yaml_emitter_t, event *yaml_event_t) {
	line, rest, _ := bytes.Cut(event.comma_comment, []byte{'\n'})

	if len(line) > 0 && len(emitter.line_comment)+len(emitter.foot_comment) > 0 {
		emitter.comma_comment = event.comma_comment
		emitter.comma_comment_column = event.comma_comment_column

		return
	}

	if len(line) > 0 {
		emitter.line_comment, emitter.line_comment_column = line, event.comma_comment_column
	}

	if rest = bytes.Trim(rest, "\n"); len(rest) > 0 {
		emitter.foot_comment = yaml_emitter_join_comments(emitter.foot_comment, rest)
	}
}

// Expect a flow key node.
func yaml_emitter_emit_flow_mapping_key(emitter *yaml_emitter_t, event *yaml_event_t, first, trail bool) bool {
	if first {
		if !yaml_emitter_write_indicator(emitter, []byte{'{'}, true, true, false) {
			return false
		}

		if !yaml_emitter_increase_indent(emitter, true, false) {
			return false
		}

		emitter.flow_level++

		if !yaml_emitter_process_open_comment(emitter, event) {
			return false
		}
	}

	if event.typ == yaml_MAPPING_END_EVENT {
		if !yaml_emitter_write_held_comma(emitter, true) {
			return false
		}

		// A head comment with nothing left to head, the one a value written
		// on its key's line left pending, is the last key's foot when that
		// key has none, as in a block mapping. Its first block only: written
		// after the key's foot, or after an empty line, it read back as the
		// mapping's own foot, and is written as that, after the closing brace.
		if len(emitter.head_comment) > 0 {
			var first, rest []byte
			if len(emitter.tail_comment) > 0 {
				rest = append(rest, emitter.head_comment...)
			} else {
				first, rest, _ = bytes.Cut(append([]byte(nil), emitter.head_comment...), []byte("\n\n"))
			}

			emitter.head_comment = append(emitter.head_comment[:0], first...)

			if len(rest) > 0 {
				emitter.foot_comment = yaml_emitter_join_comments(rest, emitter.foot_comment)
			}
		}

		// A comma before a comment that belongs inside the mapping (an
		// entry's head or tail) puts the comment on a line of its own; the
		// mapping's own foot comment is written after the closing brace and
		// takes no comma.
		if (emitter.canonical || emitter.expand_flow || len(emitter.head_comment)+len(emitter.tail_comment) > 0) &&
			!first &&
			!trail {
			if !yaml_emitter_write_indicator(emitter, []byte{','}, false, false, false) {
				return false
			}
		}

		if !yaml_emitter_process_head_comment(emitter) {
			return false
		}

		emitter.flow_level--
		entries := emitter.indent
		emitter.indent = emitter.indents[len(emitter.indents)-1]

		emitter.indents = emitter.indents[:len(emitter.indents)-1]
		if emitter.column == 0 || (emitter.canonical || emitter.expand_flow) && !first {
			if !yaml_emitter_write_flow_end_indent(emitter, entries) {
				return false
			}
		}

		if !yaml_emitter_write_indicator(emitter, []byte{'}'}, false, false, false) {
			return false
		}

		yaml_emitter_hold_simple_key_line_comment(emitter)

		if !yaml_emitter_trail_nested_flow(emitter) {
			return false
		}

		emitter.state = emitter.states[len(emitter.states)-1]
		emitter.states = emitter.states[:len(emitter.states)-1]

		return true
	}

	if !first && !trail {
		if !yaml_emitter_write_indicator(emitter, []byte{','}, false, false, false) {
			return false
		}
	}

	if !yaml_emitter_write_held_comma(emitter, false) {
		return false
	}

	if !yaml_emitter_process_head_comment(emitter) {
		return false
	}

	if emitter.column == 0 {
		if !yaml_emitter_write_indent(emitter) {
			return false
		}
	}

	if emitter.canonical || emitter.expand_flow || emitter.column > emitter.best_width {
		if !yaml_emitter_write_indent(emitter) {
			return false
		}
	}

	// The key's line comment stands before the value: left pending, the
	// value's own replaced it, or it was written after the value.
	if len(emitter.line_comment) > 0 {
		emitter.key_line_comment = emitter.line_comment
		emitter.key_line_comment_column = emitter.line_comment_column
		emitter.line_comment = nil
		emitter.line_comment_column = 0
	}

	// The comment of the value indicator's line is written at the end of a
	// simple key's line, which holds the indicator, when nothing stands
	// between the two: a line comment of the key's, or one before the
	// value, which stood before the indicator. Then the key keeps its
	// question mark, and the indicator a line of its own.
	//
	// So does the key of a value with comments before its value indicator,
	// a place the other form has none of.
	//
	// And the key with a comment on its question mark's line, before it.
	comment, column := emitter.indicator_comment, emitter.indicator_comment_column
	emitter.indicator_comment, emitter.indicator_comment_column = nil, 0

	explicit := len(comment) > 0
	if value := yaml_emitter_value_event(emitter); value != nil {
		explicit = explicit || len(value.indicator_head_comment) > 0

		if len(value.indicator_comment) > 0 && value.indicator_comment[0] != '\n' {
			explicit = explicit || len(emitter.key_line_comment)+len(value.head_comment) > 0
		}
	}

	if !emitter.canonical && !explicit && yaml_emitter_check_simple_key(emitter) {
		emitter.states = append(emitter.states, yaml_EMIT_FLOW_MAPPING_SIMPLE_VALUE_STATE)
		return yaml_emitter_emit_node(emitter, event, false, false, true, true)
	}

	if !yaml_emitter_write_indicator(emitter, []byte{'?'}, true, false, false) {
		return false
	}

	// The key starts the line under the comments of its indicator's.
	if len(comment) > 0 {
		if !yaml_emitter_pad_line_comment(emitter, column) || !yaml_emitter_write_comment(emitter, comment) ||
			!yaml_emitter_write_indent(emitter) {
			return false
		}
	}

	emitter.states = append(emitter.states, yaml_EMIT_FLOW_MAPPING_VALUE_STATE)

	return yaml_emitter_emit_node(emitter, event, false, false, true, false)
}

// yaml_emitter_process_flow_indicator_comment writes the value indicator
// after a key written with a question mark, when a comment stands on either
// side of it: the key's line comment ends the key's line, and before, the
// comments that stood before the indicator, are written before it, on lines
// of their own; then the indicator on a line of its own, with the comment of
// its line after it and the others under. With a comment on the indicator's
// line the value starts on the line under the comments; with none, those
// under it are left to be written before the value, with its head comment,
// and with none at all the value follows the indicator on its line.
func yaml_emitter_process_flow_indicator_comment(emitter *yaml_emitter_t, before []byte) bool {
	comment, column := emitter.indicator_comment, emitter.indicator_comment_column
	emitter.indicator_comment, emitter.indicator_comment_column = nil, 0

	if !yaml_emitter_process_key_line_comment(emitter) {
		return false
	}

	emitter.key_line_comment, emitter.key_line_comment_column = nil, 0

	if !yaml_emitter_write_indicator_head(emitter, before) || !yaml_emitter_write_indent(emitter) ||
		!yaml_emitter_write_indicator(emitter, []byte{':'}, true, false, false) {
		return false
	}

	if len(comment) == 0 || comment[0] == '\n' {
		emitter.head_comment = yaml_emitter_join_comments(
			append([]byte(nil), bytes.TrimLeft(comment, "\n")...), emitter.head_comment,
		)

		return true
	}

	// The value's head comment follows them, as one text.
	if len(emitter.head_comment) > 0 {
		comment = yaml_emitter_join_comments(append([]byte(nil), comment...), emitter.head_comment)
		emitter.head_comment = emitter.head_comment[:0]
	}

	if !yaml_emitter_pad_line_comment(emitter, column) || !yaml_emitter_write_comment(emitter, comment) {
		return false
	}

	return yaml_emitter_write_indent(emitter)
}

// Expect a flow value node.
func yaml_emitter_emit_flow_mapping_value(emitter *yaml_emitter_t, event *yaml_event_t, simple bool) bool {
	if simple {
		if !yaml_emitter_write_indicator(emitter, []byte{':'}, false, false, false) {
			return false
		}
	} else if len(emitter.indicator_comment)+len(event.indicator_head_comment)+len(emitter.key_line_comment) > 0 {
		// A comment after the indicator on the key's line would be read as
		// the indicator's: the key's line comment ends the key's line.
		if !yaml_emitter_process_flow_indicator_comment(emitter, event.indicator_head_comment) {
			return false
		}
	} else {
		// A key that is a collection ends its line with its line comment:
		// the indicator starts the next one, at the column of the entries.
		if emitter.canonical || emitter.column > emitter.best_width || emitter.column == 0 {
			if !yaml_emitter_write_indent(emitter) {
				return false
			}
		}

		if !yaml_emitter_write_indicator(emitter, []byte{':'}, true, false, false) {
			return false
		}
	}

	// The key's line comment is written on the key's line, and the value
	// takes the next one. A value written as nothing has no text to stand
	// there: the comment is its own, before its own if it has one.
	apart := false

	if len(emitter.key_line_comment) > 0 {
		if apart = yaml_emitter_shares_key_line(event); apart {
			if !yaml_emitter_process_key_line_comment(emitter) {
				return false
			}
		} else {
			if len(emitter.line_comment) > 0 {
				emitter.key_line_comment = append(append(emitter.key_line_comment, ' '), emitter.line_comment...)
			} else {
				emitter.line_comment_column = emitter.key_line_comment_column
			}

			emitter.line_comment = emitter.key_line_comment
		}

		emitter.key_line_comment = nil
		emitter.key_line_comment_column = 0
	}

	if len(emitter.line_comment)+len(emitter.foot_comment)+len(emitter.tail_comment)+len(emitter.comma_comment) > 0 {
		emitter.states = append(emitter.states, yaml_EMIT_FLOW_MAPPING_TRAIL_KEY_STATE)
	} else {
		emitter.states = append(emitter.states, yaml_EMIT_FLOW_MAPPING_KEY_STATE)
	}

	// Inside a flow mapping every value is written on its key's line, with
	// no line for the comment over it, which stayed pending and came out
	// after the value. The value takes a line of its own under its comment.
	if len(emitter.head_comment) > 0 || apart {
		if !yaml_emitter_process_head_comment(emitter) {
			return false
		}

		if !yaml_emitter_write_indent(emitter) {
			return false
		}
	}

	if !yaml_emitter_emit_node(emitter, event, false, false, true, false) {
		return false
	}

	return yaml_emitter_end_flow_entry(emitter, len(emitter.tail_comment) > 0)
}

// Expect a block item node.
func yaml_emitter_emit_block_sequence_item(emitter *yaml_emitter_t, event *yaml_event_t, first bool) bool {
	if first {
		// The sequence that is an explicit key keeps its indent: at the
		// key's, a comment after its last item is read as the value's.
		indentless := emitter.indentless_block_sequence &&
			emitter.states[len(emitter.states)-1] != yaml_EMIT_BLOCK_MAPPING_VALUE_STATE

		if !yaml_emitter_increase_indent(emitter, false, indentless) {
			return false
		}

		yaml_emitter_set_key_entries_indent(emitter)
	}

	if event.typ == yaml_SEQUENCE_END_EVENT {
		// A null item is no value written as nothing.
		emitter.empty_value = false

		if !yaml_emitter_hold_ended_foot(emitter) {
			return false
		}

		emitter.indent = emitter.indents[len(emitter.indents)-1]
		emitter.indents = emitter.indents[:len(emitter.indents)-1]
		emitter.state = emitter.states[len(emitter.states)-1]
		emitter.states = emitter.states[:len(emitter.states)-1]

		return true
	}

	if !yaml_emitter_process_ended_foot(emitter) {
		return false
	}

	if first && !yaml_emitter_place_start_comment(emitter) {
		return false
	}

	if first && !yaml_emitter_write_document_head_of_item(emitter) {
		return false
	}

	if !yaml_emitter_set_head_apart_from_nested(emitter) {
		return false
	}

	if !yaml_emitter_process_head_comment(emitter) {
		return false
	}

	if !yaml_emitter_write_indent(emitter) {
		return false
	}

	if !yaml_emitter_write_indicator(emitter, []byte{'-'}, true, false, true) {
		return false
	}

	emitter.states = append(emitter.states, yaml_EMIT_BLOCK_SEQUENCE_ITEM_STATE)
	emitter.leaf_indicated = true

	if !yaml_emitter_process_indicator_comment(emitter, event) {
		return false
	}

	if !yaml_emitter_emit_node(emitter, event, false, true, false, false) {
		return false
	}

	if !yaml_emitter_process_line_comment(emitter) {
		return false
	}

	if !yaml_emitter_process_foot_comment(emitter) {
		return false
	}

	return true
}

// yaml_emitter_hold_ended_foot writes, at the end of a block collection,
// the foot comment set aside before it, the one of its last entry, at the
// collection's indent, and sets aside the foot comment that came with the
// end, the collection's own: it stands at the indent of the collection that
// holds this one, and is written before that one's next entry or at its
// end. The root collection's stays pending for the document's end.
func yaml_emitter_hold_ended_foot(emitter *yaml_emitter_t) bool {
	foot := append([]byte(nil), emitter.foot_comment...)
	emitter.foot_comment = emitter.foot_comment[:0]

	if !yaml_emitter_process_ended_foot(emitter) {
		return false
	}

	if emitter.states[len(emitter.states)-1] == yaml_EMIT_DOCUMENT_END_STATE {
		emitter.foot_comment = foot
	} else {
		emitter.ended_foot = foot
	}

	return true
}

// yaml_emitter_process_ended_foot writes the foot comment set aside at the
// end of a collection nested in the entry before, at the indent of the
// collection the emitter is in.
func yaml_emitter_process_ended_foot(emitter *yaml_emitter_t) bool {
	if len(emitter.ended_foot) == 0 {
		return true
	}

	foot := emitter.foot_comment

	emitter.foot_comment = emitter.ended_foot
	emitter.ended_foot = nil
	emitter.foot_indent = -1

	if !yaml_emitter_process_foot_comment(emitter) {
		return false
	}

	emitter.foot_comment = foot

	return true
}

// yaml_emitter_write_document_head_of_item writes, at no indent, what of
// the pending head comment an empty line sets apart from its last block,
// when the comment is the first item's of a root sequence that no marker,
// anchor or tag precedes. At the start of a document that much is read as
// the document's head, written at no indent on the next pass.
func yaml_emitter_write_document_head_of_item(emitter *yaml_emitter_t) bool {
	head := emitter.head_comment

	apart := bytes.LastIndex(head, []byte("\n\n"))
	if apart < 0 || !emitter.bare_start || emitter.indents[len(emitter.indents)-1] >= 0 {
		return true
	}

	indent := emitter.indent
	emitter.indent = 0
	written := yaml_emitter_write_indent(emitter) && yaml_emitter_write_comment(emitter, head[:apart]) &&
		put_break(emitter)
	emitter.indent = indent
	emitter.head_comment = append(emitter.head_comment[:0], head[apart+2:]...)

	return written
}

// yaml_emitter_set_head_apart_from_nested has an empty line written before
// an entry's head comment when the leaf last written lies deeper than the
// entry, the end of a nested block. Adjacent to a nested block at the
// entry's indent the comment reads back as the block's foot, dedented, and
// moved there on the next pass. The empty line keeps it the entry's head;
// the indent's write puts it, as it does after a foot.
func yaml_emitter_set_head_apart_from_nested(emitter *yaml_emitter_t) bool {
	if len(emitter.head_comment) == 0 {
		return true
	}

	// After a block scalar with keep chomping the empty line would be the
	// scalar's content, and the scalar ends with one of its own.
	// A foot written first stands between the two, with its own empty line
	// after it.
	if emitter.keep_chomped || emitter.leaf_depth <= len(emitter.indents) || len(emitter.tail_comment) > 0 {
		return true
	}

	// Under an indicator written since, the comment is not adjacent to
	// that block, and the empty line would stand between the indicator's
	// line and the comments under it, one more at each pass.
	if emitter.leaf_indicated {
		return true
	}

	indent := emitter.indent
	if indent < 0 {
		indent = 0
	}

	emitter.foot_indent = indent

	return true
}

// yaml_emitter_trail_nested_flow ends a flow collection that is another's
// item or value, when its line, foot or comma comment is pending, by the
// writer of a scalar entry's end: left to the next entry, the comma after
// the line comment started a line at no indent, which is no line of a flow
// collection inside a block one.
func yaml_emitter_trail_nested_flow(emitter *yaml_emitter_t) bool {
	if len(emitter.line_comment)+len(emitter.foot_comment)+len(emitter.comma_comment) == 0 {
		return true
	}

	top := len(emitter.states) - 1

	switch emitter.states[top] {
	case yaml_EMIT_FLOW_SEQUENCE_ITEM_STATE:
		emitter.states[top] = yaml_EMIT_FLOW_SEQUENCE_TRAIL_ITEM_STATE
	case yaml_EMIT_FLOW_MAPPING_KEY_STATE:
		emitter.states[top] = yaml_EMIT_FLOW_MAPPING_TRAIL_KEY_STATE
	default:
		// Not an entry of a flow collection, or one whose comma is
		// written: no comma follows it here.
		emitter.foot_comment = yaml_emitter_join_comments(emitter.foot_comment, bytes.Trim(emitter.comma_comment, "\n"))
		emitter.comma_comment, emitter.comma_comment_column = nil, 0

		if !yaml_emitter_process_line_comment(emitter) {
			return false
		}

		return yaml_emitter_process_foot_comment(emitter)
	}

	return yaml_emitter_end_flow_entry(emitter, true)
}

// yaml_emitter_hold_simple_key_line_comment sets aside the line comment of
// a flow collection that ends as a simple key: its value indicator comes
// on its line, and the comment after that.
func yaml_emitter_hold_simple_key_line_comment(emitter *yaml_emitter_t) {
	if len(emitter.line_comment) == 0 {
		return
	}

	switch emitter.states[len(emitter.states)-1] {
	case yaml_EMIT_BLOCK_MAPPING_SIMPLE_VALUE_STATE, yaml_EMIT_FLOW_MAPPING_SIMPLE_VALUE_STATE:
		emitter.key_line_comment = emitter.line_comment
		emitter.key_line_comment_column = emitter.line_comment_column
		emitter.line_comment = nil
		emitter.line_comment_column = 0
	}
}

// yaml_emitter_join_comments is a and b as one comment, on their own lines.
func yaml_emitter_join_comments(a, b []byte) []byte {
	if len(a) == 0 {
		return append([]byte(nil), b...)
	}

	if len(b) == 0 {
		return a
	}

	return append(append(a, '\n'), b...)
}

// Expect a block key node.
func yaml_emitter_emit_block_mapping_key(emitter *yaml_emitter_t, event *yaml_event_t, first bool) bool {
	if first {
		if !yaml_emitter_increase_indent(emitter, false, false) {
			return false
		}

		yaml_emitter_set_key_entries_indent(emitter)
	}

	if event.typ == yaml_MAPPING_END_EVENT {
		if !yaml_emitter_hold_ended_foot(emitter) {
			return false
		}
	} else if !yaml_emitter_process_ended_foot(emitter) {
		return false
	}

	if first && !yaml_emitter_place_start_comment(emitter) {
		return false
	}

	// At the root mapping's end, a comment that would read back as the
	// document's foot is written as one, so the document formats to itself:
	// a head comment with nothing left to head (a value written as nothing,
	// or inside a flow collection, leaves its head comment pending). Only
	// at the root: a nested mapping's foot is written after the enclosing
	// mapping's remaining keys, which would carry the comment past them.
	// The last key's foot is no such comment, its value written as nothing
	// or not: right under the key's line, it reads back as the key's.
	if event.typ == yaml_MAPPING_END_EVENT && len(emitter.states) > 0 &&
		emitter.states[len(emitter.states)-1] == yaml_EMIT_DOCUMENT_END_STATE {
		var foot []byte

		if len(emitter.head_comment) > 0 {
			foot = yaml_emitter_join_comments(foot, emitter.head_comment)
			emitter.head_comment = emitter.head_comment[:0]
		}

		if len(foot) > 0 {
			emitter.foot_comment = yaml_emitter_join_comments(foot, emitter.foot_comment)
		}
	}

	var held_head []byte

	if event.typ == yaml_MAPPING_END_EVENT {
		emitter.empty_value = false

		// Below the root, a head comment with nothing left to head, the one
		// a value written as nothing left pending, is the last key's
		// foot, with the foot already there: written apart, at the mapping's
		// indent after an empty line, it read back as the document's. Its
		// first block only: a block after an empty line is not a foot, and
		// stays pending for the enclosing context, the document's foot in
		// the end, as the next pass reads it.
		if len(emitter.head_comment) > 0 {
			first, rest, more := bytes.Cut(emitter.head_comment, []byte("\n\n"))
			emitter.tail_comment = yaml_emitter_join_comments(emitter.tail_comment, first)
			emitter.head_comment = emitter.head_comment[:0]

			if more {
				// Held aside while the tail is written below, which writes
				// any pending head with it.
				held_head = append([]byte(nil), rest...)
			}
		}
	}

	if event.typ != yaml_MAPPING_END_EVENT && !yaml_emitter_set_head_apart_from_nested(emitter) {
		return false
	}

	if !yaml_emitter_process_head_comment(emitter) {
		return false
	}

	if len(held_head) > 0 {
		emitter.head_comment = held_head
	}

	if event.typ == yaml_MAPPING_END_EVENT {
		emitter.indent = emitter.indents[len(emitter.indents)-1]
		emitter.indents = emitter.indents[:len(emitter.indents)-1]
		emitter.state = emitter.states[len(emitter.states)-1]
		emitter.states = emitter.states[:len(emitter.states)-1]

		return true
	}

	if !yaml_emitter_write_indent(emitter) {
		return false
	}

	if len(emitter.line_comment) > 0 {
		// [Go] A line comment was provided for the key. That's unusual as the
		//      scanner associates line comments with the value. Either way,
		//      save the line comment and render it appropriately later.
		emitter.key_line_comment = emitter.line_comment
		emitter.key_line_comment_column = emitter.line_comment_column
		emitter.line_comment = nil
		emitter.line_comment_column = 0
	}

	// A key keeps its question mark when a comment stands between that
	// indicator and the key. So it does when its value has a place only
	// the explicit form has: comments between the value indicator and the
	// value on a later line, which after a key written without the
	// question mark are read as the key's line comment and the value's
	// head; and, for a value written as nothing, a line comment, the one
	// on the value indicator's line, which after such a key is read as
	// the key's. The reader gives that comment to the value whatever the
	// key: this is the only place that chooses the form.
	explicit := len(emitter.indicator_comment) > 0
	if value := yaml_emitter_value_event(emitter); !explicit && value != nil {
		if yaml_emitter_writes_nothing(value) {
			explicit = len(value.line_comment) > 0 ||
				len(value.indicator_comment) > 0 && value.indicator_comment[0] != '\n'
		} else {
			explicit = len(value.indicator_comment) > 0
		}

		// So it does for the comments before its value's indicator, a
		// place the other form has none of.
		explicit = explicit || len(value.indicator_head_comment) > 0
	}

	if !explicit && yaml_emitter_check_simple_key(emitter) {
		emitter.states = append(emitter.states, yaml_EMIT_BLOCK_MAPPING_SIMPLE_VALUE_STATE)
		return yaml_emitter_emit_node(emitter, event, false, false, true, true)
	}

	if !yaml_emitter_write_indicator(emitter, []byte{'?'}, true, false, true) {
		return false
	}

	emitter.leaf_indicated = true

	// A scalar's line comment is written on the scalar's own line: after
	// the value indicator it would be read as that line's.
	leaf := event.typ == yaml_SCALAR_EVENT || event.typ == yaml_ALIAS_EVENT
	if leaf {
		emitter.line_comment, emitter.line_comment_column = emitter.key_line_comment, emitter.key_line_comment_column
		emitter.key_line_comment, emitter.key_line_comment_column = nil, 0
	}

	// A collection with nothing in it is written in brackets, on one
	// line, and its line comment after the closing one, where it is read.
	if !leaf && len(emitter.key_line_comment) > 0 &&
		(yaml_emitter_check_empty_sequence(emitter) || yaml_emitter_check_empty_mapping(emitter)) {
		end := &emitter.events[emitter.events_head+1]
		end.line_comment = yaml_emitter_join_line(emitter.key_line_comment, end.line_comment)
		end.line_comment_column = emitter.key_line_comment_column
		emitter.key_line_comment, emitter.key_line_comment_column = nil, 0
	}

	emitter.explicit_key_comments = append(emitter.explicit_key_comments,
		yaml_key_comment_t{emitter.key_line_comment, emitter.key_line_comment_column, 0})
	emitter.key_line_comment, emitter.key_line_comment_column = nil, 0

	emitter.states = append(emitter.states, yaml_EMIT_BLOCK_MAPPING_VALUE_STATE)

	if !yaml_emitter_process_indicator_comment(emitter, event) {
		return false
	}

	if !yaml_emitter_emit_node(emitter, event, false, false, true, false) {
		return false
	}

	if leaf {
		return yaml_emitter_process_line_comment(emitter)
	}

	return true
}

// yaml_emitter_process_indicator_comment writes the comment of the line of
// the indicator just written, at the end of that line, with its lines past
// the first under it, and starts the line under them for the node: at the
// indent a block collection under the indicator takes, which the collection
// writes itself. A node written as nothing has no later line: the comment
// is its line's.
func yaml_emitter_process_indicator_comment(emitter *yaml_emitter_t, event *yaml_event_t) bool {
	if len(emitter.indicator_comment) == 0 {
		return true
	}

	comment, column := emitter.indicator_comment, emitter.indicator_comment_column
	emitter.indicator_comment, emitter.indicator_comment_column = nil, 0

	if yaml_emitter_writes_nothing(event) {
		// The lines under the indicator's have no node to stand over, as a
		// head comment of such a node has none: they stay pending with it.
		// A line comment is one line, and with none on the indicator's line
		// nothing is written on it, not the space before a comment.
		line, under, _ := bytes.Cut(comment, []byte{'\n'})

		switch {
		case len(line) == 0:
		case len(emitter.line_comment) > 0:
			emitter.line_comment = append(append(append([]byte{}, line...), ' '), emitter.line_comment...)
		default:
			emitter.line_comment, emitter.line_comment_column = append([]byte{}, line...), column
		}

		if under = bytes.Trim(under, "\n"); len(under) > 0 {
			emitter.head_comment = yaml_emitter_join_comments(emitter.head_comment, append([]byte{}, under...))
		}

		return true
	}

	block := event.typ == yaml_SEQUENCE_START_EVENT && event.sequence_style() != yaml_FLOW_SEQUENCE_STYLE &&
		!yaml_emitter_check_empty_sequence(emitter) ||
		event.typ == yaml_MAPPING_START_EVENT && event.mapping_style() != yaml_FLOW_MAPPING_STYLE &&
			!yaml_emitter_check_empty_mapping(emitter)

	// The first token of a block collection that writes no property is
	// its first entry's, at the column the collection gives it, a dash's
	// at its key's when sequences are not indented: the lines under the
	// indicator's stand where that entry's head comment does, and are
	// written with it, by its writer.
	if block && len(emitter.anchor_data.anchor)+len(emitter.tag_data.handle)+len(emitter.tag_data.suffix) == 0 {
		// Those after the bracket the collection is written without
		// follow them.
		yaml_emitter_head_open_comment(emitter, event)

		line, under, _ := bytes.Cut(comment, []byte{'\n'})

		if rest := bytes.TrimLeft(under, "\n"); len(rest) > 0 {
			// The break that sets the line's comment apart from the
			// comments under it: an empty line before them.
			apart := len(line) > 0 && bytes.HasPrefix(under, []byte{'\n'})

			under = append([]byte{}, rest...)
			if apart {
				under = append([]byte{yaml_EMPTY_LINE, '\n'}, under...)
			}

			entry := &emitter.events[emitter.events_head+1]
			entry.head_comment = yaml_emitter_join_comments(under, entry.head_comment)
		}

		if len(line) == 0 {
			return true
		}

		return yaml_emitter_pad_line_comment(emitter, column) && yaml_emitter_write_comment(emitter, line)
	}

	if !yaml_emitter_increase_indent(emitter, false, false) {
		return false
	}

	target := emitter.indent

	if comment[0] != '\n' && !yaml_emitter_pad_line_comment(emitter, column) {
		return false
	}

	if !yaml_emitter_write_comment(emitter, comment) {
		return false
	}

	emitter.indent = emitter.indents[len(emitter.indents)-1]
	emitter.indents = emitter.indents[:len(emitter.indents)-1]

	if block {
		return true
	}

	for emitter.column < target {
		if !put(emitter, ' ') {
			return false
		}
	}

	emitter.whitespace = true
	emitter.indention = true

	return true
}

// Expect a block value node.
func yaml_emitter_emit_block_mapping_value(emitter *yaml_emitter_t, event *yaml_event_t, simple bool) bool {
	if simple {
		if !yaml_emitter_write_indicator(emitter, []byte{':'}, false, false, false) {
			return false
		}
	} else {
		last := len(emitter.explicit_key_comments) - 1
		held := emitter.explicit_key_comments[last]
		emitter.explicit_key_comments = emitter.explicit_key_comments[:last]
		emitter.key_line_comment, emitter.key_line_comment_column = nil, 0

		// No comment crosses the value indicator: the line comment of a
		// key that is a block collection, whose last line is its last
		// entry's, takes a line of its own under the key, at the column of
		// its entries, where it is read as the key's, before the comments
		// before the indicator.
		if len(held.text) > 0 && !yaml_emitter_write_key_comment(emitter, held) {
			return false
		}

		// The lines before the value indicator are the place of the
		// comments read there, and of what is pending, a key's comment
		// that had no node to stand over: written under the indicator
		// they read back as the indicator's comment. The value's head
		// comment stands after the indicator.
		if !yaml_emitter_write_indicator_head(emitter, event.indicator_head_comment) {
			return false
		}

		if !yaml_emitter_write_indent(emitter) {
			return false
		}

		if !yaml_emitter_write_indicator(emitter, []byte{':'}, true, false, true) {
			return false
		}

		emitter.explicit_value_open = true
		emitter.leaf_indicated = true

		// Under the indicator the value's head comment follows the
		// indicator's comments: the two are one text there, and read
		// back as the indicator's.
		if len(emitter.indicator_comment) > 0 && len(emitter.head_comment) > 0 && !yaml_emitter_writes_nothing(event) {
			emitter.indicator_comment = yaml_emitter_join_comments(
				append([]byte(nil), emitter.indicator_comment...), emitter.head_comment,
			)
			emitter.head_comment = emitter.head_comment[:0]
		}
	}

	// A value written on its key's line has no line for the comment over
	// it, which stayed pending and headed the next key, or closed the
	// mapping as a foot: another node's comment on the next pass. Such a
	// value takes a line of its own under its comment, as it was read.
	//
	// So does the value of a key that has a line comment: the comment
	// stands between the key and the value, and stays there.
	//
	// A block collection that opens with properties writes them on the
	// key's line: under a comment they take the next line too, and the
	// collection its own indent from there.
	properties := (event.typ == yaml_MAPPING_START_EVENT || event.typ == yaml_SEQUENCE_START_EVENT) &&
		event.sequence_style() != yaml_FLOW_SEQUENCE_STYLE &&
		(len(event.anchor) > 0 || len(event.tag) > 0 && !event.implicit)

	// The comments under a value indicator with none on its line are
	// written as a head comment under that line is: the two are one text,
	// and read back as these. Before a block collection that writes no
	// property they are its first entry's to write.
	if len(emitter.indicator_comment) > 0 && emitter.indicator_comment[0] == '\n' &&
		(properties || yaml_emitter_shares_key_line(event) || yaml_emitter_writes_nothing(event) ||
			yaml_emitter_check_empty_sequence(emitter) || yaml_emitter_check_empty_mapping(emitter)) {
		emitter.head_comment = yaml_emitter_join_comments(emitter.head_comment, emitter.indicator_comment[1:])
		emitter.indicator_comment, emitter.indicator_comment_column = nil, 0
	}

	apart := len(emitter.head_comment)+len(emitter.key_line_comment) > 0 &&
		(properties || yaml_emitter_shares_key_line(event))

	if len(emitter.key_line_comment) > 0 {
		// [Go] Line comments are generally associated with the value, but when there's
		//      no value on the same line as a mapping key they end up attached to the
		//      key itself.
		if apart {
			// The value leaves the key's line, and the comment stays on it.
			if !yaml_emitter_process_key_line_comment(emitter) {
				return false
			}
		} else if event.typ == yaml_SCALAR_EVENT {
			// A scalar is coming, and writes the line comment as its own:
			// before its own, if it has one, on the one line there is.
			if len(emitter.line_comment) > 0 {
				emitter.key_line_comment = append(append(emitter.key_line_comment, ' '), emitter.line_comment...)
			} else {
				emitter.line_comment_column = emitter.key_line_comment_column
			}

			emitter.line_comment = emitter.key_line_comment
			emitter.key_line_comment = nil
			emitter.key_line_comment_column = 0
		} else if event.sequence_style() != yaml_FLOW_SEQUENCE_STYLE && (event.typ == yaml_MAPPING_START_EVENT || event.typ == yaml_SEQUENCE_START_EVENT) {
			// An indented block follows, so write the comment right now.
			if !yaml_emitter_process_key_line_comment(emitter) {
				return false
			}
		}
	}

	emitter.states = append(emitter.states, yaml_EMIT_BLOCK_MAPPING_KEY_STATE)

	if !yaml_emitter_process_indicator_comment(emitter, event) {
		return false
	}

	if apart {
		// The indent a block under this key would take.
		if !yaml_emitter_increase_indent(emitter, false, false) {
			return false
		}

		if !yaml_emitter_process_head_comment(emitter) {
			return false
		}

		if !yaml_emitter_write_indent(emitter) {
			return false
		}

		if properties {
			emitter.indent = emitter.indents[len(emitter.indents)-1]
			emitter.indents = emitter.indents[:len(emitter.indents)-1]
			apart = false
		}
	}

	emitter.value_apart = apart
	written := yaml_emitter_emit_node(emitter, event, false, false, true, false)
	emitter.value_apart = false

	if !written {
		return false
	}

	if apart {
		emitter.indent = emitter.indents[len(emitter.indents)-1]
		emitter.indents = emitter.indents[:len(emitter.indents)-1]
	}

	// The lines under the line of a value written as nothing, and its own
	// foot, are read as its key's foot comment: what writes that one
	// writes them, with it.
	if event.typ == yaml_SCALAR_EVENT && emitter.empty_value {
		if line, under, found := bytes.Cut(emitter.line_comment, []byte{'\n'}); found {
			emitter.value_tail = yaml_emitter_join_comments(emitter.value_tail, under)
			emitter.line_comment = line
		}

		if len(emitter.foot_comment) > 0 {
			emitter.value_tail = yaml_emitter_join_comments(emitter.value_tail, emitter.foot_comment)
			emitter.foot_comment = nil
		}
	}

	if !yaml_emitter_process_line_comment(emitter) {
		return false
	}

	if !yaml_emitter_process_foot_comment(emitter) {
		return false
	}

	return true
}

// yaml_emitter_write_indicator_head writes before, the comments that stood
// before the value indicator about to be written, on lines of their own at
// its column, after what is pending. The value's head comment stays for
// the lines after the indicator.
func yaml_emitter_write_indicator_head(emitter *yaml_emitter_t, before []byte) bool {
	head := emitter.head_comment

	emitter.head_comment = append([]byte(nil), before...)

	written := yaml_emitter_process_head_comment(emitter)

	emitter.head_comment = head

	return written
}

// yaml_emitter_write_key_comment writes the line comment of a key that is
// a block collection on lines of its own under the key, at the indent of
// its entries.
func yaml_emitter_write_key_comment(emitter *yaml_emitter_t, held yaml_key_comment_t) bool {
	head, tail, indent := emitter.head_comment, emitter.tail_comment, emitter.indent
	emitter.head_comment, emitter.tail_comment, emitter.indent = held.text, nil, held.indent

	written := yaml_emitter_process_head_comment(emitter)

	emitter.head_comment, emitter.tail_comment, emitter.indent = head, tail, indent

	return written
}

// yaml_emitter_set_key_entries_indent records the indent of the entries of
// the block collection that is the explicit key being written, which its
// line comment is written at: the indent that collection's first entry
// just took. The key's value is the state it returns to.
func yaml_emitter_set_key_entries_indent(emitter *yaml_emitter_t) {
	if len(emitter.states) == 0 || emitter.states[len(emitter.states)-1] != yaml_EMIT_BLOCK_MAPPING_VALUE_STATE ||
		len(emitter.explicit_key_comments) == 0 {
		return
	}

	emitter.explicit_key_comments[len(emitter.explicit_key_comments)-1].indent = emitter.indent
}

// yaml_emitter_join_line is the comments a and b on one line.
func yaml_emitter_join_line(a, b []byte) []byte {
	if len(b) == 0 {
		return append([]byte(nil), a...)
	}

	return append(append(append([]byte(nil), a...), ' '), b...)
}

// yaml_emitter_process_key_line_comment writes the key's line comment on
// the key's line, and leaves the value's own, if any, for the value.
func yaml_emitter_process_key_line_comment(emitter *yaml_emitter_t) bool {
	emitter.line_comment, emitter.key_line_comment = emitter.key_line_comment, emitter.line_comment
	emitter.line_comment_column, emitter.key_line_comment_column = emitter.key_line_comment_column, emitter.line_comment_column

	if !yaml_emitter_process_line_comment(emitter) {
		return false
	}

	emitter.line_comment, emitter.key_line_comment = emitter.key_line_comment, emitter.line_comment
	emitter.line_comment_column, emitter.key_line_comment_column = emitter.key_line_comment_column, emitter.line_comment_column

	return true
}

// yaml_emitter_writes_nothing reports whether event is a scalar written as
// nothing: an empty plain one with no anchor and no tag to write.
func yaml_emitter_writes_nothing(event *yaml_event_t) bool {
	return event.typ == yaml_SCALAR_EVENT && !yaml_emitter_shares_key_line(event)
}

// yaml_emitter_value_event returns the event that starts the value of the
// key the first queued event starts, when that key may be written without
// a question mark, and nil for any other key.
func yaml_emitter_value_event(emitter *yaml_emitter_t) *yaml_event_t {
	after := 1
	if yaml_emitter_check_empty_sequence(emitter) || yaml_emitter_check_empty_mapping(emitter) {
		after = 2
	} else if typ := emitter.events[emitter.events_head].typ; typ != yaml_SCALAR_EVENT && typ != yaml_ALIAS_EVENT {
		return nil
	}

	if len(emitter.events)-emitter.events_head <= after {
		return nil
	}

	return &emitter.events[emitter.events_head+after]
}

// yaml_emitter_shares_key_line reports whether the value that event starts
// is written on the line of its key: any but a block collection, and a
// scalar written as nothing, which has no text to stand under a comment.
// For a value that has a comment only: a collection with nothing in it is
// written as a flow one whatever its style, and has that style from the
// encoder when it comes from a node, as one with a comment does.
func yaml_emitter_shares_key_line(event *yaml_event_t) bool {
	switch event.typ {
	case yaml_SCALAR_EVENT:
		return len(event.value) > 0 || len(event.anchor) > 0 || len(event.tag) > 0 && !event.implicit ||
			event.scalar_style() != yaml_PLAIN_SCALAR_STYLE
	case yaml_SEQUENCE_START_EVENT:
		return event.sequence_style() == yaml_FLOW_SEQUENCE_STYLE
	case yaml_MAPPING_START_EVENT:
		return event.mapping_style() == yaml_FLOW_MAPPING_STYLE
	}

	return true
}

// Expect a node.
func yaml_emitter_emit_node(emitter *yaml_emitter_t, event *yaml_event_t,
	root, sequence, mapping, simple_key bool,
) bool {
	emitter.root_context = root
	emitter.sequence_context = sequence
	emitter.mapping_context = mapping
	emitter.simple_key_context = simple_key
	emitter.keep_chomped = false

	switch event.typ {
	case yaml_ALIAS_EVENT:
		return yaml_emitter_emit_alias(emitter)
	case yaml_SCALAR_EVENT:
		return yaml_emitter_emit_scalar(emitter, event)
	case yaml_SEQUENCE_START_EVENT:
		return yaml_emitter_emit_sequence_start(emitter, event)
	case yaml_MAPPING_START_EVENT:
		return yaml_emitter_emit_mapping_start(emitter, event)
	default:
		return yaml_emitter_set_emitter_error(emitter,
			fmt.Sprintf("expected SCALAR, SEQUENCE-START, MAPPING-START, or ALIAS, but got %v", event.typ))
	}
}

// Expect ALIAS.
func yaml_emitter_emit_alias(emitter *yaml_emitter_t) bool {
	emitter.leaf_depth = len(emitter.indents)
	emitter.leaf_indicated = false
	emitter.explicit_value_open = false

	if !yaml_emitter_process_anchor(emitter) {
		return false
	}

	if emitter.correct_alias_keys && emitter.simple_key_context &&
		len(emitter.states) > 1 && emitter.states[len(emitter.states)-2] == yaml_EMIT_BLOCK_MAPPING_KEY_STATE {
		if !put(emitter, ' ') {
			return false
		}
	}

	emitter.state = emitter.states[len(emitter.states)-1]
	emitter.states = emitter.states[:len(emitter.states)-1]

	return true
}

// Expect SCALAR.
func yaml_emitter_emit_scalar(emitter *yaml_emitter_t, event *yaml_event_t) bool {
	emitter.leaf_depth = len(emitter.indents)
	emitter.leaf_indicated = false
	emitter.explicit_value_open = false

	if !yaml_emitter_select_scalar_style(emitter, event) {
		return false
	}

	emitter.empty_value = len(event.value) == 0 && emitter.scalar_data.style == yaml_PLAIN_SCALAR_STYLE

	// A key's properties comment of more than one line, which no line
	// comment holds, stands between its properties and its content: written
	// as nothing, the key would have no content after it. A null is written
	// as the word, any other value in quotes.
	if emitter.empty_value && len(emitter.properties_comment) > 0 {
		emitter.empty_value = false

		if len(emitter.tag_data.handle)+len(emitter.tag_data.suffix) == 0 {
			if !yaml_emitter_analyze_scalar(emitter, []byte("null")) {
				return false
			}
		} else {
			emitter.scalar_data.style = yaml_SINGLE_QUOTED_SCALAR_STYLE
			if emitter.quote_style == yaml_DOUBLE_QUOTED_SCALAR_STYLE {
				emitter.scalar_data.style = yaml_DOUBLE_QUOTED_SCALAR_STYLE
			}
		}
	}

	if !yaml_emitter_process_anchor(emitter) {
		return false
	}

	if !yaml_emitter_process_tag(emitter) {
		return false
	}

	if !yaml_emitter_process_properties_comment(emitter, false, emitter.empty_value) {
		return false
	}

	if !yaml_emitter_increase_indent(emitter, true, false) {
		return false
	}

	if !yaml_emitter_process_scalar(emitter) {
		return false
	}

	emitter.indent = emitter.indents[len(emitter.indents)-1]
	emitter.indents = emitter.indents[:len(emitter.indents)-1]
	emitter.state = emitter.states[len(emitter.states)-1]
	emitter.states = emitter.states[:len(emitter.states)-1]

	return true
}

// Expect SEQUENCE-START.
func yaml_emitter_emit_sequence_start(emitter *yaml_emitter_t, event *yaml_event_t) bool {
	block := !(emitter.flow_level > 0 || emitter.canonical || event.sequence_style() == yaml_FLOW_SEQUENCE_STYLE ||
		yaml_emitter_check_empty_sequence(emitter))

	if block {
		emitter.state = yaml_EMIT_BLOCK_SEQUENCE_FIRST_ITEM_STATE

		if !yaml_emitter_indent_properties_line(emitter, event) {
			return false
		}
	}

	if !yaml_emitter_process_anchor(emitter) {
		return false
	}

	if !yaml_emitter_process_tag(emitter) {
		return false
	}

	yaml_emitter_take_open_comment(emitter, event, block)

	if !yaml_emitter_process_properties_comment(emitter, block, false) {
		return false
	}

	if !block {
		emitter.state = yaml_EMIT_FLOW_SEQUENCE_FIRST_ITEM_STATE
		emitter.leaf_indicated = false
		emitter.joined = append(emitter.joined, event.joined)
	}

	return true
}

// yaml_emitter_take_open_comment keeps the comments after the opening
// bracket of the collection event starts for the state that writes the
// bracket. A block collection has no bracket: its first entry heads them.
func yaml_emitter_take_open_comment(emitter *yaml_emitter_t, event *yaml_event_t, block bool) {
	emitter.open_comment, emitter.open_comment_column = nil, 0

	if block {
		yaml_emitter_head_open_comment(emitter, event)

		return
	}

	emitter.open_comment, emitter.open_comment_column = event.open_comment, event.open_comment_column
}

// yaml_emitter_head_open_comment gives the first entry of the block
// collection event starts the comments after the collection's opening
// bracket, which is not written: they stand where that entry's head comment
// does, before it, each on a line of its own, and are written with it, by
// its writer. Once: the lines of the collection's other comments that stand
// there go before them, and are added after this.
func yaml_emitter_head_open_comment(emitter *yaml_emitter_t, event *yaml_event_t) {
	lines := bytes.Trim(event.open_comment, "\n")
	event.open_comment = nil

	if len(lines) == 0 {
		return
	}

	entry := &emitter.events[emitter.events_head+1]
	entry.head_comment = yaml_emitter_join_comments(append([]byte{}, lines...), entry.head_comment)
}

// yaml_emitter_process_open_comment writes the comments after the opening
// bracket just written, before event: the first line at the end of the
// bracket's line, the others under it at the indent of the entries, which
// start on the line under the last, as the closing bracket does when there
// is no entry. The lines between the bracket and the first entry have this
// one writer: the comments pending for that entry are written here, after
// the collection's own, and so are those a mapping with no entry writes
// before its closing brace.
func yaml_emitter_process_open_comment(emitter *yaml_emitter_t, event *yaml_event_t) bool {
	comment, column := emitter.open_comment, emitter.open_comment_column
	emitter.open_comment, emitter.open_comment_column = nil, 0

	// No empty line is read back after a line with no comment, nor before
	// what follows the comments.
	comment = bytes.TrimRight(comment, "\n")
	for bytes.HasPrefix(comment, []byte("\n\n")) {
		comment = comment[1:]
	}

	if len(emitter.head_comment) > 0 && event.typ != yaml_SEQUENCE_END_EVENT {
		comment = append(append(append([]byte{}, comment...), '\n'), emitter.head_comment...)
		emitter.head_comment = nil
	}

	if len(comment) == 0 {
		return true
	}

	if comment[0] != '\n' {
		// The bracket counts as white space, for the entry written next
		// to it.
		emitter.whitespace = false

		if !yaml_emitter_pad_line_comment(emitter, column) {
			return false
		}
	}

	emitter.whitespace = true

	return yaml_emitter_write_comment(emitter, comment)
}

// yaml_emitter_indent_properties_line indents a block collection's anchor
// and tag when they open a line of their own, as after a key's line comment
// that ended the key's line: at the indent the collection's entries take
// when they are indented, which is where the parser expects a value's
// properties. A sequence's dashes may stand at the column of its key; its
// properties may not, and written there the output did not parse. On the
// key's line they follow the key.
func yaml_emitter_indent_properties_line(emitter *yaml_emitter_t, event *yaml_event_t) bool {
	if emitter.column != 0 || (len(event.anchor) == 0 && (len(event.tag) == 0 || event.implicit)) {
		return true
	}

	emitter.bare_start = false

	// The indent of indented entries, as their first one computes it; then
	// back.
	if !yaml_emitter_increase_indent(emitter, false, false) {
		return false
	}

	target := emitter.indent
	emitter.indent = emitter.indents[len(emitter.indents)-1]
	emitter.indents = emitter.indents[:len(emitter.indents)-1]

	for emitter.column < target {
		if !put(emitter, ' ') {
			return false
		}
	}

	emitter.whitespace = true
	emitter.indention = true

	return true
}

// yaml_emitter_process_properties_comment writes the comment of the line of
// the properties just written, at the end of that line, with its lines past
// the first under it, and starts the line under them for the node's
// content. A block collection starts that line itself: the lines past the
// first are written with its first entry's head comment, before it, at
// the indent the collection gives that entry. A scalar written as nothing
// has no later line: the comment is its line's.
func yaml_emitter_process_properties_comment(emitter *yaml_emitter_t, block, nothing bool) bool {
	comment, column := emitter.properties_comment, emitter.properties_comment_column
	if len(comment) == 0 {
		return true
	}

	emitter.properties_comment, emitter.properties_comment_column = nil, 0

	if nothing {
		yaml_emitter_join_properties_comment_to_line(emitter, comment, column)

		return true
	}

	// No empty line is read back after a line with no comment, nor before
	// the content.
	comment = bytes.TrimRight(comment, "\n")
	for bytes.HasPrefix(comment, []byte("\n\n")) {
		comment = comment[1:]
	}

	if len(comment) == 0 {
		return true
	}

	target := emitter.indent

	switch {
	case block:
		first, under, _ := bytes.Cut(comment, []byte{'\n'})

		if len(under) > 0 {
			// The break that sets the line's comment apart from the
			// comments under it: an empty line before them.
			apart := under[0] == '\n' && !yaml_is_empty_line(under, 1)

			under = append([]byte{}, bytes.TrimLeft(under, "\n")...)
			if apart {
				under = append([]byte{yaml_EMPTY_LINE, '\n'}, under...)
			}

			entry := &emitter.events[emitter.events_head+1]
			entry.head_comment = yaml_emitter_join_comments(under, entry.head_comment)
		}

		if len(first) == 0 {
			return true
		}

		comment = first
	case emitter.flow_level == 0 && !emitter.value_apart:
		// The indent a block under the indicator before the node takes;
		// a value on a line of its own has it already.
		if !yaml_emitter_increase_indent(emitter, false, false) {
			return false
		}

		target = emitter.indent
		emitter.indent = emitter.indents[len(emitter.indents)-1]
		emitter.indents = emitter.indents[:len(emitter.indents)-1]
	}

	if comment[0] != '\n' && !yaml_emitter_pad_line_comment(emitter, column) {
		return false
	}

	// As after an indent: at column 0 the comment's next line would take
	// a break of its own first.
	emitter.whitespace = true

	indent := emitter.indent
	emitter.indent = target
	written := yaml_emitter_write_comment(emitter, comment)
	emitter.indent = indent

	if !written || block {
		return written
	}

	for emitter.column < target {
		if !put(emitter, ' ') {
			return false
		}
	}

	emitter.whitespace = true
	emitter.indention = true

	return true
}

// yaml_emitter_explicit_key_comment is whether event, a mapping's key, has a
// properties comment of more than one line: the line of a simple key ends
// with its value indicator, and holds one. A flow mapping's first key is
// judged before the mapping's level is entered.
func yaml_emitter_explicit_key_comment(emitter *yaml_emitter_t, event *yaml_event_t) bool {
	switch emitter.state {
	case yaml_EMIT_BLOCK_MAPPING_FIRST_KEY_STATE, yaml_EMIT_BLOCK_MAPPING_KEY_STATE,
		yaml_EMIT_FLOW_MAPPING_FIRST_KEY_STATE, yaml_EMIT_FLOW_MAPPING_KEY_STATE, yaml_EMIT_FLOW_MAPPING_TRAIL_KEY_STATE:
	default:
		return false
	}

	return bytes.Contains(bytes.Trim(event.properties_comment, "\n"), []byte{'\n'})
}

// yaml_emitter_join_properties_comment_to_line makes comment, that of the
// properties of a node with no content to write under them, one with the
// node's line comment: its first line and the line comment share the line,
// and its other lines follow, with no empty line, which a line comment has
// not.
func yaml_emitter_join_properties_comment_to_line(emitter *yaml_emitter_t, comment []byte, column int) {
	var text []byte

	for i, line := range bytes.Split(comment, []byte{'\n'}) {
		if len(line) == 0 {
			continue
		}

		if len(text) > 0 {
			text = append(text, '\n')
		} else if i == 0 {
			emitter.line_comment_column = column
		}

		text = append(text, line...)

		if len(emitter.line_comment) > 0 {
			text = append(append(text, ' '), emitter.line_comment...)
			emitter.line_comment = nil
		}
	}

	if len(text) > 0 {
		emitter.line_comment = text
	}
}

// Expect MAPPING-START.
func yaml_emitter_emit_mapping_start(emitter *yaml_emitter_t, event *yaml_event_t) bool {
	block := !(emitter.flow_level > 0 || emitter.canonical || event.mapping_style() == yaml_FLOW_MAPPING_STYLE ||
		yaml_emitter_check_empty_mapping(emitter))

	if block {
		emitter.state = yaml_EMIT_BLOCK_MAPPING_FIRST_KEY_STATE

		if !yaml_emitter_indent_properties_line(emitter, event) {
			return false
		}
	}

	if !yaml_emitter_process_anchor(emitter) {
		return false
	}

	if !yaml_emitter_process_tag(emitter) {
		return false
	}

	yaml_emitter_take_open_comment(emitter, event, block)

	if !yaml_emitter_process_properties_comment(emitter, block, false) {
		return false
	}

	if !block {
		emitter.state = yaml_EMIT_FLOW_MAPPING_FIRST_KEY_STATE
		emitter.leaf_indicated = false
	}

	return true
}

// yaml_emitter_check_empty_document reports a document whose root, the
// event after the document's start, is written as nothing: an empty plain
// scalar with no anchor and no tag. With no start marker the text holds no
// document, and the comments written for it are read as no node's.
func yaml_emitter_check_empty_document(emitter *yaml_emitter_t) bool {
	if len(emitter.events)-emitter.events_head < 2 {
		return false
	}

	return yaml_emitter_written_as_nothing(&emitter.events[emitter.events_head+1])
}

// yaml_emitter_written_as_nothing reports a root event written as nothing.
func yaml_emitter_written_as_nothing(root *yaml_event_t) bool {
	style := root.scalar_style()

	return root.typ == yaml_SCALAR_EVENT && len(root.value) == 0 && len(root.anchor) == 0 &&
		(len(root.tag) == 0 || root.implicit) &&
		(style == yaml_ANY_SCALAR_STYLE || style == yaml_PLAIN_SCALAR_STYLE)
}

// Check if the next events represent an empty sequence.
func yaml_emitter_check_empty_sequence(emitter *yaml_emitter_t) bool {
	if len(emitter.events)-emitter.events_head < 2 {
		return false
	}

	return emitter.events[emitter.events_head].typ == yaml_SEQUENCE_START_EVENT &&
		emitter.events[emitter.events_head+1].typ == yaml_SEQUENCE_END_EVENT
}

// Check if the next events represent an empty mapping.
func yaml_emitter_check_empty_mapping(emitter *yaml_emitter_t) bool {
	if len(emitter.events)-emitter.events_head < 2 {
		return false
	}

	return emitter.events[emitter.events_head].typ == yaml_MAPPING_START_EVENT &&
		emitter.events[emitter.events_head+1].typ == yaml_MAPPING_END_EVENT
}

// Check if the next node can be expressed as a simple key.
func yaml_emitter_check_simple_key(emitter *yaml_emitter_t) bool {
	// A comment between a key's properties and its content ends their
	// line, and a simple key is on one line.
	if len(emitter.properties_comment) > 0 {
		return false
	}

	// So does one after a collection's opening bracket: a node that is no
	// collection has none written there.
	if key := &emitter.events[emitter.events_head]; len(bytes.Trim(key.open_comment, "\n")) > 0 &&
		(key.typ == yaml_SEQUENCE_START_EVENT || key.typ == yaml_MAPPING_START_EVENT) {
		return false
	}

	length := 0

	switch emitter.events[emitter.events_head].typ {
	case yaml_ALIAS_EVENT:
		length += len(emitter.anchor_data.anchor)
	case yaml_SCALAR_EVENT:
		// A folded scalar that no block can hold is written in quotes, as
		// its text: a key is judged by what is written. So is one whose
		// lines would have it written in quotes on the key's line.
		if (!emitter.scalar_data.block_allowed || emitter.flow_level > 0 ||
			emitter.split_quoted && emitter.scalar_data.multiline) &&
			!yaml_emitter_fold_scalar(emitter, &emitter.events[emitter.events_head]) {
			return false
		}

		// A key that holds a line break is written in double quotes, with
		// the break as its escape, whatever its style: judged by its style
		// here, it would be a simple key only once it is written in them.
		if emitter.scalar_data.multiline && !emitter.split_quoted {
			return false
		}

		length += len(emitter.anchor_data.anchor) +
			len(emitter.tag_data.handle) +
			len(emitter.tag_data.suffix) +
			len(emitter.scalar_data.value)
	case yaml_SEQUENCE_START_EVENT:
		if !yaml_emitter_check_empty_sequence(emitter) {
			return false
		}

		length += len(emitter.anchor_data.anchor) +
			len(emitter.tag_data.handle) +
			len(emitter.tag_data.suffix)
	case yaml_MAPPING_START_EVENT:
		if !yaml_emitter_check_empty_mapping(emitter) {
			return false
		}

		length += len(emitter.anchor_data.anchor) +
			len(emitter.tag_data.handle) +
			len(emitter.tag_data.suffix)
	default:
		return false
	}

	return length <= 128
}

// Determine an acceptable scalar style.
func yaml_emitter_select_scalar_style(emitter *yaml_emitter_t, event *yaml_event_t) bool {
	no_tag := len(emitter.tag_data.handle) == 0 && len(emitter.tag_data.suffix) == 0
	if no_tag && !event.implicit && !event.quoted_implicit {
		return yaml_emitter_set_emitter_error(emitter, "neither tag nor implicit flags are specified")
	}

	style := event.scalar_style()
	if style == yaml_ANY_SCALAR_STYLE {
		style = yaml_PLAIN_SCALAR_STYLE
	}

	if emitter.canonical {
		style = yaml_DOUBLE_QUOTED_SCALAR_STYLE
	}

	if emitter.simple_key_context && emitter.scalar_data.multiline {
		style = yaml_DOUBLE_QUOTED_SCALAR_STYLE
	}

	if style == yaml_PLAIN_SCALAR_STYLE {
		quoted := yaml_SINGLE_QUOTED_SCALAR_STYLE
		if emitter.quote_style == yaml_DOUBLE_QUOTED_SCALAR_STYLE {
			quoted = yaml_DOUBLE_QUOTED_SCALAR_STYLE
		}

		if emitter.flow_level > 0 && !emitter.scalar_data.flow_plain_allowed ||
			emitter.flow_level == 0 && !emitter.scalar_data.block_plain_allowed {
			style = quoted
		}

		if len(emitter.scalar_data.value) == 0 && (emitter.flow_level > 0 || emitter.simple_key_context) {
			style = quoted
		}

		// With no quotes and no tag a scalar is what its text resolves to,
		// and in quotes a string. One that is none stays as it is where
		// only its colons ask for quotes, a timestamp in a flow collection,
		// and takes its tag before the quotes anywhere else.
		if style == quoted && no_tag && event.implicit {
			if tag, _ := resolve("", string(emitter.scalar_data.value)); tag != strTag {
				if emitter.flow_level > 0 && emitter.scalar_data.flow_plain_but_colons {
					style = yaml_PLAIN_SCALAR_STYLE
				} else if !yaml_emitter_analyze_tag(emitter, []byte(longTag(tag))) {
					return false
				}
			}
		}

		if no_tag && !event.implicit {
			style = quoted
		}
	}

	if style == yaml_LITERAL_SCALAR_STYLE || style == yaml_FOLDED_SCALAR_STYLE {
		if !emitter.scalar_data.block_allowed || emitter.flow_level > 0 || emitter.simple_key_context {
			if !yaml_emitter_fold_scalar(emitter, event) {
				return false
			}

			style = yaml_DOUBLE_QUOTED_SCALAR_STYLE
			if emitter.quote_style == yaml_SINGLE_QUOTED_SCALAR_STYLE {
				style = yaml_SINGLE_QUOTED_SCALAR_STYLE
			}
		}
	}

	if style == yaml_SINGLE_QUOTED_SCALAR_STYLE {
		if !emitter.scalar_data.single_quoted_allowed {
			style = yaml_DOUBLE_QUOTED_SCALAR_STYLE
		}
	}

	if no_tag && !event.quoted_implicit && style != yaml_PLAIN_SCALAR_STYLE {
		emitter.tag_data.handle = []byte{'!'}
	}

	emitter.scalar_data.style = style

	return true
}

// The lines of a folded scalar, read as lines, are no text until folded:
// quotes hold the text. The scalar is analyzed as its text, once, and is
// no block scalar from then on.
func yaml_emitter_fold_scalar(emitter *yaml_emitter_t, event *yaml_event_t) bool {
	if emitter.scalar_data.folded || !emitter.assume_folded_as_literal ||
		event.scalar_style() != yaml_FOLDED_SCALAR_STYLE {
		return true
	}

	if !yaml_emitter_analyze_scalar(emitter, yaml_emitter_fold_lines(emitter.scalar_data.value)) {
		return false
	}

	emitter.scalar_data.folded, emitter.scalar_data.block_allowed = true, false

	return true
}

// The text that the lines of a folded scalar stand for: the line break
// between two lines that start with no blank is a space, and nothing when
// empty lines follow it.
func yaml_emitter_fold_lines(lines []byte) []byte {
	var (
		text, leading_break, trailing_breaks []byte
		leading_blank                        bool
	)

	for pos := 0; pos < len(lines); {
		start := pos
		for pos < len(lines) && !is_break(lines, pos) {
			pos++
		}

		line := lines[start:pos]

		start = pos
		if pos < len(lines) {
			pos += width(lines[pos])
		}

		line_break := lines[start:pos]

		if len(line) == 0 {
			trailing_breaks = append(trailing_breaks, line_break...)

			continue
		}

		blank := is_blank(line, 0)
		if !leading_blank && !blank && len(leading_break) > 0 && leading_break[0] == '\n' {
			if len(trailing_breaks) == 0 {
				text = append(text, ' ')
			}
		} else {
			text = append(text, leading_break...)
		}

		text = append(text, trailing_breaks...)
		text = append(text, line...)
		leading_break, trailing_breaks, leading_blank = line_break, trailing_breaks[:0], blank
	}

	return append(append(text, leading_break...), trailing_breaks...)
}

// Write an anchor.
func yaml_emitter_process_anchor(emitter *yaml_emitter_t) bool {
	if emitter.anchor_data.anchor == nil {
		return true
	}

	c := []byte{'&'}
	if emitter.anchor_data.alias {
		c[0] = '*'
	}

	if !yaml_emitter_write_indicator(emitter, c, true, false, false) {
		return false
	}

	return yaml_emitter_write_anchor(emitter, emitter.anchor_data.anchor)
}

// Write a tag.
func yaml_emitter_process_tag(emitter *yaml_emitter_t) bool {
	if len(emitter.tag_data.handle) == 0 && len(emitter.tag_data.suffix) == 0 {
		return true
	}

	if len(emitter.tag_data.handle) > 0 {
		if !yaml_emitter_write_tag_handle(emitter, emitter.tag_data.handle) {
			return false
		}

		if len(emitter.tag_data.suffix) > 0 {
			if !yaml_emitter_write_tag_content(emitter, emitter.tag_data.suffix, false, false) {
				return false
			}
		}
	} else {
		// [Go] Allocate these slices elsewhere.
		if !yaml_emitter_write_indicator(emitter, []byte("!<"), true, false, false) {
			return false
		}

		if !yaml_emitter_write_tag_content(emitter, emitter.tag_data.suffix, false, true) {
			return false
		}

		if !yaml_emitter_write_indicator(emitter, []byte{'>'}, false, false, false) {
			return false
		}
	}

	return true
}

// Write a scalar. Its empty lines are its content.
func yaml_emitter_process_scalar(emitter *yaml_emitter_t) bool {
	emitter.own_break = true
	written := yaml_emitter_write_scalar(emitter)
	emitter.own_break = false

	if emitter.keep_chomped {
		emitter.kept_line = emitter.line + 1
	}

	return written
}

func yaml_emitter_write_scalar(emitter *yaml_emitter_t) bool {
	switch emitter.scalar_data.style {
	case yaml_PLAIN_SCALAR_STYLE:
		return yaml_emitter_write_plain_scalar(emitter, emitter.scalar_data.value, !emitter.simple_key_context)

	case yaml_SINGLE_QUOTED_SCALAR_STYLE:
		return yaml_emitter_write_single_quoted_scalar(emitter, emitter.scalar_data.value, !emitter.simple_key_context)

	case yaml_DOUBLE_QUOTED_SCALAR_STYLE:
		return yaml_emitter_write_double_quoted_scalar(emitter, emitter.scalar_data.value, !emitter.simple_key_context)

	case yaml_LITERAL_SCALAR_STYLE:
		return yaml_emitter_write_literal_scalar(emitter, emitter.scalar_data.value)

	case yaml_FOLDED_SCALAR_STYLE:
		return yaml_emitter_write_folded_scalar(emitter, emitter.scalar_data.value)
	}

	panic("unknown scalar style")
}

// Write a head comment.
func yaml_emitter_process_head_comment(emitter *yaml_emitter_t) bool {
	if len(emitter.tail_comment) > 0 {
		if !yaml_emitter_write_comment_indent(emitter, emitter.tail_comment) {
			return false
		}

		if !yaml_emitter_write_comment(emitter, emitter.tail_comment) {
			return false
		}

		emitter.tail_comment = emitter.tail_comment[:0]

		yaml_emitter_set_foot_apart(emitter)
	}

	if len(emitter.head_comment) == 0 {
		return true
	}

	// After an explicit key's value indicator the line counts as indented,
	// and the indent's write would put the comment on it, where it reads
	// back as a line comment: the comment takes the next line. That line
	// is started: at no indent, the indent's write would break it again.
	if emitter.explicit_value_open && emitter.column > 0 {
		if !put_break(emitter) {
			return false
		}

		emitter.whitespace = true
	}

	emitter.explicit_value_open = false

	// A dash or a question mark ends the line so far: written on it, the
	// comment would be read as that line's, not as one on a line of its
	// own under it. It takes the next line.
	if emitter.column > 0 && emitter.indention && !emitter.whitespace && !yaml_is_empty_line(emitter.head_comment, 0) {
		if !put_break(emitter) {
			return false
		}

		emitter.whitespace = true
	}

	if !yaml_emitter_write_comment_indent(emitter, emitter.head_comment) {
		return false
	}

	if !yaml_emitter_write_comment(emitter, emitter.head_comment) {
		return false
	}

	emitter.head_comment = emitter.head_comment[:0]

	return true
}

// Write an line comment.
func yaml_emitter_process_line_comment(emitter *yaml_emitter_t) bool {
	if len(emitter.line_comment) == 0 {
		return true
	}

	// A line comment is one line. Two unfolded together, one inside a flow
	// collection and one after it, were written over two lines with an
	// empty line between, which read back as a line comment and a
	// document foot; the lines past the first follow as a foot instead,
	// adjacent, which reads back the same.
	if i := bytes.IndexByte(emitter.line_comment, '\n'); i >= 0 {
		rest := append([]byte(nil), emitter.line_comment[i+1:]...)
		emitter.line_comment = emitter.line_comment[:i]
		emitter.foot_comment = yaml_emitter_join_comments(rest, emitter.foot_comment)
	}

	if !yaml_emitter_pad_line_comment(emitter, emitter.line_comment_column) {
		return false
	}

	if !yaml_emitter_write_comment(emitter, emitter.line_comment) {
		return false
	}

	emitter.line_comment = emitter.line_comment[:0]
	emitter.line_comment_column = 0

	return true
}

// yaml_emitter_pad_line_comment writes the spaces before a comment at the
// end of the line being written, whose '#' was at column in the source.
func yaml_emitter_pad_line_comment(emitter *yaml_emitter_t, column int) bool {
	if emitter.whitespace {
		return true
	}

	pad := emitter.pad_line_comments
	// Restore the author's alignment if asked: keep the '#' at the column
	// it had in the source.
	// If the reformatted content would collide, fall back to pad_line_comments.
	if emitter.preserve_comment_indents && column > emitter.column {
		if gap := column - emitter.column; gap > pad {
			pad = gap
		}
	}
	// Insert as many spaces before the line comment as requested.
	for range pad {
		if !put(emitter, ' ') {
			return false
		}
	}

	return true
}

// Write a foot comment.
func yaml_emitter_process_foot_comment(emitter *yaml_emitter_t) bool {
	if len(emitter.foot_comment) == 0 {
		return true
	}

	if !yaml_emitter_write_comment_indent(emitter, emitter.foot_comment) {
		return false
	}

	if !yaml_emitter_write_comment(emitter, emitter.foot_comment) {
		return false
	}

	emitter.foot_comment = emitter.foot_comment[:0]

	yaml_emitter_set_foot_apart(emitter)

	return true
}

// yaml_emitter_set_foot_apart has an empty line written after the foot
// comment just written, before what comes next at its indent. Not inside a
// flow collection: read there, a comment before an entry heads it, and the
// empty line after a head is not written.
func yaml_emitter_set_foot_apart(emitter *yaml_emitter_t) {
	if emitter.flow_level > 0 {
		return
	}

	emitter.foot_indent = max(emitter.indent, 0)
}

// Check a document's directives, and take the handles of its %TAG ones for
// the tags of the document.
func yaml_emitter_analyze_directives(emitter *yaml_emitter_t, directives []yaml_directive_t) bool {
	versions := 0

	for i := range directives {
		directive := &directives[i]

		if directive.version != nil {
			versions++
			if versions > 1 {
				return yaml_emitter_set_emitter_error(emitter, "duplicate %YAML directive")
			}

			if !yaml_emitter_analyze_version_directive(emitter, directive.version) {
				return false
			}

			continue
		}

		if directive.name != nil {
			continue
		}

		if !yaml_emitter_analyze_tag_directive(emitter, &directive.tag) {
			return false
		}

		if !yaml_emitter_append_tag_directive(emitter, &directive.tag, false) {
			return false
		}
	}

	return true
}

// Write a document's directives, each on its line under its head comment
// and before its line comment. The document's own head comment waits for
// its marker.
func yaml_emitter_write_directives(emitter *yaml_emitter_t, directives []yaml_directive_t) bool {
	head_comment := emitter.head_comment
	line_comment, line_comment_column := emitter.line_comment, emitter.line_comment_column

	for i := range directives {
		directive := &directives[i]

		emitter.head_comment = directive.head_comment
		if !yaml_emitter_process_head_comment(emitter) {
			return false
		}

		if !yaml_emitter_write_indent(emitter) {
			return false
		}

		if !yaml_emitter_write_directive(emitter, directive) {
			return false
		}

		emitter.directed = true
		emitter.line_comment = directive.line_comment
		emitter.line_comment_column = directive.line_comment_column

		if !yaml_emitter_process_line_comment(emitter) {
			return false
		}
	}

	emitter.head_comment = head_comment
	emitter.line_comment, emitter.line_comment_column = line_comment, line_comment_column

	return true
}

func yaml_emitter_write_directive(emitter *yaml_emitter_t, directive *yaml_directive_t) bool {
	if directive.version != nil {
		version := strconv.AppendInt(nil, int64(directive.version.major), 10)
		version = append(version, '.')
		version = strconv.AppendInt(version, int64(directive.version.minor), 10)

		return yaml_emitter_write_indicator(emitter, []byte("%YAML"), true, false, false) &&
			yaml_emitter_write_indicator(emitter, version, true, false, false)
	}

	if directive.name != nil {
		if !yaml_emitter_write_indicator(emitter, append([]byte{'%'}, directive.name...), true, false, false) {
			return false
		}

		for _, parameter := range directive.parameters {
			if !yaml_emitter_write_indicator(emitter, parameter, true, false, false) {
				return false
			}
		}

		return true
	}

	return yaml_emitter_write_indicator(emitter, []byte("%TAG"), true, false, false) &&
		yaml_emitter_write_tag_handle(emitter, directive.tag.handle) &&
		yaml_emitter_write_tag_content(emitter, directive.tag.prefix, true, true)
}

// Check if a %YAML directive is valid.
func yaml_emitter_analyze_version_directive(emitter *yaml_emitter_t, version_directive *yaml_version_directive_t) bool {
	if version_directive.major != 1 || version_directive.minor < 1 {
		return yaml_emitter_set_emitter_error(emitter, "incompatible %YAML directive")
	}

	return true
}

// Check if a %TAG directive is valid.
func yaml_emitter_analyze_tag_directive(emitter *yaml_emitter_t, tag_directive *yaml_tag_directive_t) bool {
	handle := tag_directive.handle
	prefix := tag_directive.prefix

	if len(handle) == 0 {
		return yaml_emitter_set_emitter_error(emitter, "tag handle must not be empty")
	}

	if handle[0] != '!' {
		return yaml_emitter_set_emitter_error(emitter, "tag handle must start with '!'")
	}

	if handle[len(handle)-1] != '!' {
		return yaml_emitter_set_emitter_error(emitter, "tag handle must end with '!'")
	}

	for i := 1; i < len(handle)-1; i += width(handle[i]) {
		if !is_alpha(handle, i) {
			return yaml_emitter_set_emitter_error(emitter, "tag handle must contain alphanumerical characters only")
		}
	}

	if len(prefix) == 0 {
		return yaml_emitter_set_emitter_error(emitter, "tag prefix must not be empty")
	}

	return true
}

// Check if an anchor is valid.
func yaml_emitter_analyze_anchor(emitter *yaml_emitter_t, anchor []byte, alias bool) bool {
	if len(anchor) == 0 {
		problem := "anchor value must not be empty"
		if alias {
			problem = "alias value must not be empty"
		}

		return yaml_emitter_set_emitter_error(emitter, problem)
	}

	// The scanner's rule: a colon ends a name it is last in.
	for i := 0; i < len(anchor); i += width(anchor[i]) {
		if !is_anchor_char(anchor, i) || (anchor[i] == ':' && i+1 == len(anchor)) {
			problem := "anchor value must contain valid characters only"
			if alias {
				problem = "alias value must contain valid characters only"
			}

			return yaml_emitter_set_emitter_error(emitter, problem)
		}
	}

	emitter.anchor_data.anchor = anchor
	emitter.anchor_data.alias = alias

	return true
}

// Check if a tag is valid.
func yaml_emitter_analyze_tag(emitter *yaml_emitter_t, tag []byte) bool {
	if len(tag) == 0 {
		return yaml_emitter_set_emitter_error(emitter, "tag value must not be empty")
	}

	// The handle of the longest prefix the tag goes past: a shorthand has a
	// suffix, and without one the handle alone reads back as another tag.
	// The non-specific tag is the one tag that is a handle alone.
	longest := -1

	for i := 0; i < len(emitter.tag_directives); i++ {
		prefix := emitter.tag_directives[i].prefix
		if !bytes.HasPrefix(tag, prefix) || len(tag) == len(prefix) {
			continue
		}

		if longest < 0 || len(prefix) > len(emitter.tag_directives[longest].prefix) {
			longest = i
		}
	}

	switch {
	case longest >= 0:
		emitter.tag_data.handle = emitter.tag_directives[longest].handle
		emitter.tag_data.suffix = tag[len(emitter.tag_directives[longest].prefix):]
	case len(tag) == 1 && tag[0] == '!':
		emitter.tag_data.handle = tag
	default:
		emitter.tag_data.suffix = tag
	}

	return true
}

// Check if a scalar is valid.
func yaml_emitter_analyze_scalar(emitter *yaml_emitter_t, value []byte) bool {
	var (
		block_indicators   = false
		flow_indicators    = false
		flow_colons        = false
		line_breaks        = false
		special_characters = false
		tab_characters     = false

		leading_space  = false
		leading_break  = false
		trailing_space = false
		trailing_break = false
		break_space    = false
		space_break    = false

		preceded_by_whitespace bool
		followed_by_whitespace bool
		previous_space         = false
		previous_break         = false
	)

	emitter.scalar_data.value = value

	if len(value) == 0 {
		emitter.scalar_data.multiline = false
		emitter.scalar_data.flow_plain_allowed = false
		emitter.scalar_data.flow_plain_but_colons = false
		emitter.scalar_data.block_plain_allowed = true
		emitter.scalar_data.single_quoted_allowed = true
		emitter.scalar_data.block_allowed = false

		return true
	}

	if len(value) >= 3 &&
		((value[0] == '-' && value[1] == '-' && value[2] == '-') || (value[0] == '.' && value[1] == '.' && value[2] == '.')) {
		block_indicators = true
		flow_indicators = true
	}

	preceded_by_whitespace = true

	for i, w := 0, 0; i < len(value); i += w { //nolint:wastedassign // w is declared here for the i += w step; the body assigns it first
		w = width(value[i])
		followed_by_whitespace = i+w >= len(value) || is_blank(value, i+w)

		if i == 0 {
			switch value[i] {
			case '#', ',', '[', ']', '{', '}', '&', '*', '!', '|', '>', '\'', '"', '%', '@', '`':
				flow_indicators = true
				block_indicators = true
			case '?', ':':
				flow_indicators = true

				if followed_by_whitespace {
					block_indicators = true
				}
			case '-':
				if followed_by_whitespace {
					flow_indicators = true
					block_indicators = true
				}
			}
		} else {
			switch value[i] {
			case ',', '?', '[', ']', '{', '}':
				flow_indicators = true
			case ':':
				if followed_by_whitespace {
					flow_indicators = true
					block_indicators = true

					break
				}

				switch value[i+w] {
				case ',', '[', ']', '{', '}':
					flow_indicators = true
				default:
					flow_colons = true
				}
			case '#':
				if preceded_by_whitespace {
					flow_indicators = true
					block_indicators = true
				}
			}
		}

		if value[i] == '\t' {
			tab_characters = true
		} else if !is_printable(value, i) || !is_ascii(value, i) && !emitter.unicode {
			special_characters = true
		}

		if is_space(value, i) {
			if i == 0 {
				leading_space = true
			}

			if i+width(value[i]) == len(value) {
				trailing_space = true
			}

			if previous_break {
				break_space = true
			}

			previous_space = true
			previous_break = false
		} else if is_break(value, i) {
			line_breaks = true

			if i == 0 {
				leading_break = true
			}

			if i+width(value[i]) == len(value) {
				trailing_break = true
			}

			if previous_space {
				space_break = true
			}

			previous_space = false
			previous_break = true
		} else {
			previous_space = false
			previous_break = false
		}

		// [Go]: Why 'z'? Couldn't be the end of the string as that's the loop condition.
		preceded_by_whitespace = is_blankz(value, i)
	}

	emitter.scalar_data.multiline = line_breaks
	emitter.scalar_data.flow_plain_allowed = true
	emitter.scalar_data.block_plain_allowed = true
	emitter.scalar_data.single_quoted_allowed = true
	emitter.scalar_data.block_allowed = true

	if leading_space || leading_break || trailing_space || trailing_break {
		emitter.scalar_data.flow_plain_allowed = false
		emitter.scalar_data.block_plain_allowed = false
	}

	if trailing_space {
		emitter.scalar_data.block_allowed = false
	}

	if break_space {
		emitter.scalar_data.flow_plain_allowed = false
		emitter.scalar_data.block_plain_allowed = false
		emitter.scalar_data.single_quoted_allowed = false
	}

	if space_break || tab_characters || special_characters {
		emitter.scalar_data.flow_plain_allowed = false
		emitter.scalar_data.block_plain_allowed = false
		emitter.scalar_data.single_quoted_allowed = false
	}

	if space_break || special_characters {
		emitter.scalar_data.block_allowed = false
	}

	if line_breaks {
		emitter.scalar_data.flow_plain_allowed = false
		emitter.scalar_data.block_plain_allowed = false
	}

	if flow_indicators {
		emitter.scalar_data.flow_plain_allowed = false
	}

	// A colon that the text goes on after is no indicator in a flow
	// collection either, and is written in quotes there all the same, as
	// libyaml does for the readers that take it for one.
	emitter.scalar_data.flow_plain_but_colons = flow_colons && emitter.scalar_data.flow_plain_allowed
	if flow_colons {
		emitter.scalar_data.flow_plain_allowed = false
	}

	if block_indicators {
		emitter.scalar_data.block_plain_allowed = false
	}

	return true
}

// Check if the event data is valid.
func yaml_emitter_analyze_event(emitter *yaml_emitter_t, event *yaml_event_t) bool {
	emitter.anchor_data.anchor = nil
	emitter.tag_data.handle = nil
	emitter.tag_data.suffix = nil
	emitter.scalar_data.value = nil
	emitter.scalar_data.folded = false

	if len(event.indicator_head_comment) > 0 {
		switch emitter.state {
		case yaml_EMIT_BLOCK_MAPPING_VALUE_STATE, yaml_EMIT_FLOW_MAPPING_VALUE_STATE:
			// The value's writer has them, before its indicator.
		default:
			// No value indicator starts a line before the node: the
			// comments take lines of their own before it, ahead of its
			// head comment.
			emitter.head_comment = yaml_emitter_join_comments(emitter.head_comment, event.indicator_head_comment)
		}
	}

	if len(event.head_comment) > 0 {
		// A head still pending is an earlier node's, with no line of its
		// own yet: it stays, ahead of this one, as the text had them.
		if len(emitter.head_comment) > 0 {
			emitter.head_comment = yaml_emitter_join_comments(emitter.head_comment, event.head_comment)
		} else {
			emitter.head_comment = event.head_comment
		}
	}

	if len(event.line_comment) > 0 {
		emitter.line_comment = event.line_comment
		emitter.line_comment_column = event.line_comment_column
	}

	if len(event.foot_comment) > 0 {
		// One set aside and not written yet is kept, a block of its own
		// before this one. It may end on the break of the empty line it
		// was read before: kept, that break made two empty lines of the
		// one between the blocks.
		if len(emitter.foot_comment) > 0 {
			emitter.foot_comment = append(bytes.TrimRight(emitter.foot_comment, "\n"), '\n')
		}

		emitter.foot_comment = yaml_emitter_join_comments(emitter.foot_comment, event.foot_comment)
	}

	if len(event.comma_comment) > 0 {
		yaml_emitter_take_comma_comment(emitter, event)
	}

	if len(emitter.value_tail) > 0 {
		emitter.tail_comment = yaml_emitter_join_comments(emitter.value_tail, event.tail_comment)
		emitter.value_tail = nil
	} else if len(event.tail_comment) > 0 {
		emitter.tail_comment = event.tail_comment
	}

	if len(event.indicator_comment) > 0 {
		switch emitter.state {
		case yaml_EMIT_BLOCK_SEQUENCE_FIRST_ITEM_STATE, yaml_EMIT_BLOCK_SEQUENCE_ITEM_STATE,
			yaml_EMIT_BLOCK_MAPPING_FIRST_KEY_STATE, yaml_EMIT_BLOCK_MAPPING_KEY_STATE,
			yaml_EMIT_BLOCK_MAPPING_SIMPLE_VALUE_STATE, yaml_EMIT_BLOCK_MAPPING_VALUE_STATE:
			emitter.indicator_comment = event.indicator_comment
			emitter.indicator_comment_column = event.indicator_comment_column
		case yaml_EMIT_FLOW_MAPPING_VALUE_STATE:
			// After a question mark the indicator's comments are written
			// after it, the value's head comment before it.
			emitter.indicator_comment = event.indicator_comment
			emitter.indicator_comment_column = event.indicator_comment_column
		case yaml_EMIT_FLOW_MAPPING_SIMPLE_VALUE_STATE:
			// The end of a simple key's line, which holds its value
			// indicator, is the key's line comment's place in a flow
			// mapping, where the reader puts what stands there: the first
			// line goes there when the key has none, and is written by that
			// comment's writer. A comment before the value stood before the
			// indicator, and is written before the line's. After a key
			// written with a question mark that place is the key's own,
			// before the indicator.
			comment := event.indicator_comment
			if comment[0] != '\n' && len(emitter.key_line_comment)+len(emitter.head_comment) == 0 {
				line, rest, _ := bytes.Cut(comment, []byte{'\n'})
				emitter.key_line_comment, emitter.key_line_comment_column = line, event.indicator_comment_column
				comment = rest
			}

			emitter.head_comment = yaml_emitter_join_comments(
				emitter.head_comment, bytes.TrimPrefix(comment, []byte{'\n'}),
			)
		case yaml_EMIT_FLOW_MAPPING_FIRST_KEY_STATE, yaml_EMIT_FLOW_MAPPING_KEY_STATE,
			yaml_EMIT_FLOW_MAPPING_TRAIL_KEY_STATE:
			// The comment of a question mark's line is written after that
			// indicator, which the key keeps for it: with none on that line
			// the key needs no indicator.
			if event.indicator_comment[0] != '\n' {
				emitter.indicator_comment = event.indicator_comment
				emitter.indicator_comment_column = event.indicator_comment_column

				break
			}

			fallthrough
		default:
			// No indicator's line is written for the node: the comments
			// take lines of their own before it, after those before it.
			emitter.head_comment = yaml_emitter_join_comments(
				emitter.head_comment, bytes.TrimPrefix(event.indicator_comment, []byte{'\n'}),
			)
		}
	}

	switch event.typ {
	case yaml_ALIAS_EVENT:
		if !yaml_emitter_analyze_anchor(emitter, event.anchor, true) {
			return false
		}

	case yaml_SCALAR_EVENT:
		if len(event.anchor) > 0 {
			if !yaml_emitter_analyze_anchor(emitter, event.anchor, false) {
				return false
			}
		}

		if len(event.tag) > 0 && (emitter.canonical || (!event.implicit && !event.quoted_implicit)) {
			if !yaml_emitter_analyze_tag(emitter, event.tag) {
				return false
			}
		}

		if !yaml_emitter_analyze_scalar(emitter, event.value) {
			return false
		}

	case yaml_SEQUENCE_START_EVENT:
		if len(event.anchor) > 0 {
			if !yaml_emitter_analyze_anchor(emitter, event.anchor, false) {
				return false
			}
		}

		if len(event.tag) > 0 && (emitter.canonical || !event.implicit) {
			if !yaml_emitter_analyze_tag(emitter, event.tag) {
				return false
			}
		}

	case yaml_MAPPING_START_EVENT:
		if len(event.anchor) > 0 {
			if !yaml_emitter_analyze_anchor(emitter, event.anchor, false) {
				return false
			}
		}

		if len(event.tag) > 0 && (emitter.canonical || !event.implicit) {
			if !yaml_emitter_analyze_tag(emitter, event.tag) {
				return false
			}
		}
	}

	emitter.properties_comment, emitter.properties_comment_column = nil, 0

	switch {
	case len(event.properties_comment) == 0:
	case event.typ == yaml_ALIAS_EVENT ||
		len(emitter.anchor_data.anchor)+len(emitter.tag_data.handle)+len(emitter.tag_data.suffix) == 0:
		// No property is written for the node: the comments take lines of
		// their own before it, after those before it.
		emitter.head_comment = yaml_emitter_join_comments(
			emitter.head_comment, bytes.Trim(event.properties_comment, "\n"),
		)
	case event.typ == yaml_SCALAR_EVENT && emitter.flow_level == 0 && len(event.value) == 0 &&
		event.scalar_style() == yaml_PLAIN_SCALAR_STYLE && !yaml_emitter_explicit_key_comment(emitter, event):
		// Written as nothing, or in quotes as a simple key, which is on
		// one line: said here, before the key is judged.
		yaml_emitter_join_properties_comment_to_line(emitter, event.properties_comment, event.properties_comment_column)
	default:
		emitter.properties_comment = event.properties_comment
		emitter.properties_comment_column = event.properties_comment_column
	}

	if len(event.open_comment) > 0 && (event.typ == yaml_SCALAR_EVENT || event.typ == yaml_ALIAS_EVENT) {
		// No bracket is written for the node: the comments take lines of
		// their own before it, after those before it.
		emitter.head_comment = yaml_emitter_join_comments(
			emitter.head_comment, bytes.Trim(event.open_comment, "\n"),
		)
	}

	return true
}

// Write the BOM character.
func yaml_emitter_write_bom(emitter *yaml_emitter_t) bool {
	if !flush(emitter) {
		return false
	}

	pos := emitter.buffer_pos
	emitter.buffer[pos+0] = '\xEF'
	emitter.buffer[pos+1] = '\xBB'
	emitter.buffer[pos+2] = '\xBF'
	emitter.buffer_pos += 3

	return true
}

func yaml_emitter_write_indent(emitter *yaml_emitter_t) bool {
	indent := emitter.indent
	if indent < 0 {
		indent = 0
	}

	if !emitter.indention || emitter.column > indent || (emitter.column == indent && !emitter.whitespace) {
		if !put_break(emitter) {
			return false
		}
	}

	if emitter.foot_indent == indent {
		if !put_break(emitter) {
			return false
		}
	}

	for emitter.column < indent {
		if !put(emitter, ' ') {
			return false
		}
	}

	emitter.whitespace = true
	//emitter.indention = true
	emitter.space_above = false
	emitter.foot_indent = -1

	return true
}

func yaml_emitter_write_indicator(
	emitter *yaml_emitter_t,
	indicator []byte,
	need_whitespace, is_whitespace, is_indention bool,
) bool {
	if need_whitespace && !emitter.whitespace {
		if !put(emitter, ' ') {
			return false
		}
	}

	if !write_all(emitter, indicator) {
		return false
	}

	emitter.whitespace = is_whitespace
	emitter.indention = (emitter.indention && is_indention)
	emitter.open_ended = false

	return true
}

func yaml_emitter_write_anchor(emitter *yaml_emitter_t, value []byte) bool {
	if !write_all(emitter, value) {
		return false
	}

	emitter.whitespace = false
	emitter.indention = false

	return true
}

func yaml_emitter_write_tag_handle(emitter *yaml_emitter_t, value []byte) bool {
	if !emitter.whitespace {
		if !put(emitter, ' ') {
			return false
		}
	}

	if !write_all(emitter, value) {
		return false
	}

	emitter.whitespace = false
	emitter.indention = false

	return true
}

// A shorthand's suffix is written with its flow indicators escaped, since
// the scanner ends the suffix at one; verbatim, in a tag or a directive's
// prefix, they are written as they are.
func yaml_emitter_write_tag_content(emitter *yaml_emitter_t, value []byte, need_whitespace, verbatim bool) bool {
	if need_whitespace && !emitter.whitespace {
		if !put(emitter, ' ') {
			return false
		}
	}

	for i := 0; i < len(value); {
		var must_write bool

		switch value[i] {
		case ';', '/', '?', ':', '@', '&', '=', '+', '$', '_', '.', '~', '*', '\'', '(', ')':
			must_write = true
		case ',', '[', ']':
			must_write = verbatim
		case '!':
			// The ! that opens a local tag or a local prefix is what makes
			// it local; escaped, it reads as a global one to a reader that
			// does not expand escapes.
			must_write = verbatim && i == 0
		default:
			must_write = is_alpha(value, i)
		}

		if must_write {
			if !write(emitter, value, &i) {
				return false
			}
		} else {
			w := width(value[i])
			for k := 0; k < w; k++ {
				octet := value[i]
				i++

				if !put(emitter, '%') {
					return false
				}

				c := octet >> 4
				if c < 10 {
					c += '0'
				} else {
					c += 'A' - 10
				}

				if !put(emitter, c) {
					return false
				}

				c = octet & 0x0f
				if c < 10 {
					c += '0'
				} else {
					c += 'A' - 10
				}

				if !put(emitter, c) {
					return false
				}
			}
		}
	}

	emitter.whitespace = false
	emitter.indention = false

	return true
}

func yaml_emitter_write_plain_scalar(emitter *yaml_emitter_t, value []byte, allow_breaks bool) bool {
	if len(value) > 0 && !emitter.whitespace {
		if !put(emitter, ' ') {
			return false
		}
	}

	spaces := false
	breaks := false

	for i := 0; i < len(value); {
		if is_space(value, i) {
			if allow_breaks && !spaces && emitter.column > emitter.best_width && !is_space(value, i+1) {
				if !yaml_emitter_write_indent(emitter) {
					return false
				}

				i += width(value[i])
			} else {
				if !write(emitter, value, &i) {
					return false
				}
			}

			spaces = true
		} else if is_break(value, i) {
			if !breaks && value[i] == '\n' {
				if !put_break(emitter) {
					return false
				}
			}

			if !write_break(emitter, value, &i) {
				return false
			}
			//emitter.indention = true
			breaks = true
		} else {
			if breaks {
				if !yaml_emitter_write_indent(emitter) {
					return false
				}
			}

			if !write(emitter, value, &i) {
				return false
			}

			emitter.indention = false
			spaces = false
			breaks = false
		}
	}

	// A scalar with no text writes nothing, and leaves the line as it was:
	// counted as written, the line after a document's marker was ended, an
	// empty line under the marker.
	if len(value) > 0 {
		emitter.whitespace = false
		emitter.indention = false
	}

	if emitter.root_context {
		emitter.open_ended = true
	}

	return true
}

func yaml_emitter_write_single_quoted_scalar(emitter *yaml_emitter_t, value []byte, allow_breaks bool) bool {
	if !yaml_emitter_write_indicator(emitter, []byte{'\''}, true, false, false) {
		return false
	}

	spaces := false
	breaks := false

	for i := 0; i < len(value); {
		if is_space(value, i) {
			if allow_breaks && !spaces && emitter.column > emitter.best_width && i > 0 && i < len(value)-1 &&
				!is_space(value, i+1) {
				if !yaml_emitter_write_indent(emitter) {
					return false
				}

				i += width(value[i])
			} else {
				if !write(emitter, value, &i) {
					return false
				}
			}

			spaces = true
		} else if is_break(value, i) {
			if !breaks && value[i] == '\n' {
				if !put_break(emitter) {
					return false
				}
			}

			if !write_break(emitter, value, &i) {
				return false
			}
			//emitter.indention = true
			breaks = true
		} else {
			if breaks {
				if !yaml_emitter_write_indent(emitter) {
					return false
				}
			}

			if value[i] == '\'' {
				if !put(emitter, '\'') {
					return false
				}
			}

			if !write(emitter, value, &i) {
				return false
			}

			emitter.indention = false
			spaces = false
			breaks = false
		}
	}

	if !yaml_emitter_write_indicator(emitter, []byte{'\''}, false, false, false) {
		return false
	}

	emitter.whitespace = false
	emitter.indention = false

	return true
}

// yaml_emitter_start_quoted_line ends a line of a double-quoted scalar
// written over lines, with the backslash that has a reader skip the line
// break and the white space that starts the next line, and starts the
// next line, which holds the text from rest on: one column past the
// indent, where the quotes stand, after a backslash when the text starts
// with a space, which the reader would skip with the indent.
func yaml_emitter_start_quoted_line(emitter *yaml_emitter_t, rest []byte) bool {
	if !put(emitter, '\\') {
		return false
	}

	// A foot comment written at this indent asks for an empty line before
	// what follows it: one here would be a line feed of the scalar.
	emitter.foot_indent = -1

	if !yaml_emitter_write_indent(emitter) {
		return false
	}

	if len(rest) == 0 {
		return true
	}

	if rest[0] == ' ' {
		return put(emitter, '\\')
	}

	return put(emitter, ' ')
}

func yaml_emitter_write_double_quoted_scalar(emitter *yaml_emitter_t, value []byte, allow_breaks bool) bool {
	spaces := false

	if !yaml_emitter_write_indicator(emitter, []byte{'"'}, true, false, false) {
		return false
	}

	split := emitter.split_quoted && allow_breaks && bytes.IndexByte(value, '\n') >= 0
	if split && !yaml_emitter_start_quoted_line(emitter, value) {
		return false
	}

	for i := 0; i < len(value); {
		if !is_printable(value, i) || (!emitter.unicode && !is_ascii(value, i)) ||
			is_bom(value, i) || is_break(value, i) ||
			value[i] == '"' || value[i] == '\\' {
			octet := value[i]

			var (
				w int
				v rune
			)

			switch {
			case octet&0x80 == 0x00:
				w, v = 1, rune(octet&0x7F)
			case octet&0xE0 == 0xC0:
				w, v = 2, rune(octet&0x1F)
			case octet&0xF0 == 0xE0:
				w, v = 3, rune(octet&0x0F)
			case octet&0xF8 == 0xF0:
				w, v = 4, rune(octet&0x07)
			}

			for k := 1; k < w; k++ {
				octet = value[i+k]
				v = (v << 6) + (rune(octet) & 0x3F)
			}

			i += w

			if !put(emitter, '\\') {
				return false
			}

			var ok bool

			switch v {
			case 0x00:
				ok = put(emitter, '0')
			case 0x07:
				ok = put(emitter, 'a')
			case 0x08:
				ok = put(emitter, 'b')
			case 0x09:
				ok = put(emitter, 't')
			case 0x0A:
				ok = put(emitter, 'n')
			case 0x0b:
				ok = put(emitter, 'v')
			case 0x0c:
				ok = put(emitter, 'f')
			case 0x0d:
				ok = put(emitter, 'r')
			case 0x1b:
				ok = put(emitter, 'e')
			case 0x22:
				ok = put(emitter, '"')
			case 0x5c:
				ok = put(emitter, '\\')
			case 0x85:
				ok = put(emitter, 'N')
			case 0xA0:
				ok = put(emitter, '_')
			case 0x2028:
				ok = put(emitter, 'L')
			case 0x2029:
				ok = put(emitter, 'P')
			default:
				if v <= 0xFF {
					ok = put(emitter, 'x')
					w = 2
				} else if v <= 0xFFFF {
					ok = put(emitter, 'u')
					w = 4
				} else {
					ok = put(emitter, 'U')
					w = 8
				}

				for k := (w - 1) * 4; ok && k >= 0; k -= 4 {
					digit := byte((v >> uint(k)) & 0x0F)
					if digit < 10 {
						ok = put(emitter, digit+'0')
					} else {
						ok = put(emitter, digit+'A'-10)
					}
				}
			}

			if !ok {
				return false
			}

			if split && v == 0x0A && !yaml_emitter_start_quoted_line(emitter, value[i:]) {
				return false
			}

			spaces = false
		} else if is_space(value, i) {
			// A scalar written over the lines of its text is not broken at
			// the width too: a break here would take the space that the
			// backslash before it keeps.
			if allow_breaks && !split && !spaces && emitter.column > emitter.best_width && i > 0 && i < len(value)-1 {
				if !yaml_emitter_write_indent(emitter) {
					return false
				}

				if is_space(value, i+1) {
					if !put(emitter, '\\') {
						return false
					}
				}

				i += width(value[i])
			} else if !write(emitter, value, &i) {
				return false
			}

			spaces = true
		} else {
			if !write(emitter, value, &i) {
				return false
			}

			spaces = false
		}
	}

	if split && value[len(value)-1] != '\n' && !yaml_emitter_start_quoted_line(emitter, nil) {
		return false
	}

	if !yaml_emitter_write_indicator(emitter, []byte{'"'}, false, false, false) {
		return false
	}

	emitter.whitespace = false
	emitter.indention = false

	return true
}

func yaml_emitter_write_block_scalar_hints(emitter *yaml_emitter_t, value []byte) bool {
	// Content opening with a space, a tab or a break needs the indentation
	// indicator: without it the parser takes the leading whitespace for
	// indentation, and a tab there is an error, not content.
	//
	// The indicator is the content's indentation past the parent node's, as
	// the parser adds it: what increase_indent gave this scalar over the
	// indent it saved, two under a sequence entry whatever the configured
	// indent, the configured indent elsewhere. The configured indent alone
	// lied under a sequence entry at any other indent, and the output did
	// not parse.
	//
	// A value on a line of its own under its comment was given one indent
	// more, which the parser does not count: its parent is the indent saved
	// before that one. The indicator is one digit, so content it cannot
	// reach goes back one indent, under the scalar's own line.
	if is_blank(value, 0) || is_break(value, 0) {
		hint := emitter.best_indent

		levels := 1
		if emitter.value_apart {
			levels = 2
		}

		if n := len(emitter.indents); n >= levels {
			parent := emitter.indents[n-levels]
			if parent < 0 {
				parent = 0
			}

			past := emitter.indent - parent
			if past > 9 && levels > 1 {
				emitter.indent = emitter.indents[n-1]
				past = emitter.indent - parent
			}

			if past >= 1 && past <= 9 {
				hint = past
			}
		}

		indent_hint := []byte{'0' + byte(hint)}
		if !yaml_emitter_write_indicator(emitter, indent_hint, false, false, false) {
			return false
		}
	}

	emitter.open_ended = false

	var chomp_hint [1]byte
	if len(value) == 0 {
		chomp_hint[0] = '-'
	} else {
		i := len(value) - 1
		for value[i]&0xC0 == 0x80 {
			i--
		}

		if !is_break(value, i) {
			chomp_hint[0] = '-'
		} else if i == 0 {
			chomp_hint[0] = '+'
			emitter.open_ended = true
		} else {
			i--
			for value[i]&0xC0 == 0x80 {
				i--
			}

			if is_break(value, i) {
				chomp_hint[0] = '+'
				emitter.open_ended = true
			}
		}
	}

	if chomp_hint[0] != 0 {
		if !yaml_emitter_write_indicator(emitter, chomp_hint[:], false, false, false) {
			return false
		}
	}

	emitter.keep_chomped = chomp_hint[0] == '+'

	return true
}

func yaml_emitter_write_literal_scalar(emitter *yaml_emitter_t, value []byte) bool {
	if !yaml_emitter_write_indicator(emitter, []byte{'|'}, true, false, false) {
		return false
	}

	if !yaml_emitter_write_block_scalar_hints(emitter, value) {
		return false
	}

	if !yaml_emitter_process_line_comment(emitter) {
		return false
	}

	// The indicator line ends here, as libyaml's PUT_BREAK ends it, unless a
	// comment on it ended it already: a value that opens with a break then
	// writes that break as an empty line of its own, instead of lending it
	// to the indicator.
	if emitter.column > 0 && !put_break(emitter) {
		return false
	}

	//emitter.indention = true
	emitter.whitespace = true
	breaks := true

	for i := 0; i < len(value); {
		if is_break(value, i) {
			if !write_break(emitter, value, &i) {
				return false
			}
			//emitter.indention = true
			breaks = true
		} else {
			if breaks {
				if !yaml_emitter_write_indent(emitter) {
					return false
				}
			}

			if !write(emitter, value, &i) {
				return false
			}

			emitter.indention = false
			breaks = false
		}
	}

	return true
}

func yaml_emitter_write_folded_scalar(emitter *yaml_emitter_t, value []byte) bool {
	if !yaml_emitter_write_indicator(emitter, []byte{'>'}, true, false, false) {
		return false
	}

	if !yaml_emitter_write_block_scalar_hints(emitter, value) {
		return false
	}

	if !yaml_emitter_process_line_comment(emitter) {
		return false
	}

	// As in the literal scalar: the indicator line ends here, unless a
	// comment on it did.
	if emitter.column > 0 && !put_break(emitter) {
		return false
	}

	//emitter.indention = true
	emitter.whitespace = true

	breaks := true
	leading_spaces := true

	for i := 0; i < len(value); {
		if is_break(value, i) {
			if !breaks && !leading_spaces && value[i] == '\n' {
				// The line after the break decides whether the break needs an
				// empty line to survive folding: a more-indented line keeps its
				// break on its own. That line starts at i, not at the value's
				// start.
				k := i
				for k < len(value) && is_break(value, k) {
					k += width(value[k])
				}

				if !emitter.assume_folded_as_literal && k < len(value) && !is_blankz(value, k) {
					if !put_break(emitter) {
						return false
					}
				}
			}

			if !write_break(emitter, value, &i) {
				return false
			}
			//emitter.indention = true
			breaks = true
		} else {
			if breaks {
				if !yaml_emitter_write_indent(emitter) {
					return false
				}

				leading_spaces = is_blank(value, i)
			}

			// A line that starts with a blank is not folded by a reader: a
			// break written inside it, or before a tab, which would start
			// such a line, is a line break of the text. Where the lines
			// are the value, one that ends with a blank is no line of a
			// block scalar the next time it is read.
			if !breaks && !leading_spaces && is_space(value, i) && i+1 < len(value) && !is_blank(value, i+1) &&
				(!emitter.assume_folded_as_literal || !is_blank(value, i-1)) &&
				emitter.column > emitter.best_width {
				if !yaml_emitter_write_indent(emitter) {
					return false
				}

				i += width(value[i])
			} else {
				if !write(emitter, value, &i) {
					return false
				}
			}

			emitter.indention = false
			breaks = false
		}
	}

	return true
}

// yaml_emitter_write_comment_indent starts the line a comment begins on,
// at the indent. An empty line takes none.
func yaml_emitter_write_comment_indent(emitter *yaml_emitter_t, comment []byte) bool {
	if yaml_is_empty_line(comment, 0) {
		return true
	}

	return yaml_emitter_write_indent(emitter)
}

// yaml_emitter_write_held_marker starts the line of an end marker that a
// comment holds at i, and leaves i at the rest of that line, which is the
// comment's to write as any other text of its own. Where a marker can
// stand it writes the marker, and the pad of the comment after it as a
// line comment's at the column it was read at; elsewhere the pound that
// makes the line a comment. A marker can stand at the start of a line
// outside any document's content, before the first directive of the
// document that follows, with nothing after it but blanks and a comment:
// anywhere else it would be content, or end what it must not.
func yaml_emitter_write_held_marker(emitter *yaml_emitter_t, comment []byte, i *int) bool {
	marker := *i + 1
	rest := marker + len("...")

	text := rest
	for text < len(comment) && is_blank(comment, text) {
		text++
	}

	alone := text == len(comment) || comment[text] == yaml_EMPTY_LINE || is_break(comment, text) ||
		text > rest && comment[text] == '#'

	*i = marker

	if !emitter.outside || emitter.directed || emitter.column > 0 || !alone {
		return put(emitter, '#') && put(emitter, ' ')
	}

	if !write_all(emitter, comment[marker:rest]) {
		return false
	}

	*i = text
	emitter.unended = false
	emitter.marker_end = emitter.line + 1

	if text == len(comment) || comment[text] != '#' {
		return true
	}

	// The pad follows the marker, and the line is then a comment's as any
	// other, which the next line's indent breaks.
	emitter.whitespace = false
	padded := yaml_emitter_pad_line_comment(emitter, text-marker)
	emitter.whitespace = true

	return padded
}

// yaml_emitter_write_marker_line writes a line of the caller's that is a
// marker, then the rest of it as it is, a comment padded as a line comment
// at the column given.
func yaml_emitter_write_marker_line(emitter *yaml_emitter_t, marker, rest []byte) bool {
	comment := bytes.TrimLeft(rest, " \t")

	if !write_all(emitter, marker) {
		return false
	}

	emitter.whitespace = false
	defer func() { emitter.whitespace = true }()

	return len(comment) == 0 ||
		yaml_emitter_pad_line_comment(emitter, len(marker)+len(rest)-len(comment)) && write_all(emitter, comment)
}

// yaml_emitter_write_empty_line writes an empty line a comment held: no
// indent, no pound, and a break that is written whatever the column, after
// the one that ends an open line. None is written right after a scalar
// that keeps its trailing lines, where it would be one more of them, nor
// after an empty line when one is written for a run.
func yaml_emitter_write_empty_line(emitter *yaml_emitter_t) bool {
	if emitter.column > 0 && !put_break(emitter) {
		return false
	}

	// The line that follows starts after white space, as after an indent.
	emitter.whitespace = true

	above := emitter.line + 1
	if above == emitter.kept_line || above == emitter.empty_line && emitter.retain_one_line {
		return true
	}

	emitter.own_break = true
	written := put_break(emitter)
	emitter.own_break = false
	emitter.empty_line = emitter.line + 1

	return written
}

// yaml_emitter_write_outside writes lines between two documents as they
// are, an empty line a comment held as in a comment, so that the emitter
// knows what its next line follows.
func yaml_emitter_write_outside(emitter *yaml_emitter_t, lines []byte) bool {
	// The empty line after the end comment written last goes before a
	// comment written first, the head of what these lines start.
	apart := emitter.end_apart && bytes.HasPrefix(lines, []byte{'#'})
	emitter.end_apart = false

	if apart && !put_break(emitter) {
		return false
	}

	for more := true; more; {
		var line []byte

		line, lines, more = bytes.Cut(lines, []byte{'\n'})

		if len(line) == 1 && line[0] == yaml_EMPTY_LINE {
			if !yaml_emitter_write_empty_line(emitter) {
				return false
			}

			continue
		}

		// An end marker's line that a comment held, written as in one.
		if len(line) > 0 && yaml_is_marker_line(line, 0) {
			outside := emitter.outside
			emitter.outside = true
			written := yaml_emitter_write_comment(emitter, line)
			emitter.outside = outside

			if !written {
				return false
			}

			continue
		}

		// A marker's line written as one, its comment padded as a line
		// comment: the blanks given are those read.
		if marker, rest, found := yaml_emitter_cut_marker(line); found {
			if !yaml_emitter_write_marker_line(emitter, marker, rest) || !put_break(emitter) {
				return false
			}

			emitter.whitespace = true

			// The document they leave open is what a later one may end,
			// and no directive stands after its start.
			emitter.unended = bytes.HasPrefix(line, []byte("---"))
			emitter.directed = false

			continue
		}

		// No end marker can stand after a directive, before the start of
		// the document it is of.
		if bytes.HasPrefix(line, []byte{'%'}) {
			emitter.directed = true
		}

		// A line that holds nothing is no line a comment held: with
		// retained lines its break is not written.
		if !write_all(emitter, line) || !put_break(emitter) {
			return false
		}
	}

	return yaml_emitter_flush(emitter)
}

// yaml_emitter_cut_marker cuts a line that is a marker alone, or a marker
// and what follows it after a blank, into the marker and the rest.
func yaml_emitter_cut_marker(line []byte) (marker, rest []byte, found bool) {
	for _, marker := range [][]byte{[]byte("---"), []byte("...")} {
		rest, found := bytes.CutPrefix(line, marker)
		if found && (len(rest) == 0 || rest[0] == ' ' || rest[0] == '\t') {
			return marker, rest, true
		}
	}

	return nil, nil, false
}

func yaml_emitter_write_comment(emitter *yaml_emitter_t, comment []byte) bool {
	breaks := false
	pound := false

	for i := 0; i < len(comment); {
		if !pound && yaml_is_marker_line(comment, i) {
			if breaks && !yaml_emitter_write_indent(emitter) {
				return false
			}

			// Nothing of the line is written here but its start: the rest
			// is text of the comment, with its line breaks and empty
			// lines.
			if !yaml_emitter_write_held_marker(emitter, comment, &i) {
				return false
			}

			pound = true
			emitter.indention = false
			breaks = false

			continue
		}

		if comment[i] == yaml_EMPTY_LINE {
			if !yaml_emitter_write_empty_line(emitter) {
				return false
			}

			i++
			if i < len(comment) && comment[i] == '\n' {
				i++
			}

			breaks, pound = true, false

			continue
		}

		if is_break(comment, i) {
			if !write_break(emitter, comment, &i) {
				return false
			}
			//emitter.indention = true
			breaks = true
			pound = false
		} else {
			if breaks && !yaml_emitter_write_indent(emitter) {
				return false
			}

			if !pound {
				if comment[i] != '#' && (!put(emitter, '#') || !put(emitter, ' ')) {
					return false
				}

				pound = true
			}

			if !write(emitter, comment, &i) {
				return false
			}

			emitter.indention = false
			breaks = false
		}
	}

	if !breaks && !put_break(emitter) {
		return false
	}

	emitter.whitespace = true
	//emitter.indention = true
	return true
}
