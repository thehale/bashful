#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

WANTED='#!/usr/bin/env bash'

load bashful

setup_file() {
	build_bashful
}

setup() {
	cd "${BATS_TEST_TMPDIR:?}"

	printf '%s\necho right\n' "$WANTED" >right.sh
	printf '#!/bin/sh\necho wrong\n' >wrong.sh
	printf 'echo bare\n' >bare.sh
}

@test "passes a file whose shebang matches" {
	run "$BASHFUL" shebang <<<"right.sh"

	[ "$status" -eq 0 ]
}

@test "fails and names the offender on stdout" {
	run --separate-stderr "$BASHFUL" shebang <<<"wrong.sh"

	[ "$status" -eq 1 ]
	[ "$output" = 'wrong.sh' ]
	[ "$stderr" = "Wrong shebang, expected '$WANTED':" ]
}

@test "reports every offender, not just the first" {
	printf '#!/bin/zsh\n' >alsowrong.sh

	run --separate-stderr "$BASHFUL" shebang <<<"$(printf 'wrong.sh\nalsowrong.sh\n')"

	[ "$status" -eq 1 ]
	[ "$output" = "$(printf 'wrong.sh\nalsowrong.sh')" ]
}

@test "ignores a file with no shebang at all" {
	run "$BASHFUL" shebang <<<"bare.sh"

	[ "$status" -eq 0 ]
}

@test "accepts empty stdin" {
	run "$BASHFUL" shebang </dev/null

	[ "$status" -eq 0 ]
}

@test "--fix rewrites a wrong shebang in place and names the file" {
	run --separate-stderr "$BASHFUL" shebang --fix <<<"wrong.sh"

	[ "$status" -eq 0 ]
	[ "$output" = 'wrong.sh: rewritten' ]
	[ "$stderr" = '' ]
	[ "$(head -1 wrong.sh)" = "$WANTED" ]
}

@test "--fix leaves no copy of the file behind" {
	"$BASHFUL" shebang --fix <<<"wrong.sh"

	[ "$(ls)" = "$(printf 'bare.sh\nright.sh\nwrong.sh')" ]
}

@test "--fix keeps the file executable" {
	chmod +x wrong.sh

	run "$BASHFUL" shebang --fix <<<"wrong.sh"

	[ "$status" -eq 0 ]
	[ -x wrong.sh ]
}

@test "--fix leaves the rest of the file alone" {
	"$BASHFUL" shebang --fix <<<"wrong.sh"

	[ "$(sed -n '2 p' wrong.sh)" = 'echo wrong' ]
	[ "$(wc -l <wrong.sh)" -eq 2 ]
}

@test "--fix adds no blank line to a file that is only a shebang" {
	printf '#!/bin/sh\n' >only.sh

	"$BASHFUL" shebang --fix <<<"only.sh"

	[ "$(cat only.sh)" = "$WANTED" ]
	[ "$(wc -l <only.sh)" -eq 1 ]
}

@test "--fix does not add a shebang to a file without one" {
	"$BASHFUL" shebang --fix <<<"bare.sh"

	[ "$(head -1 bare.sh)" = 'echo bare' ]
}

@test "--expect names the shebang to want" {
	run --separate-stderr "$BASHFUL" shebang --expect '#!/bin/sh' <<<"$(printf 'right.sh\nwrong.sh\n')"

	[ "$status" -eq 1 ]
	[ "$output" = 'right.sh' ]
	[ "$stderr" = "Wrong shebang, expected '#!/bin/sh':" ]
}

@test "--expect=SHEBANG reads the same as --expect SHEBANG" {
	run "$BASHFUL" shebang --fix --expect='#!/bin/sh' <<<"right.sh"

	[ "$status" -eq 0 ]
	[ "$(head -1 right.sh)" = '#!/bin/sh' ]
}

@test "exits 2 on a flag it does not have" {
	run --separate-stderr "$BASHFUL" shebang --fixx wrong.sh

	[ "$status" -eq 2 ]
	[ "$stderr" = "$(printf "bashful: shebang takes paths and the flags --fix and --expect\nRun 'bashful help shebang' for usage.")" ]
}

@test "exits 2 when --expect is given something other than a shebang" {
	run --separate-stderr "$BASHFUL" shebang --expect bash </dev/null

	[ "$status" -eq 2 ]
	[[ "$stderr" == "bashful: --expect takes a shebang, one line that starts with #!, not 'bash'"* ]]
}

@test "exits 2 when --expect is given nothing" {
	run --separate-stderr "$BASHFUL" shebang --expect </dev/null

	[ "$status" -eq 2 ]
	[[ "$stderr" == "bashful: --expect takes a shebang"* ]]
}

