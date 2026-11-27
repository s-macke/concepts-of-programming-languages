package main

import "fmt"

func main() {
	go fmt.Println("worker")
	fmt.Println("main")
}
