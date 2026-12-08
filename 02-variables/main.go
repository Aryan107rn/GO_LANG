package main

import "fmt"

// A const declaration is available at package scope as well as inside functions.
const courseName = "Go fundamentals"

func main() {
	// var declares a variable; an explicit type may be supplied.
	var age int = 20
	// The type can be inferred from the initial value.
	var name = "Aryan"
	// Short declaration is concise and only valid inside a function.
	score := 95.5

	// Declare multiple variables in one statement.
	first, second := "Go", "learner"
	// A variable declared without a value receives its type's zero value.
	var count int      // 0
	var message string // ""
	var ready bool     // false

	// A grouped var declaration is useful for related variables.
	var (
		attempts int    = 3
		language string = "Go"
	)

	// Reassign with =; := would declare a new variable instead.
	age = age + 1
	fmt.Println(courseName, age, name, score, first, second)
	fmt.Println(count, message, ready, attempts, language)
}
