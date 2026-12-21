// What the encoder writes for a comment over a value that would share its
// key's line.

package yaml_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// heads is the head comments of the nodes of a document, each under the
// path of its node: the keys from the root, "-" for an item, "?" after a
// key for the key itself.
func heads(t *testing.T, in string) map[string]string {
	t.Helper()

	var (
		document yaml.Node
		found    = map[string]string{}
		walk     func(node *yaml.Node, path string)
	)

	if err := yaml.Unmarshal([]byte(in), &document); err != nil {
		t.Fatalf("%q: %v", in, err)
	}

	walk = func(node *yaml.Node, path string) {
		if node.HeadComment != "" {
			found[path] = node.HeadComment
		}

		for i, child := range node.Content {
			switch {
			case node.Kind == yaml.DocumentNode:
				walk(child, path)
			case node.Kind != yaml.MappingNode:
				walk(child, path+"/-")
			case i%2 == 0:
				walk(child, path+"/"+child.Value+"?")
			default:
				walk(child, path+"/"+node.Content[i-1].Value)
			}
		}
	}

	walk(&document, "")

	return found
}

// TestContractACommentOverAValueStaysOverIt: in a block mapping, a value
// that is not a block collection and has a comment over it, on a line
// between its key and itself, is written on a line of its own under the
// comment, as it was read. Written on its key's line it left the comment
// to the next key, or to the end of the mapping.
func TestContractACommentOverAValueStaysOverIt(t *testing.T) {
	t.Parallel()

	for _, in := range []string{
		"a:\n  # h\n  x\nb: 1\n",
		"a:\n  # h\n  x\n",
		"a:\n  # h\n  # i\n  x\nb: 1\n",
		"a:\n  # h\n  \"x\"\nb: 1\n",
		"a:\n  # h\n  ''\nb: 1\n",
		"a:\n  # h\n  ~\nb: 1\n",
		"a:\n  # h\n  |\n    x\nb: 1\n",
		"a:\n  # h\n  >-\n    x\nb: 1\n",
		"a:\n  # h\n  &k x\nb: *k\n",
		"a:\n  # h\n  &k\nb: 1\n",
		"a:\n  # h\n  !t x\nb: 1\n",
		"a:\n  # h\n  !!str\nb: 1\n",
		"r: &r 1\na:\n  # h\n  *r\nb: 1\n",
		"a:\n  # h\n  [x]\nb: 1\n",
		"a:\n  # h\n  [x]\n",
		"a:\n  # h\n  {x: 1}\nb: 1\n",
		"a:\n  # h\n  []\nb: 1\n",
		"a:\n  # h\n  {}\nb: 1\n",
		"a:\n  # h\n  x # l\nb: 1\n",
		"a:\n  # h\n  [x] # l\nb: 1\n",
		// The key's line comment stays on the key's line.
		"a: # l\n  # h\n  x\nb: 1\n",
		"a: # l\n  # h\n  [x]\nb: 1\n",
		"a: # l\n  # h\n  x # m\nb: 1\n",
		"a: # l\n  # h\n  |\n    t\nb: 1\n",
		"a: &n x\nb: # l\n  # h\n  *n\n",
		"- a: # l\n    # h\n    x\n",
		"a:\n  b:\n    # h\n    x\n  c: 1\n",
		"- a:\n    # h\n    [x]\n- b\n",
		"- - a:\n      # h\n      x\n",
		"? |\n  k\n:\n  # h\n  x\n",
		"? |\n  k\n:\n  # h\n  [x]\n",
		"a:\n  # h\n  x\n# f\n",
		"a:\n  # h\n  x\n\n# f\nb: 1\n",
		"a:\n  # h\n  x\nb:\n  # i\n  y\n",
		"# d\na:\n  # h\n  x\n",
	} {
		if got := written(t, in, asRead); got != in {
			t.Errorf("%q was written as %q", in, got)

			continue
		}

		sameAndStable(t, in, in, asRead)
	}
}

