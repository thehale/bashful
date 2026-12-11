// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package shebang

import "testing"

const bash = "#!/usr/bin/env bash"

func TestWrong(t *testing.T) {
	cases := map[string]bool{
		"#!/bin/sh\necho": true,
		"#!/bin/sh":       true,
		bash + "\r\necho": true,
		bash + "\r":       true,
		bash:              false,
		"echo\n":          false,
		"":                false,
	}
	for src, want := range cases {
		if got := IsWrong([]byte(src), bash); got != want {
			t.Errorf("IsWrong(%q) = %v, want %v", src, got, want)
		}
	}
}

func TestReplaceKeepsEverythingAfterTheShebang(t *testing.T) {
	cases := map[string]string{
		"#!/bin/sh\necho\n\n":   bash + "\necho\n\n",
		"#!/bin/sh":             bash,
		bash + "\r":             bash,
		"#!/bin/sh\r\necho\r\n": bash + "\necho\r\n",
		bash + "\r\necho\r\n":   bash + "\necho\r\n",
	}
	for src, want := range cases {
		if got := string(Replace([]byte(src), bash)); got != want {
			t.Errorf("Replace(%q) = %q, want %q", src, got, want)
		}
	}
}
