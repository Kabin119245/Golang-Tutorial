package main

import "fmt"



func main() {
	var nums [5]int 

	fruits := [4]string{"apple", "banana", "orange", "mango"}
	fmt.Println("Size of fruits array is", len(fruits))

	fmt.Println(fruits)

	nums[0] = 1

	fmt.Println(nums[0])

	//array length
	fmt.Println(len(nums))

	//print array
	fmt.Println(nums)


	//2d array
	num := [2][2]int{{1,0},{0,1}}
	fmt.Println("2D array is", num)
}
