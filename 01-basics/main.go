// Package main makes this directory an executable Go program.
package main

import "fmt" // Import the standard formatting and printing package.

func main() { // Execution of this program starts here.
	// Println prints each value separated by spaces, followed by a newline.
	fmt.Println("Hello, Go!")
	fmt.Print("Print keeps the cursor on this line; ")
	fmt.Printf("Printf formats values, for example %d\n", 42)
}
