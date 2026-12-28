// What the kyaml formatter writes: the KYAML style.

package kyaml_test

import (
	"strings"
	"testing"
)

// lines is the lines given, each ended.
func lines(of ...string) string {
	return strings.Join(of, "\n") + "\n"
}

// writtenTwice holds in, formatted, to want, and want, formatted again, to
// itself.
func writtenTwice(t *testing.T, in, want string) {
	t.Helper()

	formatter := made(t, nil)

	if out := written(t, formatter, in); out != want {
		t.Errorf("%q was written as %q, want %q", in, out, want)

		return
	}

	if again := written(t, formatter, want); again != want {
		t.Errorf("%q was written as %q, and that as %q", in, want, again)
	}
}

// TestContractKYAMLWritesCollectionsInFlowStyleOverLines: every document
// starts with its marker; a mapping and a sequence are written in flow
// style whatever style they had, each entry on a line of its own, indented
// by two under what holds it, and followed by a comma, the last one too;
// an empty collection is its two brackets.
func TestContractKYAMLWritesCollectionsInFlowStyleOverLines(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a: 1\nb:\n  c: 2\n  d: {e: 3}\n": lines(
			"---", "{", "  a: 1,", "  b: {", "    c: 2,", "    d: {", "      e: 3,", "    },", "  },", "}",
		),
		"- 1\n- [2, 3]\n- - 4\n": lines(
			"---", "[", "  1,", "  [", "    2,", "    3,", "  ],", "  [", "    4,", "  ],", "]",
		),
		"a: []\nb: {}\nc: [[], {}]\n": lines("---", "{", "  a: [],", "  b: {},", "  c: [[], {}],", "}"),
		"[]\n":                        lines("---", "[]"),
		"{}\n":                        lines("---", "{}"),
		"a: 1\n---\n- b\n...\n":       lines("---", "{", "  a: 1,", "}", "---", "[", "  \"b\",", "]"),
		"{a: 1, b: [2, 3]}\n":         lines("---", "{", "  a: 1,", "  b: [", "    2,", "    3,", "  ],", "}"),
		"---\n{\n  a: 1,\n  b: [\n    2,\n  ],\n}\n": lines("---", "{", "  a: 1,", "  b: [", "    2,", "  ],", "}"),
	} {
		writtenTwice(t, in, want)
	}
}

// TestContractKYAMLJoinsASequenceToItsCollections: a sequence whose items
// are all collections is written with its brackets against theirs, the
// items one after the other with no line or indent of their own. A
// sequence that holds anything else, or an item with a comment before it,
// is written with a line for each item.
func TestContractKYAMLJoinsASequenceToItsCollections(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"ports:\n  - port: 80\n    name: web\n  - port: 443\n": lines(
			"---", "{", "  ports: [{", "    port: 80,", "    name: \"web\",", "  }, {", "    port: 443,", "  }],", "}",
		),
		"- [1]\n- {a: 2}\n- []\n": lines("---", "[[", "  1,", "], {", "  a: 2,", "}, []]"),
		"- - a: 1\n  - b: 2\n":    lines("---", "[[{", "  a: 1,", "}, {", "  b: 2,", "}]]"),
		"- a: 1\n- 2\n":           lines("---", "[", "  {", "    a: 1,", "  },", "  2,", "]"),
		"- a: 1\n# second\n- b: 2\n": lines(
			"---", "[", "  {", "    a: 1,", "  },", "  # second", "  {", "    b: 2,", "  },", "]",
		),
		"- a: 1 # one\n- b: 2\n": lines("---", "[{", "  a: 1, # one", "}, {", "  b: 2,", "}]"),
	} {
		writtenTwice(t, in, want)
	}
}

// TestContractKYAMLQuotesStrings: every string is written in double quotes,
// whatever quotes or block it had, and a scalar that is no string as it is:
// a number, a boolean, a null, a date. A value with no text is a null.
func TestContractKYAMLQuotesStrings(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a: b\nc: 'd'\ne: \"f\"\ng: yes\nh: '12'\ni: \"true\"\n": lines(
			"---", "{", "  a: \"b\",", "  c: \"d\",", "  e: \"f\",", "  g: \"yes\",", "  h: \"12\",", "  i: \"true\",", "}",
		),
		"a: 12\nb: 1.5\nc: 0x1f\nd: true\ne: null\ng: ~\nh:\ni: 2001-12-14\n": lines(
			"---", "{", "  a: 12,", "  b: 1.5,", "  c: 0x1f,", "  d: true,", "  e: null,", "  g: ~,", "  h: null,",
			"  i: 2001-12-14,", "}",
		),
		// A sign after the prefix of a base makes no number, as a value or
		// as a key.
		"a: 0b-1\nb: 0o+7\nc: -0b1\n":  lines("---", "{", "  a: \"0b-1\",", "  b: \"0o+7\",", "  c: -0b1,", "}"),
		"0b-1: 1\n_0b-1: 2\n-0b1: 3\n": lines("---", "{", "  \"0b-1\": 1,", "  _0b-1: 2,", "  -0b1: 3,", "}"),
		"it's\n":                       lines("---", "\"it's\""),
		"- say \"hi\"\n":               lines("---", "[", "  \"say \\\"hi\\\"\",", "]"),
		"a: \"tab\\there\"\n":          lines("---", "{", "  a: \"tab\\there\",", "}"),
	} {
		writtenTwice(t, in, want)
	}
}

