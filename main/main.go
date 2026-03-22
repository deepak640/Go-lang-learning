package main

import (
	"fmt"
)

func main() {
	rating := 0
	fmt.Print("Give us ratings between 1 to 10: ")
	fmt.Scanln(&rating)
	fmt.Println("Thanks for giving us ratings")
 switch {
 case rating < 5:
		fmt.Println("We are sorry for your experience. We will try to improve.")
	case rating >= 5 && rating <= 8:
		fmt.Println("Thank you for your feedback! We're glad you had a good experience.")
	case rating > 8 && rating <= 10:
		fmt.Println("Wow! We're thrilled that you had an excellent experience!")
	default:
		fmt.Println("we can have rating of you atleast", rating+1,"next time! and thats sarcasm")
	}

}
