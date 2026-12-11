// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package shebang

import (
	"bytes"
	"strings"
)

func FirstLine(src []byte) string {
	first, _, _ := bytes.Cut(src, []byte("\n"))
	return string(first)
}

func IsWrong(src []byte, expected string) bool {
	shebang := FirstLine(src)
	return strings.HasPrefix(shebang, "#!") && shebang != expected
}

func Replace(src []byte, expected string) []byte {
	return append([]byte(expected), src[len(FirstLine(src)):]...)
}
