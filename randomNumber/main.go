package main

import (
	"deepak/random.net/random"

	"github.com/fatih/color"
)



func main(){

	green := color.New(color.FgHiMagenta)
	green.Printf("Your lucky number is %d!\n", random.Number())
}
