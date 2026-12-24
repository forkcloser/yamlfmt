// What the decoder and the encoder do with the comments around the comma
// that ends an entry of a flow collection, and around a value indicator
// that stands on a line of its own in a flow mapping.

package yaml_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractACommentOnACommasLineIsTheEntrysOrItsCommaComment: the
// comment at the end of the line of a comma that starts its line is the
// line comment of the entry the comma ends when that entry has none and
// nothing stands between the entry and the comma; an entry that reads as
// nothing, "a:", is an entry like another, and a pair without braces in a
// sequence is the entry, its mapping. Otherwise it is the CommaComment of
// the entry's last node, the value in a mapping. The comments on lines of
// their own
// between the entry and the comma are the entry's foot; those after the
// comma are the head of the next entry, or, after a trailing comma, the
// foot of the entry.
func TestContractACommentOnACommasLineIsTheEntrysOrItsCommaComment(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		// The entry's line comment.
		"[a\n  , #zy\n  b]\n":        `"a" L="#zy"`,
		"[a\n  , #zy\n  #zx\n  b]\n": `"a" L="#zy"; "b" H="#zx"`,
		"[a, b\n  , #zy\n  #zx\n]\n": `"b" L="#zy" F="#zx"`,
		"{a: b\n  , #zy\n  c: d}\n":  `"b" L="#zy"`,
		"[a: b\n  , #zy\n  c]\n":     `map L="#zy"`,
		"{\n  a:\n  , #zz\n  b\n}\n": `null L="#zz"`,
		"{w1:, #z1\n  w2: w3}\n":     `null L="#z1"`,
		"[w1:, #z1\n  w2]\n":         `map L="#z1"`,
		"{w1:, #z1\n  } #z2\n":       `map L="#z2"; null L="#z1"`,
		// The comma comment.
		"[\n  a #zz\n  , #zy\n  b\n]\n":    `"a" L="#zz" C="#zy"`,
		"[a\n  #zz\n  , #zy\n  b]\n":       `"a" F="#zz" C="#zy"`,
		"{a: b\n  #zy\n  , #zz\n  c: d}\n": `"a" F="#zy"; "b" C="#zz"`,
		"{a\n  #zx\n  , #zy\n  b: c}\n":    `"a" F="#zx"; null C="#zy"`,
		"{? a\n  #zx\n  , #zy\n  b: c}\n":  `"a" F="#zx"; null C="#zy"`,
		"[[a: b] #zx\n  , #zy\n  c]\n":     `seq L="#zx" C="#zy"`,
		"[{a:}\n  #zx\n  , #zy\n  c]\n":    `map F="#zx" C="#zy"`,
		"[[a] #zx\n  , #zy\n  b]\n":        `seq L="#zx" C="#zy"`,
		// No comment on the comma's line.
		"[a\n  ,\n  #zy\n  b]\n": `"b" H="#zy"`,
		"[a\n  #zz\n  ,\n  b]\n": `"a" F="#zz"`,
	} {
		if got := placesOf(t, in); got != want {
			t.Errorf("%q: the comments are %s, want %s", in, got, want)
		}
	}
}

// TestContractACommentAfterAValueIndicatorAloneInAFlowMappingIsItsOwn:
// the comment at the end of the line of a value indicator that starts
// its line in a flow mapping is the value's IndicatorComment, the
// comments before the indicator the value's head; an empty value takes
// it as its line comment.
func TestContractACommentAfterAValueIndicatorAloneInAFlowMappingIsItsOwn(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"{\n  a\n  #zy\n  : #zz\n  b\n  ,\n  c: d\n}\n": `"b" B="#zy" I="#zz"`,
		"{? a\n  : #zz\n  b}\n":                         `"b" I="#zz"`,
		"{a\n  : #zz\n  , c: d}\n":                      `null L="#zz"`,
	} {
		if got := placesOf(t, in); got != want {
			t.Errorf("%q: the comments are %s, want %s", in, got, want)
		}
	}
}

