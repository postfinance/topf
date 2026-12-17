// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/postfinance/topf/internal/topf"
	"github.com/urfave/cli/v3"
	"go.yaml.in/yaml/v4"
)

func newNodesCmd() *cli.Command {
	return &cli.Command{
		Name:   "nodes",
		Usage:  "list all nodes and their current state",
		Before: noPositionalArgs,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "output format (table, yaml)",
				Value:   "table",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			t := MustGetRuntime(ctx)

			nodes, err := t.FilteredNodes(ctx)
			if err != nil {
				return err
			}

			outputFormat := cmd.String("output")

			switch outputFormat {
			case "table":
				return renderNodesTable(t.Writer(), nodes)
			case "yaml":
				return renderNodesYAML(t.Writer(), nodes)
			default:
				return fmt.Errorf("unsupported output format: %s (supported: table, yaml)", outputFormat)
			}
		},
	}
}

func renderNodesTable(w io.Writer, nodes []*topf.Node) error {
	elipsis := func(s string) string {
		if len(s) > 8 {
			return s[:8] + "..."
		}

		return s
	}

	tw := table.NewWriter()
	tw.SetOutputMirror(w)
	tw.AppendHeader(table.Row{"Host", "IP", "Role", "Stage", "Ready", "Unmet Conditions", "Schematic", "Talos", "Error"})
	tw.SetColumnConfigs([]table.ColumnConfig{
		{Name: "Unmet Conditions", WidthMax: 30},
		{Name: "Error", WidthMax: 30},
	})

	for _, node := range nodes {
		host := node.Node.Host
		ip := node.Node.IP
		role := string(node.Node.Role)

		var ready string

		unmetConditions := ""

		schematic := elipsis(node.RunningSchematic())

		talosVersion := node.RunningVersion()
		errorMsg := ""

		stage := node.MachineStatus.Stage.String()
		if node.MachineStatus.Status.Ready {
			ready = "✓"
		} else {
			ready = "✗"
		}

		if len(node.MachineStatus.Status.UnmetConditions) > 0 {
			conditions := make([]string, len(node.MachineStatus.Status.UnmetConditions))
			for i, cond := range node.MachineStatus.Status.UnmetConditions {
				conditions[i] = cond.Name + ": " + cond.Reason
			}

			unmetConditions = strings.Join(conditions, "\n")
		}

		if node.Error != nil {
			errorMsg = node.Error.Error()
		}

		tw.AppendRow(table.Row{host, ip, role, stage, ready, unmetConditions, schematic, talosVersion, errorMsg})
	}

	tw.Render()

	return nil
}

func renderNodesYAML(w io.Writer, nodes []*topf.Node) error {
	yamlBytes, err := yaml.Marshal(nodes)
	if err != nil {
		return fmt.Errorf("failed to marshal nodes to YAML: %w", err)
	}

	fmt.Fprintln(w, string(yamlBytes))

	return nil
}
