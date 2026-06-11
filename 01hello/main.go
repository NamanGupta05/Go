package main

import "fmt"

func main() {
	fmt.Println("Hello , World")
}

// package main
// In Go, every file starts with a package declaration.
// main is a special package name in Go. It tells the Go compiler that this package should produce an executable program rather than a reusable library.
// import "fmt"
// import is used to include packages that provide additional functionality.
// fmt is a standard library package for formatted I/O (Input/Output), including functions for printing to the console.
// fmt.Println() is a function from this package that prints output and adds a newline at the end.
// func main() { ... }
// func is the keyword to declare a function.
// main() is the entry point of a Go program. Execution of the program starts here.
// Every executable Go program must have a main function in the main package.
// fmt.Println("Hello, World")
// This prints the string "Hello, World" to the console.
// Println automatically adds a newline after the output, so the next console output will appear on a new line.
// Characteristics of This Program
// Executable: Since it’s in package main and has a main function, it can be compiled and run using go run or go build.
// Standard Output: Uses the standard library fmt for printing, which is idiomatic in Go.
// Simple Structure: Demonstrates Go’s minimal and clean syntax for defining functions and packages.

//Most functions in the fmt package do not return the types int or string directly except specifically formatted functions:

//go run main.go

// Case insensitive: Go is a case-sensitive language, so "Hello" and "hello" would be considered different identifiers.
// No semicolons: Go does not require semicolons at the end of statements, which contributes to its clean syntax.
// Automatic formatting: Go has a built-in tool called gofmt that automatically formats code according to standard conventions, making it easier to read and maintain.

//Everything is type in Go
