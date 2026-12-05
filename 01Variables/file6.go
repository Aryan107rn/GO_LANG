package main

import "fmt"

const maxAttempt = 5
func main(){
	var (
	maxRetries int     = 3
	baseDelay  float64 = 0.5
	region     string  = "ap-south-1"
)
	fmt.Println(maxRetries, baseDelay, region,maxAttempt)
}