// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import "testing"

func TestGreeting(t *testing.T) {
	want := "Hello, Alice!"
	got := greeting("Alice")

	if got != want {
		t.Errorf("greeting(\"Alice\") = %q, want %q", got, want)
	}
}