// TestContractACommentOverAValueIsWrittenAtTheValuesIndent: the comment
// and the value take the indent a block under the key would take, however
// they were indented.
func TestContractACommentOverAValueIsWrittenAtTheValuesIndent(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a:\n    # h\n    x\n":               "a:\n  # h\n  x\n",
		"a:\n # h\n x\nb: 1\n":               "a:\n  # h\n  x\nb: 1\n",
		"a:\n  # h\n\n  x\nb: 1\n":           "a:\n  # h\n  x\nb: 1\n",
		"? a\n:\n   # h\n   x\n":             "? a\n:\n  # h\n  x\n",
		"a:\n  # h\n  [x, y,\n   z]\n":       "a:\n  # h\n  [x, y, z]\n",
		"a:\n  # h\n  \"x\n\n   y\"\nb: 1\n": "a:\n  # h\n  \"x\\ny\"\nb: 1\n",
		"a:\n  # h\n  >\n    x\n    y\n":     "a:\n  # h\n  >\n    x y\n",
	} {
		got := written(t, in, asRead)
		if got != want {
			t.Errorf("%q was written as %q, want %q", in, got, want)

			continue
		}

		sameAndStable(t, in, got, asRead)
	}
}

// TestContractACommentOverAValueKeepsItsNode: the comment is read back as
// the head comment of the value it was over, and of no other node.
func TestContractACommentOverAValueKeepsItsNode(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]map[string]string{
		"a:\n  # h\n  x\nb: 1\n":           {"/a": "# h"},
		"a:\n  # h\n  [x]\nb: 1\n":         {"/a": "# h"},
		"a:\n  # h\n  x\n":                 {"/a": "# h"},
		"a:\n  # h\n  x\nb:\n  # i\n  y\n": {"/a": "# h", "/b": "# i"},
		"# k\na:\n  # h\n  x\n":            {"/a?": "# k", "/a": "# h"},
		"c:\n  a:\n    # h\n    x\n  b: 1": {"/c/a": "# h"},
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

// TestContractACommentOverAValueInATreeMadeByHand: a tree that was not
// read, whose key has a line comment and whose value a head comment, is
// written with each where it is read from, and read back as written; so
// is a collection that has a head comment of its own, which a tree that
// was read gives to the first of its entries.
func TestContractACommentOverAValueInATreeMadeByHand(t *testing.T) {
	t.Parallel()

	document := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
		{Kind: yaml.ScalarNode, Value: "a", LineComment: "# l"},
		{Kind: yaml.ScalarNode, Value: "x", HeadComment: "# h"},
		{Kind: yaml.ScalarNode, Value: "b"},
		{Kind: yaml.SequenceNode, Style: yaml.FlowStyle, HeadComment: "# i", Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "y"},
		}},
	}}

	writtenTwice(t, document, "a: # l\n    # h\n    x\nb:\n    # i\n    [y]\n")

	// A collection with nothing in it is written as a flow one, on its
	// key's line; one with entries has lines of its own, and what it opens
	// with takes the line under the comment.
	for _, written := range []struct {
		value yaml.Node
		want  string
	}{
		{yaml.Node{Kind: yaml.SequenceNode}, "a:\n    # h\n    []\n"},
		{yaml.Node{Kind: yaml.MappingNode}, "a:\n    # h\n    {}\n"},
		{
			yaml.Node{Kind: yaml.SequenceNode, Anchor: "n", Content: []*yaml.Node{{Kind: yaml.ScalarNode, Value: "x"}}},
			"a:\n    # h\n    &n\n    - x\n",
		},
		{
			yaml.Node{Kind: yaml.MappingNode, Anchor: "n", Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Value: "x"}, {Kind: yaml.ScalarNode, Value: "1"},
			}},
			"a:\n    # h\n    &n\n    x: 1\n",
		},
	} {
		written.value.HeadComment = "# h"

		writtenTwice(t, &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "a"},
			&written.value,
			{Kind: yaml.ScalarNode, Value: "b"},
			{Kind: yaml.ScalarNode, Value: "1"},
		}}, written.want+"b: 1\n")
	}
}

