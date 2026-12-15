// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package upgrade

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExtractSchematicAndVersion(t *testing.T) {
	schematic := strings.Repeat("0123456789abcdef", 4)
	digest := "@sha256:" + strings.Repeat("a", 64)

	for _, tt := range []struct {
		name, image, schematic, version string
		wantErr                         bool
	}{
		{name: "factory image", image: "factory.talos.dev/metal-installer/" + schematic + ":v1.14.1", schematic: schematic, version: "1.14.1"},
		{name: "factory image with digest", image: "factory.talos.dev/metal-installer/" + schematic + ":v1.14.1" + digest, schematic: schematic, version: "1.14.1"},
		{name: "pre-release", image: "factory.talos.dev/metal-installer/" + schematic + ":v1.15.0-rc.0", schematic: schematic, version: "1.15.0-rc.0"},
		{name: "registry with port", image: "localhost:5000/metal-installer/" + schematic + ":1.14.1", schematic: schematic, version: "1.14.1"},
		{name: "custom image", image: "ghcr.io/acme/talos-installer:v1.13.10", version: "1.13.10"},
		{name: "custom image with digest", image: "ghcr.io/acme/installer:v1.13.10" + digest, version: "1.13.10"},
		{name: "no tag", image: "localhost:5000/installer", wantErr: true},
		{name: "digest without tag", image: "ghcr.io/acme/installer" + digest, wantErr: true},
		{name: "empty", wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			schematic, version, err := extractSchematicAndVersion(tt.image)
			require.Equal(t, tt.wantErr, err != nil, "error: %v", err)
			require.Equal(t, tt.schematic, schematic)
			require.Equal(t, tt.version, version)
		})
	}
}

func TestNeedsUpgrade(t *testing.T) {
	for _, tt := range []struct {
		name, schematic, version string
		want                     bool
	}{
		{name: "up to date", schematic: "abc", version: "1.14.1"},
		{name: "other version", schematic: "abc", version: "1.14.2", want: true},
		{name: "other schematic", schematic: "def", version: "1.14.1", want: true},
		{name: "custom image, same version", version: "1.14.1"},
		{name: "custom image, other version", version: "1.14.2", want: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, needsUpgrade("abc", "1.14.1", tt.schematic, tt.version))
		})
	}
}
