// What the reader makes of the prefix of a base, 0b or 0o, with a sign
// after it, and how such a string is written.

package yaml_test

import (
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractASignAfterTheBaseOfANumberMakesAString: the sign of a number
// stands before the prefix of its base. A scalar with a sign after the
// prefix is no number, and is read as the string it is; one with its sign
// before, or with none, is the integer it spells.
func TestContractASignAfterTheBaseOfANumberMakesAString(t *testing.T) {
	t.Parallel()

	for _, text := range []string{"0b-1", "0b+1", "0b-0", "0o-7", "0o+7", "0b-1_0", "-0b-1", "-0o+7", "0x-1"} {
		var value any

		if err := yaml.Unmarshal([]byte(text+"\n"), &value); err != nil {
			t.Errorf("%q: %v", text, err)
		} else if value != text {
			t.Errorf("%q was read as %T %v, want the string", text, value, value)
		}
	}

	for text, want := range map[string]int{
		"0b101": 5, "-0b101": -5, "+0b101": 5, "0b1_01": 5, "0o17": 15, "-0o17": -15, "+0o17": 15, "0x1f": 31, "-0x1f": -31,
	} {
		var value any

		if err := yaml.Unmarshal([]byte(text+"\n"), &value); err != nil {
			t.Errorf("%q: %v", text, err)
		} else if value != want {
			t.Errorf("%q was read as %T %v, want the integer %d", text, value, value, want)
		}
	}
}

// TestContractAStringWithASignAfterTheBaseIsMarshalledInQuotes: a reader built
// on go-yaml v3 takes such a string for a number, so a Go string is written
// in double quotes, as a key and as a value. One no such reader takes for a
// number has none.
func TestContractAStringWithASignAfterTheBaseIsMarshalledInQuotes(t *testing.T) {
	t.Parallel()

	for _, text := range []string{"0b-1", "0b+1", "0b-0", "0o-7", "0o+7", "0b-1_0", "0b-_1", "0_b-1"} {
		want := `"` + text + `": "` + text + `"` + "\n"

		if out, err := yaml.Marshal(map[string]string{text: text}); err != nil {
			t.Errorf("%q: %v", text, err)
		} else if string(out) != want {
			t.Errorf("%q was written %q, want %q", text, out, want)
		}
	}

	for _, text := range []string{"0b-2", "0o-8", "0b-", "0x-1", "-0b-1", "0B-1", "_0b-1", "_0o-7"} {
		want := text + ": " + text + "\n"

		if out, err := yaml.Marshal(map[string]string{text: text}); err != nil {
			t.Errorf("%q: %v", text, err)
		} else if string(out) != want {
			t.Errorf("%q was written %q, want %q", text, out, want)
		}
	}
}

// TestContractAPlainScalarWithASignAfterTheBaseIsWrittenAsRead: a document's
// own scalar keeps the style it was read with, whatever another reader makes
// of it.
func TestContractAPlainScalarWithASignAfterTheBaseIsWrittenAsRead(t *testing.T) {
	t.Parallel()

	const source = "0b-1: 0o+7\nquoted: \"0b-1\"\n"

	var document yaml.Node

	if err := yaml.Unmarshal([]byte(source), &document); err != nil {
		t.Fatal(err)
	}

	if out, err := yaml.Marshal(&document); err != nil {
		t.Fatal(err)
	} else if string(out) != source {
		t.Errorf("written %q, want %q", out, source)
	}
}
