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
	for _, child := range node.Content {
		within := inside

		switch child.Kind {
		case yaml.SequenceNode:
			child.Style |= yaml.FlowStyle
			within = true
		case yaml.MappingNode:
			within = inside || child.Style&yaml.FlowStyle != 0
		case yaml.DocumentNode, yaml.ScalarNode, yaml.AliasNode:
		}

		flow(child, within)
	}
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
