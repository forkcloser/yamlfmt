// Where the formatter writes the lines of a flow collection that stands in
// a block one.

package basic_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/internal/judge"
)

// flowClosingLines are flow collections in a block one, with a comment or
// an empty line before the closing bracket. Each with what the default
// configuration writes of it.
func flowClosingLines() map[string]string {
	return map[string]string{
		"a: [x\n  # c\n  ]\n":                         "a: [x,\n  # c\n  ]\n",
		"a: {x: 1\n  # c\n  }\n":                      "a: {x: 1,\n  # c\n  }\n",
		"a: [x # c\n  ]\n":                            "a: [x, # c\n  ]\n",
		"a: [x\n  # c\n  ] # d\nb: 1\n":               "a: [x,\n  # c\n  ] # d\nb: 1\n",
		"a: !t [x\n  # c\n  ]\n":                      "a: !t [x,\n  # c\n  ]\n",
		"a: &b {x: 1\n  # c\n  }\n":                   "a: &b {x: 1,\n  # c\n  }\n",
		"a: [x\n\n  ]\n":                              "a: [x]\n",
		"- [x\n  # c\n  ]\n":                          "- [x,\n  # c\n  ]\n",
		"- {x: 1\n  # c\n  }\n":                       "- {x: 1,\n  # c\n  }\n",
		"- - [x\n    # c\n    ]\n":                    "- - [x,\n    # c\n    ]\n",
		"- a: [x\n    # c\n    ]\n":                   "- a: [x,\n    # c\n    ]\n",
		"a:\n- [x\n  # c\n  ]\n":                      "a:\n  - [x,\n    # c\n    ]\n",
		"a:\n  b: {x: 1\n    # c\n    }\n  d: 2\n":    "a:\n  b: {x: 1,\n    # c\n    }\n  d: 2\n",
		"a:\n  - {x: 1\n    # c\n    }\n  - d\n":      "a:\n  - {x: 1,\n    # c\n    }\n  - d\n",
		"? [x\n  # c\n  ]\n: v\n":                     "? [x,\n  # c\n  ]\n: v\n",
		"a: {x: {y: 1\n  # c\n  }}\n":                 "a: {x: {y: 1,\n    # c\n  }}\n",
		"a: [x, [y\n  # c\n  ]]\n":                    "a: [x, [y,\n    # c\n  ]]\n",
		"a: {x: [y\n  # c\n  ]\n  # d\n  }\nb: 1\n":   "a: {x: [y,\n    # c\n  ],\n  # d\n  }\nb: 1\n",
		"- a: {x: [y\n    # c\n    ]\n    # d\n    }": "- a: {x: [y,\n      # c\n    ],\n    # d\n    }\n",
	}
}

// linesAtTheHolder are the lines of out, comments apart, that continue a
// flow collection opened in a block one at or before the column of what
// holds it: the key, the question mark, or the dash it is the item of.
func linesAtTheHolder(out string) []string {
	var (
		found  []string
		depth  int
		holder int
	)

	for line := range strings.SplitSeq(out, "\n") {
		line = strings.TrimRight(line, "\r")
		text, _, _ := strings.Cut(line, " #")
		text = strings.TrimLeft(text, " ")
		column := len(line) - len(strings.TrimLeft(line, " "))

		if text == "" || text[0] == '#' {
			continue
		}

		if depth > 0 && column <= holder {
			found = append(found, line)
		}

		if depth == 0 {
			holder = -1
			rest := text

			for strings.HasPrefix(rest, "- ") {
				holder = column + len(text) - len(rest)
				rest = rest[2:]
			}

			if rest != "" && !strings.ContainsRune("[{!&", rune(rest[0])) {
				holder = column + len(text) - len(rest)
			}
		}

		depth += strings.Count(text, "[") + strings.Count(text, "{")
		depth -= strings.Count(text, "]") + strings.Count(text, "}")
	}

	return found
}

// TestContractAFlowCollectionClosesPastWhatHoldsIt: a flow collection that
// is a block collection's value, item or key has its closing bracket, when
// that starts a line, at the indent of its entries. Written at the column of
// the key or the dash that holds it, the text is not YAML: every line of a
// flow collection stands past the block collection it is in.
func TestContractAFlowCollectionClosesPastWhatHoldsIt(t *testing.T) {
	t.Parallel()

	f := formatter(t, nil)

	for in, want := range flowClosingLines() {
		out, err := f.Format([]byte(in))
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		if string(out) != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)
		}
	}
}

// TestContractAFlowCollectionAtTheRootClosesAtItsColumn: nothing holds a
// flow collection that is the document: its closing bracket starts a line
// at no indent, and one inside it closes at the indent of the outer's
// entries.
func TestContractAFlowCollectionAtTheRootClosesAtItsColumn(t *testing.T) {
	t.Parallel()

	f := formatter(t, nil)

	for in, want := range map[string]string{
		"[x\n  # c\n]\n":        "[x,\n  # c\n]\n",
		"{x: 1\n  # c\n}\n":     "{x: 1,\n  # c\n}\n",
		"[[x\n  # c\n  ]]\n":    "[[x,\n    # c\n  ]]\n",
		"[{x: 1\n  # c\n  }]\n": "[{x: 1,\n    # c\n  }]\n",
	} {
		out, err := f.Format([]byte(in))
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		if string(out) != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)
		}

		again, err := f.Format(out)
		if err != nil || !bytes.Equal(again, out) {
			t.Errorf("%q was written as %q, and that as %q (%v)", in, out, again, err)
		}
	}
}

// TestContractFlowLinesStandPastWhatHoldsThem: under every configuration, no
// line of a flow collection in a block one is written at the column of
// what holds it; the text holds what it held and is written the same
// again.
func TestContractFlowLinesStandPastWhatHoldsThem(t *testing.T) {
	t.Parallel()

	for cname, config := range configurations() {
		t.Run(cname, func(t *testing.T) {
			t.Parallel()

			f := formatter(t, config)

			for in := range flowClosingLines() {
				out, err := f.Format([]byte(in))
				if err != nil {
					t.Fatalf("%q: %v", in, err)
				}

				if found := linesAtTheHolder(string(out)); len(found) > 0 {
					t.Errorf("%q was written as %q: %q do not stand past what holds the collection", in, out, found)
				}

				// The oracle refuses a collection as a key.
				if before, refused := judge.Decode([]byte(in)); refused == nil {
					after, unread := judge.Decode(out)
					if unread != nil {
						t.Errorf("%q was written as %q, which does not parse: %v", in, out, unread)
					} else if !reflect.DeepEqual(before, after) {
						t.Errorf("%q was written as %q, which holds %v", in, out, after)
					}
				}

				again, err := f.Format(out)
				if err != nil || !bytes.Equal(again, out) {
					t.Errorf("%q was written as %q, and that as %q (%v)", in, out, again, err)
				}
			}
		})
	}
}
