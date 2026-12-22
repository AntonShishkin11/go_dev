package main

import (
	"fmt"
	"os"
	"runtime"
)

func main() {
	username := os.Getenv("USER")
	if username == "" {
		username = os.Getenv("USERNAME")
	}

	fmt.Println("Username:", username)
	fmt.Println("Arguments:", os.Args[1:])
	fmt.Println("Go version:", runtime.Version())
}
