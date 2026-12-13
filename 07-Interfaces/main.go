package main

import "fmt"

type UserActions interface {
	Shout()
	GetAge()
}

type User struct {
	Name  string
	Age   int
	Email string
}

// func (u User) String() string {
// 	return fmt.Sprintf("User:\nName:%s\nAge:%d\nEmails:%d", u.Name, u.Age, u.Email)
// }

func (u User) Shout() {
	fmt.Println("Hello", u.Name)
}

func (u User) GetAge() {
	fmt.Println("Your age is", u.Age)
}

type Admin struct {
	Age         int
	Email       string
	Premissions []string
}

func (a Admin) Shout() {
	fmt.Println("Hello", a.Email)
}

func (a Admin) GetAge() {
	fmt.Println("Your age is", a.Age)
}

func introduce(u UserActions) {
	u.Shout()
	u.GetAge()
}

type Greeter interface {
	Greet() string
}

func (u User) Greet() string {
	return "Hello I am the user with email:" + u.Email
}

func (a Admin) Greet() string {
	return "Hello I am the admin with email" + a.Email
}

func main() {
	user := User{
		Name:  "ata",
		Age:   24,
		Email: "ata@deniz.com",
	}

	introduce(user)

	admin := Admin{
		Age:         25,
		Email:       "admin@admin.com",
		Premissions: []string{"Read", "Write"},
	}

	introduce(admin)

	fmt.Println(user)

	fmt.Println(user.Greet())
	fmt.Println(admin.Greet())
}
