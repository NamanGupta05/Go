package main

import "fmt"

func main() {
	fmt.Println("Welcome to array")

	var fruitlist [4]string // Compulsory to mention the size of the array in go and also the type of the array
	fruitlist[0] = "Apple"
	fruitlist[1] = "Mango"
	fruitlist[2] = "Banana"
	fruitlist[3] = "Grapes"

	fmt.Println("Fruit list is: ", fruitlist)
	fmt.Println("Length of the fruit list is: ", len(fruitlist))

	var veglist = [4]string{"Potato", "Tomato", "Onion", "Carrot"}
	fmt.Println("Veg list is: ", veglist)
	fmt.Println("Length of the veg list is: ", len(veglist))
}
