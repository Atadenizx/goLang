package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	data := "Welcome to the Go programming language!"
	filePath := "text.txt"
	err := os.WriteFile(filePath, []byte(data), 0644)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Done writing")

	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(content))

	file2, err := os.Create("file-via-create.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := file2.Close(); err != nil {
			fmt.Println(err)
		}
	}()

	_, err = file2.WriteString("Write string cuntion something")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Done")
}
