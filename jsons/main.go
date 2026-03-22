package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string
	Price    int
	Platform string
	Password string
	Tags     []string
}

func main() {
	fmt.Println("Let's start with JSON")
	// Convertjson()
	DecodeJSON()
}

func Convertjson() {
	courses := []course{
		{
			"Next JS",
			293243249,
			"learncodeonline.in",
			"123456",
			[]string{"web dev", "JS"},
		},
		{
			"Angular JS",
			293249,
			"learncodeonline.in",
			"123456",
			[]string{"web dev", "JS"},
		},
		{
			"React JS",
			299,
			"learncodeonline.in",
			"123456",
			[]string{"web dev", "JS"},
		},
	}

	finalJSON, err := json.Marshal(courses)

	if err != nil {
		fmt.Print(err)
	}

	fmt.Printf("%s\n", finalJSON)

}

func DecodeJSON() {
	courses := []byte(`{"Name":"Next JS","Price":293243249,"Platform":"learncodeonline.in","Password":"123456","Tags":["web dev","JS"]}`)

	var newCourse course

	isValid := json.Valid(courses)
	if isValid {
		fmt.Println("Its valid")
		json.Unmarshal(courses, &newCourse)
		fmt.Printf("%#v\n", newCourse)

	} else {
		fmt.Println("Not Valid")
	}
}
