package main

import (
	"bufio" // efficiently read from and write to things like files, terminal input, network connections( puts a biffer b/w your program and the actual input/output source)
	"fmt"
	"os"
	"strconv"
)

func main() {
	fmt.Println("Welcome to our pizza app")
	fmt.Println("Please read our pizza from 1 to 9")

	reader := bufio.NewReader(os.Stdin)

	// hey reader, you have a method of reading a string
	input, _ := reader.ReadString('\n')     // read until the user presses enter
	fmt.Println("Thanks for rating", input) // this is of type String

	fmt.Printf("input is of type %T", input)

	// we want to add 1 to whatever the user is giving to us
	numRating, err := strconv.ParseFloat(input, 64)
	fmt.Println("Your rating plus 1 is:", numRating)
	if err != nil {
		fmt.Println(err)

	} else {
		fmt.Println("Your rating plus 1 is:", numRating+1)
	}

	age := "19"
	ageNum, err := strconv.Atoi(age) // Atoi is a function that converts a string to an integer
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Your age plus 1 is:", ageNum+1)
	}

}

/*
strconv in go is the package for converting strings to other data types and vice versa.
It provides functions for parsing strings into numeric types, converting numeric types to string,
and handling various formatting options. It is commonly used for tasks such as converting user input from
strings to integers or floating-point numbers, formatting numbers for display, and performing type conversions in Go.
*/
