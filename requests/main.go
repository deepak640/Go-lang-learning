package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func main() {
	fmt.Println("Welcome to Request URL lesson")
	PostRequest()
	GetRequest()
}

func GetRequest() {
	const myurl = "http://localhost:3000/api/items"

	response, err := http.Get(myurl)

	if err != nil {
		panic(err)
	}
	defer response.Body.Close()

	dataByte, _ := io.ReadAll(response.Body)

	fmt.Println(string(dataByte))
}

func PostRequest() {
	const myurl = "http://localhost:3000/api/items"

	requestBody := strings.NewReader(`{
  "name": "New Item",
  "description": "This is a new item"
}`)

	res, err := http.Post(myurl, "application/json", requestBody)

	if err != nil {
		panic(err)
	}

	defer res.Body.Close()

	dataByte, _ := io.ReadAll(res.Body)

	fmt.Println(string(dataByte))

}


