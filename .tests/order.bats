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
}

check() {
	cat >script
	run bash -c "printf 'script\n' | '$BASHFUL' order"
}

out_of_order() {
	printf 'main() {\n\tfirst\n\tsecond\n}\n\nsecond() {\n\t:\n}\n\nfirst() {\n\t:\n}\n\nmain "$@"\n' >"$1"
}

definitions() {
	"$BASHFUL" order definitions "$1"
}

@test "accepts functions defined in the order they are called" {
	check <<-'EOF'
		#!/usr/bin/env bash

		main() {
			first
			second
		}

		first() {
			:
		}

		second() {
			:
		}

		main "$@"
	EOF

	[ "$status" -eq 0 ]
	[ "$output" = '' ]
}

@test "rejects a function defined before one called ahead of it" {
	check <<-'EOF'
		#!/usr/bin/env bash

		main() {
			first
			second
		}

		second() {
			:
		}

		first() {
			:
		}

		main "$@"
	EOF

	[ "$status" -eq 1 ]
	[ "$output" = "$(printf -- '--- script: definition order\n+++ script: call graph order (expected)\n@@ -1,3 +1,3 @@\n main\n-second\n first\n+second')" ]
}

@test "accepts a graph followed depth first" {
	check <<-'EOF'
		#!/usr/bin/env bash

		main() {
			outer
			last
		}

		outer() {
			inner
		}

		inner() {
			:
		}

		last() {
			:
		}

		main "$@"
	EOF

	[ "$status" -eq 0 ]
}

@test "orders a trap handler last among its caller's calls" {
	check <<-'EOF'
		#!/usr/bin/env bash

		main() {
			trap cleanup EXIT
			work
		}

		work() {
			:
		}

		cleanup() {
			:
		}

		main "$@"
	EOF

	[ "$status" -eq 0 ]
}

@test "rejects a trap handler defined ahead of the work it cleans up after" {
	check <<-'EOF'
		#!/usr/bin/env bash

		main() {
			trap cleanup EXIT
			work
		}

		cleanup() {
			:
		}

		work() {
			:
		}

		main "$@"
	EOF

	[ "$status" -eq 1 ]
	[ "$output" = "$(printf -- '--- script: definition order\n+++ script: call graph order (expected)\n@@ -1,3 +1,3 @@\n main\n-cleanup\n work\n+cleanup')" ]
}

@test "counts a quoted trap handler as a call" {
	check <<-'EOF'
		#!/usr/bin/env bash

		main() {
			trap 'cleanup "$temp"' EXIT
			work
		}

		work() {
			:
		}

		cleanup() {
			:
		}

		main "$@"
	EOF

	[ "$status" -eq 0 ]
}

@test "takes the entry point from the call at the bottom, not the first definition" {
	check <<-'EOF'
		#!/usr/bin/env bash

		start() {
			helper
		}

		helper() {
			:
		}

		start "$@"
	EOF

	[ "$status" -eq 0 ]
}

@test "reports a function nothing calls as dead code" {
	check <<-'EOF'
		#!/usr/bin/env bash

		main() {
			work
		}

		work() {
			:
		}

		orphan() {
			:
		}

		main "$@"
	EOF

	[ "$status" -eq 1 ]
	[ "$output" = "$(printf -- '--- script: definition order\n+++ script: call graph order (expected)\n@@ -1,3 +1,2 @@\n main\n work\n-orphan')" ]
}

@test "does not mistake a name in a comment or a string for a call" {
	check <<-'EOF'
		#!/usr/bin/env bash

		main() {
			# work is not called here
			echo "work"
		}

		main "$@"
	EOF

	[ "$status" -eq 0 ]
}

@test "reads the function keyword form" {
	check <<-'EOF'
		#!/usr/bin/env bash

		function main() {
			work
		}

		function work() {
			:
		}

		main "$@"
	EOF

	[ "$status" -eq 0 ]
}

@test "accepts a file that defines no functions" {
	check <<-'EOF'
		#!/usr/bin/env bash

		echo hello
	EOF

	[ "$status" -eq 0 ]
	[ "$output" = '' ]
}

@test "reports every file it is given" {
	cat >first <<-'EOF'
		#!/usr/bin/env bash

		main() {
			second
			first
		}

		first() {
			:
		}

		second() {
			:
		}

		main "$@"
	EOF
	cp first second

	run bash -c "printf 'first\nsecond\n' | '$BASHFUL' order"

	[ "$status" -eq 1 ]
	[ "$output" = "$(printf -- '--- first: definition order\n+++ first: call graph order (expected)\n@@ -1,3 +1,3 @@\n main\n-first\n second\n+first\n--- second: definition order\n+++ second: call graph order (expected)\n@@ -1,3 +1,3 @@\n main\n-first\n second\n+first')" ]
}

