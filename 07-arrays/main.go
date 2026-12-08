package main

import "fmt"

func main() {
	// An array's length is part of its type and cannot change.
	var scores [3]int // All elements start at the zero value (0).
	scores[0] = 91
	scores[1] = 84
	scores[2] = 77

	// Initialize all elements; inferred length uses [...].
	weekdays := [3]string{"Mon", "Tue", "Wed"}
	inferred := [...]int{10, 20, 30, 40}
	fmt.Println(scores, weekdays, inferred)
	fmt.Println("length:", len(scores))

	// Indexes start at zero. range visits each index and value.
	for index, value := range scores {
		fmt.Println(index, value)
	}

	// Arrays are values: assignment copies all array elements.
	copied := scores
	copied[0] = 0
	fmt.Println("original:", scores, "copy:", copied)
}
