package main

import (
	"fmt"
	"runtime"
)

func barista() {
	fmt.Println("Barista: starting to make")
	fmt.Println("Barista: Done!")
}

func main() {
	fmt.Println(runtime.GOMAXPROCS(0))
}
