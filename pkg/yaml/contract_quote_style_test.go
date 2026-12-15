// The quotes the encoder gives a scalar it cannot write in its own style.

package yaml_test

import (
	"bytes"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// TestContractSetQuoteStyleChoosesTheQuotesTheEncoderAdds: a scalar the
// encoder cannot write in the style it has gets the quotes SetQuoteStyle
// names. One with no quotes that cannot be written without, an empty one
// with a tag in a flow collection or as a key, or one whose text does not
// stand plain in a flow collection, has single quotes unless double is set.
// A block scalar that cannot be written as one, an empty one, one that is a
// key on its line or one that ends with a space, has double quotes unless
// single is set, and double still where single quotes cannot hold its text.
// A scalar that has quotes keeps them, one that needs none gets none, and a
// style that is no quoting sets nothing.
func TestContractSetQuoteStyleChoosesTheQuotesTheEncoderAdds(t *testing.T) {
	t.Parallel()

	const in = "!t : [!t, 'a', \"b\", c]\nk: !t\nl: |\n? |-\n  m\n: |-\n  n \no: |-\n  p\n   q \n"

	var document yaml.Node

	if err := yaml.Unmarshal([]byte(in), &document); err != nil {
		t.Fatal(err)
	}

	// A text that reads as plain in a block sequence, in a flow one.
	items := document.Content[0].Content[1]
	items.Content = append(items.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "d, e"})

	const unset = "!t '': [!t '', 'a', \"b\", c, 'd, e']\nk: !t\nl: \"\"\n\"m\": \"n \"\no: \"p\\n q \"\n"

	for _, row := range []struct {
		style yaml.Style
		want  string
	}{
		{0, unset},
		{yaml.FlowStyle, unset},
		{yaml.LiteralStyle, unset},
		{yaml.SingleQuotedStyle, "!t '': [!t '', 'a', \"b\", c, 'd, e']\nk: !t\nl: ''\n'm': 'n '\no: \"p\\n q \"\n"},
		{yaml.DoubleQuotedStyle, "!t \"\": [!t \"\", 'a', \"b\", c, \"d, e\"]\nk: !t\nl: \"\"\n\"m\": \"n \"\no: \"p\\n q \"\n"},
	} {
		var out bytes.Buffer

		encoder := yaml.NewEncoder(&out)
		encoder.SetIndent(2)
		encoder.SetQuoteStyle(row.style)

		if err := encoder.Encode(&document); err != nil {
			t.Fatal(err)
		}

		if err := encoder.Close(); err != nil {
			t.Fatal(err)
		}

		if out.String() != row.want {
			t.Errorf("with SetQuoteStyle(%d), %q was written as %q, want %q", row.style, in, out.String(), row.want)
		}
	}
}
