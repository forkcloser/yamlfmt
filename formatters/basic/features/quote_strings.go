package features

import (
	"errors"
	"strconv"
	"strings"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

const stringTag = "!!str"

// QuoteStrings has every string under the node written in double quotes,
// but a mapping's key that no reader takes for anything else, which is
// written with none. A scalar that is no string keeps its spelling: quotes
// would make it one.
func QuoteStrings(n yaml.Node) error {
	quoteUnder(&n, false)

	return nil
}

func quoteUnder(node *yaml.Node, key bool) {
	if node.Kind == yaml.ScalarNode && node.ShortTag() == stringTag {
		// Style is a set of bits: the tagged one is not this rule's.
		node.Style &^= yaml.SingleQuotedStyle | yaml.DoubleQuotedStyle | yaml.LiteralStyle | yaml.FoldedStyle

		if !key || !bare(node.Value) {
			node.Style |= yaml.DoubleQuotedStyle
		}
	}

	for i, child := range node.Content {
		quoteUnder(child, node.Kind == yaml.MappingNode && i%2 == 0)
	}
}

// bare reports a key that is a string to every reader with no quotes: an
// ASCII letter or an underscore, then ASCII letters, digits and
// underscores, with dashes, dots and slashes between them, that spell no
// boolean, no null and no number, in YAML 1.2, in YAML 1.1, or to a reader
// that asks its language's own parsers.
func bare(key string) bool {
	if !bareShape(key) {
		return false
	}

	// What this package's reader resolves with no quotes.
	if (&yaml.Node{Kind: yaml.ScalarNode, Value: key}).ShortTag() != stringTag {
		return false
	}

	// A reader of YAML 1.1 takes these in any letter case.
	switch strings.ToLower(key) {
	case "y", "n", "yes", "no", "on", "off", "true", "false", "null":
		return false
	}

	if _, err := strconv.ParseBool(key); err == nil {
		return false
	}

	// A reader of YAML 1.1 reads a number with its underscores taken out,
	// wherever they stand.
	return !number(strings.ReplaceAll(key, "_", ""))
}

// number reports the spelling of a number, of any size: one too large for
// this language's types is a number to a reader with larger ones.
func number(text string) bool {
	if _, err := strconv.ParseInt(text, 0, 64); err == nil || errors.Is(err, strconv.ErrRange) {
		return true
	}

	_, err := strconv.ParseFloat(text, 64)

	return err == nil || errors.Is(err, strconv.ErrRange)
}

// bareShape keeps to ASCII: what a reader makes of the other letters and
// digits, which fold and count in more ways than one, is not known of
// every reader. And it starts with no digit: every reader has its own
// spellings of a number and of a date, each of which starts with one, a
// sign or a dot, and some fail on what has the shape of one and is none.
func bareShape(key string) bool {
	if key == "" || !bareEdge(key[0]) || '0' <= key[0] && key[0] <= '9' || !bareEdge(key[len(key)-1]) {
		return false
	}

	for i := range len(key) {
		if c := key[i]; !bareEdge(c) && c != '-' && c != '.' && c != '/' {
			return false
		}
	}

	return true
}

func bareEdge(c byte) bool {
	return c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
}