@test "accepts empty stdin" {
	run bash -c "printf '' | '$BASHFUL' order"

	[ "$status" -eq 0 ]
	[ "$output" = '' ]
}

@test "accepts a sourced library, whose functions its callers reach" {
	check <<-'EOF'
		#!/usr/bin/env bash

		green() {
			:
		}

		red() {
			:
		}
	EOF

	[ "$status" -eq 0 ]
	[ "$output" = '' ]
}

@test "--fix reorders the definitions to match the call graph" {
	cat >script <<-'EOF'
		#!/usr/bin/env bash

		main() {
			first
			second
		}

		second() {
			:
		}

		first() {
			:
		}

		main "$@"
	EOF

	run bash -c "printf 'script\n' | '$BASHFUL' order --fix"

	[ "$status" -eq 0 ]
	[ "$output" = 'script: reordered' ]
	[ "$(cat script)" = "$(
		cat <<-'EOF'
			#!/usr/bin/env bash

			main() {
				first
				second
			}

			first() {
				:
			}

			second() {
				:
			}

			main "$@"
		EOF
	)" ]
}

@test "--fix carries a function's doc comment along with it" {
	cat >script <<-'EOF'
		#!/usr/bin/env bash

		main() {
			first
			second
		}

		# Second does the second thing.
		second() {
			:
		}

		first() {
			:
		}

		main "$@"
	EOF

	run bash -c "printf 'script\n' | '$BASHFUL' order --fix"

	[ "$status" -eq 0 ]
	[ "$(cat script)" = "$(
		cat <<-'EOF'
			#!/usr/bin/env bash

			main() {
				first
				second
			}

			first() {
				:
			}

			# Second does the second thing.
			second() {
				:
			}

			main "$@"
		EOF
	)" ]
}

@test "--fix leaves the shebang where it is" {
	cat >script <<-'EOF'
		#!/usr/bin/env bash

		main() {
			first
			second
		}

		second() {
			:
		}

		first() {
			:
		}

		main "$@"
	EOF

	run bash -c "printf 'script\n' | '$BASHFUL' order --fix"

	[ "$(head -1 script)" = '#!/usr/bin/env bash' ]
}

@test "--fix keeps the file executable" {
	cat >script <<-'EOF'
		#!/usr/bin/env bash

		main() {
			first
			second
		}

		second() {
			:
		}

		first() {
			:
		}

		main "$@"
	EOF
	chmod +x script

	run bash -c "printf 'script\n' | '$BASHFUL' order --fix"

	[ -x script ]
}

@test "--fix refuses a file with a function nothing reaches" {
	cat >script <<-'EOF'
		#!/usr/bin/env bash

		main() {
			work
		}

		work() {
			:
		}

		orphan() {
			:
		}

		main "$@"
	EOF
	cp script expected

	run bash -c "printf 'script\n' | '$BASHFUL' order --fix"

	[ "$status" -eq 5 ]
	[ "$output" = 'bashful: script: not reordered, the call graph does not reach every function' ]
	run diff script expected
	[ "$status" -eq 0 ]
}

@test "--fix refuses a file with a statement between the functions" {
	cat >script <<-'EOF'
		#!/usr/bin/env bash

		main() {
			first
			second
		}

		second() {
			:
		}

		readonly LIMIT=5

		first() {
			:
		}

		main "$@"
	EOF
	cp script expected

	run bash -c "printf 'script\n' | '$BASHFUL' order --fix"

	[ "$status" -eq 5 ]
	[ "$output" = 'bashful: script: not reordered, a statement sits between the functions' ]
	run diff script expected
	[ "$status" -eq 0 ]
}

@test "--fix refuses a comment that belongs to no function" {
	cat >script <<-'EOF'
		#!/usr/bin/env bash

		second() {
			:
		}

		# --- helpers ---

		main() {
			second
		}

		main "$@"
	EOF
	cp script expected

	run bash -c "printf 'script\n' | '$BASHFUL' order --fix"

	[ "$status" -eq 5 ]
	[ "$output" = 'bashful: script: not reordered, a comment between the functions belongs to none of them' ]
	run diff script expected
	[ "$status" -eq 0 ]
}

