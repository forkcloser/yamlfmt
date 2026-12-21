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
		"linters: # two\n  - a\n  - b\n":        "linters: # two\n  [a, b]\n",
		"- a: # c\n    - x\n":                   "[{a: # c\n    [x]}]\n",
		"- a: 1\n  b: # c\n    x: 1\n":          "[{a: 1, b: # c\n    {x: 1}}]\n",
		"- k: # c\n    - a: # d\n        - x\n": "[{k: # c\n    [{a: # d\n        [x]}]}]\n",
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
		"a:        # c\n  x\n":   "a:        # c\n  x\n",
		"a:        # c\n  [x]\n": "a:        # c\n  [x]\n",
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
// between the last key of a flow mapping and its value are all written
// over the value, in the order they came in and before the comments that
// follow it; and what is written is written the same again.
func TestContractCommentsBeforeTheLastFlowValueAreKept(t *testing.T) {
	t.Parallel()

	f := formatter(t, nil)

	for in, want := range map[string]string{
		"{:\n#x\n\n#y\n0}":               "{null:\n  #x\n\n  #y\n  0}\n",
		"{a:\n\n#x\n\n#y\n0}":            "{a:\n  #x\n\n  #y\n  0}\n",
		"{a:\n#x\n\n#y\n0,\n#v\n\n#z\n}": "{a:\n  #x\n\n  #y\n  0,\n  #v\n\n  #z\n}\n",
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

// TestContractANestedFlowCollectionsFootStaysBeforeTheNextItem: the foot
// comment of a flow collection that is an item of another is written after
// the collection, as a scalar's is: before the comma, on a line of its own,
// when another item follows, and after the comma when the collection is
// the last item. A line comment is written on the closing bracket's line,
// after the comma of a last item. What is written is written the same
// again.
func TestContractANestedFlowCollectionsFootStaysBeforeTheNextItem(t *testing.T) {
	t.Parallel()

	f := formatter(t, nil)

	for in, want := range map[string]string{
		"[{a: 0}\n#y\n\n#z\n, 1]":          "[{a: 0}\n  #y\n\n  #z\n  , 1]\n",
		"[{a: 0,\n  #x\n\n  #y\n}, 1]":     "[{a: 0,\n    #x\n\n    #y\n  }, 1]\n",
		"[[0]\n#y\n\n, 1]":                 "[[0]\n  #y\n  , 1]\n",
		"[{a: 0}\n#y\n]":                   "[{a: 0},\n  #y\n]\n",
		"[{a: 0} #l\n#y\n\n, 1]":           "[{a: 0} #l\n  #y\n  , 1]\n",
		"[[0] #l\n#y\n\n, 1]":              "[[0] #l\n  #y\n  , 1]\n",
		"[[{a: 0}\n#y\n\n, 1]\n#z\n\n, 2]": "[[{a: 0}\n    #y\n    , 1]\n  #z\n  , 2]\n",
		"k: [{a: 0}\n#y\n\n, 1]\nl: 2\n":   "k: [{a: 0}\n  #y\n  , 1]\nl: 2\n",
		"{a: [{b: 0}\n#y\n\n, 1], c: 2}":   "{a: [{b: 0}\n    #y\n    , 1], c: 2}\n",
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

// TestContractACommentOverAFlowValueStaysBeforeIt: under every
// configuration, a comment over a value or over a first item inside a flow
// collection is written before it, and the text is written the same again.
func TestContractACommentOverAFlowValueStaysBeforeIt(t *testing.T) {
	t.Parallel()

	documents := []string{
		"{a:\n  # h\n  val}\n",
		"{a:\n  # h\n  val, b: 2}\n",
		"{a:\n  # h\n  [val]}\n",
		"[\n  # h\n  val]\n",
		"[\n  # h\n  [val]]\n",
		"k: [\n  # h\n  [val]]\nz: 1\n",
	}

	for name, config := range configurations() {
		f := formatter(t, config)

		for _, document := range documents {
			out, err := f.Format([]byte(document))
			if err != nil {
				t.Fatalf("%s: %q: %v", name, document, err)
			}

			comment, value := bytes.Index(out, []byte("# h")), bytes.Index(out, []byte("val"))
			if comment < 0 || value < comment {
				t.Errorf("%s: %q was written as %q", name, document, out)
			}

			again, err := f.Format(out)
			if err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", name, document, out, again, err)
			}
		}
	}
}
