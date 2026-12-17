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

	"github.com/postfinance/topf/internal/yamlutils"
	"gopkg.in/yaml.v3"
)

// refPattern matches vals reference expressions like ref+vault://..., ref+sops://..., etc.
var refPattern = regexp.MustCompile(`^ref\+[a-zA-Z0-9]+://`)

// EvalContent evaluates vals references in YAML content with the vals binary.
// The content is either YAML with references as values, or a single reference to
// the whole content. It returns the evaluated content and a list of plaintext
// values that were resolved from vals references (for output redaction).
// Returns an error if the content contains vals references but the vals
// binary is not installed.
func EvalContent(content []byte) ([]byte, []string, error) {
	if !hasValsRefs(content) {
		return content, nil, nil
	}

	// vals eval ignores references outside of a map or list
	if ref, ok := singleRef(content); ok {
		evaluated, err := runVals(nil, "get", ref)
		if err != nil {
			return nil, nil, err
		}

		return evaluated, allStrings(evaluated), nil
	}

	evaluated, err := runVals(content, "eval", "-f", "-")
	if err != nil {
		return nil, nil, err
	}

	return evaluated, yamlutils.ExtractSecrets(content, evaluated, refPattern.MatchString), nil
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

// singleRef returns the vals reference if it is the only content.
func singleRef(content []byte) (string, bool) {
	dec := yaml.NewDecoder(bytes.NewReader(content))

	var doc, next any
	if err := dec.Decode(&doc); err != nil {
		return "", false
	}

	ref, ok := doc.(string)
	if !ok || !refPattern.MatchString(ref) {
		return "", false
	}

	return ref, errors.Is(dec.Decode(&next), io.EOF)
}

// allStrings returns all string values in YAML content.
func allStrings(content []byte) []string {
	return yamlutils.ExtractSecrets(content, content, func(string) bool { return true })
}

// hasValsRefs checks whether the content contains any vals reference patterns.
func hasValsRefs(content []byte) bool {
	dec := yaml.NewDecoder(bytes.NewReader(content))

	for {
		var doc any

		if err := dec.Decode(&doc); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			return false
		}

		if doc != nil && containsValsRef(doc) {
			return true
		}
	}

	return false
}

// containsValsRef recursively checks if a YAML structure contains any vals ref.
func containsValsRef(data any) bool {
	switch v := data.(type) {
	case map[string]any:
		for _, val := range v {
			if containsValsRef(val) {
				return true
			}
		}
	case []any:
		if slices.ContainsFunc(v, containsValsRef) {
			return true
		}
	case string:
		return refPattern.MatchString(v)
	}

	return false
}
