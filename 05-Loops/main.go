package main

import "fmt"

func main() {
	// for {
	// 	var order string
	// 	fmt.Println("Enter your coffe name (or type exit to quit)")
	// 	fmt.Scanln(&order)

	// 	if order == "exit" {
	// 		fmt.Println("Exiting programme")
	// 		break
	// 	}

	// 	if order == "" {
	// 		fmt.Println("Please enter a valid order")
	// 		continue
	// 	}

	// 	fmt.Println("Preparing your order", order)
	// }

	dailyIncomeForWeek := []float64{120.64, 44.50, 34.67, 89.99, 97.65, 102.03, 102.65}
	daysOfWeek := [7]string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}
	workingDaysOfWeekSlice := daysOfWeek[:5]

	var totalIncome float64

	for index, day := range workingDaysOfWeekSlice {
		income := dailyIncomeForWeek[index]
		fmt.Println("income for", day, " is ", income)
		totalIncome = totalIncome + income
	}

	fmt.Println("Total income is: ", totalIncome)
	fmt.Println(0.1 + 0.2)
}
