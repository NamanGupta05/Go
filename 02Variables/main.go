package main

import "fmt"

// In go by using first letter as Capital we can make a variable public and if we use small letter as first letter then it is private
const LoginToken string = "ascsf" //Public variable
func main() {
	fmt.Println("Varibles")

	var username string = "Naman"
	fmt.Println(username)
	fmt.Printf("The type of username is %T\n", username)

	var isLoggedIn bool = true
	fmt.Println(isLoggedIn)
	fmt.Printf("The type of isLoggedIn is %T\n", isLoggedIn)

	var smallVal uint8 = 255
	fmt.Println(smallVal)
	fmt.Printf("The type of smallVal is %T\n", smallVal)

	var smallFloat float32 = 255.4544223423432
	fmt.Println(smallFloat)
	fmt.Printf("The type of smallFloat is %T\n", smallFloat)

	//default values and some aliases
	// for int 0 for string "" for bool false
	var anotherVariable string
	fmt.Println(anotherVariable)
	fmt.Printf("The type of anotherVariable is %T\n", anotherVariable)

	//implicit type
	var website = "learncodeonline.in"
	fmt.Println(website)
	fmt.Printf("The type of website is %T\n", website)

	//no var style
	//:= valrus operator
	// Inside any method u r allowed to ue valrus operator outside as global stuff u r not allowed to use such
	numberOfUsers := 3000
	fmt.Println(numberOfUsers)
	fmt.Printf("The type of numberOfUsers is %T\n", numberOfUsers)

	fmt.Println(LoginToken)
	fmt.Printf("The type of LoginToken is %T\n", LoginToken)
}
