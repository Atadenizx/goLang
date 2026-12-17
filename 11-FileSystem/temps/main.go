package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	tempFile, err := os.CreateTemp("", "logs.txt")
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		fmt.Println("Removing the temp file named:", tempFile.Name())
		_ = os.Remove(tempFile.Name())
	}()

	_, err = tempFile.Write([]byte("Hello from temp file\n"))
	if err != nil {
		log.Fatal(err)
		tempFile.Close()
	}
}
