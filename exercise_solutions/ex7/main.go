package main

import "fmt"

/*
Use the built-in +min+ function to find the minimum of the values 10, -3, 7.2, and 800.
Assign this to a variable called +smallest+.

Use the built-in +max+ function to find the maximum of the values 10, -3, 7.2, and 800.
Assign this to a variable called +biggest+.

Print +smallest+ and +biggest+. What is the type of these variables?
*/
func main() {
	smallest := min(10, -3, 7.2, 800)
	biggest := max(10, -3, 7.2, 800)
	fmt.Println(smallest, biggest)
}
