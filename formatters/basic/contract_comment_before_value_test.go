// What the formatter does with a line on either side of a value indicator
// that starts its line: a comment, or an empty line that is retained.

package basic_test

import "testing"

// TestContractALineAroundAValueIndicatorStaysOnItsSide: a comment on a
// line of its own before a value indicator that starts its line is written
// before it, and one after it after it, with a key of any kind, in a block
// and in a flow mapping; so is an empty line when lines are retained. Under
// the line of a key that takes a question mark only as it is written, the
// line stays after the indicator; so it does after a key in a flow mapping
// whose line comment ends its line, where the indicator starts the next
// line at the column of the entries. Each text is written the same again.
func TestContractALineAroundAValueIndicatorStaysOnItsSide(t *testing.T) {
	t.Parallel()

	retain := map[string]any{"retain_line_breaks": true}
	single := map[string]any{"retain_line_breaks_single": true}

	for _, row := range []struct {
		config   map[string]any
		in, want string
	}{
		{nil, "? [a]\n#c\n: b\n", "? [a]\n#c\n: b\n"},
		{nil, "? [a]\n:\n  #c\n  b\n", "? [a]\n:\n  #c\n  b\n"},
		{nil, "? [a]\n#c\n:\n  #d\n  b\n", "? [a]\n#c\n:\n  #d\n  b\n"},
		{nil, "? a\n#c\n: b\n", "? a\n#c\n: b\n"},
		{nil, "? a\n#c\n:\n  #d\n  b\n", "? a\n#c\n:\n  #d\n  b\n"},
		{nil, "[a]:\n  #c\n  b\n", "? [a]\n:\n  #c\n  b\n"},
		{nil, "{a\n  #c\n  : b}\n", "{? a\n  #c\n  : b}\n"},
		{nil, "{? [a]\n  #c\n  : b}\n", "{? [a]\n  #c\n  : b}\n"},
		{nil, "{? [a]\n  :\n  #c\n  b}\n", "{? [a]\n  :\n  #c\n  b}\n"},
		{nil, "{[a] :\n  #c\n  b}\n", "{? [a] :\n  #c\n  b}\n"},
		{nil, "{\n  a: b,\n  ?\n  #c\n  : d\n}\n", "{a: b, ? null\n  #c\n  : d}\n"},
		{nil, "{[a]: #k\n  #c\n  b}\n", "{? [a] #k\n  :\n  #c\n  b}\n"},
		{nil, "k: {[a]: #k\n    #c\n    b}\n", "k: {? [a] #k\n  :\n  #c\n  b}\n"},

		{retain, "? [a]\n\n: b\n", "? [a]\n\n: b\n"},
		{retain, "? [a]\n:\n\n  b\n", "? [a]\n:\n\n  b\n"},
		{retain, "? [a]\n#c\n:\n\n  b\n", "? [a]\n#c\n:\n\n  b\n"},
		{retain, "? [a]\n\n#c\n: b\n", "? [a]\n\n#c\n: b\n"},
		{retain, "? [a]\n#c\n\n: b\n", "? [a]\n#c\n\n: b\n"},
		{retain, "? [a]\n\n:\n\n  b\n", "? [a]\n\n:\n\n  b\n"},
		{retain, "[a]:\n\n  b\n", "? [a]\n:\n\n  b\n"},
		{retain, "{? [a]\n\n  : b}\n", "{? [a]\n\n  : b}\n"},
		{retain, "{? [a]\n  :\n\n  b}\n", "{? [a] :\n\n  b}\n"},
		{retain, "{[a] :\n\n  b}\n", "{? [a] :\n\n  b}\n"},
		{single, "? [a]\n\n\n: b\n", "? [a]\n\n: b\n"},
		{single, "? [a]\n:\n\n\n  b\n", "? [a]\n:\n\n  b\n"},
	} {
		writtenTwice(t, row.config, row.in, row.want)
	}
}
