package main

import (
	"fmt"
	"io"
	"net/http"
)

const url = "https://negi-dev.vercel.app"

func main() {
	fmt.Println("Let's start with Web Request ...")

	res, err := http.Get(url)

	HandleError(err)

	fmt.Printf("Response is of type : %T\n", res)

	defer res.Body.Close()

	data,err :=io.ReadAll(res.Body)

	HandleError(err)

	content := string(data)

	fmt.Println(content)
}

func HandleError(err error) {
	if err != nil {
		panic(err)
	}

}