// TestContractACommentAroundACommaIsWrittenWhereItStood: an entry with a
// CommaComment is written with its comma at the start of a line of its
// own, the first line of the comment after it and the lines after the
// first under it; a value with an IndicatorComment its indicator on a
// line of its own, after a question mark. Each comment is written once,
// in its order, and what is written reads back the same.
func TestContractACommentAroundACommaIsWrittenWhereItStood(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"[\n  a #zz\n  , #zy\n  b\n]\n":                 "[a #zz\n  , #zy\n  b]\n",
		"{\n  a:\n  , #zz\n  b\n}\n":                    "{a: null, #zz\n  b: null}\n",
		"{\n  a\n  #zy\n  : #zz\n  b\n  ,\n  c: d\n}\n": "{? a\n  #zy\n  : #zz\n  b, c: d}\n",
		"[a\n  #zy\n  , #zz\n  #zc\n]\n":                "[a\n  #zy\n  , #zz\n  #zc\n]\n",
		"{a: b\n  #zy\n  , #zz\n  c: d}\n":              "{a: b\n  #zy\n  , #zz\n  c: d}\n",
		"[[b] #zx\n  , #zz\n  c]\n":                     "[[b] #zx\n  , #zz\n  c]\n",
		"[{a: b #zx\n    , #zz\n  }, c]\n":              "[{a: b #zx\n    , #zz\n  }, c]\n",
		"{w1:, #z1\n  w2: w3}\n":                        "{w1: null, #z1\n  w2: w3}\n",
		"{w1:, #z1\n  } #z2\n":                          "{w1: null, #z1\n} #z2\n",
		"[w1:, #z1\n  w2]\n":                            "[{w1: null}, #z1\n  w2]\n",
		"{a\n  #zx\n  , #zy\n  b: c}\n":                 "{a: null\n  #zx\n  , #zy\n  b: c}\n",
		"- {\n    w1:,\t#z1\n  #z2\n    w2: w3 w4 }\n":  "- {w1: null, #z1\n  #z2\n  w2: w3 w4}\n",
	} {
		got := reencode(t, in)
		if got != want {
			t.Errorf("%q is written %q, want %q", in, got, want)
		}

		if again := reencode(t, got); again != got {
			t.Errorf("%q is written %q, then %q", in, got, again)
		}
	}
}

// TestContractACommaCommentOfAHandBuiltTreeIsWrittenOnce: a CommaComment
// set on a node is written after the comma that ends it, or, on a node no
// comma ends, as lines after its foot: for a key, after its value, before
// that value's comma. Never dropped, never twice.
func TestContractACommaCommentOfAHandBuiltTreeIsWrittenOnce(t *testing.T) {
	t.Parallel()

	scalar := func(value, comma string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Value: value, CommaComment: comma}
	}

	for _, test := range []struct {
		node *yaml.Node
		want string
	}{
		{
			&yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle, Content: []*yaml.Node{
				scalar("a", "#c"), scalar("b", ""),
			}},
			"[a, #c\n  b]\n",
		},
		{
			&yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle, Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Value: "a", LineComment: "#l", CommaComment: "#c\n#d"},
				scalar("b", ""),
			}},
			"[a #l\n  , #c\n  #d\n  b]\n",
		},
		{
			&yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle, Content: []*yaml.Node{
				scalar("k", "#k"), scalar("v", ""),
			}},
			"{k: v,\n  #k\n}\n",
		},
		{
			&yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{scalar("a", "#c")}},
			"- a\n#c\n",
		},
	} {
		var buffer bytes.Buffer

		encoder := yaml.NewEncoder(&buffer)
		encoder.SetIndent(2)

		if err := encoder.Encode(test.node); err != nil {
			t.Fatalf("%v", err)
		}

		if got := buffer.String(); got != test.want {
			t.Errorf("the tree is written %q, want %q", got, test.want)
		}
	}
}

// TestContractTheCommentsOfAnEmptyKeysPropertiesStayBeforeItsValue: in a
// flow mapping, a key with properties and nothing else, whose
// PropertiesComment has more than one line, is written after a question
// mark with every line of that comment before its value.
func TestContractTheCommentsOfAnEmptyKeysPropertiesStayBeforeItsValue(t *testing.T) {
	t.Parallel()

	node := &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle, Content: []*yaml.Node{
		{Kind: yaml.ScalarNode, Tag: "!t", PropertiesComment: "#c\n#d"},
		{Kind: yaml.ScalarNode, Value: "v"},
	}}

	var buffer bytes.Buffer

	encoder := yaml.NewEncoder(&buffer)
	encoder.SetIndent(2)

	if err := encoder.Encode(node); err != nil {
		t.Fatal(err)
	}

	const want = "{? !t #c\n  #d\n  '' : v}\n"

	if got := buffer.String(); got != want {
		t.Errorf("the mapping is written %q, want %q", got, want)
	}

	var document yaml.Node

	if err := yaml.Unmarshal(buffer.Bytes(), &document); err != nil {
		t.Fatal(err)
	}

	if key := document.Content[0].Content[0]; key.PropertiesComment != "#c\n#d" {
		t.Errorf("the key's properties comment reads back %q", key.PropertiesComment)
	}
}

