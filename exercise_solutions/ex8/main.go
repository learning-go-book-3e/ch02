package main

import "fmt"

const maxVal = 200

var globalState = "state"

func main() {
	const pi = 3.14159
	x := 42
	fmt.Println(x)

	/*
		local variables must be read at least once or the code will not compile.
		package-level variables and all constants do not need to be read.

		local variables must be read because unused local variables are almost
		always a bug. See https://go.dev/doc/faq#unused_variables_and_imports for
		more info.

		constants are compile-time only; they aren't in the final source code. An
		unused constant disappears from the compiled binary.

		There's no quick way to tell if a package-level variables will be used. It
		can also be part of an API or populating it could have side-effects.
	*/
}
