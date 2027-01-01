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

package yaml

import (
	"encoding"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type encoder struct {
	emitter           yaml_emitter_t
	event             yaml_event_t
	out               []byte
	flow              bool
	indent            int
	array_indent      int
	indent_root_array bool
	doneInit          bool
	optDropMergeTag   bool
	// keyNext marks the next node as a mapping key, flowDepth how many flow
	// collections enclose the node being written: in either place the
	// emitter quotes an empty scalar, so a null there is written as "null".
	keyNext   bool
	flowDepth int
	// indicator is the IndicatorComment of the scalar node being written
	// and indicatorColumn its column, indicatorHead its
	// IndicatorHeadComment, properties its PropertiesComment and
	// propertiesColumn the column of that one.
	indicator        []byte
	indicatorColumn  int
	indicatorHead    []byte
	properties       []byte
	propertiesColumn int
	// open is the OpenComment of the scalar node being written.
	open []byte
	// comma is the CommaComment of the scalar node being written, and
	// commaColumn its column, when a comma ends it.
	comma       []byte
	commaColumn int
}

func newEncoder() *encoder {
	e := &encoder{}
	yaml_emitter_initialize(&e.emitter)
	yaml_emitter_set_output_string(&e.emitter, &e.out)
	yaml_emitter_set_pad_line_comments(&e.emitter, 1)
	yaml_emitter_set_unicode(&e.emitter, true)

	return e
}

func newEncoderWithWriter(w io.Writer) *encoder {
	e := &encoder{}
	yaml_emitter_initialize(&e.emitter)
	yaml_emitter_set_output_writer(&e.emitter, w)
	yaml_emitter_set_pad_line_comments(&e.emitter, 1)
	yaml_emitter_set_unicode(&e.emitter, true)

	return e
}

func (e *encoder) init() {
	if e.doneInit {
		return
	}

	if e.indent == 0 {
		e.indent = 4
	}

	e.emitter.best_indent = e.indent
	e.emitter.best_array_indent = e.array_indent
	e.emitter.indent_root_array = e.indent_root_array
	yaml_stream_start_event_initialize(&e.event, yaml_UTF8_ENCODING)
	e.emit()
	e.doneInit = true
}

func (e *encoder) finish() {
	e.emitter.open_ended = false
	yaml_stream_end_event_initialize(&e.event)
	e.emit()
}

func (e *encoder) destroy() {
	yaml_emitter_delete(&e.emitter)
}

func (e *encoder) emit() {
	// This will internally delete the e.event value.
	e.must(yaml_emitter_emit(&e.emitter, &e.event))
}

func (e *encoder) must(ok bool) {
	if !ok {
		msg := e.emitter.problem
		if msg == "" {
			msg = "unknown problem generating YAML content"
		}

		failf("%s", msg)
	}
}

func (e *encoder) marshalDoc(tag string, in reflect.Value) {
	e.init()

	var node *Node
	if in.IsValid() {
		node, _ = in.Interface().(*Node)
	}

	if node != nil && node.Kind == DocumentNode {
		e.nodev(in)
	} else {
		yaml_document_start_event_initialize(&e.event, nil, true)
		e.emit()
		e.marshal(tag, in)
		yaml_document_end_event_initialize(&e.event, true)
		e.emit()
	}
}

func (e *encoder) marshal(tag string, in reflect.Value) {
	tag = shortTag(tag)

	if !in.IsValid() || in.Kind() == reflect.Pointer && in.IsNil() {
		e.nilv()
		return
	}

	iface := in.Interface()
	switch value := iface.(type) {
	case *Node:
		e.nodev(in)
		return
	case Node:
		if !in.CanAddr() {
			n := reflect.New(in.Type()).Elem()
			n.Set(in)
			in = n
		}

		e.nodev(in.Addr())

		return
	case time.Time:
		e.timev(tag, in)
		return
	case *time.Time:
		e.timev(tag, in.Elem())
		return
	case time.Duration:
		e.stringv(tag, reflect.ValueOf(value.String()))
		return
	case Marshaler:
		v, err := value.MarshalYAML()
		if err != nil {
			fail(err)
		}

		if v == nil {
			e.nilv()
			return
		}

		e.marshal(tag, reflect.ValueOf(v))

		return
	case encoding.TextMarshaler:
		text, err := value.MarshalText()
		if err != nil {
			fail(err)
		}

		in = reflect.ValueOf(string(text))
	case nil:
		e.nilv()
		return
	}

	switch in.Kind() {
	case reflect.Interface:
		e.marshal(tag, in.Elem())
	case reflect.Map:
		e.mapv(tag, in)
	case reflect.Pointer:
		e.marshal(tag, in.Elem())
	case reflect.Struct:
		e.structv(tag, in)
	case reflect.Slice, reflect.Array:
		e.slicev(tag, in)
	case reflect.String:
		e.stringv(tag, in)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		e.intv(tag, in)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		e.uintv(tag, in)
	case reflect.Float32, reflect.Float64:
		e.floatv(tag, in)
	case reflect.Bool:
		e.boolv(tag, in)
	default:
		panic("cannot marshal type: " + in.Type().String())
	}
}

func (e *encoder) mapv(tag string, in reflect.Value) {
	e.mappingv(tag, func() {
		keys := keyList(in.MapKeys())
		sort.Sort(keys)

		for _, k := range keys {
			e.marshal("", k)
			e.marshal("", in.MapIndex(k))
		}
	})
}

func (e *encoder) fieldByIndex(v reflect.Value, index []int) (field reflect.Value) {
	for _, num := range index {
		for {
			if v.Kind() == reflect.Pointer {
				if v.IsNil() {
					return reflect.Value{}
				}

				v = v.Elem()

				continue
			}

			break
		}

		v = v.Field(num)
	}

	return v
}

func (e *encoder) structv(tag string, in reflect.Value) {
	sinfo, err := getStructInfo(in.Type())
	if err != nil {
		panic(err)
	}

	e.mappingv(tag, func() {
		for _, info := range sinfo.FieldsList {
			var value reflect.Value
			if info.Inline == nil {
				value = in.Field(info.Num)
			} else {
				value = e.fieldByIndex(in, info.Inline)
				if !value.IsValid() {
					continue
				}
			}

			if info.OmitEmpty && isZero(value) {
				continue
			}

			e.marshal("", reflect.ValueOf(info.Key))
			e.flow = info.Flow
			e.marshal("", value)
		}

		if sinfo.InlineMap >= 0 {
			m := in.Field(sinfo.InlineMap)
			if m.Len() > 0 {
				e.flow = false
				keys := keyList(m.MapKeys())
				sort.Sort(keys)

				for _, k := range keys {
					if _, found := sinfo.FieldsMap[k.String()]; found {
						panic(fmt.Sprintf("cannot have key %q in inlined map: conflicts with struct field", k.String()))
					}

					e.marshal("", k)
					e.flow = false
					e.marshal("", m.MapIndex(k))
				}
			}
		}
	})
}

func (e *encoder) mappingv(tag string, f func()) {
	implicit := tag == ""
	style := yaml_BLOCK_MAPPING_STYLE

	if e.flow {
		e.flow = false
		style = yaml_FLOW_MAPPING_STYLE
	}

	yaml_mapping_start_event_initialize(&e.event, nil, []byte(tag), implicit, style)
	e.emit()
	f()
	yaml_mapping_end_event_initialize(&e.event)
	e.emit()
}

func (e *encoder) slicev(tag string, in reflect.Value) {
	implicit := tag == ""
	style := yaml_BLOCK_SEQUENCE_STYLE

	if e.flow {
		e.flow = false
		style = yaml_FLOW_SEQUENCE_STYLE
	}

	e.must(yaml_sequence_start_event_initialize(&e.event, nil, []byte(tag), implicit, style))
	e.emit()

	n := in.Len()
	for i := 0; i < n; i++ {
		e.marshal("", in.Index(i))
	}

	e.must(yaml_sequence_end_event_initialize(&e.event))
	e.emit()
}

// isBase60 returns whether s is in base 60 notation as defined in YAML 1.1.
//
// The base 60 float notation in YAML 1.1 is a terrible idea and is unsupported
// in YAML 1.2 and by this package, but these should be marshalled quoted for
// the time being for compatibility with other parsers.
func isBase60Float(s string) (result bool) {
	// Fast path.
	if s == "" {
		return false
	}

	c := s[0]
	if !(c == '+' || c == '-' || c >= '0' && c <= '9') || strings.IndexByte(s, ':') < 0 {
		return false
	}
	// Do the full match.
	return base60float.MatchString(s)
}

// From http://yaml.org/type/float.html, except the regular expression there
// is bogus. In practice parsers do not enforce the "\.[0-9_]*" suffix.
var base60float = regexp.MustCompile(`^[-+]?[0-9][0-9_]*(?::[0-5]?[0-9])+(?:\.[0-9_]*)?$`)

// isOldBool returns whether s is bool notation as defined in YAML 1.1.
//
// We continue to force strings that YAML 1.1 would interpret as booleans to be
// rendered as quotes strings so that the marshalled output valid for YAML 1.1
// parsing.
func isOldBool(s string) (result bool) {
	switch s {
	case "y", "Y", "yes", "Yes", "YES", "on", "On", "ON",
		"n", "N", "no", "No", "NO", "off", "Off", "OFF":
		return true
	default:
		return false
	}
}

// isSignedRadix reports 0b or 0o before a number with its sign: a string to
// this package, and marshalled in quotes because a reader built on go-yaml v3
// reads what follows the prefix on its own, sign included, and takes the whole
// for that number. That reader looks no further at a scalar an underscore
// starts.
func isSignedRadix(s string) bool {
	const (
		binary = 2
		octal  = 8
	)

	if !strings.HasPrefix(s, "0") {
		return false
	}

	plain := strings.ReplaceAll(s, "_", "")

	return isNumberAfter(plain, "0b", binary) || isNumberAfter(plain, "0o", octal)
}

func isNumberAfter(plain, prefix string, base int) bool {
	rest, found := strings.CutPrefix(plain, prefix)
	if !found {
		return false
	}

	_, err := strconv.ParseInt(rest, base, 64)

	return err == nil
}

func (e *encoder) stringv(tag string, in reflect.Value) {
	var style yaml_scalar_style_t

	s := in.String()
	canUsePlain := true

	switch {
	case !utf8.ValidString(s):
		if tag == binaryTag {
			failf("explicitly tagged !!binary data must be base64-encoded")
		}

		if tag != "" {
			failf("cannot marshal invalid UTF-8 data as %s", shortTag(tag))
		}
		// It can't be encoded directly as YAML so use a binary tag
		// and encode it as base64.
		tag = binaryTag
		s = encodeBase64(s)
	case tag == "":
		// Check to see if it would resolve to a specific
		// tag when encoded unquoted. If it doesn't,
		// there's no need to quote it.
		rtag, _ := resolve("", s)
		canUsePlain = rtag == strTag && !(isBase60Float(s) || isOldBool(s) || isSignedRadix(s))
	}
	// Note: it's possible for user code to emit invalid YAML
	// if they explicitly specify a tag and a string containing
	// text that's incompatible with that tag.
	switch {
	case strings.Contains(s, "\n"):
		if e.flow {
			style = yaml_DOUBLE_QUOTED_SCALAR_STYLE
		} else {
			style = yaml_LITERAL_SCALAR_STYLE
		}
	case canUsePlain:
		style = yaml_PLAIN_SCALAR_STYLE
	default:
		style = yaml_DOUBLE_QUOTED_SCALAR_STYLE
	}

	e.emitScalar(s, "", tag, style, nil, nil, nil, nil, 0)
}

func (e *encoder) boolv(tag string, in reflect.Value) {
	var s string
	if in.Bool() {
		s = "true"
	} else {
		s = "false"
	}

	e.emitScalar(s, "", tag, yaml_PLAIN_SCALAR_STYLE, nil, nil, nil, nil, 0)
}

func (e *encoder) intv(tag string, in reflect.Value) {
	s := strconv.FormatInt(in.Int(), 10)
	e.emitScalar(s, "", tag, yaml_PLAIN_SCALAR_STYLE, nil, nil, nil, nil, 0)
}

func (e *encoder) uintv(tag string, in reflect.Value) {
	s := strconv.FormatUint(in.Uint(), 10)
	e.emitScalar(s, "", tag, yaml_PLAIN_SCALAR_STYLE, nil, nil, nil, nil, 0)
}

func (e *encoder) timev(tag string, in reflect.Value) {
	t := in.Interface().(time.Time)
	s := t.Format(time.RFC3339Nano)
	e.emitScalar(s, "", tag, yaml_PLAIN_SCALAR_STYLE, nil, nil, nil, nil, 0)
}

func (e *encoder) floatv(tag string, in reflect.Value) {
	// Issue #352: When formatting, use the precision of the underlying value
	precision := 64
	if in.Kind() == reflect.Float32 {
		precision = 32
	}

	s := strconv.FormatFloat(in.Float(), 'g', -1, precision)
	switch s {
	case "+Inf":
		s = ".inf"
	case "-Inf":
		s = "-.inf"
	case "NaN":
		s = ".nan"
	}

	e.emitScalar(s, "", tag, yaml_PLAIN_SCALAR_STYLE, nil, nil, nil, nil, 0)
}

func (e *encoder) nilv() {
	e.emitScalar("null", "", "", yaml_PLAIN_SCALAR_STYLE, nil, nil, nil, nil, 0)
}

// commaLinesAhead is content, the entries of a flow collection, each step
// nodes long, with the lines past the first of the CommaComment of an entry's
// last node written as the HeadComment of the next entry's first node: after
// any comma but the last, they stand where that comment does, before the
// entry. The nodes changed are copies.
func commaLinesAhead(content []*Node, step int) []*Node {
	var out []*Node

	for i := step - 1; i+1 < len(content); i += step {
		line, rest, found := strings.Cut(content[i].CommaComment, "\n")
		if rest = strings.Trim(rest, "\n"); !found || rest == "" {
			continue
		}

		if out == nil {
			out = slices.Clone(content)
		}

		ended, next := *out[i], *out[i+1]
		ended.CommaComment = line
		next.HeadComment = string(joinComments(rest, next.HeadComment))
		out[i], out[i+1] = &ended, &next
	}

	if out == nil {
		return content
	}

	return out
}

// joinComments is a and b as one comment, on their own lines.
func joinComments(a, b string) []byte {
	switch {
	case a == "":
		return []byte(b)
	case b == "":
		return []byte(a)
	default:
		return []byte(a + "\n" + b)
	}
}

func (e *encoder) emitScalar(
	value, anchor, tag string,
	style yaml_scalar_style_t,
	head, line, foot, tail []byte,
	lineColumn int,
) {
	// TODO Kill this function. Replace all initialize calls by their underlining Go literals.
	implicit := tag == ""
	if !implicit {
		tag = longTag(tag)
	}

	e.must(
		yaml_scalar_event_initialize(&e.event, []byte(anchor), []byte(tag), []byte(value), implicit, implicit, style),
	)
	e.event.head_comment = head
	e.event.line_comment = line
	e.event.line_comment_column = lineColumn
	e.event.foot_comment = foot
	e.event.tail_comment = tail
	e.event.indicator_comment, e.indicator = e.indicator, nil
	e.event.indicator_comment_column, e.indicatorColumn = e.indicatorColumn, 0
	e.event.indicator_head_comment, e.indicatorHead = e.indicatorHead, nil
	e.event.properties_comment, e.properties = e.properties, nil
	e.event.properties_comment_column, e.propertiesColumn = e.propertiesColumn, 0
	e.event.open_comment, e.open = e.open, nil
	e.event.comma_comment, e.comma = e.comma, nil
	e.event.comma_comment_column, e.commaColumn = e.commaColumn, 0
	e.emit()
}

// inFlow reports whether node, a collection, is written in flow style: it
// is marked so, or stands in a flow collection, or is empty. The emitter
// writes all three so whatever the event says, and a collection's comments
// go where its style puts them.
func (e *encoder) inFlow(node *Node) bool {
	return node.Style&FlowStyle != 0 || e.flowDepth > 0 || len(node.Content) == 0
}

// joinsItems reports a sequence written, when its entries take a line each,
// with its brackets against those of its items: one whose items are all
// collections, with no comment written outside an item's own brackets,
// where there is no line for one.
func joinsItems(node *Node) bool {
	if len(node.Content) == 0 || node.OpenComment != "" {
		return false
	}

	for _, item := range node.Content {
		if item.Kind != MappingNode && item.Kind != SequenceNode {
			return false
		}

		if item.HeadComment != "" || item.LineComment != "" || item.FootComment != "" ||
			item.IndicatorComment != "" || item.IndicatorHeadComment != "" || item.PropertiesComment != "" ||
			item.CommaComment != "" || item.EndComment != "" {
			return false
		}
	}

	return true
}

// endAsFoot is node with the lines of its EndComment after its FootComment
// when it is no document: only a document has an end marker.
func endAsFoot(node *Node) *Node {
	end := strings.Trim(node.EndComment, "\n")
	if end == "" || node.Kind == DocumentNode {
		return node
	}

	copied := *node
	copied.FootComment = string(joinComments(node.FootComment, end))
	copied.EndComment, copied.EndCommentColumn = "", 0

	return &copied
}

func (e *encoder) nodev(in reflect.Value) {
	e.node(in.Interface().(*Node), "")
}

func (e *encoder) node(node *Node, tail string) {
	isKey := e.keyNext
	e.keyNext = false

	node = endAsFoot(node)

	// A comma ends an entry of a flow collection, and a key's value. Any
	// other node has no line for the comments of a comma: they follow it,
	// after its foot. A key's are its mapping's to place.
	if e.flowDepth == 0 && node.CommaComment != "" {
		kopy := *node
		kopy.FootComment = string(joinComments(node.FootComment, strings.Trim(node.CommaComment, "\n")))
		kopy.CommaComment, kopy.CommaCommentColumn = "", 0
		node = &kopy
	}

	// Zero nodes behave as nil.
	if node.Kind == 0 && node.IsZero() {
		e.emitScalar("null", "", "", yaml_PLAIN_SCALAR_STYLE, nil, nil, nil, []byte(tail), 0)
		return
	}

	// If the tag was not explicitly requested, and dropping it won't change the
	// implicit tag of the value, don't include it in the presentation.
	var (
		tag          = node.Tag
		stag         = shortTag(tag)
		forceQuoting bool
	)

	if tag != "" && node.Style&TaggedStyle == 0 {
		if node.Kind == ScalarNode {
			if stag == strTag && node.Style&(SingleQuotedStyle|DoubleQuotedStyle|LiteralStyle|FoldedStyle) != 0 {
				tag = ""
			} else {
				rtag, _ := resolve("", node.Value)
				if rtag == stag {
					tag = ""
				} else if stag == strTag {
					tag = ""
					forceQuoting = true
				}
			}
		} else {
			var rtag string

			switch node.Kind {
			case MappingNode:
				rtag = mapTag
			case SequenceNode:
				rtag = seqTag
			}

			if rtag == stag {
				tag = ""
			}
		}
	}

	if tag == mergeTag && e.optDropMergeTag {
		tag = ""
	}

	switch node.Kind {
	case DocumentNode:
		yaml_document_start_event_initialize(&e.event, eventDirectives(node.Directives), true)

		// A document has no bracket: the lines are written before it,
		// after those before it.
		e.event.head_comment = joinComments(node.HeadComment, strings.Trim(node.OpenComment, "\n"))
		e.event.line_comment = []byte(node.LineComment)
		e.event.line_comment_column = node.LineCommentColumn
		e.emit()

		for _, node := range node.Content {
			e.node(node, "")
		}

		yaml_document_end_event_initialize(&e.event, true)
		e.event.foot_comment = []byte(node.FootComment)
		e.event.end_comment = []byte(node.EndComment)
		e.event.end_comment_column = node.EndCommentColumn
		e.emit()

	case SequenceNode:
		style := yaml_BLOCK_SEQUENCE_STYLE
		if e.inFlow(node) {
			style = yaml_FLOW_SEQUENCE_STYLE
		}

		e.must(
			yaml_sequence_start_event_initialize(&e.event, []byte(node.Anchor), []byte(longTag(tag)), tag == "", style),
		)
		e.event.tail_comment = []byte(tail)
		e.event.head_comment = []byte(node.HeadComment)
		e.event.indicator_comment = []byte(node.IndicatorComment)
		e.event.indicator_comment_column = node.IndicatorCommentColumn
		e.event.indicator_head_comment = []byte(node.IndicatorHeadComment)
		e.event.properties_comment = []byte(node.PropertiesComment)
		e.event.properties_comment_column = node.PropertiesCommentColumn
		e.event.open_comment = []byte(node.OpenComment)
		e.event.open_comment_column = node.OpenCommentColumn
		e.event.joined = style == yaml_FLOW_SEQUENCE_STYLE && e.emitter.expand_flow && joinsItems(node)

		// The line comment of a block collection that is a key is written
		// under the key, before its value indicator, which the emitter
		// learns of after the key: it goes with the start event. Any other
		// goes with the end event.
		keyLine := isKey && style != yaml_FLOW_SEQUENCE_STYLE
		if keyLine {
			e.event.line_comment = []byte(node.LineComment)
			e.event.line_comment_column = node.LineCommentColumn
		}

		e.emit()

		content := node.Content

		if style == yaml_FLOW_SEQUENCE_STYLE {
			e.flowDepth++
			content = commaLinesAhead(content, 1)
		}

		for _, node := range content {
			e.node(node, "")
		}

		if style == yaml_FLOW_SEQUENCE_STYLE {
			e.flowDepth--
		}

		e.must(yaml_sequence_end_event_initialize(&e.event))

		e.event.foot_comment = []byte(node.FootComment)
		e.event.comma_comment = []byte(node.CommaComment)
		e.event.comma_comment_column = node.CommaCommentColumn

		switch {
		case keyLine:
		case style == yaml_FLOW_SEQUENCE_STYLE:
			e.event.line_comment = []byte(node.LineComment)
			e.event.line_comment_column = node.LineCommentColumn
		default:
			// A block collection has no line for a line comment, which
			// was read after its last entry, on its closing line: it
			// follows the collection.
			e.event.foot_comment = joinComments(node.LineComment, node.FootComment)
		}

		e.emit()

	case MappingNode:
		style := yaml_BLOCK_MAPPING_STYLE
		if e.inFlow(node) {
			style = yaml_FLOW_MAPPING_STYLE
		}

		yaml_mapping_start_event_initialize(&e.event, []byte(node.Anchor), []byte(longTag(tag)), tag == "", style)
		e.event.tail_comment = []byte(tail)
		e.event.head_comment = []byte(node.HeadComment)
		e.event.indicator_comment = []byte(node.IndicatorComment)
		e.event.indicator_comment_column = node.IndicatorCommentColumn
		e.event.indicator_head_comment = []byte(node.IndicatorHeadComment)
		e.event.properties_comment = []byte(node.PropertiesComment)
		e.event.properties_comment_column = node.PropertiesCommentColumn
		e.event.open_comment = []byte(node.OpenComment)
		e.event.open_comment_column = node.OpenCommentColumn

		// As for a sequence: a key's line comment is written under the
		// key, before its value indicator.
		keyLine := isKey && style != yaml_FLOW_MAPPING_STYLE
		if keyLine {
			e.event.line_comment = []byte(node.LineComment)
			e.event.line_comment_column = node.LineCommentColumn
		}

		e.emit()

		// The tail logic below moves the foot comment of prior keys to the following key,
		// since the value for each key may be a nested structure and the foot needs to be
		// processed only the entirety of the value is streamed. The last tail is processed
		// with the mapping end event.
		tail = ""

		content := node.Content

		if style == yaml_FLOW_MAPPING_STYLE {
			e.flowDepth++
			content = commaLinesAhead(content, 2)
		}

		for i := 0; i+1 < len(content); i += 2 {
			k := endAsFoot(content[i])

			// No comma ends a key: the comments of one follow it, after
			// its foot, which is written after its value.
			foot := string(joinComments(k.FootComment, strings.Trim(k.CommaComment, "\n")))
			if foot != "" || k.CommaComment != "" {
				kopy := *k
				kopy.FootComment, kopy.CommaComment, kopy.CommaCommentColumn = "", "", 0
				k = &kopy
			}

			v := content[i+1]

			// A key's foot stood after its value, before the comma. In
			// flow style it is the value's, written before the comma by
			// the comma's writer: as the next key's tail it came after
			// the comma. In block style, with no comma, the comma's
			// comments follow it as the pair's tail.
			switch {
			case style != yaml_FLOW_MAPPING_STYLE:
				if v.CommaComment != "" {
					kopy := *v
					kopy.CommaComment, kopy.CommaCommentColumn = "", 0
					foot = string(joinComments(foot, strings.Trim(v.CommaComment, "\n")))
					v = &kopy
				}
			case foot != "":
				kopy := *v
				kopy.FootComment = string(joinComments(foot, v.FootComment))
				v, foot = &kopy, ""
			}

			e.keyNext = true
			e.node(k, tail)
			tail = foot

			e.node(v, "")
		}

		if style == yaml_FLOW_MAPPING_STYLE {
			e.flowDepth--
		}

		yaml_mapping_end_event_initialize(&e.event)
		e.event.tail_comment = []byte(tail)

		e.event.foot_comment = []byte(node.FootComment)
		e.event.comma_comment = []byte(node.CommaComment)
		e.event.comma_comment_column = node.CommaCommentColumn

		switch {
		case keyLine:
		case style == yaml_FLOW_MAPPING_STYLE:
			e.event.line_comment = []byte(node.LineComment)
			e.event.line_comment_column = node.LineCommentColumn
		default:
			// As for a sequence: the comment follows the mapping.
			e.event.foot_comment = joinComments(node.LineComment, node.FootComment)
		}

		e.emit()

	case AliasNode:
		yaml_alias_event_initialize(&e.event, []byte(node.Value))
		e.event.tail_comment = []byte(tail)
		e.event.head_comment = []byte(node.HeadComment)
		e.event.line_comment = []byte(node.LineComment)
		e.event.line_comment_column = node.LineCommentColumn
		e.event.foot_comment = []byte(node.FootComment)
		e.event.indicator_comment = []byte(node.IndicatorComment)
		e.event.indicator_comment_column = node.IndicatorCommentColumn
		e.event.indicator_head_comment = []byte(node.IndicatorHeadComment)
		e.event.properties_comment = []byte(node.PropertiesComment)
		e.event.open_comment = []byte(node.OpenComment)
		e.event.comma_comment = []byte(node.CommaComment)
		e.event.comma_comment_column = node.CommaCommentColumn
		e.emit()

	case ScalarNode:
		value := node.Value

		// A null's empty value is quoted by the emitter where an empty plain
		// scalar is not allowed, as a key or inside a flow collection, and
		// reads back as the empty string; "null" there is the same null.
		if stag == nullTag && value == "" && (isKey || e.flowDepth > 0) {
			value = "null"
		}

		if !utf8.ValidString(value) {
			if stag == binaryTag {
				failf("explicitly tagged !!binary data must be base64-encoded")
			}

			if stag != "" {
				failf("cannot marshal invalid UTF-8 data as %s", stag)
			}
			// It can't be encoded directly as YAML so use a binary tag
			// and encode it as base64.
			tag = binaryTag
			value = encodeBase64(value)
		}

		style := yaml_PLAIN_SCALAR_STYLE

		switch {
		case node.Style&DoubleQuotedStyle != 0:
			style = yaml_DOUBLE_QUOTED_SCALAR_STYLE
		case node.Style&SingleQuotedStyle != 0:
			style = yaml_SINGLE_QUOTED_SCALAR_STYLE
		case node.Style&LiteralStyle != 0:
			style = yaml_LITERAL_SCALAR_STYLE
		case node.Style&FoldedStyle != 0:
			style = yaml_FOLDED_SCALAR_STYLE
		case strings.Contains(value, "\n"):
			style = yaml_LITERAL_SCALAR_STYLE
		case forceQuoting:
			style = yaml_DOUBLE_QUOTED_SCALAR_STYLE
		}

		e.indicator, e.indicatorColumn = []byte(node.IndicatorComment), node.IndicatorCommentColumn
		e.indicatorHead = []byte(node.IndicatorHeadComment)
		e.properties = []byte(node.PropertiesComment)
		e.propertiesColumn = node.PropertiesCommentColumn
		e.open = []byte(node.OpenComment)
		e.comma, e.commaColumn = []byte(node.CommaComment), node.CommaCommentColumn

		e.emitScalar(
			value,
			node.Anchor,
			tag,
			style,
			[]byte(node.HeadComment),
			[]byte(node.LineComment),
			[]byte(node.FootComment),
			[]byte(tail),
			node.LineCommentColumn,
		)
	default:
		failf("cannot encode node with unknown kind %d", node.Kind)
	}
}

const (
	versionDirectiveName = "YAML"
	tagDirectiveName     = "TAG"
)

// eventDirectives is a document's directives as the emitter takes them. A
// %YAML directive without one version, a %TAG directive without a handle
// and a prefix, and a name or a parameter that is no word fail the
// encoding: there is nothing to write them as.
func eventDirectives(directives []Directive) []yaml_directive_t {
	events := make([]yaml_directive_t, 0, len(directives))

	for i := range directives {
		directive := &directives[i]
		event := yaml_directive_t{
			head_comment:        []byte(directive.HeadComment),
			line_comment:        []byte(directive.LineComment),
			line_comment_column: directive.LineCommentColumn,
		}

		switch {
		case directive.Name == versionDirectiveName && len(directive.Parameters) == 1:
			event.version = directiveVersion(directive.Parameters[0])
		case directive.Name == tagDirectiveName && len(directive.Parameters) == 2:
			event.tag = yaml_tag_directive_t{
				handle: []byte(directive.Parameters[0]),
				prefix: []byte(directive.Parameters[1]),
			}
		case directive.Name == versionDirectiveName || directive.Name == tagDirectiveName:
			failf("cannot write the directive %%%s with %d parameters", directive.Name, len(directive.Parameters))
		default:
			event.name = []byte(directiveWord(directive.Name))

			for _, parameter := range directive.Parameters {
				if strings.HasPrefix(parameter, "#") {
					failf("cannot write the directive parameter %q, which reads as a comment", parameter)
				}

				event.parameters = append(event.parameters, []byte(directiveWord(parameter)))
			}
		}

		events = append(events, event)
	}

	return events
}

func directiveVersion(text string) *yaml_version_directive_t {
	major, minor, found := strings.Cut(text, ".")
	if !found {
		failf("cannot write the %%YAML directive of version %q", text)
	}

	return &yaml_version_directive_t{
		major: directiveVersionNumber(text, major),
		minor: directiveVersionNumber(text, minor),
	}
}

// directiveVersionNumber is a number of a version as the scanner reads one:
// digits alone, two at most.
func directiveVersionNumber(version, digits string) int8 {
	number, err := strconv.ParseUint(digits, 10, 7)
	if err != nil || len(digits) > max_number_length {
		failf("cannot write the %%YAML directive of version %q", version)
	}

	return int8(number) // #nosec G115 -- seven bits
}

// directiveWord is the name or a parameter of a reserved directive, which
// is written as it is: empty, or with white space or a line break in it, it
// would read back as something else.
func directiveWord(word string) string {
	text := []byte(word)

	for i := 0; i < len(text); i += width(text[i]) {
		if is_blankz(text, i) || !is_printable(text, i) {
			failf("cannot write %q in a directive", word)
		}
	}

	if len(text) == 0 {
		failf("cannot write an empty word in a directive")
	}

	return word
}
