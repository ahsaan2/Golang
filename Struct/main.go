package main

import "fmt"

func main() {

	// there is no inheritance concept in golang
	// No super or parent
	ahsaan := User{
		"ahsaan",
		25,
		"ahsaan@gmail.com",
	}
	fmt.Println(ahsaan)
	fmt.Printf("ahsaan details are: %+v\n", ahsaan)

}

type User struct {
	Name  string
	Age   int
	Email string
}

// struct is a user-defined data type that groups multiple feilds
//  under a single type. Think of it like a java class that holds data, but Go structs do not have class inheritance or constructors built into the language

