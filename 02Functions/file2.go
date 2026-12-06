package main

import (
	"errors"
	"fmt"
)

func divide(a int,b int)(int,error){
	if(b==0){
		return 0,error.New("cannot divide by zero")
	}
	return /b,nil

}

func main(){
	result,err:=divide(100,25)
	if(err!=nil){
		fmt.Println("Error;",err)
		return	
	}
	fmt.Println("Result:",result)

	onlyVal,_:=divide(100,0)
	fmt.Println("Only Value:",onlyVal)
}