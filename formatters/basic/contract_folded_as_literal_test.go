// What scan_folded_as_literal writes when a folded scalar cannot stay a block.

package basic_test

import "testing"

// TestContractScanFoldedAsLiteralKeepsTheValue: with scan_folded_as_literal
// a folded scalar keeps its lines where it is written as a block, and where
// it is written in quotes, because a line of it ends with a space or because
// force_array_style puts it in a flow collection, the quotes hold the text
// its lines fold to: a line break between two lines is a space, an empty
// line a line break, and the line breaks around a line that starts with a
// blank stay. The quotes are chosen for that text, and a key is on the
// line of its value when the text is one line. A literal scalar's lines
// are its text as they are, and so is what a folded scalar holds without the
// option.
func TestContractScanFoldedAsLiteralKeepsTheValue(t *testing.T) {
	t.Parallel()

	forcedBy(t, map[string]any{"scan_folded_as_literal": true}, map[string]string{
		"a: >\n  x\n  y \n":                 "a: \"x y \\n\"\n",
		"a: >\n  x \n  y\n":                 "a: \"x  y\\n\"\n",
		"a: >\n  x\n\n  y \n":               "a: \"x\\ny \\n\"\n",
		"a: >\n  x\n\n\n  y \n":             "a: \"x\\n\\ny \\n\"\n",
		"a: >\n  x\n   y\n  z \n":           "a: \"x\\n y\\nz \\n\"\n",
		"a: >\n  x\n   y\n\n  z \n":         "a: \"x\\n y\\n\\nz \\n\"\n",
		"a: >\n  x\n\n   y\n  z \n":         "a: \"x\\n\\n y\\nz \\n\"\n",
		"a: >\n  x\n  \ty\n  z \n":          "a: \"x\\n\\ty\\nz \\n\"\n",
		"a: >\n\n  x\n  y \n":               "a: \"\\nx y \\n\"\n",
		"? >\n  x\n  y \n: 1\n":             "? \"x y \\n\"\n: 1\n",
		"? >-\n  x \n  y\n: 1\n":            "\"x  y\": 1\n",
		"? >\n  0 \n  0":                    "\"0  0\":\n",
		"? >\n  x\n  y\n: 1\n":              "? >\n  x\n  y\n: 1\n",
		"? >-\n  x \n  y\n: >\n  z \n  w\n": "\"x  y\": \"z  w\\n\"\n",
		"- >\n  x \n  y\n- >\n  z \n  w\n":  "- \"x  y\\n\"\n- \"z  w\\n\"\n",
		">\n  0\n  0 ":                      "\"0 0 \"\n",
		"a: >\n  x\u2028  y \n":             "a: \"x\\Ly \\n\"\n",
		"a: >\n  x\u2028\n  y \n":           "a: \"x\\L\\ny \\n\"\n",
		"a: >\n  x\n  y\n":                  "a: >\n  x\n  y\n",
		"- >+\n  x\n   y\n\n  z\n\n":        "- >+\n  x\n   y\n\n  z\n\n",
		"a: |\n  x\n  y \n":                 "a: \"x\\ny \\n\"\n",
	})

	forcedBy(t, map[string]any{"scan_folded_as_literal": true, "force_array_style": "flow"}, map[string]string{
		"- >\n  x\n  y\n":               "[\"x y\\n\"]\n",
		"- >-\n  x\n\n  y\n":            "[\"x\\ny\"]\n",
		"- >+\n  x\n   y\n\n  z\n\n":    "[\"x\\n y\\n\\nz\\n\\n\"]\n",
		"- >+\n  x\n  y\n\n\n":          "[\"x y\\n\\n\\n\"]\n",
		"- >-\n\n\n  x\n  y\n  z\n":     "[\"\\n\\nx y z\"]\n",
		"- >\n  x\n  y\n     \n  z\n":   "[\"x y\\n   \\nz\\n\"]\n",
		"- |\n  x\n  y\n":               "[\"x\\ny\\n\"]\n",
		"- ? >-\n    x\n    y\n  : v\n": "[{\"x y\": v}]\n",
		"- ? >\n    x\n    y\n  : v\n":  "[{? \"x y\\n\" : v}]\n",
	})

	forcedBy(t, map[string]any{"force_array_style": "flow"}, map[string]string{
		"- >-\n  x\n\n  y\n  z\n": "[\"x\\ny z\"]\n",
	})

	forcedBy(t, map[string]any{"scan_folded_as_literal": true, "force_quote_style": "single"}, map[string]string{
		"a: >-\n  x \n  y\n": "a: 'x  y'\n",
		"a: >\n  x\n  y \n":  "a: \"x y \\n\"\n",
		">\n  0\n  0 ":       "'0 0 '\n",
	})
}
