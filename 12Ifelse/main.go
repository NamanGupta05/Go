package main

import "fmt"

func main() {
	fmt.Println("If else in golang")

	loginCount := 23
	var result string

	if loginCount < 10 {
		result = "Regular user"
	} else if loginCount > 10 && loginCount < 20 {
		result = "Frequent user"
	} else if loginCount > 20 && loginCount < 30 {
		result = "Power user"
	} else {
		result = "Unknown user"
	}

	fmt.Println("Result is ", result)

	if num := 10; num < 20 {
		fmt.Println("Num is less than 20")
	} else {
		fmt.Println("Num is greater than 20")
	}

}
