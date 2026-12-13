package main

import (
	"log"
	"os"
)

func main() {
	if err := os.MkdirAll("Downloads/static/images", 0755); err != nil {
		log.Fatal(err)
	}
}
