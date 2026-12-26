// What the encoder writes for a scalar that is no string where a string of
// the same text is written in quotes.

package yaml_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// scalarTags is the tag and the value of every scalar under node, in order.
func scalarTags(node *yaml.Node) string {
	var text strings.Builder

	var walk func(node *yaml.Node)

	walk = func(node *yaml.Node) {
		if node.Kind == yaml.ScalarNode {
			text.WriteString(node.ShortTag() + " " + node.Value + "\n")
		}

		for _, child := range node.Content {
			walk(child)
		}
	}

	walk(node)

	return text.String()
}

// TestContractATimestampInAFlowCollectionTakesNoQuotes: a scalar with no
// quotes and no tag is what its text resolves to, and in quotes a string.
// A timestamp that holds a colon is written with no quotes in a flow
// collection too, where a string that holds one is written in quotes: what
// is written is read as what was read, and written again as it is.
func TestContractATimestampInAFlowCollectionTakesNoQuotes(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"[2001-12-14t21:59:43.10-05:00, a]\n":    "[2001-12-14t21:59:43.10-05:00, a]\n",
		"{t: 2001-12-14 21:59:43}\n":             "{t: 2001-12-14 21:59:43}\n",
		"{2001-12-14T21:59:43Z: 1}\n":            "{2001-12-14T21:59:43Z: 1}\n",
		"a:\n  - [b, 2001-12-14T21:59:43Z]\n":    "a:\n  - [b, 2001-12-14T21:59:43Z]\n",
		"[2001-12-14T21:59:43Z,12:30:00, b:c]\n": "[2001-12-14T21:59:43Z, '12:30:00', 'b:c']\n",
		"t: 2001-12-14T21:59:43Z\n":              "t: 2001-12-14T21:59:43Z\n",
		"- 2001-12-14T21:59:43Z\n":               "- 2001-12-14T21:59:43Z\n",
		"2001-12-14T21:59:43Z: 1\n":              "2001-12-14T21:59:43Z: 1\n",
		"[2001-12-14, 1, 1.5, true, ~, null]\n":  "[2001-12-14, 1, 1.5, true, ~, null]\n",
		"['2001-12-14T21:59:43Z', \"12\"]\n":     "['2001-12-14T21:59:43Z', \"12\"]\n",
	} {
		var document yaml.Node
		if err := yaml.Unmarshal([]byte(in), &document); err != nil {
			t.Errorf("%q: %v", in, err)

			continue
		}

		written := func(document *yaml.Node) string {
			var out bytes.Buffer

			encoder := yaml.NewEncoder(&out)
			encoder.SetIndent(2)

			if err := encoder.Encode(document); err != nil {
				t.Errorf("%q: %v", in, err)
			}

			return out.String()
		}

		out := written(&document)
		if out != want {
			t.Errorf("%q is written as %q, want %q", in, out, want)

			continue
		}

		var again yaml.Node
		if err := yaml.Unmarshal([]byte(out), &again); err != nil {
			t.Errorf("%q: %q: %v", in, out, err)

			continue
		}

		if before, after := scalarTags(&document), scalarTags(&again); before != after {
			t.Errorf("%q is written as %q: read\n%sand then\n%s", in, out, before, after)
		}

		if twice := written(&again); twice != out {
			t.Errorf("%q is written as %q, and that as %q", in, out, twice)
		}
	}
}

// TestContractATimeInAFlowCollectionIsATime: a time.Time in a field written
// in flow style is written with no quotes, and is a time to a reader that
// is told nothing of the field's type.
func TestContractATimeInAFlowCollectionIsATime(t *testing.T) {
	t.Parallel()

	at := time.Date(2001, time.December, 14, 21, 59, 43, 0, time.UTC)

	out, err := yaml.Marshal(struct {
		In map[string]time.Time `yaml:"in,flow"`
	}{In: map[string]time.Time{"t": at}})
	if err != nil {
		t.Fatal(err)
	}

	if want := "in: {t: 2001-12-14T21:59:43Z}\n"; string(out) != want {
		t.Errorf("the time is written as %q, want %q", out, want)
	}

	var read map[string]map[string]any
	if err := yaml.Unmarshal(out, &read); err != nil {
		t.Fatalf("%q: %v", out, err)
	}

	if got, isTime := read["in"]["t"].(time.Time); !isTime || !got.Equal(at) {
		t.Errorf("%q: the time is read as %#v", out, read["in"]["t"])
	}
}

// TestContractANullWithNoTextTakesItsTagInQuotes: a scalar that is no
// string and that the encoder has to write in quotes takes its tag before
// them: a node made by hand with no tag and no text, which is a null, in a
// flow collection or as a key.
func TestContractANullWithNoTextTakesItsTagInQuotes(t *testing.T) {
	t.Parallel()

	empty := func() *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode} }
	text := func(value string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Value: value} }

	out, err := yaml.Marshal(&yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
		empty(),
		{Kind: yaml.SequenceNode, Style: yaml.FlowStyle, Content: []*yaml.Node{empty(), text("a")}},
		text("b"), empty(),
	}})
	if err != nil {
		t.Fatal(err)
	}

	if want := "!!null '': [!!null '', a]\nb:\n"; string(out) != want {
		t.Errorf("the nulls are written as %q, want %q", out, want)
	}

	var read yaml.Node
	if err := yaml.Unmarshal(out, &read); err != nil {
		t.Fatalf("%q: %v", out, err)
	}

	if got, want := scalarTags(&read), "!!null \n!!null \n!!str a\n!!str b\n!!null \n"; got != want {
		t.Errorf("%q is read as\n%swant\n%s", out, got, want)
	}
}

// TestContractANullWithNoTextAfterAColonIsWritten: a node made by hand with
// no tag and no text that follows, in a flow sequence, a scalar that holds
// a colon is written as the null it is, and not as nothing.
func TestContractANullWithNoTextAfterAColonIsWritten(t *testing.T) {
	t.Parallel()

	for before, want := range map[string]string{
		"2001-12-14T21:59:43Z": "[2001-12-14T21:59:43Z, !!null '', y]\n",
		"a:b":                  "['a:b', !!null '', y]\n",
	} {
		out, err := yaml.Marshal(&yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle, Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: before},
			{Kind: yaml.ScalarNode},
			{Kind: yaml.ScalarNode, Value: "y"},
		}})
		if err != nil {
			t.Fatal(err)
		}

		if string(out) != want {
			t.Errorf("after %q the null is written as %q, want %q", before, out, want)
		}

		var read []any
		if err := yaml.Unmarshal(out, &read); err != nil || len(read) != 3 || read[1] != nil {
			t.Errorf("%q is read as %v (%v)", out, read, err)
		}
	}
}
