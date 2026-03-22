package main

import (
	"github.com/fatih/color"
)

func main(){
	cyan := color.New(color.FgCyan)
	cyan.Println("Here is about slice")
	var friendsList = []string{"deepak","piyush","priya","abhay","shikha","sarvagaya"}

	friendsList = append(friendsList, "priyanka","jeevesh")

	megenta := color.New(color.FgMagenta)
	megenta.Println("Here is friends",friendsList)

	friendsList = append(friendsList[:1],friendsList[3:]...)

	red := color.New(color.FgHiRed)
	red.Println("Here is friends excluding piyush and priya : ",friendsList)
}