// writtenTwice holds that a tree is written as wanted, and that what is
// read from that is written the same.
func writtenTwice(t *testing.T, document *yaml.Node, want string) {
	t.Helper()

	out, err := yaml.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}

	if string(out) != want {
		t.Errorf("written as %q, want %q", out, want)

		return
	}

	var again yaml.Node

	if err = yaml.Unmarshal(out, &again); err != nil {
		t.Fatal(err)
	}

	back, err := yaml.Marshal(&again)
	if err != nil {
		t.Fatal(err)
	}

	if string(back) != want {
		t.Errorf("%q was written again as %q", want, back)
	}
}

// TestContractACommentOverNothingInATreeMadeByHand: a null written as
// nothing has no text to stand under the comment over it, which heads the
// next key, or with no key left ends the mapping: the document's foot at
// the root, the last key's below it, where a second block of the comment
// is the document's foot.
func TestContractACommentOverNothingInATreeMadeByHand(t *testing.T) {
	t.Parallel()

	var (
		scalar = func(value string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Value: value} }
		null   = func(head string) *yaml.Node {
			return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", HeadComment: head}
		}
		mapping = func(content ...*yaml.Node) *yaml.Node {
			return &yaml.Node{Kind: yaml.MappingNode, Content: content}
		}
	)

	writtenTwice(t, mapping(scalar("a"), null("# h")), "a:\n\n# h\n")
	writtenTwice(t, mapping(scalar("a"), null("# h"), scalar("b"), scalar("1")), "a:\n# h\nb: 1\n")
	writtenTwice(t, mapping(scalar("k"), mapping(scalar("a"), null("# h\n\n# i")), scalar("z"), scalar("1")),
		"k:\n    a:\n    # h\n\n# i\nz: 1\n")
	writtenTwice(t,
		&yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{mapping(scalar("a"), null("# h"))}},
		"- a:\n  # h\n")

	// The null's own line comment is the one of its value indicator's
	// line, its key after a question mark, and the comment over it heads
	// the next key all the same: the place before that indicator is the
	// null's IndicatorHeadComment.
	key, value := scalar("a"), null("# h")
	key.LineComment, value.LineComment = "# l", "# m"

	writtenTwice(t, mapping(key, value, scalar("b"), scalar("1")), "? a # l\n: # m\n# h\nb: 1\n")

	key, value = scalar("a"), null("# h")
	key.LineComment = "# l"

	writtenTwice(t, mapping(key, value, scalar("b"), scalar("1")), "a: # l\n# h\nb: 1\n")

	// And at the key's column, where columns are kept.
	var (
		out     bytes.Buffer
		encoder = yaml.NewEncoder(&out)
	)

	key.LineCommentColumn = 9

	encoder.SetPreserveCommentIndents(true)

	if err := encoder.Encode(mapping(key, value, scalar("b"), scalar("1"))); err != nil {
		t.Fatal(err)
	}

	if want := "a:       # l\n# h\nb: 1\n"; out.String() != want {
		t.Errorf("written as %q, want %q", out.String(), want)
	}
}

