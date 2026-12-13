package main

import "fmt"

func DispenseCoffe(coffeAmount int, cups int) {
	defer func() {
		r := recover()
		if r != nil {
			fmt.Println("Error", r)
		}
	}()

	fmt.Printf("Dispensing %d grams of coffe into %d cups\n", coffeAmount, cups)
	amountPerCup := coffeAmount / cups
	fmt.Printf("Each cup gets %d grams of coffe\n", amountPerCup)
}

func CloseShop() {
	fmt.Println("Closing shop")
}

func ServeCustomer() {
	fmt.Println("Serving customer")
}

func main() {
	// defer ServeCustomer()
	// defer CloseShop()

	// defer func() {
	// 	fmt.Println("Cleaning the floors")
	// 	fmt.Println("Closing cash register")
	// }()

	DispenseCoffe(2, 0)
}
