package main

import "fmt"

/*
Write a program that declares a variable x of type int with the value 7,
and a variable y of type float64 with the value 3.5.

Compute x + y by converting to the appropriate type, storing the result as a float64 called sum.
Print sum.

Then compute the integer division of x by 3 and the modulus of x by 3.
Print both results and verify they satisfy the relationship (x/3)*3 + (x%3) == x.
*/
func main() {
	var x = 7
	var y = 3.5

	var sum = float64(x) + y
	fmt.Println(sum)

	var intDiv = x / 3
	var intMod = x % 3
	fmt.Println(intDiv, intMod, (intDiv*3)+intMod == x)
}
