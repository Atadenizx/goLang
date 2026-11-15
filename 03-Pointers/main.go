package main

import "fmt"

func addSugar(beveragePointer *string) {
	*beveragePointer = *beveragePointer + "with sugar"
}

func applyDiscount(beveragePrice *float64, discountPercent float64) {
	*beveragePrice = *beveragePrice - *beveragePrice*discountPercent
}

func main() {
	beverage := "coffe"
	fmt.Println(beverage)
	addSugar(&beverage)
	fmt.Println(beverage)
	bevPrice := 5.0
	discount := 0.1
	fmt.Println(bevPrice)
	applyDiscount(&bevPrice, discount)
	fmt.Println(bevPrice)
}
