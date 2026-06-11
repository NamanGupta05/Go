package main

import (
	"fmt"
	"math/rand"
)

func main() {
	fmt.Println("Welcome to switch in go")
	// switch is a control statement that allows us to execute a block of code based on the value of a variable.
	// It is similar to if-else statements but it is more concise and easier to read when we have multiple conditions to check.

	// r := rand.New(rand.NewSource(time.Now().UnixNano()))
	// diceNumber := r.Intn(6) + 1
	diceNumber := rand.Intn(6) + 1
	fmt.Println("Dice number is: ", diceNumber)

	switch diceNumber {
	case 1:
		fmt.Println("Dice value is 1 and you can move")
	case 2:
		fmt.Println("Dice value is 2 and you can move")
	case 3:
		fmt.Println("Dice value is 3 and you can move")
		fallthrough // This will execute the next case as well even if the condition is not met. It is used to execute multiple cases for the same value of the variable. It is not recommended to use fallthrough in go because it can lead to unexpected behavior and it can make the code harder to read and understand.
	case 4:
		fmt.Println("Dice value is 4 and you can move")
	case 5:
		fmt.Println("Dice value is 5 and you can move")
	case 6:
		fmt.Println("Dice value is 6 and you can move")
	default:
		fmt.Println("Invalid dice value")
	}
}
