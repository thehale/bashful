// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"encoding/json"
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/spf13/cobra"
)

type build struct {
	Version  string `json:"version"`
	Commit   string `json:"commit,omitempty"`
	Modified bool   `json:"modified"`
	Go       string `json:"go"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
}

func versionCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "version",
		Short:   "Print bashful's version.",
		GroupID: commands,
		Example: `bashful version
bashful version --json`,
		Args: noArguments("version takes no argument"),
		RunE: func(cmd *cobra.Command, _ []string) error { return printVersion(cmd) },
	}
}

func printVersion(cmd *cobra.Command) error {
	b := readBuild()
	if wantsJSON(cmd) {
		text, _ := json.Marshal(b)
		emit(cmd.OutOrStdout(), "%s\n", text)
	} else {
		emit(cmd.OutOrStdout(), "%s\n", b)
	}
	return nil
}

func readBuild() build {
	b := build{Version: "(devel)", Go: runtime.Version(), OS: runtime.GOOS, Arch: runtime.GOARCH}
	if binary, ok := debug.ReadBuildInfo(); ok {
		b.Version = binary.Main.Version
		for _, setting := range binary.Settings {
			switch setting.Key {
			case "vcs.revision":
				b.Commit = setting.Value
			case "vcs.modified":
				b.Modified = setting.Value == "true"
			}
		}
	}
	return b
}

func (b build) String() string {
	return fmt.Sprintf("bashful %s (%s/%s)", b.Version, b.OS, b.Arch)
}

func (b build) docsRef() string {
	if strings.HasPrefix(b.Version, "v") && !strings.ContainsAny(b.Version, "-+") {
		return b.Version
	} else {
		return "main"
	}
}
