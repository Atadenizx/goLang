package main

import (
	"fmt"
	"slices"
)

func printSlicesStuff(str string, slicePtr *[]string) {
	slice := *slicePtr
	fmt.Println(str)
	fmt.Println("Length:", len(*slicePtr), "Capacity:", cap(*slicePtr))
	fmt.Printf("Memory location: %p\n", slicePtr)
	fmt.Printf("Memory location of the first element: %p\n", &slice[0])
	fmt.Println()
}

func main() {
	// dessertMenuArr := [4]string{"muffin", "brownie", "baklava", "cookie"}

	// fmt.Println(dessertMenuArr, len(dessertMenuArr))

	// slice := dessertMenuArr[0:2]

	// fmt.Println(slice)

	// menu := [3]string{"Tea", "Coffe", "Water"}
	// slice := menu[:2]

	// fmt.Println("BEfore slice change:")
	// fmt.Println("menu", menu)
	// fmt.Println("slice:", slice)

	// slice[0] = "Cay"

	// menu[1] = "Juice"

	// fmt.Println(menu, slice)

	// ratings := []int{5, 4, 5, 4, 5, 5}

	// coffeTypes := make([]string, 3)

	// menu := []string{"Tea", "Coffe"}
	// ptr := &menu
	// printSlicesStuff("before adding juice", ptr)

	// menu = append(menu, "Juice")
	// ptr = &menu

	// printSlicesStuff("after adding juice", ptr)

	// menu = append(menu, "Water")
	// ptr = &menu

	// printSlicesStuff("after adding water", ptr)

	// menu = append(menu, "cola")
	// ptr = &menu
	// printSlicesStuff("after adding cola", ptr)

	coffeTypes := []string{"espresso", "latte", "mocha", "capucino"}

	fmt.Println("ORiginal menu:", coffeTypes, len(coffeTypes))

	newArr := deleteElByIndex(coffeTypes, 1)
	fmt.Println("new arr with latte removed from it:", newArr)

	loopAndLog(newArr)

}

func deleteElByIndex(slice []string, index int) []string {
	return slices.Delete(slice, index, index+1)
}

func loopAndLog(slice []string) {
	for _, menuItem := range slice {
		fmt.Printf("%s\n", menuItem)
	}
}
