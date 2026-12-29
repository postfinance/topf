// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package redact

import (
	"slices"
	"strings"
	"testing"
)

func TestPathsFromComments(t *testing.T) {
	const doc = "kind: ExtensionServiceConfig\nname: tailscale\n"

	tests := []struct {
		name, content string
		want          []string
	}{
		{"no marker", doc + "a: x # just a comment\n", nil},
		{"end of line", doc + "a: x # topf:redact\nb: y\n", []string{"ExtensionServiceConfig:tailscale/a"}},
		{"with explanation", doc + "a: x # topf:redact contains a token\n", []string{"ExtensionServiceConfig:tailscale/a"}},
		{"line above", doc + "# topf:redact\na: x\nb: y\n", []string{"ExtensionServiceConfig:tailscale/a"}},
		{"line above nested", doc + "a:\n  # topf:redact\n  b: x\n", []string{"ExtensionServiceConfig:tailscale/a/b"}},
		{"block scalar", doc + "a: | # topf:redact\n  x\n  y\n", []string{"ExtensionServiceConfig:tailscale/a"}},
		{"whole mapping", doc + "a: # topf:redact\n  b: x\n", []string{"ExtensionServiceConfig:tailscale/a"}},
		{"list entry", doc + "env:\n  - A=x # topf:redact\n  - B=y\n", []string{"ExtensionServiceConfig:tailscale/env/[]"}},
		{"field in list", doc + "files:\n  - path: /x\n    content: x # topf:redact\n", []string{"ExtensionServiceConfig:tailscale/files/[]/content"}},
		{"first field in list", doc + "files:\n  - content: | # topf:redact\n      x\n    path: /x\n", []string{"ExtensionServiceConfig:tailscale/files/[]/content"}},
		{"above list entry", doc + "files:\n  # topf:redact\n  - content: x\n    path: /x\n", []string{"ExtensionServiceConfig:tailscale/files/[]"}},
		{"v1alpha1", "machine:\n  token: x # topf:redact\n", []string{":/machine/token"}},
		{"second document", doc + "---\nkind: Other\na: x # topf:redact\n", []string{"Other:/a"}},
		{"last line", doc + "a: x\nb: y # topf:redact", []string{"ExtensionServiceConfig:tailscale/b"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := PathsFromComments([]byte(tt.content))
			if err != nil {
				t.Fatal(err)
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// TestPathsFromCommentsErrors checks that comments without effect are rejected.
func TestPathsFromCommentsErrors(t *testing.T) {
	for name, content := range map[string]string{
		"end of file":          "a: x\nb: y\n\n# topf:redact\n",
		"separated from field": "a: x\n# topf:redact\n\nb: y\n",
		"top of file":          "# topf:redact\n\na: x\n",
		"inside of a text":     "a: |\n  # topf:redact\n  x\n",
	} {
		t.Run(name, func(t *testing.T) {
			got, err := PathsFromComments([]byte(content))
			if err == nil || !strings.Contains(err.Error(), "topf:redact") {
				t.Errorf("got %v, %v, want an error", got, err)
			}
		})
	}
}
