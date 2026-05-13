package main

import "fmt"

/*
Declare a variable b of type byte with the value 255 and a variable s of type int8 with the value 127.
Add 1 to each and print the results.
Then declare a byte with value 0, subtract 1, and print that result.
Explain in a comment what is happening and why Go doesn't produce an error at runtime.
*/
func main() {
	var b byte = 255
	var s int8 = 127

	b++
	s++
	fmt.Println(b)
	fmt.Println(s)

	var b2 byte = 0
	b2--
	fmt.Println(b2)
	/*
		Go allows integer variables to overflow without error.
		- Adding 1 to the highest value for a type returns the lowest value for the type.
		- Subtracting 1 from the lowest value for a type returns the highest value for the type.
	*/
}
