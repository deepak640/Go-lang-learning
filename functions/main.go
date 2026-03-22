package main

import "fmt"

func main() {
	fmt.Println("This is the function based code's")

	// lets go with parameters

	result := addition(4, 5)
	fmt.Println("Result : ", result)
	result = proAddition(1,2,3,4,5,6,7)
	fmt.Println("Result : ", result)

	greeter()
}

func addition(a int, b int) int {
	return a + b
}

func proAddition(values ...int) int {
	total := 0

	for _, val := range values {
		total += val
	}
	return total
}

func greeter() {
	fmt.Println("Hello deepak , Welcome Back!")
}
