// What becomes of the comments between a token that leaves the content of
// its node to come, a sequence dash, a key indicator, a tag, an anchor or
// an opening bracket, and that content.

package yaml_test

import (
	"maps"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// headsAndFoots is the head, the indicator, the properties and the foot
// comments of the nodes of a document, each under the path of its node
// and "head", "indicator", "properties" or "foot": the keys from the root,
// "-" for an item, "?" after a key for the key itself.
func headsAndFoots(t *testing.T, in string) map[string]string {
	t.Helper()

	var (
		document yaml.Node
		found    = map[string]string{}
		walk     func(node *yaml.Node, path string)
	)

	if err := yaml.Unmarshal([]byte(in), &document); err != nil {
		t.Fatalf("%q: %v", in, err)
	}

	walk = func(node *yaml.Node, path string) {
		if node.HeadComment != "" {
			found[path+" head"] = node.HeadComment
		}

		if node.IndicatorComment != "" {
			found[path+" indicator"] = node.IndicatorComment
		}

		if node.IndicatorHeadComment != "" {
			found[path+" before"] = node.IndicatorHeadComment
		}

		if node.PropertiesComment != "" {
			found[path+" properties"] = node.PropertiesComment
		}

		if node.OpenComment != "" {
			found[path+" open"] = node.OpenComment
		}

		if node.FootComment != "" {
			found[path+" foot"] = node.FootComment
		}

		if node.EndComment != "" {
			found[path+" end"] = node.EndComment
		}

		for i, child := range node.Content {
			switch {
			case node.Kind == yaml.DocumentNode:
				walk(child, path)
			case node.Kind != yaml.MappingNode:
				walk(child, path+"/-")
			case i%2 == 0:
				walk(child, path+"/"+child.Value+"?")
			default:
				walk(child, path+"/"+node.Content[i-1].Value)
			}
		}
	}

	walk(&document, "")

	return found
}

// TestContractCommentsBeforeAwaitedContentAreItsHead: the comments are one
// comment of the content, whatever empty lines are between them and
// whatever their columns, and nothing's foot: its head comment, or under a
// dash or the question mark of a key the lines of its IndicatorComment
// after the first, or under a tag or an anchor the lines of its
// PropertiesComment after the first, or under the opening bracket of a
// flow collection the lines of the collection's OpenComment after the
// first. The first of two blocks was the content's foot, read after the
// block that followed it, and before a flow collection or after an opening
// bracket it was on no node.
func TestContractCommentsBeforeAwaitedContentAreItsHead(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]map[string]string{
		"-\n  # m\n\n  # n\n  v\n- b\n":           {"/- indicator": "\n# m\n\n# n"},
		"-\n  # m\n\n  # n\n  [v]\n- b\n":         {"/- indicator": "\n# m\n\n# n"},
		"-\n  # m\n\n  # n\n\n  # o\n  v\n":       {"/- indicator": "\n# m\n\n# n\n\n# o"},
		"-\n  # m\n\n\n  # n\n  v\n":              {"/- indicator": "\n# m\n\n# n"},
		"- !t\n  # m\n\n  # n\n  [v]\n- b\n":      {"/- properties": "\n# m\n\n# n"},
		"- &a\n  # m\n\n  # n\n  v\n- b\n":        {"/- properties": "\n# m\n\n# n"},
		"- !t\n  # m\n\n  # n\n  |\n    x\n- b\n": {"/- properties": "\n# m\n\n# n"},
		"?\n  # m\n\n  # n\n  k\n: v\n":           {"/k? indicator": "\n# m\n\n# n"},
		"!t\n# m\n\n# n\nv\n":                     {" properties": "\n# m\n\n# n"},
		"&a\n# m\n\n# n\n[v]\n":                   {" properties": "\n# m\n\n# n"},
		"!t\n# m\n\n# n\n---x\n":                  {" properties": "\n# m\n\n# n"},
		"!t\n# m\n\n# n\n ---\n":                  {" properties": "\n# m\n\n# n"},
		"[\n# m\n\n# n\nv]\n":                     {" open": "\n# m\n\n# n"},
		"{\n# m\n\n# n\nk: v}\n":                  {" open": "\n# m\n\n# n"},
		"- [\n  # m\n\n  # n\n  v]\n":             {"/- open": "\n# m\n\n# n"},
		"k: !t\n  # m\n\n  # n\n  v\nj: 1\n":      {"/k properties": "\n# m\n\n# n"},
		"k: &a\n  # m\n\n  # n\n  [v]\n":          {"/k properties": "\n# m\n\n# n"},
		"- -\n    # m\n\n    # n\n    v\n  - c\n": {"/-/- indicator": "\n# m\n\n# n"},
		// A comment at another column is one of them.
		"-\n  # m\n\n# n\n  v\n- b\n":       {"/- indicator": "\n# m\n\n# n"},
		"- -\n    # m\n# n\n    v\n  - c\n": {"/-/- indicator": "\n# m\n# n"},
		"k: &a\n# m\n\n  # n\n  [v]\n":      {"/k properties": "\n# m\n\n# n"},
		"k:\n  # m\n\n# n\n  v\nj: 1\n":     {"/k head": "# m\n\n# n"},
	} {
		if got := headsAndFoots(t, in); !maps.Equal(got, want) {
			t.Errorf("%q: the comments are %q, want %q", in, got, want)
		}
	}
}

