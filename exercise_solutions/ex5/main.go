package main

import "fmt"

/*
Write a program that declares an untyped constant maxSpeed with the value 299_792_458.
Assign it to variables of type int, float64, int64, and uint32.

Print all four.

Then declare a typed constant typedSpeed int64 = 299_792_458
and try assigning it to an int variable. What happens, and why?
*/
func main() {
	const maxSpeed = 299_792_458
	var i int = maxSpeed
	var f float64 = maxSpeed
	var i64 int64 = maxSpeed
	var u32 uint32 = maxSpeed

	fmt.Println(i, f, i64, u32)

	const typedSpeed int64 = 299_792_458
	// the following line will not compile when uncommented because the typed constant has a type of int64 and i2 has a type of int.
	// Go does not allow values of different types to be assigned to each other, even between ints of the same size.
	//var i2 int = typedSpeed
	//fmt.Println(i2)
}
