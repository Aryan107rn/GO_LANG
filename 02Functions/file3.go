package main

import "fmt"

func increment(counter *int) {
	*counter += 1 // dereference pointer to update caller's int
}

func main() {
	count := 0
	increment(&count)
	increment(&count)
	fmt.Println("Count:", count) // prints 2
}