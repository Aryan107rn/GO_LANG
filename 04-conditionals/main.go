package main

import "fmt"

func main() {
	score := 82
	// if conditions do not use parentheses; braces are required.
	if score >= 90 {
		fmt.Println("A")
	} else if score >= 80 {
		fmt.Println("B")
	} else {
		fmt.Println("Keep practicing")
	}

	// An if may start with a short-lived variable scoped to the if statement.
	if remainder := score % 2; remainder == 0 {
		fmt.Println("even")
	} else {
		fmt.Println("odd")
	}

	// switch selects the first matching case; break is automatic.
	day := "Monday"
	switch day {
	case "Saturday", "Sunday":
		fmt.Println("weekend")
	case "Monday":
		fmt.Println("start of week")
	default:
		fmt.Println("weekday")
	}
}
