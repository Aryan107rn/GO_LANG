package main

import "fmt"

func statusLabel(code int) string {
	if code >= 200 && code < 300 {
		return "ok"
	} else if code == 404 {
		return "not_found"
	} else {
		return "error"
	}
}

func main() {
	label := statusLabel(201)
	if label != "error" {
		fmt.Println("Response status:", label)
	}
}