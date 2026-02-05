package main

import "fmt"

//can just do a,b int if same data type
func add(a int, b int) int{
	return a + b
}

//can return multiple values also
func getLanguages() (string, string, string, bool) {
	return "golang", "java" , "C++", true
}

func processIt(fn func(a int) int) {
	fn(1)
}

func main() {

	result := add(3, 5)
	fmt.Println(result)

	fmt.Println(getLanguages())

	fn := func(a int) int {
		return 2
	} 

	processIt(fn)
}