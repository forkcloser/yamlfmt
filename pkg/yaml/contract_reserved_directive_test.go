package yaml_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractAReservedDirectiveIsKept: a directive that is neither %YAML
// nor %TAG is read, where the stream was refused, and has no effect on the
// document (YAML 1.2.2, 6.8). It is on the document's node with its name,
// its parameters and its comments, and is written back in its place. A name
// is every character up to white space, so "YAML:1.0" and "YAMLL" are such
// names; after white space a "#" starts a comment, and inside a word it is
// the word's.
func TestContractAReservedDirectiveIsKept(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in         string
		directives []yaml.Directive
		out        string
	}{
		{"%FOO bar\n---\na: 1\n", []yaml.Directive{{Name: "FOO", Parameters: []string{"bar"}}}, "%FOO bar\n---\na: 1\n"},
		{"%FOO\n---\na: 1\n", []yaml.Directive{{Name: "FOO", Parameters: []string{}}}, "%FOO\n---\na: 1\n"},
		{
			"# over\n%FOO  bar\tbaz # on\n---\na: 1\n",
			[]yaml.Directive{{
				Name:              "FOO",
				Parameters:        []string{"bar", "baz"},
				HeadComment:       "# over",
				LineComment:       "# on",
				LineCommentColumn: 14,
			}},
			"# over\n%FOO bar baz # on\n---\na: 1\n",
		},
		{
			"%FOO\n%YAML 1.2\n%FOO\n%TAG !e! tag:e:\n%BAR x\n---\na: 1\n",
			[]yaml.Directive{
				{Name: "FOO", Parameters: []string{}},
				{Name: "YAML", Parameters: []string{"1.2"}},
				{Name: "FOO", Parameters: []string{}},
				{Name: "TAG", Parameters: []string{"!e!", "tag:e:"}},
				{Name: "BAR", Parameters: []string{"x"}},
			},
			"%FOO\n%YAML 1.2\n%FOO\n%TAG !e! tag:e:\n%BAR x\n---\na: 1\n",
		},
		{"%YAMLL 1.2\n---\na: 1\n", []yaml.Directive{{Name: "YAMLL", Parameters: []string{"1.2"}}}, "%YAMLL 1.2\n---\na: 1\n"},
		{"%YAML:1.0\n---\na: 1\n", []yaml.Directive{{Name: "YAML:1.0", Parameters: []string{}}}, "%YAML:1.0\n---\na: 1\n"},
		{
			"%FOO: b#r #c\n---\na: 1\n",
			[]yaml.Directive{{Name: "FOO:", Parameters: []string{"b#r"}, LineComment: "#c", LineCommentColumn: 10}},
			"%FOO: b#r #c\n---\na: 1\n",
		},
		{
			"%\u00e9 \u00fc\n---\na: 1\n",
			[]yaml.Directive{{Name: "\u00e9", Parameters: []string{"\u00fc"}}},
			"%\u00e9 \u00fc\n---\na: 1\n",
		},
	} {
		var n yaml.Node

		if err := yaml.Unmarshal([]byte(tc.in), &n); err != nil {
			t.Errorf("%q: %v", tc.in, err)

			continue
		}

		if !reflect.DeepEqual(n.Directives, tc.directives) {
			t.Errorf("%q: directives %#v, want %#v", tc.in, n.Directives, tc.directives)
		}

		if got, want := documents(t, tc.in), []any{map[string]any{"a": 1}}; !reflect.DeepEqual(got, want) {
			t.Errorf("%q reads as %#v, want %#v", tc.in, got, want)
		}

		out := rewritten(t, tc.in)
		if out != tc.out {
			t.Errorf("%q is written %q, want %q", tc.in, out, tc.out)
		}

		if again := rewritten(t, out); again != out {
			t.Errorf("%q is written %q, then %q", tc.in, out, again)
		}
	}
}

