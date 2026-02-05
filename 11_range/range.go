package main

import "fmt"

//iterating over data structures
func main() {
	nums := []int {1,2,3,4,5}

	//using for loop
	for i:= 0; i < len(nums); i ++ {
		fmt.Println(nums[i])
	}

	var sum int = 0
	for i , num := range nums {
		sum += num
		fmt.Println(num,i)
	}
	fmt.Println("Sum is", sum)


	//iterating over maps
	m := map[string]int {"price": 200, "qty": 10}

	for k, v := range m {
		fmt.Println(k, v)
	}

	name := "Kabin Giri"

	//c -> unicode code point rune
	// i -> starting byte of rune
	// inside 255 -> 1 byte
	for i,c := range name {
		fmt.Println(i,string(c))
	}



}
