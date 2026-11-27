package main

import "fmt"

func main() {
	X := 10
	P := &X // P is a pointer to X, it stores the memory address of X
	fmt.Println("Value of X:", X)
	fmt.Println("Address of X:", P)

	// go to the address stored in P and change the value there
	*P = 20 // Dereferencing P to change the value of X

	fmt.Println("Dereference the pointer P:", *P) // Dereferencing P to get the value of X
	fmt.Println("Value of X:", X)                 // since value is changed at the address, this will hold the new value now

}

/*

A pointer is a variable that stores the memory address of another variable.
In Go, pointers are used to reference values and allow for efficient manipulation of
data without copying the entire value.(that is pointers help you to access and modify the
value without making a copy of it)

&X -> Gets the memory address of variable X
*P -> Dereferences the pointer P to access the value stored at the memory address it points to

*/
