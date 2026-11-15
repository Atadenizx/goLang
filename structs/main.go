package main

import "fmt"

type User struct {
	Name        string
	Age         int
	Income      float64
	Nationality string
}

func main() {
	user := User{
		Name:        "Ata",
		Age:         24,
		Income:      1500.00,
		Nationality: "TUR",
	}

	fmt.Println("User", user)
	fmt.Println("User name is", user.Name)

}
