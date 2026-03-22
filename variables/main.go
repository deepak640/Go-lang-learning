package main

import "fmt"


var x string = "Hello, World!"
var p = &x
var z = 22

func main(){

	fmt.Println(*p)
}
