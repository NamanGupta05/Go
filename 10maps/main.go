package main

import "fmt"

func main() {
	fmt.Println("Welcome to maps in go")

	languages := make(map[string]string)

	languages["Js"] = "Javascript"
	languages["Py"] = "Python"
	languages["Rb"] = "Ruby"

	fmt.Println("Languages: ", languages)
	fmt.Println("Js is short for: ", languages["Js"])

	delete(languages, "Rb")
	fmt.Println("Languages after deleting Rb: ", languages)

	for key, value := range languages {
		fmt.Printf("for key%v, value is %v\n", key, value)
		fmt.Println("Key is: ", key, " and value is: ", value)
	}
}
