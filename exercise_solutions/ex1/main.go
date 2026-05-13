package main

import "fmt"

/*
Write a program that declares variables using each of the four literal forms
(integer in base 2, 8, 10, and 16 with underscore separators),
a floating-point literal with an exponent,
a rune literal using a Unicode escape,
and both an interpreted and raw string literal.
Use fmt.Printf with appropriate verbs to display each value and its type.
You can find the verbs documented at https://pkg.go.dev/fmt@go1.26.2.
*/
func main() {
	var binary = 0b1010_1011_0011
	var octal = 0o5644_7431
	var decimal = 1_000_453_999
	var hexidecimal = 0x1a_2b_3c_4d
	var float = 2.99792458e8
	var r = '\U0001F999'
	var interpretedString = "Hello\nworld"
	var rawString = `Goodnight
Moon`
	/*
		Formats we will use:

		Integer:
		%b	base 2
		%c	the character represented by the corresponding Unicode code point
		%d	base 10
		%o	base 8
		%x	base 16, with lower-case letters for a-f
		%U	Unicode format: U+1234; same as "U+%04X"

		Floating-point and complex constituents:
		%e	scientific notation, e.g. -1.234456e+78
		%f	decimal point but no exponent, e.g. 123.456

		String:
		%s	the uninterpreted bytes of the string or slice
	*/
	fmt.Printf("%b\t%d\t%o\t%x\n", binary, binary, binary, binary)
	fmt.Printf("%b\t%d\t%o\t%x\n", octal, octal, octal, octal)
	fmt.Printf("%b\t%d\t%o\t%x\n", decimal, decimal, decimal, decimal)
	fmt.Printf("%b\t%d\t%o\t%x\n", hexidecimal, hexidecimal, hexidecimal, hexidecimal)
	fmt.Printf("%e\t%f\n", float, float)
	fmt.Printf("%c\t%U\n", r, r)
	fmt.Printf("%s\n", interpretedString)
	fmt.Printf("%s\n", rawString)
}
