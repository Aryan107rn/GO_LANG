package main

import "fmt"

func main() {
	// 1. Classic counter loop
	for i := 0; i < 3; i++ {
		fmt.Println("Step:", i)
	}

	// 2. Condition-only loop (like `while`)
	retries := 2
	for retries > 0 {
		fmt.Println("Retrying... remaining:", retries)
		retries--
	}

	// 3. `range` over a slice/string (index and value)
	ports := []int{3000, 5432, 8080}
	for idx, port := range ports {
		fmt.Printf("Index %d -> Port %d\n", idx, port)
	}
}