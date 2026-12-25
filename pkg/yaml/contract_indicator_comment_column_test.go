// What the decoder records of where the comment on an indicator's line
// stood.

package yaml_test

import (
	"bytes"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractAnIndicatorCommentHasItsColumn: the node with an
// IndicatorComment has in IndicatorCommentColumn the column of the '#' of
// its first line, the comment at the end of the indicator's line, counted
// from zero; with no comment on that line it is zero, and so it is on a
// node with no IndicatorComment.
func TestContractAnIndicatorCommentHasItsColumn(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]int{
		"-      # c\n  a: 1\n":        7,
		"- # c\n  - a\n":              2,
		"k:\n  -   # c\n    a\n":      6,
		"? a\n:      # c\n  b\n":      7,
		"?    # c\n  a\n: b\n":        5,
		"{? a\n  :      # c\n  b}\n":  9,
		"{?    # c\n  a\n  : b}\n":    6,
		"[ ?     # c\n    a\n]\n":     8,
		"{x: 1, ?   # c\n  a: b}\n":   11,
		"-\n  # c\n  a: 1\n":          0,
		"- - -      # c\n      a\n":   11,
		"-      # c\n  # d\n  a: 1\n": 7,
	} {
		var document yaml.Node
		if err := yaml.Unmarshal([]byte(in), &document); err != nil {
			t.Errorf("%q: %v", in, err)

			continue
		}

		var found *yaml.Node

		var walk func(node *yaml.Node)

		walk = func(node *yaml.Node) {
			if node.IndicatorComment != "" && found == nil {
				found = node
			} else if node.IndicatorComment == "" && node.IndicatorCommentColumn != 0 {
				t.Errorf("%q: a node with no indicator comment has the column %d", in, node.IndicatorCommentColumn)
			}

			for _, child := range node.Content {
				walk(child)
			}
		}

		walk(&document)

		if found == nil {
			t.Errorf("%q: no node has an indicator comment", in)

			continue
		}

		if found.IndicatorCommentColumn != want {
			t.Errorf("%q: the comment %q is read at column %d, want %d",
				in, found.IndicatorComment, found.IndicatorCommentColumn, want)
		}
	}
}

// TestContractAHandBuiltIndicatorCommentIsWrittenAtItsColumn: the
// IndicatorCommentColumn of a tree built by hand is honoured as one read
// is, under SetPreserveCommentIndents alone, on a node written as nothing
// too; at zero, or left of where the indicator ends, the comment is
// written after the pad.
func TestContractAHandBuiltIndicatorCommentIsWrittenAtItsColumn(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		entry    *yaml.Node
		preserve bool
		want     string
	}{
		{&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", IndicatorComment: "# c", IndicatorCommentColumn: 7}, true, "-      # c\n"},
		{&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", IndicatorComment: "# c", IndicatorCommentColumn: 7}, false, "- # c\n"},
		{&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", IndicatorComment: "# c"}, true, "- # c\n"},
		{&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", IndicatorComment: "# c", IndicatorCommentColumn: 1}, true, "- # c\n"},
		{sequenceOf("a", "# c", 7), true, "-      # c\n  - a\n"},
		{sequenceOf("a", "# c", 7), false, "- # c\n  - a\n"},
		{sequenceOf("a", "# c", 0), true, "- # c\n  - a\n"},
	} {
		node := &yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{row.entry}}

		var buffer bytes.Buffer

		encoder := yaml.NewEncoder(&buffer)
		encoder.SetIndent(2)
		encoder.SetPreserveCommentIndents(row.preserve)

		if err := encoder.Encode(node); err != nil {
			t.Fatal(err)
		}

		if got := buffer.String(); got != row.want {
			t.Errorf("column %d, preserve %v: the tree is written %q, want %q",
				row.entry.IndicatorCommentColumn, row.preserve, got, row.want)
		}
	}
}

// TestContractAHandBuiltFlowKeysIndicatorCommentIsWrittenAtItsColumn: the
// IndicatorCommentColumn of a key of a flow mapping built by hand is
// honoured under SetPreserveCommentIndents, after the key's question
// mark; at zero, or left of where the indicator ends, the comment is
// written after the pad.
func TestContractAHandBuiltFlowKeysIndicatorCommentIsWrittenAtItsColumn(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		column   int
		preserve bool
		want     string
	}{
		{7, true, "{?     # c\n  a : b}\n"},
		{7, false, "{? # c\n  a : b}\n"},
		{0, true, "{? # c\n  a : b}\n"},
		{1, true, "{? # c\n  a : b}\n"},
	} {
		node := &yaml.Node{
			Kind:  yaml.MappingNode,
			Style: yaml.FlowStyle,
			Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Value: "a", IndicatorComment: "# c", IndicatorCommentColumn: row.column},
				{Kind: yaml.ScalarNode, Value: "b"},
			},
		}

		var buffer bytes.Buffer

		encoder := yaml.NewEncoder(&buffer)
		encoder.SetIndent(2)
		encoder.SetPreserveCommentIndents(row.preserve)

		if err := encoder.Encode(node); err != nil {
			t.Fatal(err)
		}

		if got := buffer.String(); got != row.want {
			t.Errorf("column %d, preserve %v: the tree is written %q, want %q", row.column, row.preserve, got, row.want)
		}
	}
}

// sequenceOf is a block sequence of one scalar, with the comment of the
// line of the dash before it and that comment's column.
func sequenceOf(value, comment string, column int) *yaml.Node {
	return &yaml.Node{
		Kind:                   yaml.SequenceNode,
		Content:                []*yaml.Node{{Kind: yaml.ScalarNode, Value: value}},
		IndicatorComment:       comment,
		IndicatorCommentColumn: column,
	}
}
