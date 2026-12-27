// What the kyaml formatter keeps of a document that holds more than JSON
// does: it is written in the style, and nothing of it is rewritten or
// refused.

package kyaml_test

import "testing"

// TestContractKYAMLKeepsAnchorsAndAliases: an anchor and an alias are
// written as they are, the alias never as a copy of what it names: an
// alias inside the node its anchor names too, and one used as a key.
func TestContractKYAMLKeepsAnchorsAndAliases(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a: &a [1]\nb: *a\n":     lines("---", "{", "  a: &a [", "    1,", "  ],", "  b: *a,", "}"),
		"a: &a [*a]\n":           lines("---", "{", "  a: &a [", "    *a,", "  ],", "}"),
		"&a {b: *a}\n":           lines("---", "&a {", "  b: *a,", "}"),
		"x: &k s\n*k : 1\n":      lines("---", "{", "  x: &k \"s\",", "  *k: 1,", "}"),
		"a: &x\nb: [*x]\n":       lines("---", "{", "  a: &x null,", "  b: [", "    *x,", "  ],", "}"),
		"- &x {a: 1}\n- *x\n":    lines("---", "[", "  &x {", "    a: 1,", "  },", "  *x,", "]"),
		"- &x {a: 1}\n- &y []\n": lines("---", "[&x {", "  a: 1,", "}, &y []]"),
	} {
		writtenTwice(t, in, want)
	}
}

// TestContractKYAMLKeepsAMergeAndAKeyThatIsACollection: a merge key is
// written as one, and a key that is a sequence or a mapping after a
// question mark.
func TestContractKYAMLKeepsAMergeAndAKeyThatIsACollection(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"base: &b {a: 1}\nd:\n  <<: *b\n  c: 2\n": lines(
			"---", "{", "  base: &b {", "    a: 1,", "  },", "  d: {", "    <<: *b,", "    c: 2,", "  },", "}",
		),
		"d:\n  \"<<\": {a: 1}\n": lines("---", "{", "  d: {", "    \"<<\": {", "      a: 1,", "    },", "  },", "}"),
		"? [a, b]\n: 1\n":        lines("---", "{", "  ? [", "    \"a\",", "    \"b\",", "  ] : 1,", "}"),
		"? {a: 1}\n: 2\n":        lines("---", "{", "  ? {", "    a: 1,", "  } : 2,", "}"),
	} {
		writtenTwice(t, in, want)
	}
}

// TestContractKYAMLKeepsTagsAndTypes: a tag is written with its node, and
// a scalar that is no string stays what it is: a key that is a number, and
// a timestamp, which takes no quotes for its colons.
func TestContractKYAMLKeepsTagsAndTypes(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a: !!binary aGk=\nb: !custom v\nc: !!float 1\nd: !!str 1\ne: !t [1]\n": lines(
			"---", "{", "  a: !!binary aGk=,", "  b: !custom v,", "  c: !!float 1,", "  d: !!str \"1\",", "  e: !t [",
			"    1,", "  ],", "}",
		),
		"at: 2001-12-14T21:59:43Z\non: 2001-12-14\n": lines(
			"---", "{", "  at: 2001-12-14T21:59:43Z,", "  \"on\": 2001-12-14,", "}",
		),
		"- \n- ~\n- !!null\n":    lines("---", "[", "  null,", "  ~,", "  !!null null,", "]"),
		"%YAML 1.2\n---\na: 1\n": lines("%YAML 1.2", "---", "{", "  a: 1,", "}"),
	} {
		writtenTwice(t, in, want)
	}
}
