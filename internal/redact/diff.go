// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package redact

import (
	"encoding/base64"
	"slices"
	"strings"

	talosconfig "github.com/siderolabs/talos/pkg/machinery/config"
	"github.com/siderolabs/talos/pkg/machinery/config/encoder"
	"github.com/siderolabs/talos/pkg/machinery/textdiff"
)

// Diff returns the changes from oldCfg to newCfg as a unified diff with the secrets
// masked, or "" if there are none.
func (r *Redactor) Diff(oldCfg, newCfg talosconfig.Provider) (string, error) {
	paths, err := r.secretPaths(oldCfg, newCfg)
	if err != nil {
		return "", err
	}

	oldYAML, err := r.hashConfig(oldCfg, paths)
	if err != nil {
		return "", err
	}

	newYAML, err := r.hashConfig(newCfg, paths)
	if err != nil {
		return "", err
	}

	diff, err := textdiff.Diff(oldYAML, newYAML)

	return removeHashes(diff), err
}

func (r *Redactor) hashConfig(cfg talosconfig.Provider, paths []string) (string, error) {
	yamlBytes, err := cfg.EncodeBytes(encoder.WithComments(encoder.CommentsDisabled))
	if err != nil {
		return "", err
	}

	return r.hashSecrets(yamlBytes, paths)
}

// secretPaths returns the [yamlValue.path] of all registered fields, and of those that
// Talos redacts in cfgs.
func (r *Redactor) secretPaths(cfgs ...talosconfig.Provider) ([]string, error) {
	if r == nil {
		return nil, nil
	}

	r.mu.Lock()
	paths := slices.Clone(r.paths)
	r.mu.Unlock()

	// Talos has no list of its secret fields: redact with a marker and look for it
	const marker = "TOPFREDACTIONMARKER"

	for _, cfg := range cfgs {
		yamlBytes, err := cfg.RedactSecrets(marker).EncodeBytes()
		if err != nil {
			return nil, err
		}

		docs, err := parseYAML(yamlBytes)
		if err != nil {
			return nil, err
		}

		for _, v := range yamlValues(docs) {
			text := v.value.Value

			// a map with redacted keys is secret as a whole
			if parent, _, found := strings.Cut(v.path, "/"+marker); found {
				paths = append(paths, parent)
			} else if strings.Contains(text, marker) || text == base64.StdEncoding.EncodeToString([]byte(marker)) {
				paths = append(paths, v.path)
			}
		}
	}

	return paths, nil
}
