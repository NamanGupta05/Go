package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Welcome to out pizza app")
	fmt.Println("Please rate our pizza between 1 to 5: ")

	// 	Using fmt.Scan
	// var num int
	// fmt.Scan(&num)

	// 👉 Ye directly int le leta hai ✔
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')

	fmt.Println("Thanks for rating, ", input)

	//numRating := input + 1 // This will give an error because we cannot add a string and an integer
	// If we use only input in the brackets it include /n along  with 4 so we have to remove that /n from the input and then we can convert it to a number
	numRating, err := strconv.ParseFloat(strings.TrimSpace(input), 64)
	if err != nil {
		fmt.Println("Invalid input. Please enter a number between 1 and 5.")
		return
	} else {
		fmt.Println("Adding 1 to ur rating", numRating+1)
	}

}
