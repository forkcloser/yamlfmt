package basic_test

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractReservedDirectivesAreFormatted: under every configuration a
// document under a reserved directive and a %YAML directive of a later
// minor version is formatted, where it was refused: both directives are
// kept with their parameters and their comments, the content is the same,
// and what is written is written the same again.
func TestContractReservedDirectivesAreFormatted(t *testing.T) {
	t.Parallel()

	const input = "# over\n%FOO  bar baz # on\n%YAML 1.3\n---\na:   1\n"

	type directive struct {
		name       string
		parameters []string
		head, line string
	}

	read := func(data []byte) ([]directive, any) {
		var (
			n       yaml.Node
			content any
			found   []directive
		)

		if err := yaml.Unmarshal(data, &n); err != nil {
			t.Errorf("%q does not parse: %v", data, err)

			return nil, nil
		}

		if err := n.Decode(&content); err != nil {
			t.Errorf("%q does not decode: %v", data, err)
		}

		for _, d := range n.Directives {
			found = append(found, directive{d.Name, d.Parameters, d.HeadComment, d.LineComment})
		}

		return found, content
	}

	want := []directive{
		{"FOO", []string{"bar", "baz"}, "# over", "# on"},
		{"YAML", []string{"1.3"}, "", ""},
	}

	for cname, config := range configurations() {
		t.Run(cname, func(t *testing.T) {
			t.Parallel()

			f := formatter(t, config)

			out, err := f.Format([]byte(input))
			if err != nil {
				t.Fatalf("Format: %v", err)
			}

			directives, content := read(out)
			if !reflect.DeepEqual(directives, want) {
				t.Errorf("written %q, with the directives %q, want %q", out, directives, want)
			}

			if !reflect.DeepEqual(content, map[string]any{"a": 1}) {
				t.Errorf("written %q, which reads as %#v", out, content)
			}

			again, err := f.Format(out)
			if err != nil || !bytes.Equal(again, out) {
				t.Errorf("written %q, and that as %q (%v)", out, again, err)
			}
		})
	}
}
