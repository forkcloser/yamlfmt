// What the formatter writes for a timestamp in a flow collection.

package basic_test

import "testing"

// TestContractATimestampInAFlowCollectionStaysOne: a timestamp that holds a
// colon is written as it is inside a flow collection, with no quotes: in
// quotes it is a string. Whatever puts it in a flow collection, the file
// or force_array_style, and whatever the quotes asked for. One that has
// quotes or a tag keeps them.
func TestContractATimestampInAFlowCollectionStaysOne(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		config   map[string]any
		in, want string
	}{
		{nil, "[2001-12-14t21:59:43.10-05:00, a]\n", "[2001-12-14t21:59:43.10-05:00, a]\n"},
		{nil, "{t: 2001-12-14 21:59:43}\n", "{t: 2001-12-14 21:59:43}\n"},
		{nil, "{2001-12-14T21:59:43Z: 1}\n", "{2001-12-14T21:59:43Z: 1}\n"},
		{
			map[string]any{"force_array_style": "flow"},
			"- 2001-12-14T21:59:43Z\n- b\n", "[2001-12-14T21:59:43Z, b]\n",
		},
		{
			map[string]any{"force_quote_style": "double"},
			"[2001-12-14T21:59:43Z, a:b]\n", "[2001-12-14T21:59:43Z, \"a:b\"]\n",
		},
		{nil, "[!!timestamp '2001-12-14T21:59:43Z']\n", "[!!timestamp '2001-12-14T21:59:43Z']\n"},
		{nil, "['2001-12-14T21:59:43Z']\n", "['2001-12-14T21:59:43Z']\n"},
		{nil, "[2001-12-14, 1, ~]\n", "[2001-12-14, 1, ~]\n"},
		{nil, "t: 2001-12-14T21:59:43Z\n", "t: 2001-12-14T21:59:43Z\n"},
		{nil, "- 2001-12-14T21:59:43Z\n", "- 2001-12-14T21:59:43Z\n"},
	} {
		writtenTwice(t, row.config, row.in, row.want)
	}
}
