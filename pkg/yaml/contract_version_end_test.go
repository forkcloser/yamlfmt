package yaml_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractAVersionEndsAtWhiteSpace: the version of a %YAML directive
// ends at white space or at the end of its line. A comment needs white
// space before it (YAML 1.2.2, 6.6), so a "#" right after the version
// starts none, and the stream is refused, as with any other character
// there; it was read as a comment. After white space the comment is the
// directive's, and a version at the end of the stream is one.
func TestContractAVersionEndsAtWhiteSpace(t *testing.T) {
	t.Parallel()

	for _, in := range []string{
		"%YAML 1.1#x\n---\na\n",
		"%YAML 1.2#\n---\na\n",
		"%YAML 1.2x\n---\na\n",
		"%YAML 1.2.3\n---\na\n",
		"%YAML 1.2---\na\n",
	} {
		var n yaml.Node

		err := yaml.Unmarshal([]byte(in), &n)
		if err == nil || !strings.Contains(err.Error(), "did not find expected whitespace or line break") {
			t.Errorf("%q: %v, want no white space found after the version", in, err)
		}
	}

	for in, comment := range map[string]string{
		"%YAML 1.1 #x\n---\na\n":    "#x",
		"%YAML 1.1\t#x\n---\na\n":   "#x",
		"%YAML 1.1\n---\na\n":       "",
		"%YAML 1.1 \n---\na\n":      "",
		"%YAML 1.1\r\n---\r\na\r\n": "",
	} {
		var n yaml.Node

		if err := yaml.Unmarshal([]byte(in), &n); err != nil {
			t.Errorf("%q: %v", in, err)

			continue
		}

		want := []yaml.Directive{{Name: "YAML", Parameters: []string{"1.1"}, LineComment: comment}}

		for i := range n.Directives {
			n.Directives[i].LineCommentColumn = 0
		}

		if !reflect.DeepEqual(n.Directives, want) {
			t.Errorf("%q: directives %#v, want %#v", in, n.Directives, want)
		}
	}

	var n yaml.Node

	err := yaml.Unmarshal([]byte("%YAML 1.1"), &n)
	if err == nil || !strings.Contains(err.Error(), "did not find expected <document start>") {
		t.Errorf("a version at the end of the stream: %v, want a document start missed", err)
	}
}
