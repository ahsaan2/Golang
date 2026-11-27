/*
 Set: A set in golang is an abstract data structure that is used for storing a value without maintaing any particular order and without any duplicates.
 Although the Go language doesn't have a set data structure in-built, we can use the map data structure and implement the set using it.
 A set is a collection of elements without the key-value pair that we have in the map. 

 Implementation of set using a map:
*/

package main

import "fmt"

func main()  {
	// zoo acts as a set of strings
	zoo := map[string]struct{}{}

	// we can ad members to the set by setting the value of each key to the empty struct

	zoo["dog"] = struct{}{}
	zoo["cat"] = struct{}{}
	zoo["bird"] = struct{}{}

	if _, ok := zoo["dog"]; ok {
		fmt.Println("Dog is in the zoo")
	}

	if _, ok := zoo["cat"]; ok {
		fmt.Println("Cat is in the zoo")
	}
	// removing a member from the set is done by deleting the key from the map
	delete(zoo, "cat")

	// print set
	fmt.Println("Zoo members:", zoo)

	fmt.Println("Contains duplicate:", containsDuplicate())
}

// Q) Duplicate numbers: given an array of integers, return true if any value appears at least twice in the array.

func  containsDuplicate() bool  {
	arr := []int{1, 2, 3, 4, 5, 6, 6, 7, 8, 9, 10}

	// create a set (use of map)
	set := map[int]bool{} 	// map of type int to bool

	for i := 0; i < len(arr); i++ {
		// if it's already in the set, return true, otherwise add it to the set
		if _, ok := set[arr[i]]; ok {
			fmt.Println("Duplicate found:", arr[i])
			return true
		}
		set[arr[i]] = true // Adds an entry to the set with the value true. 6:true
	}
	return false
}