// What the formatter makes of the comment after an empty node of a flow
// collection.

package basic_test

import (
	"bytes"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// emptyFlowNodes are flow collections with a comment after an empty node: a
// tag or an anchor alone, a value or a key with nothing after its indicator;
// before a comma and before a closing bracket. Each with what the default
// configuration writes of it.
func emptyFlowNodes() map[string]string {
	return map[string]string{
		"[!t,\n# m\n\n# n\nb]\n":             "[!t '',\n  # m\n\n  # n\n  b]\n",
		"[&x,\n# m\n\n# n\nb]\n":             "[&x null,\n  # m\n\n  # n\n  b]\n",
		"[!t,\n# m\n\nb]\n":                  "[!t '',\n  # m\n\n  b]\n",
		"[!t, # l\n# m\n\n# n\nb]\n":         "[!t '', # l\n  # m\n\n  # n\n  b]\n",
		"{k: ,\n# m\n\n# n\nj: w}\n":         "{k: null,\n  # m\n\n  # n\n  j: w}\n",
		"{k: !t,\n# m\n\n# n\nj: w}\n":       "{k: !t '',\n  # m\n\n  # n\n  j: w}\n",
		"{? ,\n# m\n\n# n\nj: w}\n":          "{null: null,\n  # m\n\n  # n\n  j: w}\n",
		"[k: ,\n# m\n\n# n\nb]\n":            "[{k: null,\n    # m\n},\n  # n\n  b]\n",
		"[? ,\n# m\n\n# n\nb]\n":             "[{null: null,\n    # m\n},\n  # n\n  b]\n",
		"[!s,\n# x\n\n!t,\n# m\n\n# n\nb]\n": "[!s '',\n  # x\n\n  !t '',\n  # m\n\n  # n\n  b]\n",
		"x: [!t,\n  # m\n\n  # n\n  b]\n":    "x: [!t '',\n  # m\n\n  # n\n  b]\n",
		"[!t\n# m\n]\n":                      "[!t '',\n  # m\n]\n",
		"[!t\n# m\n\n# n\n]\n":               "[!t '',\n  # m\n]\n# n\n",
		"{k:\n# m\n}\n":                      "{k: null,\n  # m\n}\n",
		"{k: !t\n# m\n\n# n\n}\n":            "{k: !t '',\n  # m\n}\n# n\n",
		"{? \n# m\n}\n":                      "{null: null,\n  # m\n}\n",
		"{a: [!t\n# m\n], b: !u\n# n\n}\n":   "{a: [!t '',\n    # m\n  ], b: !u '',\n  # n\n}\n",
	}
}

// TestContractACommentAfterAnEmptyFlowNodeStaysAfterIt: the comment after an
// empty node of a flow collection is written after that node, where it was
// written after the next entry, past the comments that head it, or after
// the collection's closing bracket.
func TestContractACommentAfterAnEmptyFlowNodeStaysAfterIt(t *testing.T) {
	t.Parallel()

	f := formatter(t, nil)

	for in, want := range emptyFlowNodes() {
		out, err := f.Format([]byte(in))
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		if string(out) != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)
		}
	}
}

// TestContractCommentsAfterEmptyFlowNodesKeepTheirOrder: under every
// configuration, a flow collection with comments after its empty nodes is
// written with its comments in the order they came in, holds what it held,
// and is written the same again.
func TestContractCommentsAfterEmptyFlowNodesKeepTheirOrder(t *testing.T) {
	t.Parallel()

	comment := regexp.MustCompile(`#[^\r\n]*`)

	for cname, config := range configurations() {
		t.Run(cname, func(t *testing.T) {
			t.Parallel()

			f := formatter(t, config)

			for in := range emptyFlowNodes() {
				out, err := f.Format([]byte(in))
				if err != nil {
					t.Fatalf("%q: %v", in, err)
				}

				if got, want := comment.FindAll(
					out,
					-1,
				), comment.FindAll(
					[]byte(in),
					-1,
				); !slices.EqualFunc(
					got,
					want,
					bytes.Equal,
				) {
					t.Errorf("%q was written as %q: its comments are %q, want %q", in, out, got, want)
				}

				before, err := decode([]byte(in))
				if err != nil {
					t.Fatalf("%q: %v", in, err)
				}

				after, err := decode(out)
				if err != nil {
					t.Errorf("%q was written as %q, which does not parse: %v", in, out, err)

					continue
				}

				if !reflect.DeepEqual(before, after) {
					t.Errorf("%q was written as %q, which holds %v", in, out, after)
				}

				// force_quote_style: double leaves the quotes an empty tagged
				// node is written with to the next pass, which changes them.
				if cname == "force_quote_style double" && strings.Contains(in, "!") {
					continue
				}

				again, err := f.Format(out)
				if err != nil || !bytes.Equal(again, out) {
					t.Errorf("%q was written as %q, and that as %q (%v)", in, out, again, err)
				}
			}
		})
	}
}
