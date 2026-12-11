#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load bashful

setup_file() {
	build_bashful
}

setup() {
	cd "${BATS_TEST_TMPDIR:?}"
	cp "$BATS_TEST_DIRNAME"/portable/*.bash.txt .
}

@test "names every example in rejected.bash.txt" {
	local examples=rejected.bash.txt
	run "$BASHFUL" portable <<<"$examples"

	[ "$status" -eq 1 ]
	local number
	for number in $(grep -nv -e '^#' -e '^$' "$examples" | cut -d: -f1); do
		if [[ "$output" != *"$examples:$number:"* ]]; then
			echo "not rejected: ${examples##*/}:$number"
			return 1
		fi
	done
}

@test "accepts every example in accepted.bash.txt" {
	run "$BASHFUL" portable <<<accepted.bash.txt

	echo "$output"
	[ "$status" -eq 0 ]
}

@test "accepts empty input" {
	run "$BASHFUL" portable </dev/null

	[ "$status" -eq 0 ]
}

@test "names a finding on stdout and says why on stderr" {
	printf 'rsync -a from to\n' >script

	run --separate-stderr "$BASHFUL" portable <<<script

	[ "$status" -eq 1 ]
	[ "$output" = 'script:1:rsync -a from to' ]
	[[ "$stderr" == "Git Bash on Windows does not ship this tool."* ]]
}

@test "checks the files given as arguments" {
	printf 'rsync -a from to\n' >script

	run --separate-stderr "$BASHFUL" portable accepted.bash.txt script

	[ "$status" -eq 1 ]
	[ "$output" = 'script:1:rsync -a from to' ]
}

@test "--group-by rule checks the files given as arguments" {
	printf 'rsync -a from to\n' >script

	run --separate-stderr "$BASHFUL" portable --group-by rule script

	[ "$status" -eq 1 ]
	[ "$output" = 'script:1:rsync -a from to' ]
}

@test "exits 2 rather than wait when stdin is a terminal" {
	on_terminal "'$BASHFUL' portable"

	[ "$status" -eq 2 ]
	[[ "$output" == *"bashful: portable takes the paths to check, as in: bashful portable script.sh"* ]]
}

@test "--help prints usage with examples on stdout" {
	run --separate-stderr "$BASHFUL" portable --help

	[ "$status" -eq 0 ]
	[ "$stderr" = '' ]
	[[ "$output" == *"Usage: bashful portable"* ]]
	[[ "$output" == *'the grouping of the findings, file or rule (default "file")'* ]]
	[[ "$output" == *"Examples:"* ]]
}

@test "reads a path with a space in it" {
	printf 'rsync -a from to\n' >'my script'

	run --separate-stderr "$BASHFUL" portable <<<'my script'

	[ "$status" -eq 1 ]
	[ "$output" = 'my script:1:rsync -a from to' ]
}

@test "names a file it cannot read and fails" {
	run --separate-stderr "$BASHFUL" portable <<<missing

	[ "$status" -eq 5 ]
	[ "$output" = '' ]
	[ "$stderr" = 'bashful: cannot read missing' ]
}

@test "exits 2 on --fix, which it does not have" {
	run --separate-stderr "$BASHFUL" portable --fix </dev/null

	[ "$status" -eq 2 ]
	[ "$stderr" = "$(printf "bashful: portable takes paths and the flag --group-by\nRun 'bashful help portable' for usage.")" ]
}

@test "--json names the rule each line breaks" {
	printf 'rsync -a from to\n' >script

	run --separate-stderr "$BASHFUL" portable --json <<<script

	[ "$status" -eq 1 ]
	[ "$stderr" = '' ]
	[ "$output" = '[
{"file":"script","line":1,"text":"rsync -a from to","rule":"missing-in-git-bash"}
]' ]
}

@test "names findings file by file, line by line, by default" {
	printf 'rsync -a from to\nmkdir --parents dir\n' >first
	printf 'rsync -a here there\n' >second

	run --separate-stderr "$BASHFUL" portable <<<"$(printf 'first\nsecond')"

	[ "$status" -eq 1 ]
	[ "$output" = "$(printf 'first:1:rsync -a from to\nfirst:2:mkdir --parents dir\nsecond:1:rsync -a here there')" ]
}

