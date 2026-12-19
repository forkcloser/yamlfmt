// What the decoder does with the comments after a mapping entry when its
// key has one of its own: the comment between an explicit key and its
// value indicator, before an empty line.

package yaml_test

import (
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// footsOf is the foot comments of a document's nodes, in order, each with
// the kind and the value of its node.
func footsOf(t *testing.T, text string) string {
	t.Helper()

	var document yaml.Node

	if err := yaml.Unmarshal([]byte(text), &document); err != nil {
		t.Fatalf("%q: %v", text, err)
	}

	var (
		b    strings.Builder
		walk func(node *yaml.Node)
	)

	walk = func(node *yaml.Node) {
		if node.FootComment != "" {
			b.WriteString("[" + string(rune('0'+node.Kind)) + " " + node.Value + " " + node.FootComment + "]")
		}

		for _, child := range node.Content {
			walk(child)
		}
	}

	walk(&document)

	return b.String()
}

// TestContractAnEntrysFootCommentsAreItsKeysInTheirOrder: the comments
// after a mapping entry are its key's foot: the key's own, the value's,
// the one read at the next key and the one read at the mapping's end, in
// the order of the text. None replaces another. In a block mapping the
// comment between a key and the indicator of a value that follows stands
// before that value: it heads it, and is no foot.
func TestContractAnEntrysFootCommentsAreItsKeysInTheirOrder(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		// The key's own and the value's.
		"? a\n# m\n\n: 1\n# n\n":             "[8 a # n]",
		"? a\n# m\n\n: 1\n# n\n\nb: 2\n":     "[8 a # n]",
		"? a\n# m\n\n: [x]\n# n\n\nb: 2\n":   "[8 a # n]",
		"{a\n# m\n\n: 1\n# n\n}\n":           "[8 a # m\n# n]",
		"{a\n# m\n\n:\n# n\n}\n":             "[8 a # m\n# n]",
		"[? a\n# m\n\n: 1\n# n\n]\n":         "[8 a # m\n# n]",
		"[{0\n#\n\n:\n#\n} ]":                "[8 0 #\n#]",
		"? a\n# m\n\n? b\n# n\n\n: 1\n# o\n": "[8 a # m][8 b # o]",
		// The key's own and the one read at the next key.
		"? a\n# m\n\n:\n# n\n\nb: 2\n":           "[8 a # m\n# n]",
		"? a\n# m\n\n:\n  - x\n# n\n\nb: 2\n":    "[8 a # n]",
		"? a\n# m\n\n:\n  x: 1\n# n\n\nb: 2\n":   "[8 a # n]",
		"- ? a\n  # m\n\n  :\n  # n\n\n  b: 2\n": "[8 a # m\n# n]",
		// The key's own and the one read at the mapping's end.
		"? a\n# m\n\n:\n# n\n":               "[8 a # m\n# n]",
		"? a\n# m\n\n:\n  - x\n  # v\n# n\n": "[8 a # n][8 x # v]",
		// One alone.
		"? a\n# m\n\n: 1\n":      "",
		"a: 1\n# n\n\nb: 2\n":    "[8 a # n]",
		"a:\n# n\n\nb: 2\n":      "[8 a # n]",
		"a: 1\nb: 2\n# n\n":      "[8 b # n]",
		"{a: 1,\n  # n\n}\n":     "[8 a # n]",
		"? a\n# m\n\nb: 2\n":     "[8 a # m]",
		"a:\n  - x\n# n\n\nb:\n": "[8 a # n]",
	} {
		if got := footsOf(t, in); got != want {
			t.Errorf("%q: the foot comments are %q, want %q", in, got, want)
		}
	}
}

// TestContractAnEntrysFootCommentsAreWrittenInTheirOrder: the comment
// between a key and its value indicator is written between the two in a
// block mapping, over the value, and in a flow mapping after the entry,
// before the comment that follows the value; the text is written the same
// again.
func TestContractAnEntrysFootCommentsAreWrittenInTheirOrder(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"? a\n# m\n\n: 1\n# n\n":                 "a:\n  # m\n  1\n# n\n",
		"? a\n# m\n\n: 1\n# n\n\nb: 2\n":         "a:\n  # m\n  1\n# n\n\nb: 2\n",
		"? a\n# m\n\n: [x]\n# n\n\nb: 2\n":       "a:\n  # m\n  [x]\n# n\n\nb: 2\n",
		"? a\n# m\n\n: 1\n# n\n\n# o\nb: 2\n":    "a:\n  # m\n  1\n# n\n\n# o\nb: 2\n",
		"? a\n# m\n\n:\n# n\n\nb: 2\n":           "a:\n# m\n# n\n\nb: 2\n",
		"? a\n# m\n\n:\n  - x\n# n\n\nb: 2\n":    "a:\n  # m\n  - x\n# n\n\nb: 2\n",
		"? a\n# m\n\n:\n  x: 1\n# n\n\nb: 2\n":   "a:\n  # m\n  x: 1\n# n\n\nb: 2\n",
		"- ? a\n  # m\n\n  :\n  # n\n\n  b: 2\n": "- a:\n  # m\n  # n\n\n  b: 2\n",
		"? a\n# m\n\n:\n# n\n":                   "a:\n\n# m\n# n\n",
		"? a\n# m\n\n:\n  - x\n  # v\n# n\n":     "a:\n  # m\n  - x\n  # v\n# n\n",
		"{a\n# m\n\n: 1\n# n\n}\n":               "{a: 1,\n  # m\n  # n\n}\n",
		"{a\n# m\n\n:\n# n\n}\n":                 "{a: null,\n  # m\n  # n\n}\n",
		"[? a\n# m\n\n: 1\n# n\n]\n":             "[{a: 1,\n    # m\n    # n\n  }]\n",
		"[{0\n#\n\n:\n#\n} ]":                    "[{0: null,\n    #\n    #\n  }]\n",
		"? a\n# m\n\n? b\n# n\n\n: 1\n# o\n":     "a:\n# m\n\nb:\n  # n\n  1\n# o\n",
	} {
		out := written(t, in, asRead)
		if out != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)

			continue
		}

		if again := written(t, out, asRead); again != out {
			t.Errorf("%q was written as %q, and that as %q", in, out, again)
		}
	}
}
