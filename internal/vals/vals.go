// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

// Package vals provides utilities for evaluating vals references in YAML content
package vals

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// refPattern matches vals references like ref+vault://..., also inside of a text. It is
// the same as DefaultRefRegexp of vals.
var refPattern = regexp.MustCompile(`(secret)?ref\+[^+:]*://[^+\n ]+[^+\n ",]\+?`)

// EvalContent evaluates vals references in YAML content with the vals binary.
// The content is either YAML with references in its values, or a single reference
// to the whole content. It returns the evaluated content and a list of plaintext
// values that were resolved from vals references (for output redaction).
// Returns an error if the content contains vals references but the vals
// binary is not installed.
func EvalContent(content []byte) ([]byte, []string, error) {
	docs, err := parseYAML(content)
	if err != nil {
		return nil, nil, err
	}

	refs := references(docs)
	if len(refs) == 0 {
		return content, nil, nil
	}

	// vals eval ignores a reference to the whole content
	if len(docs.Content) == 1 && docs.Content[0].Kind == yaml.ScalarNode {
		evaluated, err := runVals(nil, "get", docs.Content[0].Value)
		if err != nil {
			return nil, nil, err
		}

		secrets, err := parseYAML(evaluated)
		if err != nil {
			return nil, nil, err
		}

		return evaluated, texts(secrets), nil
	}

	// Evaluate the references also on their own, to get their values. All in one YAML
	// document, as vals would read generated secrets again for each document.
	input, err := yaml.Marshal(map[string]any{"refs": refs, "docs": docs})
	if err != nil {
		return nil, nil, err
	}

	output, err := runVals(input, "eval", "-f", "-")
	if err != nil {
		return nil, nil, err
	}

	var evaluated struct{ Refs, Docs yaml.Node }
	if err := yaml.Unmarshal(output, &evaluated); err != nil {
		return nil, nil, err
	}

	content, err = formatYAML(&evaluated.Docs)
	if err != nil {
		return nil, nil, err
	}

	return content, texts(&evaluated.Refs), nil
}

// runVals runs the vals binary and returns its output. No output is an error,
// so that callers don't mistake an unresolved reference for an empty file.
func runVals(stdin []byte, args ...string) ([]byte, error) {
	valsPath, err := exec.LookPath("vals")
	if err != nil {
		return nil, fmt.Errorf("content contains vals references but vals binary not found in PATH: %w", err)
	}

	// #nosec G204 required as long as we don't inline vals evaluation
	cmd := exec.Command(valsPath, args...)

	cmd.Stdin = bytes.NewReader(stdin)

	var stdout, stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("vals evaluation failed: %s: %w", strings.TrimSpace(stderr.String()), err)
	}

	if len(bytes.TrimSpace(stdout.Bytes())) == 0 {
		return nil, errors.New("vals evaluation returned no content")
	}

	return stdout.Bytes(), nil
}

// references returns all vals references in n.
func references(n *yaml.Node) []string {
	var refs []string

	for _, text := range texts(n) {
		found := refPattern.FindAllString(text, -1)

		// a reference inside of a reference can only be evaluated as a whole
		if slices.ContainsFunc(found, func(ref string) bool { return strings.HasSuffix(ref, "ref+") }) {
			found = []string{text}
		}

		refs = append(refs, found...)
	}

	return refs
}

// texts returns all strings in n, except for keys.
func texts(n *yaml.Node) []string {
	if n.Kind == yaml.ScalarNode && n.ShortTag() == "!!str" {
		return []string{n.Value}
	}

	var found []string

	for i, child := range n.Content {
		if isKey := n.Kind == yaml.MappingNode && i%2 == 0; !isKey {
			found = append(found, texts(child)...)
		}
	}

	return found
}

// parseYAML returns a list of all documents that are not empty.
func parseYAML(content []byte) (*yaml.Node, error) {
	docs := &yaml.Node{Kind: yaml.SequenceNode}
	dec := yaml.NewDecoder(bytes.NewReader(content))

	for {
		var doc yaml.Node

		err := dec.Decode(&doc)
		if errors.Is(err, io.EOF) {
			return docs, nil
		}

		if err != nil {
			return nil, err
		}

		if doc.Content[0].ShortTag() != "!!null" {
			docs.Content = append(docs.Content, doc.Content[0])
		}
	}
}

func formatYAML(docs *yaml.Node) ([]byte, error) {
	var buf bytes.Buffer

	enc := yaml.NewEncoder(&buf)

	for _, doc := range docs.Content {
		if err := enc.Encode(doc); err != nil {
			return nil, err
		}
	}

	return buf.Bytes(), nil
}
