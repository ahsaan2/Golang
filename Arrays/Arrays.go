package main

import "fmt"

func main() {
	//var arr [5]int // Declaring an array of integers with size 5
	// 	var arr [5]int = [5]int{1, 2, 3, 4, 5} // Declaring and initializing an array of integers with size 5

	// 	fmt.Println(arr)
	// 	fmt.Println(arr[0])
	arr := [5]int{1, 2, 3, 4, 5} // Declaring and initializing an array of integers with size 5
	fmt.Println(arr)
	fmt.Println(arr[0])

	// Iterating over an array

	for i := 0; i < len(arr); i++ {
		fmt.Println(arr[i])
	}

	for index, value := range arr {
		fmt.Println("Index:", index, "Value:", value)
	}
}

/*
Arrays in golang are a fixed-size, ordered collection of elements of the same
type.
the size of an array is determined at the time of its decleration and cannot be c
changed later.

*/
