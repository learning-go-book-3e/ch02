package main

import "fmt"

/*
Write a program that demonstrates the difference between var and := in three scenarios:
(a) declaring an int variable with the value 20
(b) declaring a byte variable with the value 20
(c) declaring a float64 variable set to its zero value

Add comments explaining which style is idiomatic in each case.
*/
func main() {
	// use the short := form when assigning a literal to a variable of the default type of the literal (in this case, int)
	i := 20
	// use the full var form when assigning a literal to a variable that isn't the default type of the literal
	var b byte = 20
	// use var and the type when assigning the zero value to a variable
	var z float64
	fmt.Println(i, b, z)
}