// TestContractALaterMinorVersionIsRead: a document whose %YAML directive
// names a later minor version of the first major version is read as this
// version's, where the stream was refused (YAML 1.2.2, 6.8.1), and its
// directive is written back as it was. Another major version is refused,
// and so is 1.0, which this version does not read.
func TestContractALaterMinorVersionIsRead(t *testing.T) {
	t.Parallel()

	for _, version := range []string{"1.1", "1.2", "1.3", "1.9", "1.12", "1.99"} {
		in := "%YAML " + version + "\n---\na: 1\n"

		var n yaml.Node

		if err := yaml.Unmarshal([]byte(in), &n); err != nil {
			t.Errorf("%q: %v", in, err)

			continue
		}

		if want := []yaml.Directive{
			{Name: "YAML", Parameters: []string{version}},
		}; !reflect.DeepEqual(
			n.Directives,
			want,
		) {
			t.Errorf("%q: directives %#v, want %#v", in, n.Directives, want)
		}

		if got, want := documents(t, in), []any{map[string]any{"a": 1}}; !reflect.DeepEqual(got, want) {
			t.Errorf("%q reads as %#v, want %#v", in, got, want)
		}

		if out := rewritten(t, in); out != in {
			t.Errorf("%q is written %q", in, out)
		}
	}

	for _, version := range []string{"1.0", "2.0", "2.2", "0.9", "0.2", "10.2"} {
		in := "%YAML " + version + "\n---\na: 1\n"

		var n yaml.Node

		err := yaml.Unmarshal([]byte(in), &n)
		if err == nil || !strings.Contains(err.Error(), "found incompatible YAML document") {
			t.Errorf("%q: %v, want an incompatible document", in, err)
		}
	}
}

// TestContractAReservedDirectiveIsADirective: what holds for a directive
// holds for a reserved one. It needs a document start marker after it, a
// name right after its "%", and it does not start in the middle of a
// scalar.
func TestContractAReservedDirectiveIsADirective(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"%FOO bar\n":         "did not find expected <document start>",
		"%FOO bar":           "did not find expected <document start>",
		"%FOO bar\na: 1\n":   "mapping values are not allowed in this context",
		"% FOO\n---\na: 1\n": "could not find expected directive name",
		"%\n---\na: 1\n":     "could not find expected directive name",
	} {
		var n yaml.Node

		err := yaml.Unmarshal([]byte(in), &n)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", in, err, want)
		}
	}

	if got, want := documents(t, "--- a\n%FOO\n"), []any{"a %FOO"}; !reflect.DeepEqual(got, want) {
		t.Errorf("a line of a scalar that starts with %% reads as %#v, want %#v", got, want)
	}
}

// TestContractAReservedDirectiveIsWrittenFromTheDocument: a reserved
// directive and a later minor version set on a document node are written
// as their lines, and read back as they were set.
func TestContractAReservedDirectiveIsWrittenFromTheDocument(t *testing.T) {
	t.Parallel()

	directives := []yaml.Directive{
		{Name: "YAML", Parameters: []string{"1.12"}},
		{Name: "FOO", Parameters: []string{"bar", "b#z"}, HeadComment: "# over", LineComment: "# on"},
		{Name: "BAR"},
	}

	out, err := yaml.Marshal(document(taggedScalar("", "a"), directives...))
	if err != nil {
		t.Fatal(err)
	}

	if want := "%YAML 1.12\n# over\n%FOO bar b#z # on\n%BAR\n---\na\n"; string(out) != want {
		t.Errorf("written as %q, want %q", out, want)
	}

	var n yaml.Node

	if err := yaml.Unmarshal(out, &n); err != nil {
		t.Fatal(err)
	}

	for i := range n.Directives {
		n.Directives[i].LineCommentColumn = 0

		if len(n.Directives[i].Parameters) == 0 {
			n.Directives[i].Parameters = nil
		}
	}

	if !reflect.DeepEqual(n.Directives, directives) {
		t.Errorf("%q reads back with %#v, want %#v", out, n.Directives, directives)
	}
}