// TestContractCommentsAfterANodeWithoutContentAreReadAsBefore: where the
// content that follows is not the node's, the node is empty and the first
// block after it is its foot. In a flow collection the comments before the
// node's comma are its foot, all of them, and those before a value
// indicator that starts its line are the value's, before that indicator.
func TestContractCommentsAfterANodeWithoutContentAreReadAsBefore(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]map[string]string{
		"-\n  # m\n\n- b\n":          {"/- foot": "# m"},
		"-\n  # m\n\n  # n\n- b\n":   {"/- foot": "# m", "/- head": "# n"},
		"- !t\n  # m\n\n- b\n":       {"/- foot": "# m"},
		"k: !t\n  # m\n\nj: 1\n":     {"/k? foot": "# m"},
		"!t\n# m\n\n---\nb\n":        {" foot": "# m"},
		"!t\n# m\n\n...\n":           {" foot": "# m"},
		"[!t\n# m\n\n, b]\n":         {"/- foot": "# m"},
		"{!t\n# m\n\n: v}\n":         {"/ before": "# m\n"},
		"!t\n# m\n\n# n\n...\n":      {" foot": "# m\n\n# n"},
		"!t\n# m\n\n...\n# z\n":      {" foot": "# m", " end": "\n# z"},
		"- a\n  # m\n\n  # n\n- b\n": {"/- foot": "# m", "/- head": "# n"},
		"[a,\n# m\n\n# n\nb]\n":      {"/- head": "# m\n\n# n"},
	} {
		if got := headsAndFoots(t, in); !maps.Equal(got, want) {
			t.Errorf("%q: the comments are %q, want %q", in, got, want)
		}
	}
}

// TestContractCommentsBeforeAwaitedContentAreWritten: every comment is
// kept, in the order of the text, in a form that is written the same
// again: under a dash, the question mark of a key, a tag or an anchor,
// where it stands.
func TestContractCommentsBeforeAwaitedContentAreWritten(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"-\n  # m\n\n  # n\n  v\n- b\n":      "-\n  # m\n\n  # n\n  v\n- b\n",
		"-\n  # m\n\n  # n\n  [v]\n- b\n":    "-\n  # m\n\n  # n\n  [v]\n- b\n",
		"-\n  # m\n\n  # n\n  [v]\n":         "-\n  # m\n\n  # n\n  [v]\n",
		"- !t\n  # m\n\n  # n\n  [v]\n- b\n": "- !t\n  # m\n\n  # n\n  [v]\n- b\n",
		"-\n  # m\n\n  v\n- b\n":             "-\n  # m\n  v\n- b\n",
		"!t\n# m\n\n# n\nv\n":                "!t\n# m\n\n# n\nv\n",
		"?\n  # m\n\n  # n\n  k\n: v\n":      "?\n    # m\n\n    # n\n    k\n: v\n",
	} {
		got := rewritten(t, in)
		if got != want {
			t.Errorf("%q was written as %q, want %q", in, got, want)
		}

		if again := rewritten(t, got); again != got {
			t.Errorf("%q was written again as %q", got, again)
		}
	}
}
