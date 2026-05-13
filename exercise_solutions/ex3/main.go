package main

import (
	"fmt"
	"math"
)

/*
Write a program that assigns the value 1 << 53 (2^53) to a float64 variable a,
and 1<<53 + 1 to a float64 variable b.

Print whether a == b. Explain the result.
*/
func main() {
	var a float64 = 1 << 53
	var b float64 = 1<<53 + 1

	fmt.Println(a == b)
	/*
		64-bit floating point numbers can only represent integers accurately in the range of -2^53 to 2^53.
		Any integer outside that range is only an approximation.
		Most fractional values are also approximations.
		This is why you shouldn't use == to compare floating point numbers.
		The math.Nextafter function shows the next representable value higher or lower than the supplied value.
	*/
	fmt.Printf("After %g, the next representable value is %g\n", a, math.Nextafter(a, math.Inf(1)))
	fmt.Printf("Before %g, the previous representable value is %g\n", a, math.Nextafter(a, math.Inf(-1)))
	fmt.Println()
	fmt.Printf("After %g, the next representable value is %g\n", 0.0, math.Nextafter(0.0, math.Inf(1)))
	fmt.Printf("Before %g, the previous representable value is %g\n", 0.0, math.Nextafter(0.0, math.Inf(-1)))
}
