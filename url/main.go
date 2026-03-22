package main

import (
	"fmt"
	"net/url"
)

// Checking the query params

const query string = "https://wooadventure.ebslonserver3.com/destinations?isPopular=true&interest=Family+Vacation"

func main() {

	fmt.Println("Lets start with handling URL")

	result, _ := url.Parse(query)

	// fmt.Println(result.Scheme)
	// fmt.Println(result.Host)
	// fmt.Println(result.Path)
	// fmt.Println(result.Port())
	// fmt.Println(result.RawQuery)

	queryParams := result.Query()

	// fmt.Println(queryParams)
	for _, value := range queryParams {
		fmt.Println(value)
	}

	newUrl := &url.URL{
		Scheme: "https",
		Host:   "deepak",
		Path:   "/about",
	}

	anotherURl := newUrl.String()

	fmt.Println(anotherURl)
}
