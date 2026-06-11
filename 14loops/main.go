package main

import "fmt"

func main() {
	fmt.Println("Welcome to loops in go")

	days := []string{"Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	fmt.Println("Days are: ", days)

	for d := 0; d < len(days); d++ {
		fmt.Println(days[d])
	}

	for i := range days {
		fmt.Printf("index is %v and value is %v\n", i, days[i])
	}

	roughValue := 1

	for roughValue < 10 {
		if roughValue == 2 {
			goto lco
		}
		if roughValue == 5 {
			roughValue++
			continue
		}
		fmt.Println("Value is: ", roughValue)
		roughValue++
	}

lco:
	fmt.Println("This is lco label")
}
