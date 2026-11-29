package main

import (
	"fmt"
	"sort"
)

/*
Slice is a flexible and powerful data structure in Go that provides a dynamic view into the elements of an array. Unlike arrays,

Slices can grow and shrink in size, making them more versatile. They are built on top of arrays and provide a convenient way to work with sequences of elements.

*/

func main() {
	s := []int{1, 2, 3, 4, 5}
	fmt.Println(s)

	// length of slice
	fmt.Println(len(s))
	s = append(s, 6) // append adds an element to the end of the slice
	fmt.Println(s)

	var fruitList = []string{}
	fmt.Printf("Type of fruitlist is %T \n", fruitList)

	fruitList = append(fruitList, "Apple", "Banana", "Grapes", "Mango", "Orange") // append adds an element to the end of the slice
	fmt.Println(fruitList)

	// slicing an existing slice

	// fruitList = append(fruitList[1:3]) //extracting a portion of the slice, end is always exclusive, so it will extract elements from index 1 to 2
	fmt.Println(fruitList)

	// append re-allocate the memory and all of the values will be accomodated.

	// make() is a built-in function in Go that is used to create slices, maps, and channels.
	// It allocates and initializes the underlying data structure and returns a value of the specified type.

	highScores := make([]int, 3)
	highScores[0] = 234
	highScores[1] = 234
	highScores[2] = 234
	highScores = append(highScores, 400)

	fmt.Println("Create a slice with length 3", highScores)

	// create an initialized map
	hashMap := make(map[string]int)
	fmt.Println(hashMap)

	// remove a value from a slice based on index
	var courses = []string{}
	courses = append(courses, "Kotlin", "java", "javascript", "pythong")
	idx := 2
	courses = append(courses[:idx], courses[idx+1:]...)
	fmt.Println(courses)

	// Emptying a slice, set's all of the slice's elements to their zero value.
	// the length of the slice remains unchanged
	clear(courses)
	fmt.Println("cources are ", courses, "length of cources is", len(courses))
	sort.Ints(highScores)

}
