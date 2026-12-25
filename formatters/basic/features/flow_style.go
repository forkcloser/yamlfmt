package features

import "github.com/forkcloser/yamlfmt/pkg/yaml"

// FlowStyle has every collection under the node written in flow style.
func FlowStyle(n yaml.Node) error {
	flowAll(&n)

	return nil
}

func flowAll(node *yaml.Node) {
	if node.Kind == yaml.SequenceNode || node.Kind == yaml.MappingNode {
		node.Style |= yaml.FlowStyle
	}

	for _, child := range node.Content {
		flowAll(child)
	}
}
