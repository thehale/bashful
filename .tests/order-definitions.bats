#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

load bashful

setup_file() {
	build_bashful
}

setup() {
	cd "${BATS_TEST_TMPDIR:?}"
}

definitions() {
	cat >script
	run "$BASHFUL" order definitions script
}

@test "lists the functions in the order the file defines them" {
	definitions <<-'EOF'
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

	[ "$status" -eq 0 ]
	[ "$output" = "$(printf 'main\nfirst\nsecond')" ]
}

@test "lists a function nothing calls" {
	definitions <<-'EOF'
		#!/usr/bin/env bash

		main() {
			:
		}

		orphan() {
			:
		}

		main "$@"
	EOF

	[ "$output" = "$(printf 'main\norphan')" ]
}

@test "reads the function keyword form" {
	definitions <<-'EOF'
		#!/usr/bin/env bash

		function main() {
			:
		}

		function work() {
			:
		}

		main "$@"
	EOF

	[ "$output" = "$(printf 'main\nwork')" ]
}

@test "does not mistake a name in a comment or a string for a definition" {
	definitions <<-'EOF'
		#!/usr/bin/env bash

		main() {
			# work() is not defined here
			echo "work() {"
		}

		main "$@"
	EOF

	[ "$output" = "$(printf 'main')" ]
}

@test "prints nothing for a file that defines no functions" {
	definitions <<-'EOF'
		#!/usr/bin/env bash

		echo hello
	EOF

	[ "$status" -eq 0 ]
	[ "$output" = '' ]
}

@test "needs no other tool on PATH" {
	echo 'main() { :; }' >script
	mkdir empty
	run env PATH="$PWD/empty" "$BASHFUL" order definitions script

	[ "$status" -eq 0 ]
	[ "$output" = 'main' ]
}
