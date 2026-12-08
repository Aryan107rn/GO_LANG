package main

import "fmt"

func main() {
	a, b := 17, 5
	// Arithmetic operators: + - * / %. Integer division drops the remainder.
	fmt.Println(a+b, a-b, a*b, a/b, a%b)
	// Comparison operators produce bool values.
	fmt.Println(a == b, a != b, a > b, a <= b)
	// Logical operators combine bool expressions; && and || short-circuit.
	isAdult, hasTicket := true, false
	fmt.Println(isAdult && hasTicket, isAdult || hasTicket, !hasTicket)
	// Assignment operators update an existing variable.
	a += 3
	fmt.Println(a)
}
