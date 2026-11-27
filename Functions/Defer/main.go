package main

import "fmt"

// defer statement is used to scheduler a function call to execute when the
// surronding function is about to finish
// It is commonly used for closing files, releasing resources, unblocking mutexes, and cleaning up after operations

func main() {
	defer fmt.Println("World")
	defer fmt.Println("One")
	defer fmt.Println("Two")
	defer fmt.Println("three")
	fmt.Println("Defer stores values in a stack and they get pulled out as LIFO")
	myDefer() // 0 1 2 3 4
	// world one two three
	// ans = Defer stores ..., 4, 3, 2, 1, three, two one world

}

func myDefer() {
	for i := 0; i < 5; i++ {
		defer fmt.Println(i) // 4, 3, 2, 1
	}
}
