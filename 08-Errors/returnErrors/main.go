package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("coffe_orders.txt")

	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("THis fiLE DOES NTO EXISTS")
		} else {
			fmt.Println("GENERAL FILE OPENING ERR", err)
		}
		return
	}

	fmt.Println("SUccessfully accessed file:", file.Name())
}
