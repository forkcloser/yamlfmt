// What the encoder writes for a comment over a value or a first item inside
// a flow collection.

package yaml_test

import (
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractACommentOverAFlowValueStaysOverIt: inside a flow collection,
// a comment on a line of its own over a mapping's value, or over the first
// item or the first key, is written over it, as it was read. Written after
// it, it read back as the comment of what follows, or left the collection.
func TestContractACommentOverAFlowValueStaysOverIt(t *testing.T) {
	t.Parallel()

	for _, in := range []string{
		"{a:\n  # h\n  x}\n",
		"{a:\n  # h\n  x, b: 2}\n",
		"{a:\n  # h\n  # i\n  x}\n",
		"{a:\n  # h\n\n  # i\n  x}\n",
		"{a:\n  # h\n  [x]}\n",
		"{a:\n  # h\n  {x: 1}, b: 2}\n",
		"{a:\n  # h\n  \"\"}\n",
		"{a:\n  # h\n  ~}\n",
		"{a:\n  # h\n  !t x}\n",
		"{a:\n  # h\n  &k x, b: *k}\n",
		"{a:\n  # h\n  x, b:\n  # i\n  y}\n",
		"{a:\n  # h\n  x, # l\n}\n",
		"[\n  # h\n  x]\n",
		"[\n  # h\n  x, y]\n",
		"[\n  # h\n\n  # i\n  x]\n",
		"[\n  # h\n  [x]]\n",
		"[\n  # h\n  {x: 1}]\n",
		"{\n  # h\n  a: 1}\n",
		"{\n  # h\n  a: 1, b: 2}\n",
		"k: [\n  # h\n  [x]]\nz: 1\n",
		"a: [\n  # h\n  x]\n",
		"a: {\n  # h\n  b: 1}\n",
		"[[\n    # h\n    x]]\n",
		"[{a:\n    # h\n    x}]\n",
		"{a: [\n    # h\n    x]}\n",
		"{a: {\n    # h\n    b: 1}}\n",
		"# d\n[\n  # h\n  x]\n",
		"# d\n{a:\n  # h\n  x}\n",
		// A later item's comment, and a block value's, as before.
		"[a,\n  # h\n  [x]]\n",
		"k:\n  # h\n  [x]\nz: 1\n",
	} {
		if got := written(t, in, asRead); got != in {
			t.Errorf("%q was written as %q", in, got)

			continue
		}

		sameAndStable(t, in, in, asRead)
	}
}

// TestContractACommentOverAFlowValueIsWrittenInOrder: the comments between
// a flow mapping's key and its value come before the value, and the
// comments after the value after it; one pass settles the text.
func TestContractACommentOverAFlowValueIsWrittenInOrder(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"{a:\n#x\n\n#y\n0,\n#v\n\n#z\n}":    "{a:\n  #x\n\n  #y\n  0,\n  #v\n\n  #z\n}\n",
		"{:\n#x\n\n#y\n0}":                  "{null:\n  #x\n\n  #y\n  0}\n",
		"[{a:\n\n#x\n\n0\n#v\n\n#z\n}]\n":   "[{a:\n    #x\n    0,\n    #v\n\n    #z\n  }]\n",
		"[{:\n#\n\n0\n#\n\n#\n} ]":          "[{null:\n    #\n    0,\n    #\n\n    #\n  }]\n",
		"{a:\n\n  # h\n\n  x}\n":            "{a:\n  # h\n  x}\n",
		"- [\n    # h\n    x]\n":            "- [\n  # h\n  x]\n",
		"a:\n  # g\n  [\n    # h\n    x]\n": "a:\n  # g\n  [\n  # h\n  x]\n",
	} {
		got := written(t, in, asRead)
		if got != want {
			t.Errorf("%q was written as %q, want %q", in, got, want)

			continue
		}

		sameAndStable(t, in, got, asRead)
	}
}

// TestContractACommentOverAFlowValueKeepsItsNode: the comment is read back
// as the head comment of the node it was over, and of no other node. The
// one over a first item or a first key stands after the opening bracket:
// it is the collection's OpenComment, and no node's head.
func TestContractACommentOverAFlowValueKeepsItsNode(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]map[string]string{
		"{a:\n  # h\n  x}\n":                 {"/a": "# h"},
		"{a:\n  # h\n  x, b: 2}\n":           {"/a": "# h"},
		"{a:\n  # h\n  [x]}\n":               {"/a": "# h"},
		"{a:\n  # h\n  x, b:\n  # i\n  y}\n": {"/a": "# h", "/b": "# i"},
		"[\n  # h\n  x]\n":                   {},
		"[\n  # h\n  [x]]\n":                 {},
		"k: [\n  # h\n  [x]]\nz: 1\n":        {},
		"{\n  # h\n  a: 1}\n":                {},
	} {
		before := heads(t, in)
		after := heads(t, written(t, in, asRead))

		for path, comment := range want {
			if before[path] != comment || after[path] != comment {
				t.Errorf("%q: the head comment at %s is %q as read and %q as written, want %q",
					in, path, before[path], after[path], comment)
			}
		}

		if len(before) != len(want) || len(after) != len(want) {
			t.Errorf("%q: head comments %v as read and %v as written, want %v", in, before, after, want)
		}
	}
}

// TestContractACommentOverAFlowValueInATreeMadeByHand: a flow collection
// that was not read is written with the head comment of a value, of a
// first item and of its own each over its node, and read back as written.
func TestContractACommentOverAFlowValueInATreeMadeByHand(t *testing.T) {
	t.Parallel()

	scalar := func(value, head string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Value: value, HeadComment: head}
	}

	writtenTwice(t, &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle, Content: []*yaml.Node{
		scalar("a", ""), scalar("x", "# h"),
		scalar("b", ""),
		{Kind: yaml.SequenceNode, Style: yaml.FlowStyle, HeadComment: "# i", Content: []*yaml.Node{scalar("y", "# j")}},
	}}, "{a:\n    # h\n    x, b:\n    # i\n    [\n        # j\n        y]}\n")

	// A null, and a collection with no style of its own, are written in the
	// flow mapping as text on the key's line too.
	writtenTwice(t, &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle, Content: []*yaml.Node{
		scalar("a", ""),
		{Kind: yaml.ScalarNode, Tag: "!!null", HeadComment: "# h"},
		scalar("b", "# k"),
		{Kind: yaml.SequenceNode, HeadComment: "# i", Content: []*yaml.Node{scalar("y", "")}},
		scalar("c", ""),
		{Kind: yaml.MappingNode, HeadComment: "# j", Content: []*yaml.Node{scalar("z", ""), scalar("1", "")}},
	}}, "{a:\n    # h\n    null,\n    # k\n    b:\n    # i\n    [y], c:\n    # j\n    {z: 1}}\n")

	writtenTwice(t, &yaml.Node{
		Kind: yaml.SequenceNode, Style: yaml.FlowStyle, HeadComment: "# d",
		Content: []*yaml.Node{scalar("x", "# h")},
	}, "# d\n[\n    # h\n    x]\n")
}
