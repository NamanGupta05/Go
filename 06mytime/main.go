package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Welcome to my time app")

	presentTime := time.Now()
	fmt.Println("Present time is: ", presentTime)

	//Given in the documentation of time package we can use the format function to format the time in a specific way
	fmt.Println(presentTime.Format("01-02-2006 Monday 15:04:05"))

	// date time timezone
	createdDate := time.Date(2020, time.April, 5, 23, 0, 0, 0, time.UTC)
	fmt.Println("Created date is: ", createdDate)
	fmt.Println(createdDate.Format("01-02-2006 Monday 15:04:05"))
}

// GOOS = "Linux" go build
// GOOS = "Windows" go build
// GOOS = "Darwin" go build	 can be used to build the executable for different operating systems

// Memory management in go is done by the garbage collector which automatically frees up the memory that is no longer being used by the program.
// This helps to prevent memory leaks and makes it easier for developers to write efficient code without worrying about manual memory management.

//NEW() // This is a built-in function in Go that allocates memory for a new variable of a specified type and returns a pointer to it.
// It is used to create new instances of structs, slices, maps, and other types in Go.
//Allocate memory but no INIT
// you will get a memory address
// zeroed storage

//make() // This is another built-in function in Go that is used to create and initialize slices, maps, and channels.
// It allocates memory for the specified type and returns a reference to it. Unlike NEW(), make() also initializes the
// underlying data structure, making it ready for use immediately after creation.
// Allocate memory and INIT
// you will get a memory address
// non-zeroed storage

/*
Garbage Collection trigger percentage
“GOGC controls the trade-off between memory usage and CPU overhead by adjusting when garbage collection is triggered.”
import "runtime/debug"
debug.SetGCPercent(50)
The GOGC variable sets the initial garbage collection target percentage. A collection is triggered when the ratio of freshly allocated data to live data remaining after the previous collection reaches this percentage.
The default is GOGC=100. Setting GOGC=off disables the garbage collector entirely. runtime/debug.SetGCPercent allows changing this percentage at run time.
*/
