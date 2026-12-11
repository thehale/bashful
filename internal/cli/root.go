// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

const (
	checks       = "checks"
	commands     = "commands"
	helpOf       = "help"
	parent       = "parent"
	precondition = "precondition"
	off          = false
)

func rootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "bashful <check> [<flag>...] [<path>...]",
		Short: "Simple tools for better bash.",
		Example: `bashful order script.sh
bashful shebang --fix *.sh
bashful help order`,
		Args:          cobra.ArbitraryArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE:          runRoot,
	}
	root.SuggestionsMinimumDistance = 2
	addFlags(root)
	addCommands(root)
	root.SetHelpFunc(printHelp)
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error { return misuse(err.Error(), helpHint(cmd)) })
	return root
}

func addFlags(root *cobra.Command) {
	root.Flags().Bool("version", off, "print the version")
	root.PersistentFlags().BoolP("help", "h", off, "print this help")
	root.PersistentFlags().Bool("json", off, "print findings, fixes and errors as JSON")
	root.PersistentFlags().Bool("no-color", off, "print no color, even at a terminal")
}

func addCommands(root *cobra.Command) {
	root.AddGroup(&cobra.Group{ID: checks, Title: "Checks:"}, &cobra.Group{ID: commands, Title: "Commands:"})
	root.AddCommand(orderCommand(), portableCommand(), shebangCommand(), versionCommand())
	addCompletion(root)
	root.SetHelpCommand(helpCommand())
	root.InitDefaultHelpCmd()
}

func addCompletion(root *cobra.Command) {
	root.SetCompletionCommandGroupID(commands)
	root.InitDefaultCompletionCmd()
	completion, _, _ := root.Find([]string{"completion"})
	completion.Short = "Print a script that completes bashful's commands in a shell."
	completion.Example = `source <(bashful completion bash)
bashful completion zsh >"${fpath[1]}/_bashful"
bashful completion powershell | Out-String | Invoke-Expression`
}

func runRoot(cmd *cobra.Command, args []string) error {
	version, _ := cmd.Flags().GetBool("version")
	switch {
	case version:
		return printVersion(cmd)
	case len(args) == 0:
		printHelp(cmd, args)
		return nil
	default:
		return unknownCheck(cmd, args[0])
	}
}

func unknownCheck(root *cobra.Command, name string) error {
	if suggestions := slices.DeleteFunc(root.SuggestionsFor(name), isCommand(root)); len(suggestions) > 0 {
		return misuse("no check named '"+name+"'; did you mean '"+suggestions[0]+"'?", "bashful --help")
	} else {
		return misuse("no check named '"+name+"'; the checks are "+strings.Join(checkNames(root), " "), "bashful --help")
	}
}

func isCommand(root *cobra.Command) func(name string) bool {
	return func(name string) bool {
		return !slices.Contains(checkNames(root), name)
	}
}

func checkNames(root *cobra.Command) []string {
	var names []string
	for _, cmd := range root.Commands() {
		if cmd.GroupID == checks {
			names = append(names, cmd.Name())
		}
	}
	return names
}

func helpCommand() *cobra.Command {
	return &cobra.Command{
		Use:         "help [<check>]",
		Short:       "Print the overview, or a check's usage.",
		Annotations: map[string]string{helpOf: parent},
		Args:        cobra.ArbitraryArgs,
		ValidArgsFunction: func(cmd *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
			return checkNames(cmd.Root()), cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			root := cmd.Root()
			switch len(args) {
			case 0:
				printPage(root, cmd)
				return nil
			case 1:
				return helpFor(cmd, args[0])
			default:
				return misuse("help takes one check", "bashful --help")
			}
		},
	}
}

func helpFor(help *cobra.Command, name string) error {
	root := help.Root()
	if target, rest, err := root.Find([]string{name}); err != nil || target == root || len(rest) > 0 {
		return unknownCheck(root, name)
	} else {
		printPage(target, help)
		return nil
	}
}
