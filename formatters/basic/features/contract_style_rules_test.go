// The two rules that restyle a whole document: every collection in flow
// style, and every string in double quotes.

package features_test

import (
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/formatters/basic/features"
	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// restyled is in, read, given to the rule, and written.
func restyled(t *testing.T, rule func(yaml.Node) error, in string) string {
	t.Helper()

	var document yaml.Node

	if err := yaml.Unmarshal([]byte(in), &document); err != nil {
		t.Fatal(err)
	}

	if err := rule(document); err != nil {
		t.Fatal(err)
	}

	out, err := yaml.Marshal(&document)
	if err != nil {
		t.Fatal(err)
	}

	return string(out)
}

// TestContractFlowStyleSetsEveryCollection: every mapping and every
// sequence under the node is in flow style, at any depth, a key that is
// one too; a scalar keeps its style.
func TestContractFlowStyleSetsEveryCollection(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a:\n  - b: 1\n  - [c]\nd: |\n  e\n": "{a: [{b: 1}, [c]], d: \"e\\n\"}\n",
		"- a\n- - b\n":                       "[a, [b]]\n",
		"? - a\n: b\n":                       "{? [a] : b}\n",
		"a\n":                                "a\n",
	} {
		if out := restyled(t, features.FlowStyle, in); out != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)
		}
	}
}

// TestContractQuoteStringsQuotesEveryString: every string under the node is
// in double quotes, whatever style it had, but a key that needs none. A
// scalar that is no string keeps its spelling, and one with a tag of its
// own its style.
func TestContractQuoteStringsQuotesEveryString(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"a: b\nc: 'd'\ne: |-\n  f\ng: >-\n  h\n": "a: \"b\"\nc: \"d\"\ne: \"f\"\ng: \"h\"\n",
		"- 1\n- '1'\n- true\n- null\n- ~\n- 2001-12-14\n- !!str 2\n": "- 1\n- \"1\"\n- true\n- null\n- ~\n" +
			"- 2001-12-14\n- !!str \"2\"\n",
		"'a': 1\n\"b-c\": 2\n'yes': 3\n'1': 4\n'd e': 5\n1: 6\n": "a: 1\nb-c: 2\n\"yes\": 3\n\"1\": 4\n\"d e\": 5\n1: 6\n",
		"- !t a\n- !t 'b'\n": "- !t a\n- !t 'b'\n",
		"a: {b: [c]}\n":      "a: {b: [\"c\"]}\n",
	} {
		if out := restyled(t, features.QuoteStrings, in); out != want {
			t.Errorf("%q was written as %q, want %q", in, out, want)
		}
	}
}

// TestContractQuoteStringsLeavesAKeyBareAsTheKubernetesEncoderDoes: a key
// has no quotes when it is letters and numbers of any script and
// underscores, with dashes, dots and slashes between them, and spells no
// boolean, no null, no number and no date. Past what the Kubernetes encoder
// quotes, so is a key that a reader of YAML takes for one of those: a
// boolean word under Unicode's case folding, a number too large for 64
// bits, 0b or 0o before a signed number, 0x or 0b before
// underscores alone, the shape of a date that is none, and 29 February of
// a year that the Julian calendar alone has it in.
func TestContractQuoteStringsLeavesAKeyBareAsTheKubernetesEncoderDoes(t *testing.T) {
	t.Parallel()

	for _, key := range []string{
		"a", "apiVersion", "x_y", "_", "a.b", "app.kubernetes.io/name", "a-b", "a1", "a-1", "v1.1.1", "x0",
		"nulls", "truey", "x_1", "e1", "inff",
		"1a", "1-1", "1.1.1", "10-config", "8080-tcp", "0xg", "1e", "0x", "0b", "0_x", "_0x", "2001-02-30a", "2001-2-30", "1700-2-29", "1501-2-29", "1500-2-2a",
		"99999999999999999999a", "0xFFFFFFFFFFFFFFFFFg", "20261228010937123456-backup", "1e999a",
		"0b-2", "0o-8", "0x-1", "0B-1", "_0b-1", "_0o-7", "_0b-_1",
		"caf\u00e9", "\u65e5\u672c", "\u0661\u0662\u0663", "\uff11\uff12\uff13", "\u00b2", "k\u017f", "\uff4eull",
	} {
		if out := restyled(t, features.QuoteStrings, "'"+key+"': 1\n"); out != key+": 1\n" {
			t.Errorf("the key %q was written as %q", key, out)
		}
	}

	for _, key := range []string{
		"", " ", "a b", "a:", "a-", "-a", ".a", "a.", "/a", "a/", "a#", "a,b", "[a]", "*a", "&a", "!a", "a!", "a@b",
		"y", "Y", "n", "yes", "No", "ON", "off", "t", "F", "T", "f", "true", "False", "TRUE", "null", "Null", "~",
		"nan", "NaN", "inf", "Infinity", ".inf", "1", "01", "-1", "+1", "1.5", "1e3", "0x1f", "0o7", "0b1", "1_000",
		"2001-12-14", "<<", "TrUe", "truE", "tRUE", "falsE", "fAlse", "FALSe", "nulL", "NuLL", "nUll", "yEs", "oN", "oFF",
		"fal\u017fe", "Ye\u017f", "o\ufb00", "a\u0301", "0x_", "0b__", "2001-02-30", "0000-00-00", "2001-02-3", "0b-1", "0o-7", "0b-_1", "0o-0", "0_b-1",
		"1500-2-29", "0100-2-29", "1500-02-29", "99999999999999999999.5",
		"_10", "1__0", "10_", "in_f", "_nan", "0x_ff", "1e309", "1__0e999", "0x1p9999", "99999999999999999999",
		"0xFFFFFFFFFFFFFFFFF", "0XFFFF__FFFFFFFFFFFFFF", "0o7777777777777777777777", "0b" + strings.Repeat("1", 65),
	} {
		if out := restyled(t, features.QuoteStrings, "'"+key+"': 1\n"); out != "\""+key+"\": 1\n" {
			t.Errorf("the key %q was written as %q", key, out)
		}
	}
}
