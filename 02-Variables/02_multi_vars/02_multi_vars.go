package main

import "fmt"

func main() {
	// declaration and initialization
	var coffeName = "Cappucino"
	// type is inferred
	var size = "Medium"

	// short declaration and initialization
	price := 2.5

	fmt.Printf("%s %s price is $%.2f \n", size, coffeName, price)
}
