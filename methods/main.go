package main

import "fmt"

func main() {
	fmt.Println("Lets study struct")
	deepak := User{"deepak", "ayushdeepnegi@gmail.com", true, 24}
	// fmt.Printf("Deepak details are: %+v\n", deepak)
	r := Rectangle{Length: 5, Width: 10}
	// fmt.Println(r.Area())
	r.SetLength(15)

	deepak.GetStatus()

	// fmt.Println("Length of the Rectangle is : ", r.Length)
}

func (r Rectangle) Area() float64 {
	return r.Length * r.Width
}

func (r *Rectangle) SetLength(newLength float64) {
	r.Length = newLength
}

type Rectangle struct {
	Length float64
	Width  float64
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

func (u User) GetStatus() {
	fmt.Println("Is user active : ", u.Status)
}
