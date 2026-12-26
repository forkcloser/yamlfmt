// The lines the encoder breaks in a folded scalar at the width it is set.

package yaml_test

import (
	"bytes"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractSetWidthBreaksNoLineAReaderDoesNotFold: a folded scalar is
// read back as the text it was given, whatever the width: a line of the
// text that starts with a space or a tab is written whole, and no line is
// broken before a tab, where its rest would start with one. The lines a
// reader folds are broken at the width.
func TestContractSetWidthBreaksNoLineAReaderDoesNotFold(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		"aaaa bbbb cccc dddd\n",
		"aaaa bbbb\n cccc dddd eeee ffff\ngggg hhhh\n",
		"aaaa bbbb\n\tcccc dddd eeee\nffff\n",
		"aaaa bbbb \tcccc dddd",
		"aaaa  bbbb   cccc dddd\n\n\n  eeee ffff gggg\nhhhh",
		" aaaa bbbb cccc\ndddd eeee ffff\n",
	} {
		for _, width := range []int{5, 12, 30, 80, -1} {
			var out bytes.Buffer

			encoder := yaml.NewEncoder(&out)
			encoder.SetIndent(2)
			encoder.SetWidth(width)

			in := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Style: yaml.FoldedStyle, Value: text}
			if err := encoder.Encode(map[string]*yaml.Node{"k": in}); err != nil {
				t.Fatal(err)
			}

			var read map[string]string
			if err := yaml.Unmarshal(out.Bytes(), &read); err != nil {
				t.Errorf("width %d: %q is written as %q: %v", width, text, out.String(), err)

				continue
			}

			if read["k"] != text {
				t.Errorf("width %d: %q is written as %q, which reads %q", width, text, out.String(), read["k"])
			}
		}
	}

	var out bytes.Buffer

	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	encoder.SetWidth(8)

	in := &yaml.Node{
		Kind:  yaml.ScalarNode,
		Style: yaml.FoldedStyle,
		Value: "aaaa bbbb cccc\n dddd eeee ffff gggg\nhhhh iiii jjjj\n",
	}
	if err := encoder.Encode(in); err != nil {
		t.Fatal(err)
	}

	if want := ">\n  aaaa bbbb\n  cccc\n   dddd eeee ffff gggg\n  hhhh iiii\n  jjjj\n"; out.String() != want {
		t.Errorf("the scalar is written as %q, want %q", out.String(), want)
	}
}
