// Copyright 2025 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package kyaml

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	yaml "go.yaml.in/yaml/v3"
	"sigs.k8s.io/yaml/kyaml"

	"github.com/forkcloser/yamlfmt"
)

const KYAMLFormatterType string = "kyaml"

const (
	mergeTag = "!!merge"
	nullTag  = "!!null"
)

var (
	errAnchorHoldsItself = errors.New("an alias inside the node its anchor names has no KYAML form")
	errCollectionAsKey   = errors.New("a sequence or a mapping as a key has no KYAML form")
	errAliasAsKey        = errors.New("an alias as a key is not written as what it names")
	errMergeKey          = errors.New("a merge key is written as an ordinary key")
	errEmptyItem         = errors.New("an empty sequence item is written as nothing")
)

type KYAMLFormatter struct {
	crlf bool
}

func (f *KYAMLFormatter) Type() string {
	return KYAMLFormatterType
}

func (f *KYAMLFormatter) Format(input []byte) ([]byte, error) {
	// The parser places a comment by the line breaks around it, and drops
	// some that a carriage return ends; it is given line feeds alone.
	lines := bytes.ReplaceAll(input, []byte("\r\n"), []byte("\n"))
	lines = bytes.ReplaceAll(lines, []byte("\r"), []byte("\n"))

	documents, err := check(lines)
	if err != nil {
		return input, err
	}

	// The encoder writes nothing for no document, comments included.
	if documents == 0 {
		return f.ended(lines), nil
	}

	encoder := &kyaml.Encoder{}
	in := bytes.NewReader(lines)

	out := bytes.Buffer{}
	if err := encoder.FromYAML(in, &out); err != nil {
		return input, err
	}

	return f.ended(out.Bytes()), nil
}

// check counts the documents of an input and refuses one the encoder writes
// as something else or does not return from. The input is read by the parser
// the encoder reads it with, so that the two see the same nodes; what that
// parser refuses is counted as a document and left for the encoder to
// report.
func check(input []byte) (int, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(input))
	documents := 0

	for {
		var doc yaml.Node

		err := decoder.Decode(&doc)
		if errors.Is(err, io.EOF) {
			return documents, nil
		}

		documents++

		if err != nil {
			return documents, nil //nolint:nilerr // the encoder meets the same error and reports it
		}

		if err := unwritable(&doc, map[*yaml.Node]struct{}{}); err != nil {
			return documents, err
		}
	}
}

// unwritable is why the encoder does not write the first node under node,
// itself included, as what it is. open is the anchored nodes around node: an
// alias refers to an anchor before it, a node that is complete or one that
// is still open, and only the second makes a cycle, so the aliases' own
// nodes need no visit.
func unwritable(node *yaml.Node, open map[*yaml.Node]struct{}) error {
	if node.Kind == yaml.AliasNode {
		if _, inside := open[node.Alias]; inside {
			return fmt.Errorf("line %d: *%s: %w", node.Line, node.Value, errAnchorHoldsItself)
		}

		return nil
	}

	if err := unwritableEntries(node); err != nil {
		return err
	}

	if node.Anchor != "" {
		open[node] = struct{}{}
		defer delete(open, node)
	}

	for _, child := range node.Content {
		if err := unwritable(child, open); err != nil {
			return err
		}
	}

	return nil
}

// unwritableEntries is why the encoder does not write one of a mapping's
// keys or of a sequence's items as what it is, by what holds it alone: the
// same node elsewhere is written.
func unwritableEntries(node *yaml.Node) error {
	switch node.Kind {
	case yaml.MappingNode:
		for i := 0; i < len(node.Content); i += 2 {
			if err := unwritableKey(node.Content[i]); err != nil {
				return err
			}
		}
	case yaml.SequenceNode:
		for _, item := range node.Content {
			if err := unwritableItem(item); err != nil {
				return err
			}
		}
	case yaml.DocumentNode, yaml.ScalarNode, yaml.AliasNode:
	}

	return nil
}

// unwritableItem is why the encoder does not write a sequence's item as
// what it is: a null with no text, the item's own or the one its alias
// names, is written as nothing, and the comma left alone does not parse.
// As a mapping's value the same nothing still reads as a null.
func unwritableItem(item *yaml.Node) error {
	named := item
	if item.Kind == yaml.AliasNode {
		named = item.Alias
	}

	if named.Kind == yaml.ScalarNode && named.Value == "" && named.ShortTag() == nullTag {
		return fmt.Errorf("line %d: %w", item.Line, errEmptyItem)
	}

	return nil
}

// unwritableKey is why the encoder does not write a key as what it is: a
// collection is written as the empty string, an alias as its anchor's name,
// and a merge as a key named <<.
func unwritableKey(key *yaml.Node) error {
	switch {
	case key.Kind == yaml.AliasNode:
		return fmt.Errorf("line %d: *%s: %w", key.Line, key.Value, errAliasAsKey)
	case key.Kind == yaml.SequenceNode, key.Kind == yaml.MappingNode:
		return fmt.Errorf("line %d: %w", key.Line, errCollectionAsKey)
	case key.ShortTag() == mergeTag:
		return fmt.Errorf("line %d: %w", key.Line, errMergeKey)
	default:
		return nil
	}
}

func (f *KYAMLFormatter) ConfigMap() (map[string]any, error) {
	ending := yamlfmt.LineBreakStyleLF
	if f.crlf {
		ending = yamlfmt.LineBreakStyleCRLF
	}

	return map[string]any{"type": KYAMLFormatterType, "line_ending": string(ending)}, nil
}

// ended is text whose lines end in line feeds, each ended as configured. A
// line break inside a scalar is one too: a parser reads a line feed for
// any, so no value changes.
func (f *KYAMLFormatter) ended(text []byte) []byte {
	if !f.crlf {
		return text
	}

	return bytes.ReplaceAll(text, []byte("\n"), []byte("\r\n"))
}
