package main

import "fmt"

const SALES_TAX = 5.0

// Using floating point for money is bad, but we're going to ignore that for this exercise.
// If you want to skip ahead, look into using https://github.com/shopspring/decimal
// to represent prices, discount rates, and taxes.
func main() {
	var a string = "Widget"
	var b float64 = 49.99
	var c int = 3
	const d float64 = 10.0
	var e float64 = b * float64(c)
	var f float64 = e * d / 100
	var g float64 = e - f
	var h = g * SALES_TAX / 100
	var i = h + g
	var x bool = true

	fmt.Println("Item:", a)
	fmt.Println("Unit price in dollars:", b)
	fmt.Println("Quantity:", c)
	fmt.Println("Discount percent:", d/100)
	fmt.Println("Undiscounted Price:", e)
	fmt.Println("Discount amount:", f)
	fmt.Println("Discounted Price:", g)
	fmt.Println("Tax Rate:", SALES_TAX/100)
	fmt.Println("Tax:", h)
	fmt.Println("Total:", i)
	fmt.Println("Member:", x)
}
