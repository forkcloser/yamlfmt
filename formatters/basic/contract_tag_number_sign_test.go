package basic_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/internal/judge"
	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractATagWithANumberSignIsFormatted: under every configuration a
// document whose tags hold a "#" is formatted, keeps its tags and its
// comment, and is written the same again. The "#" of a tag has no white
// space before it and starts no comment. The oracle takes no "#" in a tag
// and reads what is written, where the character is escaped.
func TestContractATagWithANumberSignIsFormatted(t *testing.T) {
	t.Parallel()

	const input = "a: !x#y 1 # c\nb: !<tag:x#y>\n  - !z# two\n"

	tags := func(data []byte) []string {
		var (
			n    yaml.Node
			tags []string
			walk func(n *yaml.Node)
		)

		walk = func(n *yaml.Node) {
			if n.Style&yaml.TaggedStyle != 0 {
				tags = append(tags, n.Tag)
			}

			for _, c := range n.Content {
				walk(c)
			}
		}

		if err := yaml.Unmarshal(data, &n); err != nil {
			t.Errorf("%q does not parse: %v", data, err)
		}

		walk(&n)

		return tags
	}

	want := []string{"!x#y", "tag:x#y", "!z#"}

	for cname, config := range configurations() {
		t.Run(cname, func(t *testing.T) {
			t.Parallel()

			f := formatter(t, config)

			out, err := f.Format([]byte(input))
			if err != nil {
				t.Fatalf("Format: %v", err)
			}

			if got := tags(out); !slices.Equal(got, want) {
				t.Errorf("written %q, with the tags %q, want %q", out, got, want)
			}

			if _, refusal := judge.Decode(out); refusal != nil {
				t.Errorf("written %q, which the oracle refuses: %v", out, refusal)
			}

			if !strings.Contains(string(out), "# c") {
				t.Errorf("written %q, without the comment", out)
			}

			again, err := f.Format(out)
			if err != nil || !bytes.Equal(again, out) {
				t.Errorf("written %q, and that as %q (%v)", out, again, err)
			}
		})
	}
}
