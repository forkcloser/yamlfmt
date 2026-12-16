// A file that holds a byte order mark after its own.

package basic_test

import (
	"bytes"
	"testing"
)

// TestContractASecondMarkLeavesTheLinesWhole: a file that starts with two
// byte order marks is written as the file without the second: every key of
// it keeps its first character, and its comments stay. A mark at the start
// of a later line is skipped the same way, and one inside a quoted scalar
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
		"a: 1\n" + mark + "bc: 2\n":             "a: 1\nbc: 2\n",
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
