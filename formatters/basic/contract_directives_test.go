// What the formatter does with a document's directives: the lines that
// start with % before its start marker.

package basic_test

import (
	"bytes"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/formatters/basic"
	"github.com/forkcloser/yamlfmt/internal/judge"
)

// The oracle refuses a document that says it is YAML 1.2.
var versionDirective = regexp.MustCompile(`(?m)^%YAML[^\n]*\n`)

// meaning is the oracle's reading of the text without its %YAML directives.
func meaning(t *testing.T, text []byte) []any {
	t.Helper()

	read, err := judge.Decode(versionDirective.ReplaceAll(text, nil))
	if err != nil {
		t.Fatalf("%q: the oracle: %v", text, err)
	}

	return read
}

// TestContractDirectivesAreKept: a document's directives are written back
// with it, in their order, each under the comment over it and before the
// comment on its line; a tag written with a handle keeps the handle; a
// directive after a document keeps the end marker it needs, and one over an
// empty document keeps its marker. Each of these is written as it was, and
// reads back as it read.
func TestContractDirectivesAreKept(t *testing.T) {
	t.Parallel()

	kept := []string{
		"%YAML 1.2\n---\na: 1\n",
		"%YAML 1.1\n---\na: yes\n",
		"%TAG !e! tag:example.com,2000:\n---\na: !e!x 1\n",
		"%TAG !e! tag:example.com,2000:\n%YAML 1.1\n---\na: 1\n",
		"%YAML 1.2\n%TAG !e! tag:example.com,2000:\n---\n!e!x\na: 1\n...\n%TAG !e! tag:other,1:\n---\n!e!x 2\n",
		"a: 1\n...\n%YAML 1.2\n---\nb: 2\n",
		"%YAML 1.2\n---\na\n---\nb\n...\n%YAML 1.1\n---\nc\n",
		"# over the directive\n%YAML 1.2 # on its line\n# over the marker\n---\na: 1\n",
		"%TAG !e! tag:e,1: # on the first\n# over the second\n%YAML 1.1 # on the second\n---\na: 1\n",
		"a: 1\n...\n# over a later directive\n%YAML 1.2\n---\nb: 2\n",
		"%YAML 1.2 # on the directive\n---\n!t # on the tag\na: 1\n",
		"%YAML 1.2\n---\n",
		"%YAML 1.2\n---\n# after the marker\n",
		"%YAML 1.2\n---\n...\n%YAML 1.2\n---\n",
		"---\n...\n%YAML 1.2\n---\nb\n",
		"a\n---\n...\n%YAML 1.2\n---\n",
		"%YAML 1.2\n---\n---\n...\n%TAG !e! tag:e,1:\n---\n!e!x\n- a\n",
		"%TAG ! !local-\n---\n- !x 1\n- !<!x> 2\n",
		"%TAG !! tag:e,1:\n---\n- !!str 1\n- !<tag:yaml.org,2002:int> 2\n",
		"%TAG ! tag:e,1:\n---\n- ! a\n- !x b\n- !<!y> c\n",
		"%TAG !a! tag:e,1:\n%TAG !b! tag:e,1:x/\n---\n- !b!y 1\n- !a!z 2\n",
		"%TAG !a! tag:e,1:\n---\n- !<tag:e,1:> a\n",
	}

	f := formatter(t, nil)

	for _, input := range kept {
		out, err := f.Format([]byte(input))
		if err != nil {
			t.Errorf("%q: %v", input, err)

			continue
		}

		if string(out) != input {
			t.Errorf("%q was written as %q", input, out)
		}

		if read, meant := meaning(t, out), meaning(t, []byte(input)); !reflect.DeepEqual(read, meant) {
			t.Errorf("%q was written as %q, which reads back as %#v, want %#v", input, out, read, meant)
		}
	}
}

