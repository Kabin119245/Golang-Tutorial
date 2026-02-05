package main

import "fmt"

// there is no ternary operator in go

func checkLeapYear() {
	var year int;

	year = 2024;

	if((year % 4 == 0 && year % 100 != 0) || year % 400 == 0) {
		fmt.Println("Leap year")
	} else {
		fmt.Println("Not a leap year")
	}
}


func main() {
	var age int;
	age = 17;

	if age > 16 && age < 18 {
		fmt.Println("You are not eligible to vote but can have a driving license")
	} else if age >= 18 {
		fmt.Println("You are eligible to vote")
	} else {
		fmt.Println("You are not eligible to vote")
	}
	checkLeapYear()
}

