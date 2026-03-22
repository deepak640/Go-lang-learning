package main

import "fmt"

var score int = 2

func checkGrade(){
	if score >= 85 {
		fmt.Println("pass")
	}else{
		fmt.Println("fail")
	}
}

func main(){
	checkGrade()
}
