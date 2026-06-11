package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("Welcome to files in go")
	content := "This is a sample file content to go in a files"

	file, err := os.Create("./mylcogofile.txt")
	if err != nil {
		panic(err)
		// fmt.Println("Error creating file: ", err)
		// return
	}

	len, err := io.WriteString(file, content)
	if err != nil {
		panic(err)
	}
	fmt.Println("Length of content written: ", len)

	readFile("./mylcogofile.txt")
	defer file.Close()
}

func readFile(filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	fmt.Println("File content: ", string(data))
}
