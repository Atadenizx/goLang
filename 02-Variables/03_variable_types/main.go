package main

import (
	"fmt"
	"net/http"
)

func getUser() (user string, age int) {
	user = "deniz"
	age = 24
	return user, age
}

// named return value
func estimateBrewTime(cupsQty, secondsPerCup int) (totalTimeInSecodns int) {
	totalTimeInSecodns = cupsQty * secondsPerCup
	return totalTimeInSecodns
}

func hello(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(w, "helloooo\n")
}

func main() {
	// userName, yas := getUser()

	// fmt.Println(userName, yas)

	// greet := func() (greeting string) {
	// 	greeting = "HEllo"
	// 	return greeting
	// }

	// greet()

	http.HandleFunc("/hello", hello)
	http.ListenAndServe(":8090", nil)
}
