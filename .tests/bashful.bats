#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load bashful

setup_file() {
	build_bashful
}

setup() {
	PATH="$(dirname "$BASHFUL"):$PATH"
}

@test "prints usage on stdout for --help, listing every check" {
	run --separate-stderr bashful --help

	[ "$status" -eq 0 ]
	[ "$stderr" = '' ]
	[[ "$output" == *"Usage: bashful <check> [<flag>...] [<path>...]"* ]]
	[[ "$output" == *"  order     Find functions defined out of the order"* ]]
	[[ "$output" == *"  portable  Find spellings"* ]]
	[[ "$output" == *"  shebang   Find files whose shebang"* ]]
}

@test "-h, help and no check at all print the same usage as --help" {
	run bashful --help
	expected="$output"

	run bashful -h
	[ "$status" -eq 0 ]
	[ "$output" = "$expected" ]

	run bashful help
	[ "$status" -eq 0 ]
	[ "$output" = "$expected" ]

	run bashful
	[ "$status" -eq 0 ]
	[ "$output" = "$expected" ]
}

@test "help with a check prints that check's usage" {
	run bashful shebang --help
	expected="$output"

	run bashful help shebang
	[ "$status" -eq 0 ]
	[ "$output" = "$expected" ]
}

@test "exits 2 and names the checks when given one it does not have" {
	run --separate-stderr bashful spelling

	[ "$status" -eq 2 ]
	[ "$stderr" = "$(printf "bashful: no check named 'spelling'; the checks are order portable shebang\nRun 'bashful --help' for usage.")" ]
}

@test "exits 2 when help is given two checks" {
	run --separate-stderr bashful help order shebang

	[ "$status" -eq 2 ]
	[[ "$stderr" == "bashful: help takes one check"* ]]
}

@test "hands a check its arguments and passes on its exit status" {
	cd "${BATS_TEST_TMPDIR:?}"
	printf '#!/bin/sh\n' >wrong.sh

	run --separate-stderr bashful shebang --expect '#!/usr/bin/env bash' <<<"wrong.sh"

	[ "$status" -eq 1 ]
	[ "$output" = 'wrong.sh' ]
}

@test "exits 2 when asked for help on a check it does not have" {
	run --separate-stderr bashful help spelling

	[ "$status" -eq 2 ]
	[[ "$stderr" == "bashful: no check named 'spelling'"* ]]
}

@test "--version and version print the version on stdout" {
	run --separate-stderr bashful --version
	expected="$output"

	[ "$status" -eq 0 ]
	[[ "$output" == "bashful "* ]]
	run bashful version
	[ "$output" = "$expected" ]
}

@test "version --json prints the version as JSON" {
	run --separate-stderr bashful version --json

	[ "$status" -eq 0 ]
	[[ "$output" == '{"version":"'* ]]
}

@test "completion bash prints a script that completes bashful" {
	run --separate-stderr bashful completion bash

	[ "$status" -eq 0 ]
	[[ "$output" == *"__start_bashful"* ]]
}

@test "suggests the check a misspelled one is close to" {
	run --separate-stderr bashful shebnag

	[ "$status" -eq 2 ]
	[[ "$stderr" == "bashful: no check named 'shebnag'; did you mean 'shebang'?"* ]]
}

@test "help --json describes a check" {
	run --separate-stderr bashful help order --json

	[ "$status" -eq 0 ]
	[[ "$output" == *'"name": "bashful order"'* ]]
	[[ "$output" == *'"code": 5'* ]]
}

@test "prints a usage error as JSON on stderr under --json" {
	run --separate-stderr bashful spelling --json

	[ "$status" -eq 2 ]
	[ "$output" = '' ]
	[[ "$stderr" == '{"error":{"code":"USAGE","exit_code":2,"message":"no check named '"'spelling'"'; '* ]]
}

@test "prints a usage error as JSON under --json=true" {
	run --separate-stderr bashful spelling --json=true

	[ "$status" -eq 2 ]
	[[ "$stderr" == '{"error":{"code":"USAGE",'* ]]
}

@test "exits 143 when terminated while it reads its paths" {
	[[ "$OSTYPE" != msys* && "$OSTYPE" != cygwin* ]] || skip "a native Windows program gets no POSIX signals"
	cd "${BATS_TEST_TMPDIR:?}"
	mkfifo paths || skip "no named pipes here"
	"$BASHFUL" shebang <paths 3>&- &
	exec 7>paths

	kill -TERM "$!"
	wait "$!" || status=$?
	exec 7>&-

	[ "$status" -eq 143 ]
}
