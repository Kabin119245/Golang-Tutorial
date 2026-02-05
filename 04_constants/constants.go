package main

import "fmt"

const age = 25;



func main() {
	const name string = "Kanchan"

	// name = "Kabin" // error: cannot assign to name

	var age int = 29;

	const (
		PORT = 8080
		HOST = "localhost"
	)

	fmt.Println(age)

	fmt.Println(name, age)

	fmt.Println(PORT, HOST)
}