@test "--group-by rule gathers every file's findings under each rule" {
	printf 'rsync -a from to\nmkdir --parents dir\n' >first
	printf 'rsync -a here there\n' >second

	run --separate-stderr "$BASHFUL" portable --group-by rule <<<"$(printf 'first\nsecond')"

	[ "$status" -eq 1 ]
	[ "$output" = "$(printf 'first:2:mkdir --parents dir\nfirst:1:rsync -a from to\nsecond:1:rsync -a here there')" ]
}

@test "--group-by rule says why once per rule, ahead of its lines" {
	printf 'rsync -a from to\nmkdir --parents dir\n' >first
	printf 'mkdir --parents more\n' >second

	run "$BASHFUL" portable --group-by rule <<<"$(printf 'first\nsecond')"

	[ "$status" -eq 1 ]
	[[ "${lines[0]}" == "These spellings are GNU's."* ]]
	[ "${lines[1]}" = 'first:2:mkdir --parents dir' ]
	[ "${lines[2]}" = 'second:1:mkdir --parents more' ]
	[[ "${lines[3]}" == 'Git Bash on Windows does not ship this tool.'* ]]
	[ "${lines[4]}" = 'first:1:rsync -a from to' ]
}

@test "--group-by rule --json lists the records rule by rule" {
	printf 'rsync -a from to\n' >first
	printf 'mkdir --parents dir\n' >second

	run --separate-stderr "$BASHFUL" portable --group-by rule --json <<<"$(printf 'first\nsecond')"

	[ "$status" -eq 1 ]
	[ "$output" = '[
{"file":"second","line":1,"text":"mkdir --parents dir","rule":"gnu-option"},
{"file":"first","line":1,"text":"rsync -a from to","rule":"missing-in-git-bash"}
]' ]
}

@test "--group-by file reads the same as the default" {
	printf 'rsync -a from to\n' >first
	printf 'mkdir --parents dir\n' >second

	run --separate-stderr "$BASHFUL" portable --group-by file <<<"$(printf 'first\nsecond')"

	[ "$status" -eq 1 ]
	[ "$output" = "$(printf 'first:1:rsync -a from to\nsecond:1:mkdir --parents dir')" ]
}

@test "exits 2 when --group-by names neither file nor rule" {
	run --separate-stderr "$BASHFUL" portable --group-by line </dev/null

	[ "$status" -eq 2 ]
	[ "$stderr" = "$(printf "bashful: --group-by takes file or rule, not 'line'\nRun 'bashful help portable' for usage.")" ]
}

@test "exits 2 when --group-by is given nothing" {
	run --separate-stderr "$BASHFUL" portable --group-by </dev/null

	[ "$status" -eq 2 ]
	[[ "$stderr" == "bashful: --group-by takes file or rule, as in: --group-by rule"* ]]
}

@test "completes --group-by with file and rule" {
	run --separate-stderr "$BASHFUL" __complete portable --group-by ''

	[ "$status" -eq 0 ]
	[ "${lines[0]}" = 'file' ]
	[ "${lines[1]}" = 'rule' ]
}

@test "says why again whenever the rule changes from the line before" {
	printf 'rsync -a from to\nmkdir --parents dir\nrsync -a here there\n' >script

	run "$BASHFUL" portable <<<script

	[ "$status" -eq 1 ]
	[[ "${lines[0]}" == 'Git Bash on Windows does not ship this tool.'* ]]
	[ "${lines[1]}" = 'script:1:rsync -a from to' ]
	[[ "${lines[2]}" == "These spellings are GNU's."* ]]
	[ "${lines[3]}" = 'script:2:mkdir --parents dir' ]
	[[ "${lines[4]}" == 'Git Bash on Windows does not ship this tool.'* ]]
	[ "${lines[5]}" = 'script:3:rsync -a here there' ]
}

@test "help lists no --fix among its exit codes" {
	run --separate-stderr "$BASHFUL" help portable

	[ "$status" -eq 0 ]
	[[ "$output" == *"  0  it finds nothing"$'\n'* ]]
	[[ "$output" != *"--fix"* ]]
}
