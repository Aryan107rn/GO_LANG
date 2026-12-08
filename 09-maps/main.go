package main

import "fmt"

func main() {
	// A map associates keys with values. Its iteration order is unspecified.
	ages := map[string]int{"Mina": 22, "Leo": 25}
	// make creates an initially empty map ready for assignments.
	scores := make(map[string]int)

	// Add or replace a key's value.
	ages["Mina"] = 23
	ages["Sam"] = 19
	scores["math"] = 95

	// A missing key returns the value type's zero value. Use the comma-ok
	// form to distinguish a missing key from a key holding that zero value.
	age, exists := ages["Mina"]
	missingAge, missingExists := ages["Unknown"]
	fmt.Println(age, exists, missingAge, missingExists)

	// Delete is safe even when the key does not exist.
	delete(ages, "Sam")

	// range visits map entries in no guaranteed order.
	for name, years := range ages {
		fmt.Println(name, years)
	}
	fmt.Println("scores:", scores, "entries:", len(ages))
}
