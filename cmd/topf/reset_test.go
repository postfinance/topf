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

func TestShutdownFlagRemoved(t *testing.T) {
	tests := []struct {
		name string
		args []string
		env  string
		want string
	}{
		{name: "shutdown", args: []string{"--shutdown"}, want: "use --reboot=false"},
		{name: "shutdown false", args: []string{"--shutdown=false"}, want: "use --reboot instead"},
		{name: "env true", env: "true", want: "use --reboot=false"},
		{name: "env false", env: "false", want: "use --reboot instead"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.env != "" {
				t.Setenv("TOPF_SHUTDOWN", tt.env)
			}

			cmd := &cli.Command{
				Name:   "reset",
				Flags:  newResetCmd().Flags,
				Action: func(context.Context, *cli.Command) error { return nil },
			}

			err := cmd.Run(context.Background(), append([]string{"reset"}, tt.args...))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want containing %q", err, tt.want)
			}
		})
	}
}

func TestResolveReboot(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		env     map[string]string
		isSet   bool
		reboot  bool
		wantErr bool
	}{
		{name: "default", isSet: false, reboot: true},
		{name: "explicit true", args: []string{"--reboot"}, isSet: true, reboot: true},
		{name: "explicit false", args: []string{"--reboot=false"}, isSet: true, reboot: false},
		{name: "env false", env: map[string]string{"TOPF_REBOOT": "false"}, isSet: true, reboot: false},
		{name: "default with wait", args: []string{"--wait-for-maintenance"}, isSet: false, reboot: true},
		{name: "false with wait", args: []string{"--reboot=false", "--wait-for-maintenance"}, isSet: true, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			var (
				isSet  bool
				reboot bool
				err    error
			)

			cmd := &cli.Command{
				Name:  "reset",
				Flags: newResetCmd().Flags,
				Action: func(_ context.Context, c *cli.Command) error {
					isSet = c.IsSet("reboot")
					reboot, err = resolveReboot(c)

					return nil
				},
			}

			if runErr := cmd.Run(context.Background(), append([]string{"reset"}, tt.args...)); runErr != nil {
				t.Fatalf("run: %v", runErr)
			}

			if isSet != tt.isSet {
				t.Fatalf("IsSet(reboot) = %v, want %v", isSet, tt.isSet)
			}

			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && reboot != tt.reboot {
				t.Fatalf("reboot = %v, want %v", reboot, tt.reboot)
			}
		})
	}
}
