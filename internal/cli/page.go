// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"fmt"
	"strings"
)

type page struct {
	Name        string     `json:"name"`
	Summary     string     `json:"summary"`
	Usage       []entry    `json:"usage"`
	Description string     `json:"description,omitempty"`
	Checks      []entry    `json:"checks,omitempty"`
	Commands    []entry    `json:"commands,omitempty"`
	Flags       []flag     `json:"flags"`
	Examples    []string   `json:"examples,omitempty"`
	ExitCodes   []exitCode `json:"exit_codes,omitempty"`
	Docs        string     `json:"docs"`
}

type entry struct {
	Name    string `json:"name"`
	Summary string `json:"summary"`
}

type flag struct {
	Name      string `json:"name"`
	Shorthand string `json:"shorthand,omitempty"`
	Value     string `json:"value,omitempty"`
	Default   string `json:"default,omitempty"`
	Summary   string `json:"summary"`
}

type exitCode struct {
	Code    int    `json:"code"`
	Meaning string `json:"meaning"`
}

func (p page) String() string {
	var out strings.Builder
	p.printIntroduction(&out)
	p.printLists(&out)
	p.printReferences(&out)
	return out.String()
}

func (p page) printIntroduction(out *strings.Builder) {
	fmt.Fprintf(out, "%s\n\n", p.Summary)
	printEntries(out, "Usage: ", "    # ", p.Usage)
	printDescription(out, p.Description)
}

func (p page) printLists(out *strings.Builder) {
	printSection(out, "Checks:", p.Checks)
	printSection(out, "Commands:", p.Commands)
	printSection(out, "Flags:", flagEntries(p.Flags))
}

func (p page) printReferences(out *strings.Builder) {
	printExamples(out, p.Examples)
	printExitCodes(out, p.ExitCodes)
	fmt.Fprintf(out, "\nDocs: %s\n", p.Docs)
}

func printEntries(out *strings.Builder, lead string, between string, entries []entry) {
	width := 0
	for _, e := range entries {
		width = max(width, len(e.Name))
	}
	for _, e := range entries {
		fmt.Fprintf(out, "%s%s\n", lead, e.aligned(width, between))
		lead = strings.Repeat(" ", len(lead))
	}
}

func (e entry) aligned(width int, between string) string {
	if e.Summary == "" {
		return e.Name
	} else {
		return fmt.Sprintf("%-*s%s%s", width, e.Name, between, e.Summary)
	}
}

func printDescription(out *strings.Builder, description string) {
	if description != "" {
		fmt.Fprintf(out, "\n%s\n", description)
	}
}

func printSection(out *strings.Builder, title string, entries []entry) {
	if len(entries) > 0 {
		fmt.Fprintf(out, "\n%s\n", title)
		printEntries(out, "  ", "  ", entries)
	}
}

func flagEntries(flags []flag) []entry {
	var entries []entry
	for _, f := range flags {
		entries = append(entries, entry{Name: f.spelling(), Summary: f.help()})
	}
	return entries
}

func (f flag) spelling() string {
	shorthand := "    "
	if f.Shorthand != "" {
		shorthand = "-" + f.Shorthand + ", "
	}
	placeholder := ""
	if f.Value != "" {
		placeholder = " <" + f.Value + ">"
	}
	return shorthand + "--" + f.Name + placeholder
}

func (f flag) help() string {
	if f.Default == "" {
		return f.Summary
	} else {
		return fmt.Sprintf("%s (default %q)", f.Summary, f.Default)
	}
}

func printExamples(out *strings.Builder, examples []string) {
	if len(examples) > 0 {
		fmt.Fprintf(out, "\nExamples:\n")
		for _, example := range examples {
			fmt.Fprintf(out, "  %s\n", example)
		}
	}
}

func printExitCodes(out *strings.Builder, codes []exitCode) {
	if len(codes) > 0 {
		fmt.Fprintf(out, "\nExits:\n")
		for _, code := range codes {
			fmt.Fprintf(out, "  %d  %s\n", code.Code, code.Meaning)
		}
	}
}
