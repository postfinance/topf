// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package redact

import (
	"strings"
	"sync"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestMaskYAMLValues(t *testing.T) {
	tests := []struct {
		name    string
		secrets []string
		in      string
		want    string
	}{
		{"no secrets", nil, "a text", "a text"},
		{"no match", []string{"secret"}, "a text", "a text"},
		{"empty secret", []string{"", "\n"}, "a\ntext", "|-\n    a\n    text"},
		{"newline at the end", []string{"secret\n"}, "a secret or c2VjcmV0", "a <redacted> or <redacted>"},
		{"several matches", []string{"foo", "bar"}, "foo, bar and foo", "<redacted>, <redacted> and <redacted>"},
		{"longest wins", []string{"foo", "foobar"}, "foobar foo", "<redacted> <redacted>"},
		{"partial match of the longest", []string{"foobar", "foo"}, "foobaz", "<redacted>baz"},
		{"marker is not masked again", []string{"foo", "redacted"}, "foo", "<redacted>"},
		{"multi-line", []string{"a\nb"}, "x a\nb y", "x <redacted> y"},
		{"base64", []string{"secret"}, "c2VjcmV0", "<redacted>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := New()
			r.AddSecrets(tt.secrets, nil)

			if got, err := r.MaskYAML(tt.in); err != nil || got != tt.want+"\n" {
				t.Errorf("MaskYAML() = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestMaskYAMLConcurrent(t *testing.T) {
	r := New()

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			r.AddSecrets([]string{"secret"}, []string{"a"})

			if got, err := r.MaskYAML("secret"); err != nil || got != "<redacted>\n" {
				t.Errorf("MaskYAML() = %q, %v", got, err)
			}
		})
	}

	wg.Wait()
}

func TestMaskYAML(t *testing.T) {
	data := map[string]any{
		"key":    "{\n  \"a\": \"b\"\n}\n", // multi-line, so indented in YAML
		"list":   []any{"x secret", 1, true, "1"},
		"long":   strings.Repeat("long line ", 20) + "end",
		"secret": map[string]any{"nested": "plain"},
	}

	r := New()
	r.AddSecrets([]string{"{\n  \"a\": \"b\"\n}\n", "secret"}, nil)

	got, err := r.MaskYAML(data)
	if err != nil {
		t.Fatal(err)
	}

	want := `key: <redacted>
list:
    - x <redacted>
    - 1
    - true
    - "1"
long: ` + strings.Repeat("long line ", 20) + `end
secret:
    nested: plain
`
	if got != want {
		t.Errorf("MaskYAML() =\n%s\nwant\n%s", got, want)
	}

	plain, err := yaml.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}

	var disabled *Redactor
	for name, r := range map[string]*Redactor{"disabled": disabled, "no secrets": New()} {
		if got, err := r.MaskYAML(data); err != nil || got != string(plain) {
			t.Errorf("%s: MaskYAML() = %q, %v, want %q", name, got, err, plain)
		}
	}
}
