package main

import "fmt"

func main() {
	// A slice is a flexible view over elements; unlike an array, it can grow.
	numbers := []int{10, 20, 30, 40, 50}
	fmt.Println("slice:", numbers, "len:", len(numbers), "cap:", cap(numbers))
	fmt.Println("index:", numbers[0], "sub-slice [1:4]:", numbers[1:4])

	// append returns the updated slice; always assign its result.
	numbers = append(numbers, 60, 70)
	fmt.Println("after append:", numbers)

	// make creates a slice with a chosen length and optional capacity.
	made := make([]int, 2, 5)
	made[0], made[1] = 7, 8
	made = append(made, 9)
	fmt.Println("made:", made, "len:", len(made), "cap:", cap(made))

	// copy copies up to the shorter of the source and destination lengths.
	destination := make([]int, len(numbers))
	copiedCount := copy(destination, numbers)
	fmt.Println("copied:", copiedCount, destination)

	// Iterate with index and value; use _ when the index is unnecessary.
	for index, value := range numbers {
		fmt.Println(index, value)
	}
}
