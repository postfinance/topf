// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package vals

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func TestReferences(t *testing.T) {
	const ref = "ref+vault://secret/data/foo#/bar"

	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{"no refs", "foo: bar\nbaz: 1\n", nil},
		{"vault", "foo: " + ref, []string{ref}},
		{"sops", "foo: ref+sops://path/to/file#/key", []string{"ref+sops://path/to/file#/key"}},
		{"awsssm", "foo: ref+awsssm://my/param", []string{"ref+awsssm://my/param"}},
		{"secretref", "foo: secret" + ref, []string{"secret" + ref}},
		{"no provider", "foo: ref+noprovider", nil},
		{"in a map and list", "foo:\n  bar:\n    - " + ref, []string{ref}},
		{"in a map with a number as key", "foo:\n  1: " + ref, []string{ref}},
		{"as key", ref + ": foo", nil},
		{"in a later document", "# comment\n---\nfoo: bar\n---\n---\nfoo: " + ref, []string{ref}},
		{"several in a text", "foo: (" + ref + "+:" + ref + "+)", []string{ref + "+", ref + "+"}},
		{"in a reference", "foo: ref+file://" + ref + "+/x", []string{"ref+file://" + ref + "+/x"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			docs, err := parseYAML([]byte(tt.content))
			if err != nil {
				t.Fatal(err)
			}

			if got := references(docs); !slices.Equal(got, tt.want) {
				t.Errorf("references() = %q, want %q", got, tt.want)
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

	t.Run("ref inside of a text", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "user"), []byte("a:b"), 0o600); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(dir, "password"), []byte("s3cret"), 0o600); err != nil {
			t.Fatal(err)
		}

		content, secrets, err := EvalContent([]byte("url: https://ref+file://" + dir + "/user+:ref+file://" + dir + "/password+@host\n"))
		if err != nil {
			t.Fatal(err)
		}

		if want := "url: https://a:b:s3cret@host\n"; string(content) != want {
			t.Errorf("content = %q, want %q", content, want)
		}

		if want := []string{"a:b", "s3cret"}; !slices.Equal(secrets, want) {
			t.Errorf("secrets = %q, want %q", secrets, want)
		}
	})

	t.Run("ref to a map", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "creds.yaml")
		if err := os.WriteFile(file, []byte("creds:\n  password: s3cret\n  tokens: [t0ken]\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		_, secrets, err := EvalContent([]byte("a: ref+file://" + file + "#/creds\n"))
		if err != nil {
			t.Fatal(err)
		}

		if want := []string{"s3cret", "t0ken"}; !slices.Equal(secrets, want) {
			t.Errorf("secrets = %q, want %q", secrets, want)
		}
	})

	t.Run("generated secrets are only read once", func(t *testing.T) {
		var requests atomic.Int64

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprintf(w, `{"password": "s3cret-%d"}`, requests.Add(1))
		}))
		defer server.Close()

		ref := "ref+httpjson://" + server.Listener.Addr().String() + "/creds?insecure=true#/password"

		content, secrets, err := EvalContent([]byte("a: " + ref + "\n---\nb: x " + ref + "\n"))
		if err != nil {
			t.Fatal(err)
		}

		if want := "a: s3cret-1\n---\nb: x s3cret-1\n"; string(content) != want {
			t.Errorf("content = %q, want %q", content, want)
		}

		if want := []string{"s3cret-1", "s3cret-1"}; !slices.Equal(secrets, want) {
			t.Errorf("secrets = %q, want %q", secrets, want)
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
