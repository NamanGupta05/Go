package main

import "fmt"

func main() {
	fmt.Println("Welcme to struct in go")
	// no inheritance in go but we can achieve the same thing by using struct and embedding
	// No super or parent
	naman := User{"Naman", "naman@dev.io", true, 12}
	fmt.Println(naman)
	fmt.Printf("naman details are %+v\n", naman)
	fmt.Printf("Name is %v and email is %v\n", naman.Name, naman.Email)
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}
