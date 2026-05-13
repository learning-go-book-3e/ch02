package main

import "fmt"

// constants don't use CAPITAL_SNAKE_CASE in Go. name them like a variable, using inCaps.
const salesTax = 5.0

// Using floating point for money is bad, but we're going to ignore that for this exercise.
// If you want to skip ahead, look into using https://github.com/shopspring/decimal
// to represent prices, discount rates, and taxes.
func main() {
	// Go doesn't use snake_case for variable names. Make sure your variable names make
	// their intent clear. Also notice that if the type is obvious, you shouldn't specify it.
	// Also prefer := over var
	itemName := "Widget"
	price := 49.99
	quantity := 3
	const discountRate float64 = 10.0
	undiscountedPrice := price * float64(quantity)
	discount := undiscountedPrice * discountRate / 100
	discountedPrice := undiscountedPrice - discount
	tax := discountedPrice * salesTax / 100
	total := tax + discountedPrice
	isMember := true

	fmt.Println("Item:", itemName)
	fmt.Println("Unit price in dollars:", price)
	fmt.Println("Quantity:", quantity)
	fmt.Println("Discount percent:", discountRate/100)
	fmt.Println("Undiscounted Price:", undiscountedPrice)
	fmt.Println("Discount amount:", discount)
	fmt.Println("Discounted Price:", discountedPrice)
	fmt.Println("Tax Rate:", salesTax/100)
	fmt.Println("Tax:", tax)
	fmt.Println("Total:", total)
	fmt.Println("Member:", isMember)
}
