package main

import "fmt"

// Parameter names may share a type: (a, b int). Functions can return values.
func add(a, b int) int {
	return a + b
}

// Multiple return values are common; these examples return two ordinary values.
func minMax(numbers []int) (int, int) {
	smallest, largest := numbers[0], numbers[0]
	for _, number := range numbers[1:] {
		if number < smallest {
			smallest = number
		}
		if number > largest {
			largest = number
		}
	}
	return smallest, largest
}

// A variadic parameter accepts zero or more values and is available as a slice.
func sum(numbers ...int) int {
	total := 0
	for _, number := range numbers {
		total += number
	}
	return total
}

func main() {
	fmt.Println("sum:", add(3, 4))
	low, high := minMax([]int{8, 2, 10, 4})
	fmt.Println("min/max:", low, high)
	fmt.Println("variadic:", sum(1, 2, 3))
	values := []int{4, 5}
	// Pass a slice's elements to a variadic function with ...
	fmt.Println("expanded slice:", sum(values...))
}
