// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

//go:build !windows

package cli

func rendersEscapes(stream any) bool {
	return isTerminal(stream)
}