// TestContractKYAMLWritesAKeyWithoutQuotesWhenItNeedsNone: a key that is a
// string is written without quotes when it is made of letters and numbers
// of any script and underscores, with dashes, dots and slashes between
// them, and spells nothing else to a reader: no boolean, no null, no
// number, no date. Any other is in double quotes. A key that is no string
// is written as it is.
func TestContractKYAMLWritesAKeyWithoutQuotesWhenItNeedsNone(t *testing.T) {
	t.Parallel()

	for _, key := range []string{
		"a", "apiVersion", "pod-template-hash", "x_y", "_a", "__", "a.b", "app.kubernetes.io/name", "a1",
		"v1.1.1", "nulls", "truey", "A", "x_1", "1a", "1-1", "1.1.1", "10-config", "0xg", "1e",
		"20261228010937123456-backup",
		"caf\u00e9", "\u0661\u0662\u0663",
	} {
		writtenTwice(t, "\""+key+"\": 1\n", lines("---", "{", "  "+key+": 1,", "}"))
	}

	for _, key := range []string{
		"", " ", "a b", "a:", "a-", "-a", ".a", "a.", "/a", "a#", "#a", "a,b", "[a]", "{a}", "*a", "&a", "!a", "a!",
		"yes", "No", "ON", "off", "y", "N", "t", "F", "true", "False", "null", "Null", "~", "nan", ".inf", "Inf",
		"1", "01", "-1", "1.5", "1e3", "0x1f", "0o7", "0b1", "1_000", "2001-12-14", "<<",
		"truE", "tRue", "falsE", "FALSe", "nulL", "NuLL", "yEs", "oFF", "_10", "in_f", "1e309", "0xFFFFFFFFFFFFFFFFF",
		"fal\u017fe", "o\ufb00", "0x_", "2001-02-30", "0b-1", "1500-2-29",
	} {
		writtenTwice(t, "\""+key+"\": 1\n", lines("---", "{", "  \""+key+"\": 1,", "}"))
	}

	writtenTwice(t, "1: a\ntrue: b\nnull: c\n? \n: d\n", lines(
		"---", "{", "  1: \"a\",", "  true: \"b\",", "  null: \"c\",", "  null: \"d\",", "}",
	))
}

// TestContractKYAMLWritesAStringWithLineFeedsOverLines: a string that holds
// a line feed is written with each of its lines on a line of its own,
// ended by its escaped line feed and a backslash, one column past the
// closing quote, which stands two past the entry; a line that starts with
// a space starts with a backslash, at the quote's column. A key is written
// on one line, whatever it is read as.
func TestContractKYAMLWritesAStringWithLineFeedsOverLines(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a: |\n  one\n  two\n": lines("---", "{", "  a: \"\\", "     one\\n\\", "     two\\n\\", "    \",", "}"),
		"a: \"one\\ntwo\"\n":   lines("---", "{", "  a: \"\\", "     one\\n\\", "     two\\", "    \",", "}"),
		"a: \"\\n\"\n":         lines("---", "{", "  a: \"\\", "     \\n\\", "    \",", "}"),
		"a: \"x\\n\\n y \\n\"\n": lines(
			"---", "{", "  a: \"\\", "     x\\n\\", "     \\n\\", "    \\ y \\n\\", "    \",", "}",
		),
		"- - |-\n    one\n    two\n": lines("---", "[[", "  \"\\", "     one\\n\\", "     two\\", "    \",", "]]"),
		"\"one\\ntwo\"\n":            lines("---", "\"\\", "   one\\n\\", "   two\\", "  \""),
		"a: \"x\\n\" # c\n":          lines("---", "{", "  a: \"\\", "     x\\n\\", "    \", # c", "}"),
		"a: \"one\\r\\ntwo\"\n":      lines("---", "{", "  a: \"\\", "     one\\r\\n\\", "     two\\", "    \",", "}"),
		"\"a\\nb\": 1\n":             lines("---", "{", "  \"a\\nb\": 1,", "}"),
		"? |\n  a\n  b\n: 1\n":       lines("---", "{", "  \"a\\nb\\n\": 1,", "}"),
		"? !t |\n  a\n: 1\n":         lines("---", "{", "  !t \"a\\n\": 1,", "}"),
	} {
		writtenTwice(t, in, want)
	}
}

// TestContractKYAMLKeepsTheComments: the comments are written where they
// stood: before an entry, at the end of its line, after it, and around the
// document.
func TestContractKYAMLKeepsTheComments(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"# head\na: 1 # line\n# foot of a\nb:\n  # head c\n  c: 2 # lc\n  # foot c\n# foot doc\n": lines(
			"---", "{", "  # head", "  a: 1, # line", "  # foot of a", "  b: {", "    # head c", "    c: 2, # lc",
			"    # foot c", "  },", "  # foot doc", "}",
		),
		"- a # la\n# hb\n- b\n":  lines("---", "[", "  \"a\", # la", "  # hb", "  \"b\",", "]"),
		"# only\n\n# comments\n": "# only\n\n# comments\n",
	} {
		writtenTwice(t, in, want)
	}
}
