// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package schematicids

import (
	"bytes"
	"context"
	"regexp"
	"testing"

	"github.com/postfinance/topf/internal/topf"
	"github.com/postfinance/topf/pkg/config"
)

type fakeTopf struct {
	topf.Topf

	cfg    *config.TopfConfig
	filter *regexp.Regexp
}

func (f fakeTopf) Config() *config.TopfConfig { return f.cfg }

func (f fakeTopf) MatchesNodesFilter(host string) bool { return f.filter.MatchString(host) }

func (f fakeTopf) ResolveSchematic(_ context.Context, node *config.Node) (string, error) {
	return node.SchematicID, nil
}

func TestExecuteHonorsNodesFilter(t *testing.T) {
	cfg := &config.TopfConfig{Nodes: []config.Node{
		{Host: "cp-1", SchematicID: "b"},
		{Host: "gpu-1", SchematicID: "a"},
		{Host: "gpu-2", SchematicID: "a"},
	}}

	tests := []struct {
		filter string
		want   string
	}{
		{filter: ".*", want: "a\nb\n"},
		{filter: "^gpu-", want: "a\n"},
		{filter: "^none$", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.filter, func(t *testing.T) {
			var out bytes.Buffer

			err := Execute(context.Background(), fakeTopf{cfg: cfg, filter: regexp.MustCompile(tt.filter)}, &out)
			if err != nil {
				t.Fatal(err)
			}

			if out.String() != tt.want {
				t.Errorf("got %q, want %q", out.String(), tt.want)
			}
		})
	}
}
