package main

import "fmt"

func main() {
	// Go's for loop with init, condition, and post statements.
	for i := 0; i < 3; i++ {
		fmt.Println("counter", i)
	}

	// A for loop with only a condition behaves like a while loop.
	remaining := 2
	for remaining > 0 {
		fmt.Println("remaining", remaining)
		remaining--
	}

	// range gives index and value when iterating over a slice.
	colors := []string{"red", "green", "blue"}
	for index, color := range colors {
		fmt.Println(index, color)
	}
	// Use _ to ignore a value you do not need.
	for _, color := range colors {
		if color == "green" {
			continue // Skip to the next iteration.
		}
		fmt.Println("not green:", color)
	}
	// break exits the nearest loop.
	for i := 0; i < 5; i++ {
		if i == 2 {
			break
		}
	}
}
