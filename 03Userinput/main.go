package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	welcome := "Welcome to the user input"
	fmt.Println(welcome)

	// comma error syntax
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter  the rating for our Pizza:")

	//comma ok syntax/ error ok synatx
	//There is no try catch as language thinks that u treat the error as true or false or variable

	// We will get an input from the user and we will store it in the variable called input and if there is an error then we will store it in the variable called err
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading input:", err)
		return
	}
	fmt.Println("Thanks for rating,", input)
	fmt.Printf("Type of input is %T\n", input)

}
