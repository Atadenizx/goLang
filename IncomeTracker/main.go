package main

import (
	"fmt"
	"slices"
)

func main() {
	incomes := []float64{}

	for {
		fmt.Println("\n===== INCOME TRACKER =====")
		fmt.Println("1. Add income")
		fmt.Println("2. List incomes")
		fmt.Println("3. Calculate total")
		fmt.Println("4. Edit an income")
		fmt.Println("5. Delete an income")
		fmt.Println("6. Exit")

		var choice int

		fmt.Print("\nChoose an option: ")
		_, err := fmt.Scanln(&choice)

		if err != nil {
			fmt.Println("Invalid input!")
			continue
		}

		switch choice {
		case 1:
			var income float64
			fmt.Print("\nEnter income: ")
			_, err := fmt.Scanln(&income)

			if err != nil {
				fmt.Println("Invalid input!")
				continue
			}

			incomes = append(incomes, income)

			fmt.Println(income, "has been added to your incomes")
		case 2:
			var totalIncome float64
			for _, income := range incomes {
				totalIncome += income
				fmt.Println("Income:", income)
			}
		case 3:
			var totalIncome float64
			for _, income := range incomes {
				totalIncome += income
			}
			fmt.Println("Total income:", totalIncome)
		case 4:
			fmt.Println("Please choose an income from below, type in it's list number to choose")
			for i, income := range incomes {
				fmt.Println(i+1, "-", income)
			}
			var choice int
			_, err := fmt.Scanln(&choice)
			if err != nil {
				fmt.Println("Invalid input, returning to menu")
				continue
			}

			fmt.Print("Please enter new income")
			var newIncome float64
			_, err2 := fmt.Scanln(&newIncome)
			if err2 != nil {
				fmt.Println("Invalid input, returning to menu")
				continue
			}

			incomes[choice-1] = newIncome

			fmt.Println("Chosen income has been edited successfully, returning to menu...")
			continue

		case 5:
			fmt.Println("Please choose an income from below, type in it's list number to choose")
			for i, income := range incomes {
				fmt.Println(i+1, "-", income)
			}
			var choice int
			_, err := fmt.Scanln(&choice)
			if err != nil {
				fmt.Println("Invalid input, returning to menu")
				continue
			}
			incomes = slices.Delete(incomes, choice-1, choice)
			fmt.Println("Chosen income has been deleted successfully, returning to menu...")
			continue
		case 6:
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Unkown option!")
		}
	}
}
