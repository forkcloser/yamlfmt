package features

import (
	"errors"
	"math/big"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

const stringTag = "!!str"

// QuoteStrings has every string under the node written in double quotes,
// but a mapping's key that the KYAML style leaves bare, which is written
// with none. A scalar that is no string keeps its spelling: quotes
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

// bare reports a key written with no quotes: one the Kubernetes encoder
// of KYAML writes so, but for those a reader takes for a boolean, a null, a
// number or a date, which that encoder misses when the spelling is none to
// Go's own parsers.
func bare(key string) bool {
	if !bareShape(key) {
		return false
	}

	// What this package's reader resolves with no quotes.
	if (&yaml.Node{Kind: yaml.ScalarNode, Value: key}).ShortTag() != stringTag {
		return false
	}

	// A reader of YAML 1.1 takes these in any letter case, and one that
	// folds case as Unicode does takes a long s for an s, which EqualFold
	// knows, and the ligature of two f for them, which it does not: no
	// other character folds to letters that follow each other in a word
	// of these.
	folded := strings.ReplaceAll(key, "\ufb00", "ff")
	for _, word := range [...]string{"y", "n", "yes", "no", "on", "off", "true", "false", "null"} {
		if strings.EqualFold(folded, word) {
			return false
		}
	}

	if _, err := strconv.ParseBool(key); err == nil {
		return false
	}

	// A reader of YAML 1.1 reads a number with its underscores taken out,
	// wherever they stand.
	plain := strings.ReplaceAll(key, "_", "")

	return !number(plain) && !radixAlone(key, plain) && !signedRadix(key, plain) && !dated(key)
}

// number reports the spelling of a number, of any size: one too large for
// this language's types is a number to a reader with larger ones.
func number(text string) bool {
	_, err := strconv.ParseInt(text, 0, 64)
	if err == nil {
		return true
	}

	// The range error comes at the digit that passes 64 bits, whatever
	// follows it.
	if errors.Is(err, strconv.ErrRange) {
		if _, whole := new(big.Int).SetString(text, 0); whole {
			return true
		}
	}

	_, err = strconv.ParseFloat(text, 64)

	return err == nil || errors.Is(err, strconv.ErrRange)
}

// radixAlone reports 0x or 0b followed by underscores alone: a number by
// its shape to a reader of YAML 1.1, which then fails on it.
func radixAlone(key, plain string) bool {
	return (plain == "0x" || plain == "0b") && key != plain && strings.HasPrefix(key, plain)
}

// signedRadix reports 0b or 0o before a number with its sign: a reader
// built on go-yaml v3 reads what follows the prefix on its own, sign
// included, and takes the whole for that number. It looks no further at a
// key an underscore starts.
func signedRadix(key, plain string) bool {
	const (
		binary = 2
		octal  = 8
	)

	if !strings.HasPrefix(key, "0") {
		return false
	}

	return numberAfter(plain, "0b", binary) || numberAfter(plain, "0o", octal)
}

func numberAfter(plain, prefix string, base int) bool {
	rest, found := strings.CutPrefix(plain, prefix)
	if !found {
		return false
	}

	_, err := strconv.ParseInt(rest, base, 64)

	return err == nil
}

// dated reports a date to a reader with another calendar than this
// package's, which the reading above does not see. Four digits, two and
// two: a reader of YAML 1.1 takes the shape for a date and fails on one
// the calendar does not have. And 29 February of a year that is a leap
// year by the Julian calendar alone: a date to a reader that counts the
// years before the Gregorian one as they were counted.
func dated(key string) bool {
	const (
		yearDigits = 4
		gregorian  = 1582
		leap       = 4
	)

	year, rest, found := strings.Cut(key, "-")
	month, day, also := strings.Cut(rest, "-")

	if !found || !also || len(year) != yearDigits || !digits(year) || !digits(month) || !digits(day) {
		return false
	}

	if len(month) == len("02") && len(day) == len("29") {
		return true
	}

	count, _ := strconv.Atoi(year)

	return count < gregorian && count%leap == 0 && month == "2" && day == "29"
}

func digits(text string) bool {
	for i := range len(text) {
		if text[i] < '0' || '9' < text[i] {
			return false
		}
	}

	return text != ""
}

// bareShape is the shape the Kubernetes encoder leaves with no quotes:
// letters and numbers of any script and underscores, with dashes, dots and
// slashes between them.
func bareShape(key string) bool {
	if key == "" {
		return false
	}

	first, _ := utf8.DecodeRuneInString(key)
	last, _ := utf8.DecodeLastRuneInString(key)

	if !bareEdge(first) || !bareEdge(last) {
		return false
	}

	for _, r := range key {
		if !bareEdge(r) && r != '-' && r != '.' && r != '/' {
			return false
		}
	}

	return true
}

func bareEdge(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r)
}
