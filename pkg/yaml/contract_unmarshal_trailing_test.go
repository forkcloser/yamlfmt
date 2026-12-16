// What Unmarshal makes of what follows the document it reads.

package yaml_test

import (
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractUnmarshalRefusesWhatIsNoStream: Unmarshal reads the first
// document, and refuses a text in which that document is followed, on its
// last line or under it, by what neither continues it nor starts another:
// such a text is no stream, and its first part no document of one. The
// value is left as it was.
func TestContractUnmarshalRefusesWhatIsNoStream(t *testing.T) {
	t.Parallel()

	const want = "did not find expected <document start>"

	for _, input := range []string{
		"[a] b\n",
		"[a]\n[b]\n",
		"{a: 1} x\n",
		"\"a\" \"b\"\n",
		"[a]\n\n\n[c]\n",
		"--- [a]\n%YAML 1.2\nb\n",
	} {
		value := any("untouched")

		err := yaml.Unmarshal([]byte(input), &value)
		if err == nil || !strings.HasSuffix(err.Error(), want) {
			t.Errorf("%q: %v, want an error that ends with %q", input, err, want)
		}

		if value != "untouched" {
			t.Errorf("%q: the value is %#v after the error", input, value)
		}
	}
}

// TestContractUnmarshalReadsTheFirstDocument: what follows a document
// that is whole is not Unmarshal's to read: another document, started by
// its marker, whatever is in it, and anything at all after an end marker,
// which says the document is over.
func TestContractUnmarshalReadsTheFirstDocument(t *testing.T) {
	t.Parallel()

	for _, input := range []string{
		"a\n",
		"a # c\n",
		"a\n# c\n",
		"a\n---\nb\n",
		"a\n---\n[\n",
		"a\n--- }\n",
		"a\n...\n",
		"a\n...\nb\n",
		"a\n...\n}not yaml",
		"--- a\n...\n%YAML 9.9\n",
		"a\n\n\n",
	} {
		var value any

		if err := yaml.Unmarshal([]byte(input), &value); err != nil || value != "a" {
			t.Errorf("%q: %#v (%v), want \"a\"", input, value, err)
		}
	}
}
