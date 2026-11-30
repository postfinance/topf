// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/urfave/cli/v3"
)

func TestFullFlagRemoved(t *testing.T) {
	tests := []struct {
		name string
		args []string
		env  string
		want string
	}{
		{name: "full", args: []string{"--full"}, want: "is the default"},
		{name: "full true", args: []string{"--full=true"}, want: "is the default"},
		{name: "full false", args: []string{"--full=false"}, want: "--system-labels-to-wipe STATE,EPHEMERAL"},
		{name: "env true", env: "true", want: "is the default"},
		{name: "env false", env: "false", want: "--system-labels-to-wipe STATE,EPHEMERAL"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.env != "" {
				t.Setenv("TOPF_FULL", tt.env)
			}

			called := false
			cmd := &cli.Command{
				Name:  "reset",
				Flags: newResetCmd().Flags,
				Action: func(context.Context, *cli.Command) error {
					called = true
					return nil
				},
			}

			err := cmd.Run(context.Background(), append([]string{"reset"}, tt.args...))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want containing %q", err, tt.want)
			}

			if called {
				t.Fatal("action must not run when --full is set")
			}
		})
	}
}

func TestWipeModeValidation(t *testing.T) {
	cmd := &cli.Command{
		Name:   "reset",
		Flags:  newResetCmd().Flags,
		Action: func(context.Context, *cli.Command) error { return nil },
	}

	if err := cmd.Run(context.Background(), []string{"reset", "--wipe-mode", "user-disk"}); err == nil {
		t.Fatal("expected error for invalid wipe mode")
	}

	for _, invalid := range []string{"USER_DISKS", "user_disks", "User-Disks"} {
		if err := cmd.Run(context.Background(), []string{"reset", "--wipe-mode", invalid}); err == nil {
			t.Fatalf("expected error for wipe mode %q", invalid)
		}
	}

	for _, valid := range []string{"all", "system-disk", "user-disks"} {
		if err := cmd.Run(context.Background(), []string{"reset", "--wipe-mode", valid}); err != nil {
			t.Fatalf("unexpected error for %q: %v", valid, err)
		}
	}
}

func TestSystemLabelsCommaSeparated(t *testing.T) {
	var labels []string

	cmd := &cli.Command{
		Name:  "reset",
		Flags: newResetCmd().Flags,
		Action: func(_ context.Context, c *cli.Command) error {
			labels = c.StringSlice("system-labels-to-wipe")
			return nil
		},
	}

	if err := cmd.Run(context.Background(), []string{"reset", "--system-labels-to-wipe", "STATE,EPHEMERAL"}); err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(labels, []string{"STATE", "EPHEMERAL"}) {
		t.Fatalf("labels = %v", labels)
	}
}
