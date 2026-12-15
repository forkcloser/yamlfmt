package yaml_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractADirectiveFollowsAnEndMarker: a directive stands at the start
// of the stream or after a document end marker. After a document that no
// marker ended, a line that starts with "%" is no directive and nothing
// else (YAML 1.2.2, 9.2), and the stream is refused; it was read as the
// next document's. A document whose content is empty, after its start
// marker, is such a document as well.
func TestContractADirectiveFollowsAnEndMarker(t *testing.T) {
	t.Parallel()

	for _, in := range []string{
		"---\nscalar1 # comment\n%YAML 1.2\n---\nscalar2\n",
		"a: 1\n%YAML 1.2\n---\nb: 2\n",
		"%YAML 1.2\n---\n%YAML 1.2\n---\n",
		"%TAG !e! tag:e:\n---\n%TAG !e! tag:e:\n---\n!e!x a\n",
		"a: 1\n%FOO\n---\nb: 2\n",
		"- a\n%FOO\n---\nb: 2\n",
		"[a]\n%FOO\n---\nb: 2\n",
		"--- |\n text\n%FOO\n---\nb: 2\n",
		"---\n%FOO\n---\nc\n",
		"a: 1\n...\nb: 2\n%FOO\n---\nc\n",
	} {
		dec := yaml.NewDecoder(strings.NewReader(in))

		var err error

		for err == nil {
			var n yaml.Node

			err = dec.Decode(&n)
		}

		if !strings.Contains(err.Error(), "found a directive after a document with no end marker") {
			t.Errorf("%q: %v, want a directive found after a document with no end marker", in, err)
		}
	}

	for in, want := range map[string][]any{
		"a\n...\n%YAML 1.2\n---\nb\n":                                    {"a", "b"},
		"a\n... # c\n# d\n%YAML 1.2\n---\nb\n":                           {"a", "b"},
		"a\n...\n...\n%YAML 1.2\n---\nb\n":                               {"a", "b"},
		"...\n%YAML 1.2\n---\nb\n":                                       {"b"},
		"# c\n%YAML 1.2\n---\nb\n":                                       {"b"},
		"%YAML 1.2\n---\na\n...\n%YAML 1.2\n---\nb\n...\n%FOO\n---\nc\n": {"a", "b", "c"},
		"a\n---\nb\n...\n%FOO\n---\nc\n":                                 {"a", "b", "c"},
		"---\n...\n%FOO\n---\nc\n":                                       {nil, "c"},
		"---\nscalar\n%YAML 1.2\n":                                       {"scalar %YAML 1.2"},
	} {
		if got := documents(t, in); !reflect.DeepEqual(got, want) {
			t.Errorf("%q reads as %#v, want %#v", in, got, want)
		}
	}
}
