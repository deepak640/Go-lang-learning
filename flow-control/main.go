package main

import "fmt"

func main() {
	fmt.Println("If else in GO lang !")

	loginCount := 30
	var result string
	if loginCount < 20 {
		result = "New User"
	} else if loginCount < 10 {
		result = "Bore User"
	} else {
		result = "Old User"
	}

	fmt.Println(result)
}
