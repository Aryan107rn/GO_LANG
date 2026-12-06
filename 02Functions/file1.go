package main

import "fmt"

func add(a int,b int)int{
	return a+b
}

func multiply(a int,b int)int{
	return a*b
}
func main(){
fmt.Println(add(10,20))
fmt.Println(multiply(10,20))
}