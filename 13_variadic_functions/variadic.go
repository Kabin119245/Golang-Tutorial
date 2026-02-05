package main

import "fmt"



func add(nums ...int) int{
	total := 0
	for _, v := range nums {
		total += v
	}

	return  total
}


func main() {
	sum := add(2,2,2,2,2,2,2,2,7)

	nums := []int{8,8,5,3,6,7,98,9,9}


	fmt.Println("Sum of the slice is", 	add(nums...))


	fmt.Println("Sum is", sum)
}