// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

// Package redact masks secrets in YAML and machine configs.
package redact

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"

	"go.yaml.in/yaml/v4"
)

// Redactor masks the secrets registered with AddSecrets. It is safe for concurrent
// use. A nil Redactor masks nothing.
type Redactor struct {
	mu     sync.Mutex
	values []string
	paths  []string // of secret fields
}

// New returns a Redactor without any secrets.
func New() *Redactor {
	return &Redactor{}
}

// AddSecrets registers secret values, which are also masked if base64-encoded, and
// the paths of secret fields, as returned by [PathsFromComments].
func (r *Redactor) AddSecrets(values, paths []string) {
	if r == nil {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.paths = append(r.paths, paths...)

	for _, value := range values {
		// often used without the newline at the end
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}

		for _, v := range []string{value, trimmed} {
			r.values = append(r.values, v, base64.StdEncoding.EncodeToString([]byte(v)))
		}
	}
}

// MaskYAML returns v as YAML with the secret values masked.
func (r *Redactor) MaskYAML(v any) (string, error) {
	yamlBytes, err := yaml.Marshal(v)
	if err != nil {
		return "", err
	}

	hashed, err := r.hashSecrets(yamlBytes, nil)

	return removeHashes(hashed), err
}

// hashSecrets returns yamlBytes with all registered values, and the fields with the
// given paths, replaced by their hashes.
func (r *Redactor) hashSecrets(yamlBytes []byte, paths []string) (string, error) {
	docs, err := parseYAML(yamlBytes)
	if err != nil {
		return "", err
	}

	known := r.valueReplacer()

	// the values point into docs, so replacing their text changes docs
	for _, v := range yamlValues(docs) {
		if slices.Contains(paths, v.path) && !v.empty() {
			// can be a mapping or list
			secret, err := yaml.Marshal(v.value)
			if err != nil {
				return "", err
			}

			setText(v.value, hash(string(secret)))
		} else {
			setText(v.value, known.Replace(v.value.Value))
		}
	}

	return formatYAML(docs)
}

func (r *Redactor) valueReplacer() *strings.Replacer {
	if r == nil {
		return strings.NewReplacer()
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// longest first: a secret can contain another one
	values := slices.SortedFunc(slices.Values(r.values), func(a, b string) int { return len(b) - len(a) })

	var oldnew []string
	for _, value := range values {
		oldnew = append(oldnew, value, hash(value))
	}

	return strings.NewReplacer(oldnew...)
}

// setText turns n into a text, even if it was a mapping or list.
func setText(n *yaml.Node, text string) {
	if text != n.Value { // keeps the type of unchanged nodes
		*n = yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: text}
	}
}

var hashPattern = regexp.MustCompile(`<redacted [0-9a-f]{64}>`)

// hash returns "<redacted HASH>". The hash makes a changed secret visible in a diff.
func hash(secret string) string {
	return fmt.Sprintf("<redacted %x>", sha256.Sum256([]byte(secret)))
}

func removeHashes(text string) string {
	return hashPattern.ReplaceAllString(text, "<redacted>")
}
