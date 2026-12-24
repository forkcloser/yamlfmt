// What the encoder writes for the line comment of a key whose value is one
// it writes on the key's line when the key has no comment.

package yaml_test

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// Which collections of a document are marked as flow before it is written.
const (
	asRead = iota
	outermost
	every
)

// written is in as the encoder writes it, with its collections marked as
// flow: none but those read so, the outermost alone, which makes flow of
// those inside it, or every one.
func written(t *testing.T, in string, marked int) string {
	t.Helper()

	var document yaml.Node

	if err := yaml.Unmarshal([]byte(in), &document); err != nil {
		t.Fatalf("%q: %v", in, err)
	}

	var mark func(node *yaml.Node)

	mark = func(node *yaml.Node) {
		if marked == asRead {
			return
		}

		if node.Kind == yaml.SequenceNode || node.Kind == yaml.MappingNode {
			node.Style |= yaml.FlowStyle

			if marked == outermost {
				return
			}
		}

		for _, child := range node.Content {
			mark(child)
		}
	}

	mark(&document)

	var out bytes.Buffer

	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)

	if err := encoder.Encode(&document); err != nil {
		t.Fatalf("%q: %v", in, err)
	}

	if err := encoder.Close(); err != nil {
		t.Fatalf("%q: %v", in, err)
	}

	return out.String()
}

// sameAndStable reports, as test errors, an out that does not hold what in
// holds, or that is not written as itself again.
func sameAndStable(t *testing.T, in, out string, marked int) {
	t.Helper()

	var before, after any

	if err := yaml.Unmarshal([]byte(in), &before); err != nil {
		t.Fatal(err)
	}

	if err := yaml.Unmarshal([]byte(out), &after); err != nil {
		t.Errorf("%q was written as %q, which does not parse: %v", in, out, err)

		return
	}

	if !reflect.DeepEqual(before, after) {
		t.Errorf("%q was written as %q, which holds %v", in, out, after)
	}

	if again := written(t, out, marked); again != out {
		t.Errorf("%q was written as %q, and that as %q", in, out, again)
	}
}

// TestContractFlowKeyCommentStaysOnTheKeysLine: in a mapping written in
// flow style, the line comment of a key stays on the key's line, after the
// value indicator, and the value takes the next line, a collection or a
// scalar. The text holds what the input held and is written the same
// again, whether the collections inside the outermost are marked as flow
// or are flow for standing in one. The comment on the line of a value's
// properties stays on that line, the value's content under it.
func TestContractFlowKeyCommentStaysOnTheKeysLine(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"- a: # c\n    - x\n":                       "[{a: # c\n    [x]}]\n",
		"a: # c\n  x: 1\n":                          "{a: # c\n  {x: 1}}\n",
		"- a: 1\n  b: # c\n    x: 1\n":              "[{a: 1, b: # c\n    {x: 1}}]\n",
		"a: # c\n  []\n":                            "{a: # c\n  []}\n",
		"a: # c\n  [x] # d\n":                       "{a: # c\n  [x], # d\n}\n",
		"a: # c\n  &k\n  - x\n":                     "{a: # c\n  &k [x]}\n",
		"a: &k # c\n  - x\n":                        "{a: &k # c\n  [x]}\n",
		"a: # c\n  &k\n  x: 1\n":                    "{a: # c\n  &k {x: 1}}\n",
		"k: # c\n  - a: # d\n      - x\n":           "{k: # c\n  [{a: # d\n      [x]}]}\n",
		"- a: # c\n    - x\n  b: 2\n":               "[{a: # c\n    [x], b: 2}]\n",
		"a: # c\n  x\n":                             "{a: # c\n  x}\n",
		"a: # c\n  b: # d\n    c: # e\n      - 1\n": "{a: # c\n  {b: # d\n    {c: # e\n      [1]}}}\n",
	} {
		for _, marked := range []int{outermost, every} {
			got := written(t, in, marked)
			if got != want {
				t.Errorf("%q, marked %d: written as %q, want %q", in, marked, got, want)

				continue
			}

			sameAndStable(t, in, got, marked)
		}
	}
}

// TestContractKeyCommentStaysOnTheKeysLine: in a block mapping, the line
// comment of a key stays on the key's line, and a value that would be
// written on that line takes the next one, with its own comment if it has
// one: a flow or an empty collection, an alias, a scalar. Before a block
// collection it stays on the key's line as well.
func TestContractKeyCommentStaysOnTheKeysLine(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a: # c\n  [x]\n":             "a: # c\n  [x]\n",
		"a: # c\n  {x: 1}\n":          "a: # c\n  {x: 1}\n",
		"a: # c\n  []\n":              "a: # c\n  []\n",
		"a: # c\n  !!seq [x]\n":       "a: # c\n  !!seq [x]\n",
		"b: &k 1\na: # c\n  *k\n":     "b: &k 1\na: # c\n  *k\n",
		"a: # c\n  x # d\n":           "a: # c\n  x # d\n",
		"a: # c\n  [x] # d\n":         "a: # c\n  [x] # d\n",
		"? a # c\n: [x]\n":            "a: # c\n  [x]\n",
		"a: # c\n  b: # d\n    [x]\n": "a: # c\n  b: # d\n    [x]\n",
		"a: # c\n  x\n":               "a: # c\n  x\n",
		"a: # c\n  |\n    text\n":     "a: # c\n  |\n    text\n",
		"a: # c\n  &k x\nb: *k\n":     "a: # c\n  &k x\nb: *k\n",
		"a: # c\n  - x\n":             "a: # c\n  - x\n",
		"a: # c\n  x: 1\n":            "a: # c\n  x: 1\n",
	} {
		got := written(t, in, asRead)
		if got != want {
			t.Errorf("%q was written as %q, want %q", in, got, want)

			continue
		}

		sameAndStable(t, in, got, asRead)
	}
}

// TestContractKeyCommentBesideAnEmptyBlockCollection: an empty collection
// is written as a flow one whatever its style, and the key's comment stays
// on the key's line, before it, as before one in flow style.
func TestContractKeyCommentBesideAnEmptyBlockCollection(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a: # c\n  []\n": "a: # c\n    []\n",
		"a: # c\n  {}\n": "a: # c\n    {}\n",
	} {
		var document yaml.Node

		if err := yaml.Unmarshal([]byte(in), &document); err != nil {
			t.Fatal(err)
		}

		document.Content[0].Content[1].Style &^= yaml.FlowStyle

		out, err := yaml.Marshal(&document)
		if err != nil {
			t.Fatal(err)
		}

		if string(out) != want {
			t.Errorf("%q, its collection in block style, was written as %q, want %q", in, out, want)
		}
	}
}
