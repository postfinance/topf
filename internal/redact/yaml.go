// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package redact

import (
	"strings"

	"go.yaml.in/yaml/v4"
)

// yamlValue is any value in a YAML document, together with its path. For example:
//
//	path                                          value
//	VolumeConfig:EPHEMERAL                        the whole document
//	RegistryAuthConfig:ghcr.io/password           a text
//	ExtensionServiceConfig:tailscale/environment  a list
//	:/machine/files/[]                            a list entry
type yamlValue struct {
	// path is where value is located: <kind>:<name>/<field>/<field>..., with [] for any
	// entry of a list. Kind and name are empty if there are none, e.g. in v1alpha1.
	path     string
	value    *yaml.Node
	comments string // of value and its key
}

// yamlValues returns all values in all docs, with their paths and comments.
// The path of the root value is <kind>:<name> if present.
func yamlValues(docs []yaml.Node) []yamlValue {
	values := make([]yamlValue, 0, len(docs))

	for _, doc := range docs {
		var id struct{ Kind, Name string }

		_ = doc.Decode(&id) // stays empty if doc is not a mapping

		root := doc.Content[0]
		values = append(values, withChildren(yamlValue{id.Kind + ":" + id.Name, root, comments(root)})...)
	}

	return values
}

// withChildren returns v and all values inside of it.
func withChildren(v yamlValue) []yamlValue {
	values := []yamlValue{v}
	children := v.value.Content

	switch v.value.Kind {
	case yaml.MappingNode:
		for i := 0; i < len(children); i += 2 {
			key, child := children[i], children[i+1]
			values = append(values, withChildren(yamlValue{v.path + "/" + key.Value, child, comments(key) + comments(child)})...)
		}
	case yaml.SequenceNode:
		for _, child := range children {
			values = append(values, withChildren(yamlValue{v.path + "/[]", child, comments(child)})...)
		}
	default: // no children
	}

	return values
}

func (v yamlValue) empty() bool {
	return v.value.Value == "" && len(v.value.Content) == 0
}

func comments(n *yaml.Node) string {
	return n.HeadComment + "\n" + n.LineComment + "\n"
}

func parseYAML(yamlBytes []byte) ([]yaml.Node, error) {
	var docs []yaml.Node

	err := yaml.Load(yamlBytes, &docs, yaml.WithAllDocuments())

	return docs, err
}

func formatYAML(docs []yaml.Node) (string, error) {
	var parts []string

	for _, doc := range docs {
		yamlBytes, err := yaml.Marshal(&doc)
		if err != nil {
			return "", err
		}

		parts = append(parts, string(yamlBytes))
	}

	return strings.Join(parts, "---\n"), nil
}
