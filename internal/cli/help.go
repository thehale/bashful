// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"cmp"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	docsURL        = "https://github.com/thehale/bashful/blob/%s/README.md#%s"
	pathsParagraph = "With no path, or the path -, it reads the paths to check on stdin, one per line."
)

func printHelp(cmd *cobra.Command, _ []string) {
	printPage(cmd, cmd)
}

func printPage(cmd *cobra.Command, asked *cobra.Command) {
	page := newPage(subject(cmd))
	if wantsJSON(asked) {
		text, _ := json.MarshalIndent(page, "", "  ")
		emit(asked.OutOrStdout(), "%s\n", text)
	} else {
		emit(asked.OutOrStdout(), "%s", page)
	}
}

func subject(cmd *cobra.Command) *cobra.Command {
	if cmd.Annotations[helpOf] == parent {
		return cmd.Parent()
	} else {
		return cmd
	}
}

func newPage(cmd *cobra.Command) page {
	return page{
		Name:        cmd.CommandPath(),
		Summary:     cmd.Short,
		Usage:       usage(cmd),
		Description: description(cmd),
		Checks:      listed(cmd, checks),
		Commands:    listed(cmd, commands),
		Flags:       flags(cmd),
		Examples:    examples(cmd),
		ExitCodes:   exitCodes(cmd),
		Docs:        fmt.Sprintf(docsURL, readBuild().docsRef(), anchor(cmd)),
	}
}

func usage(cmd *cobra.Command) []entry {
	lines := []entry{{Name: parentPath(cmd) + cmd.Use}}
	for _, sub := range grouped(cmd, "") {
		lines = append(lines, entry{Name: cmd.CommandPath() + " " + sub.Use, Summary: sub.Short})
	}
	return lines
}

func parentPath(cmd *cobra.Command) string {
	if cmd.HasParent() {
		return cmd.Parent().CommandPath() + " "
	} else {
		return ""
	}
}

func description(cmd *cobra.Command) string {
	switch {
	case !hasPathOperands(cmd):
		return cmd.Long
	case cmd.Long == "":
		return pathsParagraph
	default:
		return cmd.Long + "\n\n" + pathsParagraph
	}
}

func hasPathOperands(cmd *cobra.Command) bool {
	return cmd.GroupID == checks || !cmd.HasParent()
}

func listed(cmd *cobra.Command, group string) []entry {
	var entries []entry
	for _, sub := range grouped(cmd, group) {
		entries = append(entries, entry{Name: sub.Name(), Summary: sub.Short})
	}
	return entries
}

func grouped(cmd *cobra.Command, group string) []*cobra.Command {
	var subs []*cobra.Command
	for _, sub := range cmd.Commands() {
		if (sub.IsAvailableCommand() || sub.Name() == "help") && sub.GroupID == group {
			subs = append(subs, sub)
		}
	}
	return subs
}

func flags(cmd *cobra.Command) []flag {
	var flags []flag
	collect := func(f *pflag.Flag) { flags = append(flags, flagOf(f)) }
	cmd.LocalFlags().VisitAll(collect)
	cmd.InheritedFlags().VisitAll(collect)
	return flags
}

func flagOf(f *pflag.Flag) flag {
	placeholder, summary := pflag.UnquoteUsage(f)
	return flag{Name: f.Name, Shorthand: f.Shorthand, Value: placeholder, Default: defaultOf(f), Summary: summary}
}

func defaultOf(f *pflag.Flag) string {
	if f.Value.Type() == "string" {
		return f.DefValue
	} else {
		return ""
	}
}

func examples(cmd *cobra.Command) []string {
	if cmd.Example == "" {
		return nil
	} else {
		return strings.Split(cmd.Example, "\n")
	}
}

func exitCodes(cmd *cobra.Command) []exitCode {
	if hasPathOperands(cmd) {
		return checkExitCodes(cmd)
	} else {
		return nil
	}
}

func checkExitCodes(cmd *cobra.Command) []exitCode {
	return []exitCode{
		{0, "it finds nothing" + whenFixing(cmd, ", or --fix fixes everything it finds")},
		{exitFound, "it finds something" + whenFixing(cmd, ", or --fix cannot write a file")},
		{exitUsage, "the command line is wrong, or it would read paths from a terminal"},
		{exitPrecondition, cmp.Or(cmd.Annotations[precondition], "it cannot read a file")},
	}
}

func whenFixing(cmd *cobra.Command, clause string) string {
	if cmd.Flags().Lookup("fix") == nil {
		return ""
	} else {
		return clause
	}
}

func anchor(cmd *cobra.Command) string {
	if cmd.GroupID == checks {
		return cmd.Name()
	} else {
		return "usage"
	}
}