@test "--fix keeps the shebang on the first line when a function follows it directly" {
	cat >script <<-'EOF'
		#!/usr/bin/env bash
		second() {
			:
		}

		main() {
			second
		}

		main "$@"
	EOF

	run bash -c "printf 'script\n' | '$BASHFUL' order --fix"

	[ "$status" -eq 0 ]
	[ "$(head -n 1 script)" = '#!/usr/bin/env bash' ]
	[ "$(sed -n 2p script)" = 'main() {' ]
}

@test "--fix refuses functions that share a line" {
	cat >script <<-'EOF'
		#!/usr/bin/env bash

		second() { :; }; main() { second; }

		main "$@"
	EOF
	cp script expected

	run bash -c "printf 'script\n' | '$BASHFUL' order --fix"

	[ "$status" -eq 5 ]
	[ "$output" = 'bashful: script: not reordered, a statement sits between the functions' ]
	run diff script expected
	[ "$status" -eq 0 ]
}

@test "--fix leaves an already ordered file alone" {
	cat >script <<-'EOF'
		#!/usr/bin/env bash

		main() {
			work
		}

		work() {
			:
		}

		main "$@"
	EOF
	cp script expected

	run bash -c "printf 'script\n' | '$BASHFUL' order --fix"

	[ "$status" -eq 0 ]
	[ "$output" = '' ]
	run diff script expected
	[ "$status" -eq 0 ]
}

@test "reports a file out of order on stdout" {
	cat >script <<-'EOF'
		main() {
			first
			second
		}

		second() {
			:
		}

		first() {
			:
		}

		main "$@"
	EOF

	run --separate-stderr bash -c "printf 'script\n' | '$BASHFUL' order"

	[ "$status" -eq 1 ]
	[ "$stderr" = '' ]
	[[ "$output" == *"+++ script: call graph order (expected)"* ]]
}

@test "--fix names each file it reordered on stdout" {
	cat >script <<-'EOF'
		main() {
			first
			second
		}

		second() {
			:
		}

		first() {
			:
		}

		main "$@"
	EOF

	run --separate-stderr bash -c "printf 'script\n' | '$BASHFUL' order --fix"

	[ "$status" -eq 0 ]
	[ "$stderr" = '' ]
	[ "$output" = 'script: reordered' ]
	[ "$(find . -name 'script.*')" = '' ]
}

@test "--help prints usage with examples on stdout" {
	run --separate-stderr "$BASHFUL" order --help

	[ "$status" -eq 0 ]
	[ "$stderr" = '' ]
	[[ "$output" == *"Usage: bashful order [--fix] [<path>...]"* ]]
	[[ "$output" == *"bashful order --fix lib/*.sh"* ]]
}

@test "-h and --help after callgraph print the same usage as --help" {
	run "$BASHFUL" order --help
	expected="$output"

	run "$BASHFUL" order -h
	[ "$status" -eq 0 ]
	[ "$output" = "$expected" ]

	run "$BASHFUL" order callgraph --help
	[ "$status" -eq 0 ]
	[ "$output" = "$expected" ]
}

@test "prints usage with nothing on PATH" {
	mkdir empty
	run env PATH="$PWD/empty" "$BASHFUL" order --help

	[ "$status" -eq 0 ]
	[[ "$output" == *"Usage: bashful order"* ]]
}

@test "exits 2 on an unknown flag rather than checking without it" {
	run --separate-stderr bash -c "printf 'script\n' | '$BASHFUL' order --fixx"

	[ "$status" -eq 2 ]
	[ "$stderr" = "$(printf "bashful: order takes paths and the flag --fix\nRun 'bashful help order' for usage.")" ]
}

@test "checks the files given as arguments" {
	out_of_order first
	out_of_order second

	run --separate-stderr "$BASHFUL" order first second

	[ "$status" -eq 1 ]
	[[ "$output" == "--- first: definition order"*"--- second: definition order"* ]]
}

@test "--fix reorders the files given as arguments" {
	out_of_order script

	run --separate-stderr "$BASHFUL" order --fix script

	[ "$status" -eq 0 ]
	[ "$output" = 'script: reordered' ]
}

@test "reads a file named like a subcommand as ./callgraph" {
	out_of_order callgraph

	run --separate-stderr "$BASHFUL" order ./callgraph

	[ "$status" -eq 1 ]
	[[ "$output" == "--- ./callgraph: definition order"* ]]
}

@test "exits 2 when callgraph is given no file" {
	run --separate-stderr "$BASHFUL" order callgraph

	[ "$status" -eq 2 ]
	[ "$stderr" = "$(printf "bashful: callgraph takes one file\nRun 'bashful help order' for usage.")" ]
}

