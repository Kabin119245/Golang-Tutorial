package main

import "fmt"

//by value
func changeNum(num int) {
	num = 5

	fmt.Println("In change num", num)
}

func changeNumByReference(num *int) {
	*num = 10

	fmt.Println("In change num", *num)
}


func main() {
	var num int = 1

	 changeNumByReference(&num)

	fmt.Printf("Memory address of %d is	 %p\n", num, &num)
	fmt.Println("In main function ", num)
}