// TestContractAKeyCommentInAFlowMappingMadeByHand: in a flow mapping, a
// key's line comment goes to its value whether the value has a comment
// over it or none: left to the key, it was written with the entry's comma
// between the key and a collection, which does not parse.
func TestContractAKeyCommentInAFlowMappingMadeByHand(t *testing.T) {
	t.Parallel()

	for _, value := range []*yaml.Node{
		{Kind: yaml.ScalarNode, Value: "x", HeadComment: "# h"},
		{Kind: yaml.SequenceNode, Style: yaml.FlowStyle, HeadComment: "# h", Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "x"},
		}},
	} {
		out, err := yaml.Marshal(&yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle, Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "a", LineComment: "# l"},
			value,
			{Kind: yaml.ScalarNode, Value: "b"},
			{Kind: yaml.ScalarNode, Value: "1"},
		}})
		if err != nil {
			t.Fatal(err)
		}

		var again yaml.Node

		if err = yaml.Unmarshal(out, &again); err != nil {
			t.Errorf("written as %q, which does not parse: %v", out, err)

			continue
		}

		back, err := yaml.Marshal(&again)
		if err != nil {
			t.Fatal(err)
		}

		if !bytes.Equal(back, out) || !bytes.Contains(out, []byte("# l")) || !bytes.Contains(out, []byte("# h")) {
			t.Errorf("written as %q, and that as %q", out, back)
		}
	}
}

// TestContractACommentOverAFlowCollectionInsideAnother: the comment is not
// written after the inner collection's opening bracket, where it is read
// as nothing: it is kept, and the output is written the same again.
func TestContractACommentOverAFlowCollectionInsideAnother(t *testing.T) {
	t.Parallel()

	for _, in := range []string{
		"{a:\n  # h\n  [x]}\n",
		"{a:\n  # h\n  {x: 1}, b: 2}\n",
		"[\n  # h\n  [x]]\n",
		"k: {a:\n  # h\n  [x]}\n",
		"- [\n  # h\n  {x: 1}]\n- b\n",
	} {
		got := written(t, in, asRead)
		if !strings.Contains(got, "# h\n") {
			t.Errorf("%q was written as %q, without its comment", in, got)
		}

		sameAndStable(t, in, got, asRead)
	}
}

// TestContractACommentWithNoValueUnderIt: a value that is a block
// collection has lines of its own, and its comment stays over it as it
// did; a value written as nothing has no text to stand under a comment,
// which heads the next key as it did.
func TestContractACommentWithNoValueUnderIt(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a:\n  # h\n  - x\nb: 1\n":  "a:\n  # h\n  - x\nb: 1\n",
		"a:\n  # h\n  x: 1\nb: 1\n": "a:\n  # h\n  x: 1\nb: 1\n",
		"a:\n  # h\nb: 1\n":         "a:\n# h\nb: 1\n",
	} {
		got := written(t, in, asRead)
		if got != want {
			t.Errorf("%q was written as %q, want %q", in, got, want)

			continue
		}

		sameAndStable(t, in, got, asRead)
	}
}

// TestContractABlockScalarUnderACommentKeepsItsValue: a block scalar on a
// line of its own under its comment says where its content starts when
// that opens with a space, a tab or an empty line. The indicator counts
// from the key, as the parser does, and not from the scalar's own line:
// counted from that line, every line of the content was read back with
// the indent between the two, and one more on each pass.
func TestContractABlockScalarUnderACommentKeepsItsValue(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a:\n  # h\n  |\n\n  x\n":                  "a:\n  # h\n  |4\n\n    x\n",
		"a:\n  # h\n  >\n\n  x\n":                  "a:\n  # h\n  >4\n\n    x\n",
		"a:\n  # h\n  |2\n   x\n":                  "a:\n  # h\n  |4\n     x\n",
		"a:\n  # h\n  |+\n\n  x\n\nb: 1\n":         "a:\n  # h\n  |4+\n\n    x\n\nb: 1\n",
		"a:\n  b:\n    # h\n    |\n\n    x\n":      "a:\n  b:\n    # h\n    |4\n\n      x\n",
		"- a:\n    # h\n    |\n\n    x\n":          "- a:\n    # h\n    |4\n\n      x\n",
		"a: # l\n  # h\n  |\n\n  x\nb: |\n\n  y\n": "a: # l\n  # h\n  |4\n\n    x\nb: |2\n\n  y\n",
		// A scalar on its key's line, and one that is no value of a key,
		// count from their own parent, after a value under a comment too.
		"p:\n  a: |\n\n    x\n":                            "p:\n  a: |2\n\n    x\n",
		"p:\n  - a:\n      # h\n      x\n  - |\n\n    y\n": "p:\n  - a:\n      # h\n      x\n  - |2\n\n    y\n",
	} {
		got := written(t, in, asRead)
		if got != want {
			t.Errorf("%q was written as %q, want %q", in, got, want)

			continue
		}

		sameAndStable(t, in, got, asRead)
	}
}

