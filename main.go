// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import "fmt"

func main() {
	fmt.Println(greeting("World"))
}

func greeting(name string) string {
	return fmt.Sprintf("Hello, %s!", name)
}
