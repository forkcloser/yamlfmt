// Copyright 2025 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package features

import (
	"errors"
	"fmt"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

type SequenceStyle string

const (
	SequenceStyleBlock SequenceStyle = "block"
	SequenceStyleFlow  SequenceStyle = "flow"
)

var ErrUnrecognizedSequenceStyle = errors.New("unrecognized sequence style")

func FeatureForceSequenceStyle(style SequenceStyle) (YAMLFeatureFunc, error) {
	switch style {
	case SequenceStyleFlow:
		return func(n yaml.Node) error {
			flow(&n, false)

			return nil
		}, nil
	case SequenceStyleBlock:
		return func(n yaml.Node) error {
			block(&n)

			return nil
		}, nil
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnrecognizedSequenceStyle, style)
	}
}

// flow has every sequence under the node written in flow style. Style is a
// set of bits: the flow one is the only one that is this option's. Whatever
// is inside such a sequence is written in flow style too: inside says the
// node is.
func flow(node *yaml.Node, inside bool) {
	for i, child := range node.Content {
		within := inside

		var key *yaml.Node
		if node.Kind == yaml.MappingNode && i%2 == 1 {
			key = node.Content[i-1]
		}

		switch child.Kind {
		case yaml.SequenceNode:
			if child.Style&yaml.FlowStyle == 0 {
				liftPropertiesComment(child, key)
			}

			child.Style |= yaml.FlowStyle
			within = true
		case yaml.MappingNode:
			if inside && child.Style&yaml.FlowStyle == 0 {
				liftPropertiesComment(child, key)
			}

			within = inside || child.Style&yaml.FlowStyle != 0
		case yaml.DocumentNode, yaml.ScalarNode, yaml.AliasNode:
		}

		flow(child, within)
	}
}

// liftPropertiesComment moves the line comment of a block collection that
// opens with an anchor or a tag off the collection. It was read on that
// line, before the entries; in flow style a collection's line comment
// follows its closing bracket, after them. On the line of a key that has
// no comment it becomes the key's, which is written there; anywhere else it
// goes over the collection.
func liftPropertiesComment(node, key *yaml.Node) {
	if node.LineComment == "" || len(node.Content) == 0 {
		return
	}

	plain := "!!map"
	if node.Kind == yaml.SequenceNode {
		plain = "!!seq"
	}

	tagged := node.Tag != "" && (node.Style&yaml.TaggedStyle != 0 || node.ShortTag() != plain)
	if node.Anchor == "" && !tagged {
		return
	}

	comment := node.LineComment
	node.LineComment = ""

	if key != nil && key.Kind == yaml.ScalarNode && key.LineComment == "" && node.HeadComment == "" {
		key.LineComment = comment

		return
	}

	if node.HeadComment != "" {
		node.HeadComment += "\n"
	}

	node.HeadComment += comment
}

// block has every sequence under the node written in block style, and
// reports whether the node holds one with an item. Whatever is inside a
// flow mapping is written in flow style, so a mapping that holds such a
// sequence is written in block style too. A sequence with no item has one
// spelling, [], and a mapping is not rewritten for it.
func block(node *yaml.Node) bool {
	holds := false

	for _, c := range node.Content {
		if block(c) {
			holds = true
		}
	}

	switch node.Kind {
	case yaml.SequenceNode:
		node.Style &^= yaml.FlowStyle
		holds = holds || len(node.Content) > 0
	case yaml.MappingNode:
		if holds {
			node.Style &^= yaml.FlowStyle
		}
	case yaml.DocumentNode, yaml.ScalarNode, yaml.AliasNode:
	}

	return holds
}
