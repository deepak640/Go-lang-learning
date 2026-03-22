package main

import "fmt"

// Defer follows last in first out  

func main()  {
	defer fmt.Println("World")
	fmt.Println("Hello")
}