@test "exits 2 when definitions is given two files" {
	run --separate-stderr "$BASHFUL" order definitions first second

	[ "$status" -eq 2 ]
	[ "$stderr" = "$(printf "bashful: definitions takes one file\nRun 'bashful help order' for usage.")" ]
}

@test "exits 2 when callgraph is given a flag" {
	run --separate-stderr "$BASHFUL" order callgraph --fix script

	[ "$status" -eq 2 ]
	[[ "$stderr" == "bashful: callgraph takes one file and no flag"* ]]
}

@test "reads a file named like a flag after --" {
	printf 'main() {\n\t:\n}\n\nmain\n' >-script

	run "$BASHFUL" order callgraph -- -script

	[ "$status" -eq 0 ]
	[ "$output" = 'main' ]
}

@test "exits 2 rather than wait when stdin is a terminal" {
	on_terminal "'$BASHFUL' order"

	[ "$status" -eq 2 ]
	[[ "$output" == *"bashful: order takes the paths to check, as in: bashful order script.sh"* ]]
}

@test "names a file it cannot read on stderr and checks the rest" {
	printf 'main() {\n\t:\n}\n\nmain\n' >script

	run --separate-stderr bash -c "printf 'missing\nscript\n' | '$BASHFUL' order"

	[ "$status" -eq 5 ]
	[ "$output" = '' ]
	[ "$stderr" = 'bashful: cannot read missing' ]
}

@test "--fix rewrites the file a symlink points to and keeps the link" {
	out_of_order target
	symlink target link

	run bash -c "printf 'link\n' | '$BASHFUL' order --fix"

	[ "$status" -eq 0 ]
	[ -L link ]
	[ "$(definitions target)" = "$(printf 'main\nfirst\nsecond')" ]
}

@test "--fix leaves the file whole and no copy behind when a rewrite fails" {
	mkdir locked
	out_of_order locked/script
	cp locked/script before
	lock locked

	run --separate-stderr bash -c "printf 'locked/script\n' | '$BASHFUL' order --fix"
	chmod u+w locked

	[ "$status" -eq 1 ]
	[ "$stderr" = 'bashful: locked/script: not reordered, permission denied' ]
	cmp locked/script before
	[ "$(ls locked)" = 'script' ]
}

@test "--json prints each file out of order with both orders" {
	out_of_order script

	run --separate-stderr bash -c "printf 'script\n' | '$BASHFUL' order --json"

	[ "$status" -eq 1 ]
	[ "$output" = "$(printf '[\n{"file":"script","definitions":["main","second","first"],"callgraph":["main","first","second"]}\n]')" ]
}

@test "--fix --json names each file it reordered" {
	out_of_order script

	run --separate-stderr bash -c "printf 'script\n' | '$BASHFUL' order --fix --json"

	[ "$status" -eq 0 ]
	[ "$output" = "$(printf '[\n{"file":"script","fix":"reordered"}\n]')" ]
}

@test "callgraph --json prints the names as a JSON list" {
	out_of_order script

	run --separate-stderr "$BASHFUL" order callgraph --json script

	[ "$status" -eq 0 ]
	[ "$output" = "$(printf '[\n"main",\n"first",\n"second"\n]')" ]
}

@test "names a file it cannot parse and exits 5" {
	printf 'main() {\n\techo "unclosed\n' >script

	run --separate-stderr bash -c "printf 'script\n' | '$BASHFUL' order"

	[ "$status" -eq 5 ]
	[[ "$stderr" == "bashful: cannot parse script:"* ]]
}

@test "--fix keeps CRLF line endings" {
	out_of_order lf
	sed 's/$/\r/' lf >script

	run bash -c "printf 'script\n' | '$BASHFUL' order --fix"

	[ "$status" -eq 0 ]
	[ "$(definitions script)" = "$(printf 'main\nfirst\nsecond')" ]
	[ "$(grep -c $'\r$' script)" -eq "$(wc -l <script)" ]
}

@test "colors the diff at a terminal" {
	out_of_order script

	on_terminal "printf 'script\n' | TERM=xterm '$BASHFUL' order"

	[ "$status" -eq 1 ]
	[[ "$output" == *$'\e[31m-second'* ]]
}

@test "--no-color leaves the diff plain at a terminal" {
	out_of_order script

	on_terminal "printf 'script\n' | '$BASHFUL' order --no-color"

	[ "$status" -eq 1 ]
	[[ "$output" != *$'\e['* ]]
}
