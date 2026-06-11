package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("Welcome to Slices in go")

	var fruitList = []string{"Apple", "Mango", "Banana", "Grapes"}
	// Slices are like arrays but they are dynamic in size and they do not have a fixed size like arrays. We can add
	//  or remove elements from a slice and the size of the slice will automatically adjust itself. We do not need
	// to mention the size of the slice while declaring it. We can also declare a slice without initializing it and then we can append elements to it later.
	fmt.Printf("Type of fruitList is %T\n", fruitList) // Type of fruitList is []string

	fruitList = append(fruitList, "Papaya")
	// We can use the append function to add elements to a slice. The append function takes the slice and the element to be added as arguments and returns a new slice with the element added to it. We need to assign the result of the append function back to the original slice variable because the append function returns a new slice and does not modify the original slice.

	fmt.Println("Fruit list is: ", fruitList)
	fmt.Println("Length of the fruit list is: ", len(fruitList))

	fruitList = append(fruitList[1:])
	fmt.Println("Fruit list is: ", fruitList)

	fruitList = append(fruitList[1:3]) // last index is exclusive
	fmt.Println("Fruit list is: ", fruitList)

	highScores := make([]int, 4) // This is how we can create a slice using the make function. The make function takes the type of the slice and the length of the slice as arguments and returns a new slice of the specified type and length.
	//  The make function is used to create slices that are not initialized with any values. The elements of the slice
	// created using the make function will be initialized with the zero value of the type of the slice. In this case,
	// the elements of the highScores slice will be initialized with 0 because the type of the slice is int.

	fmt.Println("High scores are: ", highScores)

	highScores[0] = 234
	highScores[1] = 345
	highScores[2] = 456
	highScores[3] = 567
	//highScore[4] = 323 // this will not work because the length of the slice is 4 and we are trying to access the index 4 which is out of range. We need to use the append function to add elements to the slice if we want to add more elements than the initial length of the slice.	can work with append
	fmt.Println("High scores are: ", highScores)

	highScores = append(highScores, 678) // We can also append elements to a slice created using the make function. The append function will automatically adjust the size of the slice to accommodate the new element.
	fmt.Println("High scores are: ", highScores)

	sort.Ints(highScores)
	fmt.Println(highScores)

	fmt.Println("Are high scores sorted? ", sort.IntsAreSorted(highScores))

	//how to remove a value from slices based on index
	var courses = []string{"ReactJS", "NodeJS", "Angular", "VueJS"}
	fmt.Println("Courses are: ", courses)

	var index int = 2
	courses = append(courses[:index], courses[index+1:]...)
	fmt.Println("Courses are: ", courses)
}
