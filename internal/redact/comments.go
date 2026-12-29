// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package redact

import (
	"errors"
	"regexp"
)

var commentPattern = regexp.MustCompile(`#\s*topf:redact\b`)

// PathsFromComments returns the [yamlValue.path] of all fields that have a
// "# topf:redact" comment at the end of their line or on the line above.
func PathsFromComments(yamlBytes []byte) ([]string, error) {
	want := len(commentPattern.FindAll(yamlBytes, -1))
	if want == 0 {
		return nil, nil
	}

	docs, err := parseYAML(yamlBytes)
	if err != nil {
		return nil, err
	}

	var paths []string

	for _, v := range yamlValues(docs) {
		for range commentPattern.FindAllString(v.comments, -1) {
			paths = append(paths, v.path)
		}
	}

	// a comment without a field has no effect, e.g. if it's followed by an empty line
	if len(paths) != want {
		return nil, errors.New(`misplaced "# topf:redact" comment`)
	}

	return paths, nil
}
