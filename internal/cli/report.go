// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"encoding/json"
	"io"

	"github.com/spf13/cobra"
)

type report struct {
	stdout    io.Writer
	stderr    io.Writer
	asJSON    bool
	terminal  bool
	records   int
	status    int
	explained string
}

type fix struct {
	File string `json:"file"`
	Fix  string `json:"fix"`
}

func newReport(cmd *cobra.Command) *report {
	return &report{
		stdout:   cmd.OutOrStdout(),
		stderr:   cmd.ErrOrStderr(),
		asJSON:   wantsJSON(cmd),
		terminal: isTerminal(cmd.OutOrStdout()),
	}
}

func (r *report) finding(text string, record any) {
	r.write(text, record)
	r.status = max(r.status, exitFound)
}

func (r *report) fixed(file string, outcome string) {
	r.write(file+": "+outcome, fix{File: file, Fix: outcome})
}

func (r *report) write(text string, record any) {
	if r.asJSON {
		line, _ := json.Marshal(record)
		emit(r.stdout, "%s%s", r.separator(), line)
	} else {
		emit(r.stdout, "%s\n", text)
	}
	r.records++
}

func (r *report) separator() string {
	if r.records == 0 {
		return "[\n"
	} else {
		return ",\n"
	}
}

func (r *report) because(why string) {
	if !r.asJSON && r.explained != why {
		emit(r.stderr, "%s\n", why)
	}
	r.explained = why
}

func (r *report) problem(p *problem) {
	p.print(r.stderr, r.asJSON)
	r.status = max(r.status, p.ExitCode)
}

func (r *report) close(empty string) error {
	switch {
	case r.asJSON && r.records == 0:
		emit(r.stdout, "[]\n")
	case r.asJSON:
		emit(r.stdout, "\n]\n")
	case r.terminal && r.records == 0 && r.status == 0 && empty != "":
		emit(r.stdout, "%s\n", empty)
	}
	return statusError(r.status)
}

func statusError(status int) error {
	if status == 0 {
		return nil
	} else {
		return exitStatus(status)
	}
}
