// A file that holds a byte order mark after its own.

package basic_test

import (
	"bytes"
	"testing"
)

// TestContractASecondMarkLeavesTheLinesWhole: a file that starts with two
// byte order marks is written as the file without the second: every key of
// it keeps its first character, and its comments stay. A mark that starts a
// later document is skipped the same way, and one inside a quoted scalar
// is written as an escape, the characters after it as they are. A second
// run changes nothing.
func TestContractASecondMarkLeavesTheLinesWhole(t *testing.T) {
	t.Parallel()

	const mark = "\xef\xbb\xbf"

	f := formatter(t, nil)

	for in, want := range map[string]string{
		mark + mark + "a: 1\nbc: 2\ndef: 3\n":   "a: 1\nbc: 2\ndef: 3\n",
		mark + mark + "# c\n# d\nkey: v\n":      "# c\n# d\nkey: v\n",
		mark + mark + "# c\n\n# d\nkey: v\n":    "# c\n\n# d\nkey: v\n",
		mark + mark + "---\nkey: v\n":           "key: v\n",
		mark + "a: 1\n" + mark + "---\nbc: 2\n": "a: 1\n---\nbc: 2\n",
		"# c\n" + mark + "# d\nkey: v\n":        "# c\n# d\nkey: v\n",
		"a: \"" + mark + "xy z\"\n":             "a: \"\\uFEFFxy z\"\n",
	} {
		out, err := f.Format([]byte(in))
		if err != nil || string(out) != want {
			t.Errorf("%q was written as %q (%v), want %q", in, out, err, want)
		}

		if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
			t.Errorf("%q was written as %q, and that as %q (%v)", in, out, again, err)
		}
	}
}

// TestContractAMarkInsideADocumentFailsTheFile: a byte order mark that
// starts no document and is in no quoted scalar is no YAML, and the file is
// refused with the line of the mark rather than written without it.
func TestContractAMarkInsideADocumentFailsTheFile(t *testing.T) {
	t.Parallel()

	const (
		mark = "\xef\xbb\xbf"
		want = "yaml: line 2: found a byte order mark inside a document"
	)

	f := formatter(t, nil)

	for _, in := range []string{
		"a: 1\n" + mark + "bc: 2\n",
		"a: 1\nbc: " + mark + "2\n",
		"a: 1\n# c" + mark + "\n",
		"a: |\n  x" + mark + "\n",
		"...\n%FOO bar" + mark + "\n---\na\n",
	} {
		if out, err := f.Format([]byte(in)); err == nil || err.Error() != want {
			t.Errorf("%q was written as %q (%v), want %s", in, out, err, want)
		}
	}
}
