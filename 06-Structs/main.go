package main

import "fmt"

type User struct {
	Name        string
	Age         int
	Income      float64
	Nationality string
}

func (user User) Shout() {
	fmt.Println("Hello", user.Name)
}

func (user User) increaseAgeBy(num int) {
	user.Age = user.Age + num
}

func increaseAge(userPtr *User) {
	userPtr.Age++
}

func main() {
	user := User{
		Name:        "Ata",
		Age:         24,
		Income:      1500.00,
		Nationality: "TUR",
	}

	ptr := &user
	increaseAge(ptr)
	increaseAge(ptr)
	increaseAge(ptr)

	fmt.Println("User", user)
	fmt.Println("User name is", user.Name)
	user.Shout()
	user.increaseAgeBy(15)
	fmt.Println("USER", user)
}