// TestContractDirectivesAreWrittenInOneForm: what is not kept of a
// directive's line is its spacing, and the empty lines around it; a comment
// on the line of the end marker before it goes over it; a tag under the
// prefix of a %TAG directive is written with its handle, the longest prefix
// first, however it was written; the configuration's line ending and its
// padding of line comments apply. Each form is written back as it is.
func TestContractDirectivesAreWrittenInOneForm(t *testing.T) {
	t.Parallel()

	cases := []struct {
		config map[string]any
		input  string
		want   string
	}{
		{nil, "%YAML   1.2    # c\n---\na: 1\n", "%YAML 1.2 # c\n---\na: 1\n"},
		{nil, "%TAG   !e!   tag:e,1:\n---\na: !e!x 1\n", "%TAG !e! tag:e,1:\n---\na: !e!x 1\n"},
		{nil, "# head\n\n%YAML 1.2\n\n---\na: 1\n", "# head\n%YAML 1.2\n---\na: 1\n"},
		{nil, "a: 1\n... # end\n%YAML 1.2\n---\nb: 2\n", "a: 1\n... # end\n%YAML 1.2\n---\nb: 2\n"},
		{nil, "%YAML 1.2\n--- # on the marker\n", "%YAML 1.2\n--- # on the marker\n"},
		{nil, "%YAML 1.2\n---\n...\n%YAML 1.2\n---\n...\n", "%YAML 1.2\n---\n...\n%YAML 1.2\n---\n"},
		{nil, "%TAG !a! tag:e,1:\n---\n- !<tag:e,1:x> a\n", "%TAG !a! tag:e,1:\n---\n- !a!x a\n"},
		{
			nil,
			"%TAG !a! tag:e,1:\n%TAG !b! tag:e,1:x/\n---\n- !a!x/y 1\n- !<tag:e,1:x/> 2\n",
			"%TAG !a! tag:e,1:\n%TAG !b! tag:e,1:x/\n---\n- !b!y 1\n- !a!x/ 2\n",
		},
		{nil, "%TAG !e! !ex-\n---\n- !ex-a 1\n", "%TAG !e! !ex-\n---\n- !e!a 1\n"},
		{nil, "%TAG ! !l-\n---\n- !<tag:e,1:x!y> a\n", "%TAG ! !l-\n---\n- !<tag:e,1:x%21y> a\n"},
		{
			nil,
			"%YAML 1.2\r\n%TAG !e! tag:e,1: # c\r\n---\r\na: !e!x 1\r\n",
			"%YAML 1.2\n%TAG !e! tag:e,1: # c\n---\na: !e!x 1\n",
		},
		{
			map[string]any{"line_ending": "crlf"},
			"# h\n%YAML 1.2 # c\n---\na: 1\n...\n%YAML 1.2\n---\n",
			"# h\r\n%YAML 1.2 # c\r\n---\r\na: 1\r\n...\r\n%YAML 1.2\r\n---\r\n",
		},
		{map[string]any{"pad_line_comments": 2}, "%YAML 1.2 # c\n---\na: 1\n", "%YAML 1.2  # c\n---\na: 1\n"},
		{
			map[string]any{"preserve_comment_indents": true},
			"%YAML 1.2      # c\n---\na: 1\n",
			"%YAML 1.2      # c\n---\na: 1\n",
		},
		{map[string]any{"include_document_start": true}, "%YAML 1.2\n---\na: 1\n", "%YAML 1.2\n---\na: 1\n"},
		{
			map[string]any{"trim_trailing_whitespace": true},
			"# h  \n%YAML 1.2 # c  \n---\na: 1\n",
			"# h\n%YAML 1.2 # c\n---\na: 1\n",
		},
	}

	for _, c := range cases {
		f := formatter(t, c.config)

		out, err := f.Format([]byte(c.input))
		if err != nil {
			t.Errorf("%v %q: %v", c.config, c.input, err)

			continue
		}

		if string(out) != c.want {
			t.Errorf("%v %q was written as %q, want %q", c.config, c.input, out, c.want)

			continue
		}

		if again, err := f.Format(out); err != nil || string(again) != c.want {
			t.Errorf("%v %q was written again as %q (%v)", c.config, c.want, again, err)
		}

		if read, meant := meaning(t, out), meaning(t, []byte(c.input)); !reflect.DeepEqual(read, meant) {
			t.Errorf("%q was written as %q, which reads back as %#v, want %#v", c.input, out, read, meant)
		}
	}
}

// TestContractDirectivesUnderEveryConfiguration: under each knob the
// directives are still there, the documents read back as they read, and a
// second pass changes nothing.
func TestContractDirectivesUnderEveryConfiguration(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"# head\n%YAML 1.2 # version\n%TAG !e! tag:example.com,2000:\n\n# marker\n---\na: !e!x 1\nb: [1, 2]\n",
		"a: 1\n...\n%YAML 1.2\n---\nb: 2\n---\n...\n%TAG !e! tag:example.com,2000:\n--- !e!x\n- c\n",
		"%YAML 1.2\n---\n...\n\n# over\n%YAML 1.1\n---\n# only this\n",
	}

	for name, config := range configurations() {
		f := formatter(t, config)

		for _, input := range inputs {
			out, err := f.Format([]byte(input))
			if err != nil {
				t.Errorf("%s: %q: %v", name, input, err)

				continue
			}

			if got, want := directiveLines(out), directiveLines([]byte(input)); !reflect.DeepEqual(got, want) {
				t.Errorf("%s: %q was written as %q: directives %q, want %q", name, input, out, got, want)
			}

			if read, meant := meaning(t, out), meaning(t, []byte(input)); !reflect.DeepEqual(read, meant) {
				t.Errorf("%s: %q was written as %q, which reads back as %#v, want %#v", name, input, out, read, meant)
			}

			if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, then as %q (%v)", name, input, out, again, err)
			}
		}
	}
}

// directiveLines is the directives of a text, each without the comment on
// its line.
func directiveLines(text []byte) []string {
	var lines []string

	for line := range strings.SplitSeq(string(text), "\n") {
		if strings.HasPrefix(line, "%") {
			directive, _, _ := strings.Cut(line, " #")
			lines = append(lines, strings.TrimRight(directive, " \r"))
		}
	}

	return lines
}

// TestContractStripDirectivesIsNoOption: the formatter keeps directives by
// reading them, and has no strip_directives option to take them out of the
// text and put them back: a configuration that sets it, to either value,
// is refused as one that names no setting.
func TestContractStripDirectivesIsNoOption(t *testing.T) {
	t.Parallel()

	for _, value := range []bool{true, false} {
		f, err := (&basic.BasicFormatterFactory{}).NewFormatter(map[string]any{"strip_directives": value})
		if err == nil {
			t.Errorf("strip_directives: %v gives the formatter %v, want an error", value, f)
		}
	}
}
