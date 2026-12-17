// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package vals

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestHasValsRefs(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{
			name:    "no refs",
			content: "foo: bar\nbaz: qux\n",
			want:    false,
		},
		{
			name:    "has vault ref",
			content: "foo: ref+vault://secret/data/foo#/bar\n",
			want:    true,
		},
		{
			name:    "has sops ref",
			content: "foo: ref+sops://path/to/file#/key\n",
			want:    true,
		},
		{
			name:    "has awsssm ref",
			content: "foo: ref+awsssm://my/param\n",
			want:    true,
		},
		{
			name:    "ref in nested map",
			content: "nested:\n  deep: ref+vault://secret/data/foo#/bar\n",
			want:    true,
		},
		{
			name:    "ref in list",
			content: "items:\n  - ref+vault://secret/data/foo#/bar\n",
			want:    true,
		},
		{
			name:    "plain string with ref not at start",
			content: "foo: something ref+vault://secret/data/foo#/bar more\n",
			want:    false,
		},
		{
			name:    "string starting with ref but no provider",
			content: "foo: ref+noprovider\n",
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hasValsRefs([]byte(tt.content))
			if got != tt.want {
				t.Errorf("hasValsRefs() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSingleRef(t *testing.T) {
	const ref = "ref+vault://secret/data/foo#/bar"

	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{"only a ref", ref, true},
		{"quoted with comment", "# comment\n\"" + ref + "\"\n", true},
		{"ref in map", "foo: " + ref, false},
		{"ref in list", "- " + ref, false},
		{"several documents", ref + "\n---\nfoo: bar\n", false},
		{"plain string", "foo", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := singleRef([]byte(tt.content))
			if ok != tt.want {
				t.Fatalf("singleRef() ok = %v, want %v", ok, tt.want)
			}

			if ok && got != ref {
				t.Errorf("singleRef() = %q, want %q", got, ref)
			}
		})
	}
}

func TestEvalContent(t *testing.T) {
	t.Run("no vals refs returns content unchanged", func(t *testing.T) {
		input := []byte("foo: bar\nbaz: 42\n")
		gotContent, secrets, err := EvalContent(input)
		if err != nil {
			t.Fatal(err)
		}
		if string(gotContent) != string(input) {
			t.Errorf("content should be unchanged when no refs present")
		}
		if len(secrets) != 0 {
			t.Errorf("expected no secrets, got %v", secrets)
		}
	})

	t.Run("echo provider resolves refs", func(t *testing.T) {
		dir := t.TempDir()

		secretFile := filepath.Join(dir, "mysecret")
		if err := os.WriteFile(secretFile, []byte("plaintext-value"), 0o644); err != nil {
			t.Fatal(err)
		}

		input := []byte(fmt.Sprintf("foo: ref+file://%s\nbar: plain-value\n", secretFile))
		content, secrets, err := EvalContent(input)
		if err != nil {
			t.Fatal(err)
		}

		contentStr := string(content)
		if !strings.Contains(contentStr, "plaintext-value") {
			t.Errorf("vals-evaluated content missing resolved secret, got: %s", contentStr)
		}
		if !strings.Contains(contentStr, "plain-value") {
			t.Errorf("vals-evaluated content missing plain value, got: %s", contentStr)
		}

		if len(secrets) != 1 {
			t.Fatalf("expected 1 secret, got %d: %v", len(secrets), secrets)
		}
		if secrets[0] != "plaintext-value" {
			t.Errorf("secret = %q, want %q", secrets[0], "plaintext-value")
		}
	})

	t.Run("nested vals refs", func(t *testing.T) {
		dir := t.TempDir()

		secretFile := filepath.Join(dir, "nestedsecret")
		if err := os.WriteFile(secretFile, []byte("deep-secret"), 0o644); err != nil {
			t.Fatal(err)
		}

		input := []byte(fmt.Sprintf("level1:\n  level2: ref+file://%s\n", secretFile))
		_, secrets, err := EvalContent(input)
		if err != nil {
			t.Fatal(err)
		}

		if len(secrets) != 1 {
			t.Fatalf("expected 1 secret, got %d: %v", len(secrets), secrets)
		}
		if secrets[0] != "deep-secret" {
			t.Errorf("secret = %q, want %q", secrets[0], "deep-secret")
		}
	})

	t.Run("top-level list", func(t *testing.T) {
		dir := t.TempDir()

		secretFile := filepath.Join(dir, "listsecret")
		if err := os.WriteFile(secretFile, []byte("list-secret"), 0o644); err != nil {
			t.Fatal(err)
		}

		input := []byte(fmt.Sprintf("- host: n1\n  data:\n    token: ref+file://%s\n", secretFile))
		content, secrets, err := EvalContent(input)
		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(string(content), "token: list-secret") {
			t.Errorf("list content not resolved, got: %s", content)
		}

		if len(secrets) != 1 || secrets[0] != "list-secret" {
			t.Errorf("secrets = %v, want [list-secret]", secrets)
		}
	})

	t.Run("single ref is replaced by the whole content", func(t *testing.T) {
		secretFile := filepath.Join(t.TempDir(), "bundle")
		if err := os.WriteFile(secretFile, []byte("foo: secret-1\nbar:\n  baz: secret-2\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		content, secrets, err := EvalContent([]byte("# comment\nref+file://" + secretFile + "\n"))
		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(string(content), "baz: secret-2") {
			t.Errorf("content not resolved, got: %s", content)
		}

		slices.Sort(secrets)

		if !slices.Equal(secrets, []string{"secret-1", "secret-2"}) {
			t.Errorf("secrets = %v, want [secret-1 secret-2]", secrets)
		}
	})

	t.Run("missing secret is an error", func(t *testing.T) {
		if _, _, err := EvalContent([]byte("ref+file://" + filepath.Join(t.TempDir(), "missing"))); err == nil {
			t.Fatal("expected error for missing secret")
		}
	})

	t.Run("empty result is an error", func(t *testing.T) {
		secretFile := filepath.Join(t.TempDir(), "empty")
		if err := os.WriteFile(secretFile, nil, 0o600); err != nil {
			t.Fatal(err)
		}

		if _, _, err := EvalContent([]byte("ref+file://" + secretFile)); err == nil {
			t.Fatal("expected error for empty result")
		}
	})
}