// TestContractABlockScalarUnderACommentAtEveryIndent: the indicator is one
// digit, so at an indent past four the content two indents under its key
// is out of its reach, and is written under the scalar's own line. At
// every indent, and under a mapping or a sequence, the value read back is
// the value written, and it is written the same again.
func TestContractABlockScalarUnderACommentAtEveryIndent(t *testing.T) {
	t.Parallel()

	encoded := func(document *yaml.Node, indent int) string {
		var out bytes.Buffer

		encoder := yaml.NewEncoder(&out)
		encoder.SetIndent(indent)

		if err := encoder.Encode(document); err != nil {
			t.Fatal(err)
		}

		if err := encoder.Close(); err != nil {
			t.Fatal(err)
		}

		return out.String()
	}

	under := map[string]func(value *yaml.Node) *yaml.Node{
		"a key": func(value *yaml.Node) *yaml.Node {
			return &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{{Kind: yaml.ScalarNode, Value: "a"}, value}}
		},
		"a key of a key": func(value *yaml.Node) *yaml.Node {
			return &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Value: "p"},
				{Kind: yaml.MappingNode, Content: []*yaml.Node{{Kind: yaml.ScalarNode, Value: "a"}, value}},
			}}
		},
		"a key of an item": func(value *yaml.Node) *yaml.Node {
			return &yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{
				{Kind: yaml.MappingNode, Content: []*yaml.Node{{Kind: yaml.ScalarNode, Value: "a"}, value}},
			}}
		},
	}

	for indent := 2; indent <= 9; indent++ {
		for _, style := range []yaml.Style{yaml.LiteralStyle, yaml.FoldedStyle} {
			for _, value := range []string{"\nx\n", " x\n", "\n\n x", "\tx\n", " x\n\n", "\n", "x\n"} {
				for where, tree := range under {
					scalar := &yaml.Node{
						Kind:        yaml.ScalarNode,
						Tag:         "!!str",
						Value:       value,
						Style:       style,
						HeadComment: "# h",
					}
					out := encoded(tree(scalar), indent)

					var document yaml.Node

					if err := yaml.Unmarshal([]byte(out), &document); err != nil {
						t.Errorf(
							"indent %d, %q under %s was written as %q, which does not parse: %v",
							indent,
							value,
							where,
							out,
							err,
						)

						continue
					}

					read := &document
					for len(read.Content) > 0 {
						read = read.Content[len(read.Content)-1]
					}

					if read.Value != value || read.HeadComment != "# h" {
						t.Errorf("indent %d, %q under %s was written as %q, read back as %q under %q",
							indent, value, where, out, read.Value, read.HeadComment)
					}

					if again := encoded(&document, indent); again != out {
						t.Errorf(
							"indent %d, %q under %s was written as %q, and that as %q",
							indent,
							value,
							where,
							out,
							again,
						)
					}
				}
			}
		}
	}

	scalar := &yaml.Node{Kind: yaml.ScalarNode, Value: "\nx\n", Style: yaml.LiteralStyle, HeadComment: "# h"}
	if got, want := encoded(under["a key"](scalar), 5), "a:\n     # h\n     |5\n\n     x\n"; got != want {
		t.Errorf("at indent 5, written as %q, want %q", got, want)
	}
}