@test "exits 2 rather than wait when stdin is a terminal" {
	on_terminal "'$BASHFUL' shebang"

	[ "$status" -eq 2 ]
	[[ "$output" == *"bashful: shebang takes the paths to check, as in: bashful shebang script.sh"* ]]
}

@test "--help prints usage with examples on stdout" {
	run --separate-stderr "$BASHFUL" shebang --help

	[ "$status" -eq 0 ]
	[ "$stderr" = '' ]
	[[ "$output" == *"Usage: bashful shebang [--fix] [--expect <shebang>] [<path>...]"* ]]
	[[ "$output" == *'--expect <shebang>  the shebang to expect (default "#!/usr/bin/env bash")'* ]]
	[[ "$output" == *"Examples:"* ]]
	[[ "$output" == *"bashful shebang --expect '#!/bin/sh' script.sh"* ]]
}

@test "--fix rewrites the file a symlink points to and keeps the link" {
	symlink wrong.sh link.sh

	run "$BASHFUL" shebang --fix <<<"link.sh"

	[ "$status" -eq 0 ]
	[ -L link.sh ]
	[ "$(head -1 wrong.sh)" = "$WANTED" ]
}

@test "--fix changes only the first line" {
	printf '#!/bin/sh\necho one\n\n\necho last' >exact.sh

	"$BASHFUL" shebang --fix <<<"exact.sh"

	[ "$(od -c exact.sh)" = "$(printf '%s\necho one\n\n\necho last' "$WANTED" | od -c)" ]
}

@test "--fix names a file it cannot rewrite, leaves no copy, and goes on" {
	mkdir locked
	printf '#!/bin/sh\n' >locked/wrong.sh
	lock locked

	run --separate-stderr "$BASHFUL" shebang --fix <<<"$(printf 'locked/wrong.sh\nwrong.sh\n')"
	chmod u+w locked

	[ "$status" -eq 1 ]
	[ "$output" = 'wrong.sh: rewritten' ]
	[ "$(ls locked)" = 'wrong.sh' ]
}

@test "names a file it cannot read and checks the rest" {
	run --separate-stderr "$BASHFUL" shebang <<<"$(printf 'missing.sh\nwrong.sh\n')"

	[ "$status" -eq 5 ]
	[ "$output" = 'wrong.sh' ]
	[ "$stderr" = "$(printf "bashful: cannot read missing.sh\nWrong shebang, expected '%s':" "$WANTED")" ]
}

@test "reads a path named like a flag after --" {
	printf '#!/bin/sh\n' >--fix

	run --separate-stderr "$BASHFUL" shebang -- --fix

	[ "$status" -eq 1 ]
	[ "$output" = '--fix' ]
	[ "$(head -1 ./--fix)" = '#!/bin/sh' ]
}

@test "exits 2 when --expect is given an empty shebang" {
	run --separate-stderr "$BASHFUL" shebang --expect= </dev/null

	[ "$status" -eq 2 ]
	[[ "$stderr" == "bashful: --expect takes a shebang, one line that starts with #!, not ''"* ]]
}

@test "--fix rewrites a file whose name starts with a dash" {
	printf '#!/bin/sh\n' >-wrong.sh

	run --separate-stderr "$BASHFUL" shebang --fix <<<"-wrong.sh"

	[ "$status" -eq 0 ]
	[ "$output" = '-wrong.sh: rewritten' ]
	[ "$(cat ./-wrong.sh)" = "$WANTED" ]
}

@test "checks the paths given as arguments" {
	run --separate-stderr "$BASHFUL" shebang right.sh wrong.sh bare.sh

	[ "$status" -eq 1 ]
	[ "$output" = 'wrong.sh' ]
}

@test "--fix rewrites the files given as arguments" {
	run --separate-stderr "$BASHFUL" shebang --fix wrong.sh

	[ "$status" -eq 0 ]
	[ "$output" = 'wrong.sh: rewritten' ]
	[ "$(head -1 wrong.sh)" = "$WANTED" ]
}

@test "reads no path on stdin when given paths as arguments" {
	run "$BASHFUL" shebang right.sh <<<"wrong.sh"

	[ "$status" -eq 0 ]
	[ "$output" = '' ]
}

@test "reads the paths on stdin where - stands among the arguments" {
	printf '#!/bin/zsh\n' >alsowrong.sh

	run --separate-stderr "$BASHFUL" shebang alsowrong.sh - <<<"wrong.sh"

	[ "$status" -eq 1 ]
	[ "$output" = "$(printf 'alsowrong.sh\nwrong.sh')" ]
}

@test "checks the paths given as arguments when stdin is a terminal" {
	on_terminal "'$BASHFUL' shebang wrong.sh"

	[ "$status" -eq 1 ]
	[[ "$output" == *"wrong.sh"* ]]
}

