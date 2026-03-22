package main

import "fmt"


func main(){
	 number := 0
	fmt.Print("Enter a number : ")
	fmt.Scanln(&number)
	fmt.Println("here is your number" , number)
	fmt.Printf("Type of this %T",number)
}
