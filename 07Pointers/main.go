package main

import "fmt"

func main() {
	// When we pass on something sometime the copy of the value is passed on and sometime the reference of the value is passed on.
	// When we pass on the copy of the value then any changes made to the value inside the function will not affect the original value outside the function.
	// But when we pass on the reference of the value then any changes made to the value inside the function will affect the original value outside the function.

	// So that why we use pointers in go to pass on the reference of the value instead of the copy of the value.
	// Pointers are used to store the memory address of a variable. We can use pointers to modify the value of a variable
	// inside a function and that change will be reflected outside the function as well.
	fmt.Println("Welcome to pointers in go")

	var ptr *int // This is a pointer variable that can store the memory address of an integer variable

	fmt.Println("The value of ptr is: ", ptr) //nil because it is not pointing to any memory address

	mynumber := 23
	var ptr2 = &mynumber // This is a pointer variable that is storing the memory address of the variable mynumber

	fmt.Println("The value of ptr2 is: ", ptr2)  // address
	fmt.Println("The value of ptr2 is: ", *ptr2) // value
}
