package main

import (
	"fmt"
	"slices"
)

//slice -> dynamic
// most used construct in go
// useful methods
func main() {
	// uninitialized slice is nil
	var nums []int

	fmt.Println(len(nums))

	fmt.Println(nums)
	fmt.Println(nums == nil)

	nums = append(nums, 2,3)

	var nums2 = make([]int, 5)

	//copy
	copy(nums2, nums)

	fmt.Println(nums, nums2)


	//creating slices using make()
	//capacity -> maximum numbers of element can fit
	// var fruits = make([]string, 2, 3)
	fruits :=[]string{}
	fruits = append(fruits, "apple", "banana", "mango")
	fruits = append(fruits, "jackfruit")
	
	fmt.Println(cap(fruits))
	fmt.Println(fruits)


	//slice operation
	var nums3 = []int{1,2,3,4,5,6,7,8,9}

	fmt.Println(nums3[1:4])

	fmt.Println(nums3[0:4])

	//slice package
	// var nums4 = []int{1,2,3,4,5,6,7,8,9}

	fmt.Println(slices.Equal(nums3, nums2))

}
