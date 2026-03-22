package main

import (
	"fmt"
	"net/http"
)

func helloWorldHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello, World!")
}

func main() {
	fmt.Print("Server is running ! ")
	http.HandleFunc("/", helloWorldHandler)
	http.ListenAndServe(":8080", nil)
}
