#!/usr/bin/env bash
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

# Usage: load bashful, then call build_bashful from setup_file

export MSYS_NO_PATHCONV=1

build_bashful() {
	if [[ -z "${BASHFUL:-}" ]]; then
		export BASHFUL="$BATS_FILE_TMPDIR/bashful"
		go build -o "$BASHFUL" "$BATS_TEST_DIRNAME/.."
	fi
}

on_terminal() {
	if script --version 2>/dev/null | grep -q util-linux; then
		run timeout 10 script --quiet --return --command "$1" /dev/null
	elif command -v script >/dev/null; then
		run script -q /dev/null sh -c "$1"
	else
		skip "no script command here to lend a terminal"
	fi
}

symlink() {
	ln -s "$1" "$2"
	[[ -L "$2" ]] || skip "ln -s makes no symlink here"
}

lock() {
	chmod a-w "$1"
	if touch "$1/probe" 2>/dev/null; then
		rm "$1/probe"
		skip "chmod a-w does not lock a directory here"
	fi
}
