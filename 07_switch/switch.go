package main

import (
	"fmt"
	"time"
)
func main() {
	//simple switch

	day := 5;

	switch day {
	case 1: 
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	case 4:
		fmt.Println("Thursday")
	case 5:
		fmt.Println("Friday")
	case 6:
		fmt.Println("Saturday")
	case 7:
		fmt.Println("Sunday")
	default:
		fmt.Println("Invalid day")
	}

	// multiple condition switch
	 switch time.Now().Weekday(){
	 case time.Saturday, time.Sunday : 
		fmt.Println("It's the weekend")
	default:
		fmt.Println("It's a weekday")
	 }

	 // type switch
	 whoAmI := func(i interface{}) {
		switch v := i.(type) {
			case bool:
				fmt.Println("I am a boolean")
			case int:
				fmt.Println("I am an integer")
			case string:
				fmt.Println("I am a string")
			case float64:
				fmt.Println("I am a float")
			default:
				fmt.Println("I am an unknown type", v)
		}
	 }
	 whoAmI(true)
	 whoAmI(1)
	 whoAmI("Hello")
	 whoAmI(1.5)
	 whoAmI(nil)
	 whoAmI(struct{name string}{name: "Kanchan"})
	 whoAmI(func() {
		fmt.Println("I am a function")
	 })
}
