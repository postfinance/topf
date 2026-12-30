// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

// Package progress shows the progress of a node, either in the terminal with
// talos' console reporter or as log messages.
package progress

import (
	"context"
	"log/slog"

	"github.com/siderolabs/talos/cmd/talosctl/pkg/talos/safeout"
	"github.com/siderolabs/talos/pkg/reporter"
)

// Progress shows the progress of one node.
type Progress struct {
	logger   *slog.Logger
	reporter *reporter.Reporter
	host     string
}

// New builds a Progress for one node. It logs if rep is nil.
func New(logger *slog.Logger, rep *reporter.Reporter, host string) Progress {
	return Progress{logger: logger, reporter: rep, host: host}
}

// Running shows what is being done. In the terminal, the next message replaces
// it, so nothing else may write to the terminal until then.
func (p Progress) Running(msg string) {
	p.report(slog.LevelDebug, reporter.StatusRunning, msg)
}

// Info shows a message that stays visible.
func (p Progress) Info(msg string) {
	p.report(slog.LevelInfo, reporter.StatusSkip, msg)
}

// Warn shows a warning.
func (p Progress) Warn(msg string) {
	p.report(slog.LevelWarn, reporter.StatusSkip, msg)
}

// Done shows that something was completed.
func (p Progress) Done(msg string) {
	p.report(slog.LevelInfo, reporter.StatusSucceeded, msg)
}

// Fail shows that something failed. The error still has to be returned. In the
// terminal, the next message replaces it, so report a failure only once.
func (p Progress) Fail(msg string) {
	p.report(slog.LevelError, reporter.StatusError, msg)
}

func (p Progress) report(level slog.Level, status reporter.Status, msg string) {
	if p.reporter == nil {
		p.logger.Log(context.Background(), level, "progress", "message", msg)

		return
	}

	if level == slog.LevelWarn {
		msg = "warning: " + msg
	}

	p.reporter.Report(reporter.Update{Message: p.host + ": " + msg, Status: status})
}

// NewReporter returns nil when plain output was requested or upgrades run in
// parallel, since the reporter renders a single status line. Debug messages
// would garble that line, so it also returns nil if logger logs them.
func NewReporter(logger *slog.Logger, mode reporter.OutputMode, concurrency int) *reporter.Reporter {
	rep := reporter.New(
		reporter.WithOutputMode(mode),
		reporter.WithLineFilter(safeout.String),
	)

	if !rep.IsColorized() || concurrency > 1 || logger.Enabled(context.Background(), slog.LevelDebug) {
		return nil
	}

	return rep
}
