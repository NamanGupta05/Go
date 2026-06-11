package main

import (
	"fmt"
	"io"
	"net/http"
)

const url = "https://pkg.go.dev/runtime"

func main() {
	fmt.Println("Welcome to web request in go")
	response, err := http.Get(url)

	if err != nil {
		panic(err)
	}
	fmt.Println("Response received: ", response)

	defer response.Body.Close() //Its our responsibility to close the response body after we are done with it. We can use defer to ensure that it gets closed even if there is an error in the middle of our code.

	databytes, err := io.ReadAll(response.Body) //is used to read the response body and it returns the body as a byte slice and an error if there is any. We can convert the byte slice to a string to get the actual content of the response.
	if err != nil {
		panic(err)
	}
	fmt.Println("Response body: ", string(databytes))
}
