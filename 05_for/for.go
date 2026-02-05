package main

import "fmt"


func main() {
	// while loop

	fmt.Println("While Loop")
	i := 1;

	for i <=10 {
		fmt.Println(i)
		i++
	}

	//infinite loop 
	// for {
	// 	fmt.Println("Kabin is a golang developer")
	// }


	// classic for loop
	fmt.Println("Classic For Loop")
	for i := 1; i <=5; i++ {
		if i == 3 {continue;}
		fmt.Println(i)
	}

	//range
	fmt.Println("Using Range")
	for i := range 5 {
		fmt.Println(i)
	}

}