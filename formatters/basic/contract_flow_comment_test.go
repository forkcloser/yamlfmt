// What forcing sequences into flow style makes of the comments on the keys
// that hold them.

package basic_test

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractForcedFlowKeepsWhatACommentedKeyHolds: with force_array_style
// set to flow, a key with a line comment keeps the collection that is its
// value: the comment is written after the collection, the document holds
// what it held, and is written the same again.
func TestContractForcedFlowKeepsWhatACommentedKeyHolds(t *testing.T) {
	t.Parallel()

	f := formatter(t, map[string]any{"force_array_style": "flow"})

	for in, want := range map[string]string{
		"linters: # two\n  - a\n  - b\n":        "linters: [a, b] # two\n",
		"- a: # c\n    - x\n":                   "[{a: [x] # c\n  }]\n",
		"- a: 1\n  b: # c\n    x: 1\n":          "[{a: 1, b: {x: 1} # c\n  }]\n",
		"- k: # c\n    - a: # d\n        - x\n": "[{k: [{a: [x] # d\n      }] # c\n  }]\n",
	} {
		out, err := f.Format([]byte(in))
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		if string(out) != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)
		}

		var before, after any

		if err = yaml.Unmarshal([]byte(in), &before); err != nil {
			t.Fatal(err)
		}

		if err = yaml.Unmarshal(out, &after); err != nil {
			t.Errorf("%q was written as %q, which does not parse: %v", in, out, err)

			continue
		}

		if !reflect.DeepEqual(before, after) {
			t.Errorf("%q was written as %q, which holds %v", in, out, after)
		}

		again, err := f.Format(out)
		if err != nil || !bytes.Equal(again, out) {
			t.Errorf("%q was written as %q, and that as %q (%v)", in, out, again, err)
		}
	}
}

// TestContractAMovedKeyCommentKeepsItsColumn: with preserve_comment_indents,
// a key's line comment written after the value keeps the column it was
// read at, after a collection as after a scalar.
func TestContractAMovedKeyCommentKeepsItsColumn(t *testing.T) {
	t.Parallel()

	f := formatter(t, map[string]any{"preserve_comment_indents": true})

	for in, want := range map[string]string{
		"a:        # c\n  x\n":   "a: x      # c\n",
		"a:        # c\n  [x]\n": "a: [x]    # c\n",
	} {
		out, err := f.Format([]byte(in))
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		if string(out) != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)
		}
	}
}

// TestContractCommentsBeforeTheLastFlowValueAreKept: the comment blocks
// between the last key of a flow mapping and its value are all written, the
// first inside the braces as the key's foot when it has none, the others
// after the closing brace, before the mapping's own foot and in the order
// they came in; and what is written is written the same again.
func TestContractCommentsBeforeTheLastFlowValueAreKept(t *testing.T) {
	t.Parallel()

	f := formatter(t, nil)

	for in, want := range map[string]string{
		"{:\n#x\n\n#y\n0}":               "{null: 0,\n  #x\n}\n#y\n",
		"{a:\n\n#x\n\n#y\n0}":            "{a: 0,\n  #x\n}\n#y\n",
		"{a:\n#x\n\n#y\n0,\n#v\n\n#z\n}": "{a: 0,\n  #v\n}\n#x\n\n#y\n#z\n",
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

// TestContractANestedFlowCollectionsFootFollowsItsComma: the foot comment
// of a flow collection that is an item of another is written after the
// comma that follows the collection, as a scalar's is, with an empty line
// before the next item; written before the comma it read back as that
// item's head. A line comment stays after the closing bracket. What is
// written is written the same again.
func TestContractANestedFlowCollectionsFootFollowsItsComma(t *testing.T) {
	t.Parallel()

	f := formatter(t, nil)

	for in, want := range map[string]string{
		"[{a: 0}\n#y\n\n#z\n, 1]":          "[{a: 0},\n  #y\n\n  #z\n  1]\n",
		"[{a: 0,\n  #x\n\n  #y\n}, 1]":     "[{a: 0,\n    #x\n  },\n  #y\n\n  1]\n",
		"[[0]\n#y\n\n, 1]":                 "[[0],\n  #y\n\n  1]\n",
		"[{a: 0}\n#y\n]":                   "[{a: 0},\n  #y\n]\n",
		"[{a: 0} #l\n#y\n\n, 1]":           "[{a: 0} #l\n,\n  #y\n\n  1]\n",
		"[[0] #l\n#y\n\n, 1]":              "[[0] #l\n,\n  #y\n\n  1]\n",
		"[[{a: 0}\n#y\n\n, 1]\n#z\n\n, 2]": "[[{a: 0},\n    #y\n\n    1],\n  #z\n\n  2]\n",
		"k: [{a: 0}\n#y\n\n, 1]\nl: 2\n":   "k: [{a: 0},\n  #y\n\n  1]\nl: 2\n",
		"{a: [{b: 0}\n#y\n\n, 1], c: 2}":   "{a: [{b: 0},\n    #y\n\n    1], c: 2}\n",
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

// TestContractAKeyCommentThatStaysKeepsItsColumn: with
// preserve_comment_indents, a key's line comment left on the key's line,
// its value standing under a comment of its own, keeps the column it was
// read at.
func TestContractAKeyCommentThatStaysKeepsItsColumn(t *testing.T) {
	t.Parallel()

	f := formatter(t, map[string]any{"preserve_comment_indents": true})

	for _, in := range []string{
		"a:        # c\n  # h\n  x\n",
		"a:        # c\n  # h\n  [x]\nb: 1\n",
	} {
		out, err := f.Format([]byte(in))
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}

		if string(out) != in {
			t.Errorf("%q was written as %q", in, out)
		}
	}
}