@test "exits 2 rather than wait when - reads from a terminal" {
	on_terminal "'$BASHFUL' shebang right.sh -"

	[ "$status" -eq 2 ]
	[[ "$output" == *"bashful: shebang takes the paths to check"* ]]
}

@test "names a directory in the list as a file it cannot read" {
	mkdir directory

	run --separate-stderr "$BASHFUL" shebang <<<"directory"

	[ "$status" -eq 5 ]
	[ "$stderr" = 'bashful: cannot read directory' ]
}

@test "names a directory given as an argument as a file it cannot read" {
	mkdir directory

	run --separate-stderr "$BASHFUL" shebang directory wrong.sh

	[ "$status" -eq 5 ]
	[ "$output" = 'wrong.sh' ]
	[ "$stderr" = "$(printf "bashful: cannot read directory\nWrong shebang, expected '%s':" "$WANTED")" ]
}

@test "names a file whose shebang's line ends in CRLF" {
	printf '%s\r\necho right\r\n' "$WANTED" >crlf.sh

	run --separate-stderr "$BASHFUL" shebang <<<"crlf.sh"

	[ "$status" -eq 1 ]
	[ "$output" = 'crlf.sh' ]
	[ "$stderr" = "Wrong shebang, expected '$WANTED':" ]
}

@test "--expect with a CR passes a shebang whose line ends in CRLF" {
	printf '%s\r\necho right\r\n' "$WANTED" >crlf.sh

	run "$BASHFUL" shebang --expect "$WANTED"$'\r' <<<"crlf.sh"

	[ "$status" -eq 0 ]
}

@test "--json shows the CR on a shebang's line" {
	printf '%s\r\necho right\r\n' "$WANTED" >crlf.sh

	run --separate-stderr "$BASHFUL" shebang --json <<<"crlf.sh"

	[ "$status" -eq 1 ]
	[ "$output" = "$(printf '[\n{"file":"crlf.sh","shebang":"%s\\r","expected":"%s"}\n]' "$WANTED" "$WANTED")" ]
}

@test "--fix ends the shebang's line in LF and leaves the other lines' CRLF" {
	printf '#!/bin/sh\r\necho wrong\r\n' >crlf.sh

	run --separate-stderr "$BASHFUL" shebang --fix <<<"crlf.sh"

	[ "$status" -eq 0 ]
	[ "$output" = 'crlf.sh: rewritten' ]
	[ "$(od -c crlf.sh)" = "$(printf '%s\necho wrong\r\n' "$WANTED" | od -c)" ]
}

@test "--fix adds no newline to a file that is only a shebang without one" {
	printf '#!/bin/sh' >only.sh

	"$BASHFUL" shebang --fix <<<"only.sh"

	[ "$(od -c only.sh)" = "$(printf '%s' "$WANTED" | od -c)" ]
}

@test "--json prints each offender as a JSON record on stdout" {
	run --separate-stderr "$BASHFUL" shebang --json <<<"wrong.sh"

	[ "$status" -eq 1 ]
	[ "$stderr" = '' ]
	[ "$output" = "$(printf '[\n{"file":"wrong.sh","shebang":"#!/bin/sh","expected":"%s"}\n]' "$WANTED")" ]
}

@test "--json prints an empty list when it finds nothing" {
	run --separate-stderr "$BASHFUL" shebang --json <<<"right.sh"

	[ "$status" -eq 0 ]
	[ "$output" = '[]' ]
}

@test "--json prints a file it cannot read as a JSON error on stderr" {
	run --separate-stderr "$BASHFUL" shebang --json <<<"missing.sh"

	[ "$status" -eq 5 ]
	[ "$output" = '[]' ]
	[ "$stderr" = '{"error":{"code":"UNREADABLE","exit_code":5,"message":"cannot read missing.sh","file":"missing.sh"}}' ]
}

@test "--fix --json names each file it rewrote" {
	run --separate-stderr "$BASHFUL" shebang --fix --json <<<"wrong.sh"

	[ "$status" -eq 0 ]
	[ "$output" = "$(printf '[\n{"file":"wrong.sh","fix":"rewritten"}\n]')" ]
}

@test "says so at a terminal when it finds nothing" {
	on_terminal "printf 'right.sh\n' | '$BASHFUL' shebang"

	[ "$status" -eq 0 ]
	[[ "$output" == *"Every shebang is $WANTED."* ]]
}

@test "exits 2 when --expect holds more than one line" {
	run --separate-stderr "$BASHFUL" shebang --fix --expect "$(printf '#!/bin/sh\necho injected')" </dev/null

	[ "$status" -eq 2 ]
	[[ "$stderr" == "bashful: --expect takes a shebang, one line that starts with #!, not '#!/bin/sh"* ]]
}
