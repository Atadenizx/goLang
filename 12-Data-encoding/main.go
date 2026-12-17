package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
)

type User struct {
	Name     string `json:"name"` // renames the Name to name in json
	Age      int    `json:"age"`
	Phone    string
	isActive bool
}

func main() {
	demoUser := User{
		Name:     "Jane",
		Age:      24,
		Phone:    "123",
		isActive: true,
	}

	byteSlice, err := json.Marshal(demoUser)
	if err != nil {
		log.Fatal(err)
	}

	marshalled := string(byteSlice)

	fmt.Println("marshalled", marshalled)

	var user User

	err = json.Unmarshal([]byte(marshalled), &user)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Unmarshalled:", user)

	data := "Welcome to the go world"

	encoded := base64.StdEncoding.EncodeToString([]byte(data))
	fmt.Println(encoded)
	byteSlice, err = base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(byteSlice))

}
