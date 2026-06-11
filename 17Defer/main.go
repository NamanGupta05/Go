package main

import "fmt"

func main() {
	fmt.Println("Welcome to defer in go")
	// Follows LIFO order for multiple defer statements
	defer fmt.Println("World")
	defer fmt.Println("One")
	defer fmt.Println("twop")
	fmt.Println("Hello")
	MyDefer()
}

func MyDefer() {
	for i := 0; i < 5; i++ {
		defer fmt.Println(i)
	}
}