func reencode(t *testing.T, in string) string {
	t.Helper()

	var document yaml.Node

	if err := yaml.Unmarshal([]byte(in), &document); err != nil {
		t.Fatalf("%q: %v", in, err)
	}

	var buffer bytes.Buffer

	encoder := yaml.NewEncoder(&buffer)
	encoder.SetIndent(2)

	if err := encoder.Encode(&document); err != nil {
		t.Fatalf("%q: %v", in, err)
	}

	return buffer.String()
}

// TestContractACommaCommentInABlockMappingIsThePairsTail: in a block
// mapping, where no comma is written, the CommaComment of a value is
// written after the pair, after its key's foot, as the comments that
// follow a pair are: what is written reads back and is written the same.
func TestContractACommaCommentInABlockMappingIsThePairsTail(t *testing.T) {
	t.Parallel()

	for _, value := range []*yaml.Node{
		{Kind: yaml.ScalarNode, CommaComment: "#c"},
		{Kind: yaml.ScalarNode, Value: "v", CommaComment: "#c\n#d"},
		{Kind: yaml.MappingNode, Style: yaml.FlowStyle, CommaComment: "#c"},
	} {
		node := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "a"},
			{Kind: yaml.ScalarNode, Value: "b"},
			{Kind: yaml.ScalarNode, Value: "k", FootComment: "#f"},
			value,
		}}

		var buffer bytes.Buffer

		encoder := yaml.NewEncoder(&buffer)
		encoder.SetIndent(2)

		if err := encoder.Encode(node); err != nil {
			t.Fatal(err)
		}

		once := buffer.String()
		if !strings.Contains(once, "#f\n#c") {
			t.Errorf("the mapping is written %q: the key's foot does not come first", once)
		}

		if again := reencode(t, once); again != once {
			t.Errorf("the mapping is written %q, then %q", once, again)
		}
	}
}

// TestContractAnEmptyFlowKeyAfterItsIndicatorHasItsLinesComment: in a
// flow collection, the comment on the line of a ? with no key after it is
// the empty key's line comment, as in a block mapping, and the comment on
// the line of a value indicator with no value after it the empty value's:
// neither waits for the closing bracket. The comments before the ? head
// the key, the entry's first node, in any entry.
func TestContractAnEmptyFlowKeyAfterItsIndicatorHasItsLinesComment(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"{\n  ? #k1\n  : #v1\n  , #y1\n}\n":    `null L="#k1"; null L="#v1" C="#y1"`,
		"{\n  ? #k1\n  , #y1\n}\n":             `null L="#k1"; null L="#y1"`,
		"[\n  ? #k1\n  : #v1\n  , #y1\n]\n":    `map L="#y1"; null L="#k1"; null L="#v1"`,
		"{? #k\n: #m\n} #v\n":                  `map L="#v"; null L="#k"; null L="#m"`,
		"{? #k\n} #v\n":                        `map L="#v"; null L="#k"`,
		"{\n  a1: b1,\n  #z1\n  ? #z0\n  :}\n": `null H="#z1" L="#z0"`,
		"{\n  a1: b1,\n  #z1\n  ?\n  : v}\n":   `null H="#z1"`,
	} {
		if got := placesOf(t, in); got != want {
			t.Errorf("%q: the comments are %s, want %s", in, got, want)
		}
	}
}

// TestContractAnEmptyFlowKeyLeavesTheCommentAfterItsEntrysComma: in a flow
// mapping, a key of properties alone whose value indicator stands on its
// line, the comma that ends the entry after it, takes no comment of that
// line: the one at its end stands after the comma and is the empty
// value's, as after a key with a text.
func TestContractAnEmptyFlowKeyLeavesTheCommentAfterItsEntrysComma(t *testing.T) {
	t.Parallel()

	const want = `null L="#z0"`

	for _, in := range []string{
		"{!t a:, #z0\n  b: c}\n",
		"{!t :, #z0\n  b: c}\n",
		"{? !t :, #z0\n  b: c}\n",
		"{? &x\n  !t :, #z0\n  b: c}\n",
	} {
		if got := placesOf(t, in); got != want {
			t.Errorf("%q: the comments are %s, want %s", in, got, want)
		}
	}
}
