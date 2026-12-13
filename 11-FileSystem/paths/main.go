package main

import (
	"fmt"
	"path/filepath"
)

func main() {
	filePath := filepath.Join("config", "app.yaml")
	fmt.Println(filePath)                // config/app.yaml
	fmt.Println(filepath.Base(filePath)) // app.yaml
	fmt.Println(filepath.Ext(filePath))  // .yaml
}
