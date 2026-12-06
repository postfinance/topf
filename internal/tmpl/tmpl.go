// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

// Package tmpl renders Go templates for patches and schematics.
package tmpl

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"text/template"

	"github.com/go-sprout/sprout"
	"github.com/go-sprout/sprout/registry/checksum"
	"github.com/go-sprout/sprout/registry/conversion"
	"github.com/go-sprout/sprout/registry/encoding"
	"github.com/go-sprout/sprout/registry/env"
	"github.com/go-sprout/sprout/registry/filesystem"
	"github.com/go-sprout/sprout/registry/maps"
	"github.com/go-sprout/sprout/registry/network"
	"github.com/go-sprout/sprout/registry/numeric"
	"github.com/go-sprout/sprout/registry/random"
	"github.com/go-sprout/sprout/registry/reflect"
	"github.com/go-sprout/sprout/registry/regex"
	"github.com/go-sprout/sprout/registry/semver"
	"github.com/go-sprout/sprout/registry/slices"
	"github.com/go-sprout/sprout/registry/std"
	"github.com/go-sprout/sprout/registry/strings"
	"github.com/go-sprout/sprout/registry/time"
	"github.com/go-sprout/sprout/registry/uniqueid"
)

// ErrEncryptedTemplate is returned when a template source is SOPS-encrypted.
var ErrEncryptedTemplate = errors.New("SOPS-encrypted templates are not supported; use data in topf.yaml or a ref+sops:// reference")

// registries mirrors sprout's "all" group, but with the new regex registry
// instead of the deprecated regexp one. We could use all.RegistryGroup(), but
// switching to regex now avoids a second breaking change later. Once sprout
// v1.2 ships regex in "all", switch back to all.RegistryGroup().
func registries() []sprout.Registry {
	return []sprout.Registry{
		checksum.NewRegistry(),
		conversion.NewRegistry(),
		encoding.NewRegistry(),
		env.NewRegistry(),
		filesystem.NewRegistry(),
		maps.NewRegistry(),
		network.NewRegistry(),
		numeric.NewRegistry(),
		random.NewRegistry(),
		reflect.NewRegistry(),
		regex.NewRegistry(),
		semver.NewRegistry(),
		slices.NewRegistry(),
		std.NewRegistry(),
		strings.NewRegistry(),
		time.NewRegistry(),
		uniqueid.NewRegistry(),
	}
}

// Render executes src as a Go template with the sprout function library and
// the given context. Missing map keys and unknown fields are errors.
// name identifies the template in error messages, typically the file path.
func Render(name string, src []byte, data *Context) ([]byte, error) {
	if bytes.Contains(src, []byte("ENC[AES256_GCM,")) {
		return nil, fmt.Errorf("%s: %w", name, ErrEncryptedTemplate)
	}

	t, err := template.New(name).
		Funcs(sprout.New(
			sprout.WithLogger(slog.Default()),
			sprout.WithRegistries(registries()...),
		).Build()).
		Option("missingkey=error").
		Parse(string(src))
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
