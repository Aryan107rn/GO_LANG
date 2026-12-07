package main

import "fmt"

func routeConcurrency(currency string)string{
	switch currency{
	case "INR":
		return "UPI/India Rail"
	case "USD","EUR":
		return "Card/Visa/Paypal"
	default:
		return "Currency Not supported"	
	}

}
func main(){
	fmt.Println(routeConcurrency("INR"))
	fmt.Println(routeConcurrency("USD"))
	fmt.Println(routeConcurrency("JPY"))	
}
