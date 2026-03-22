package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
)

func main() {
	fmt.Println("Welcome to files in go lang")
	content := "Hello here is deepak using file handling in go lang"
	filePath := "./goFile.txt"
	file, err := os.Create(filePath)

	if err != nil {
		panic(err)
	}
	defer file.Close()
	length, err := io.WriteString(file, content)

	if err != nil {
		panic(err)
	}
	fmt.Println("Length is:", length)
	readFile(filePath)
}

func readFile(fileName string) {
	databyte, err := ioutil.ReadFile(fileName)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("Text data inside the file", string(databyte))
}
