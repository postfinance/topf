// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package redact

import (
	"slices"
	"strings"
	"testing"

	talosconfig "github.com/siderolabs/talos/pkg/machinery/config"
	"github.com/siderolabs/talos/pkg/machinery/config/configloader"
	"github.com/siderolabs/talos/pkg/machinery/config/container"
)

func parse(t *testing.T, content string) talosconfig.Provider {
	t.Helper()

	cfg, err := configloader.NewFromBytes([]byte(content))
	if err != nil {
		t.Fatal(err)
	}

	return cfg
}

func emptyConfig(t *testing.T) talosconfig.Provider {
	t.Helper()

	cfg, err := container.New()
	if err != nil {
		t.Fatal(err)
	}

	return cfg
}

func registry(user, password string) string {
	return "---\napiVersion: v1alpha1\nkind: RegistryAuthConfig\nname: r.example\nusername: " + user + "\npassword: " + password + "\n"
}

func extension(name, content string) string {
	return "---\napiVersion: v1alpha1\nkind: ExtensionServiceConfig\nname: " + name +
		"\nconfigFiles:\n  - mountPath: /etc/x\n    content: |\n      " + strings.ReplaceAll(content, "\n", "\n      ") + "\n"
}

func TestDiff(t *testing.T) {
	pathsFrom := func(content string) []string {
		paths, err := PathsFromComments([]byte(content))
		if err != nil {
			t.Fatal(err)
		}

		return paths
	}

	fieldPath := pathsFrom("kind: ExtensionServiceConfig\nname: tailscale\nconfigFiles:\n  - content: x # topf:redact\n")
	entryPath := pathsFrom("kind: ExtensionServiceConfig\nname: tailscale\nconfigFiles:\n  - {content: x} # topf:redact\n")

	tests := []struct {
		name     string
		old, new string
		paths    []string
		known    []string // registered secret values
		want     []string
		wantNot  []string
	}{
		{
			name: "field known to Talos", old: registry("u", "OLD"), new: registry("u", "NEW"),
			want:    []string{"-password: <redacted>\n", "+password: <redacted>\n"},
			wantNot: []string{"OLD", "NEW"},
		},
		{
			name: "unchanged secret", old: registry("a", "SAME"), new: registry("b", "SAME"),
			want:    []string{"-username: a\n", "+username: b\n", " password: <redacted>\n"},
			wantNot: []string{"SAME"},
		},
		{
			name: "marked field", old: extension("tailscale", "OLD\nx") + extension("other", "one"), new: extension("tailscale", "NEW\nx") + extension("other", "two"),
			paths:   fieldPath,
			want:    []string{"-    - content: <redacted>\n", "+    - content: <redacted>\n", "two"},
			wantNot: []string{"OLD", "NEW"},
		},
		{
			name: "marked list entry", old: extension("tailscale", "OLD"), new: extension("tailscale", "NEW"),
			paths:   entryPath,
			want:    []string{"-    - <redacted>\n", "+    - <redacted>\n"},
			wantNot: []string{"OLD", "NEW", "mountPath"},
		},
		{
			name: "known multi-line secret", old: extension("other", "x"), new: extension("other", "x") + extension("tailscale", "head\n{\n  \"key\": \"NEW\"\n}\ntail"),
			known:   []string{"{\n  \"key\": \"NEW\"\n}"},
			want:    []string{"head", "<redacted>", "tail"},
			wantNot: []string{"NEW"},
		},
		{
			name: "one known secret replaced with another", old: extension("tailscale", "user KEYA"), new: extension("tailscale", "user KEYB"),
			known:   []string{"KEYA", "KEYB"},
			want:    []string{"-        user <redacted>\n", "+        user <redacted>\n"},
			wantNot: []string{"KEYA", "KEYB"},
		},
		{
			name: "text around a known secret changed", old: extension("tailscale", "one KEYA"), new: extension("tailscale", "two KEYA"),
			known:   []string{"KEYA"},
			want:    []string{"one <redacted>\n", "two <redacted>\n"},
			wantNot: []string{"KEYA"},
		},
		{
			name: "empty secret", old: "machine:\n  type: worker\n  ca:\n    crt: Y3J0\n    key: a2V5\n", new: "machine:\n  type: worker\n  ca:\n    crt: Y3J0\n    key: \"\"\n",
			want: []string{"-        key: <redacted>\n", "+        key: \"\"\n"},
		},
		{
			name: "removed document", old: registry("u", "OLD") + extension("other", "x"), new: extension("other", "x"),
			want:    []string{"-password: <redacted>\n"},
			wantNot: []string{"OLD"},
		},
		{
			name: "secret volume with file names", old: extension("other", "x"),
			new:     extension("other", "x") + "---\napiVersion: v1alpha1\nkind: InlineDataVolumeConfig\nname: v\nsecret: true\nfiles:\n  SECRETNAME:\n    contents: NEW\n",
			want:    []string{"+files: <redacted>\n"},
			wantNot: []string{"NEW", "SECRETNAME"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := New()
			r.AddSecrets(tt.known, tt.paths)

			got, err := r.Diff(parse(t, tt.old), parse(t, tt.new))
			if err != nil {
				t.Fatal(err)
			}

			for _, s := range tt.want {
				if !strings.Contains(got, s) {
					t.Errorf("diff does not contain %q", s)
				}
			}

			for _, s := range tt.wantNot {
				if strings.Contains(got, s) {
					t.Errorf("diff contains %q", s)
				}
			}

			if t.Failed() {
				t.Log("\n" + got)
			}
		})
	}
}

func TestDiffWithoutCurrentConfig(t *testing.T) {
	got, err := New().Diff(emptyConfig(t), parse(t, registry("u", "NEW")))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(got, "+password: <redacted>\n") || strings.Contains(got, "NEW") {
		t.Errorf("unexpected diff:\n%s", got)
	}

	cfg := parse(t, registry("u", "x"))
	if got, err := New().Diff(cfg, cfg); err != nil || got != "" {
		t.Errorf("Diff() of equal configs = %q, %v", got, err)
	}
}

func TestDiffWithoutRedaction(t *testing.T) {
	var disabled *Redactor

	got, err := disabled.Diff(parse(t, registry("u", "OLD")), parse(t, registry("u", "NEW")))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(got, "-password: OLD\n") || !strings.Contains(got, "+password: NEW\n") {
		t.Errorf("unexpected diff:\n%s", got)
	}
}

func TestSecretPaths(t *testing.T) {
	cfg := parse(t, `version: v1alpha1
machine:
  type: worker
  token: abc
  ca:
    crt: Y3J0
    key: a2V5
`+registry("u", "p")+`---
apiVersion: v1alpha1
kind: SideroLinkConfig
apiUrl: https://siderolink.example/?jointoken=abc
`+extension("tailscale", "x"))

	got, err := New().secretPaths(cfg)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		":/machine/token",
		":/machine/ca/key", // []byte
		"RegistryAuthConfig:r.example/password",
		"SideroLinkConfig:/apiUrl", // the token is only a part of the value
	}

	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
