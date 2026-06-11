// package main

// import "fmt"

// func main() {
// Methods are functions with a receiver argument
// A method is a function that is associated with a type. The receiver appears in its own argument list between the func keyword and the method name.
// The receiver can be either a struct or a non-struct type. The receiver can be a value type or a pointer type.
// 	fmt.Println("Welcome to methods in go")
// }

package main

import "fmt"

func main() {
	fmt.Println("Welcme to struct in go")
	// no inheritance in go but we can achieve the same thing by using struct and embedding
	// No super or parent
	naman := User{"Naman", "naman@dev.io", true, 12, 1}
	fmt.Println(naman)
	fmt.Printf("naman details are %+v\n", naman)
	fmt.Printf("Name is %v and email is %v\n", naman.Name, naman.Email)
	naman.GetStatus()
	naman.NewEmail()
	fmt.Printf("Name is %v and email is %v\n", naman.Name, naman.Email)

}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
	oneAge int
}

func (u User) GetStatus() bool {
	fmt.Println("User status is: ", u.Status)
	return u.Status
}

// Yh actual email chnge nhi krta bcz whi copy pass ho rhi h na ki reference
func (u User) NewEmail() {
	u.Email = "namgupta2@email.com"
	fmt.Println("New email is: ", u.Email)

}
