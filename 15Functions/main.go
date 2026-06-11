package main

import "fmt"

func main() {
	fmt.Println("Welcome to functions in go")
	greeter()
	greeter2()

	result, name := proAdder(1, 2, 3, 4, 5)
	fmt.Println("the sum of 2 and 3 is: ", adder(2, 3))
	fmt.Println("Pro sum is: ", result, "Name is: ", name)
}

func adder(val1 int, val2 int) int {
	return val1 + val2
}

// two values return krni ho toh
func proAdder(values ...int) (int, string) {
	sum := 0
	for _, val := range values {
		sum += val
	}
	return sum, "Naman"
}
func greeter2() {
	fmt.Println("Hello from greeter2")
}

func greeter() {
	fmt.Println("Namaste from golang")
}
