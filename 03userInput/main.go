package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	welcomeMessage := "Welcome to user input"
	fmt.Println(welcomeMessage)

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter the reading for our pizza: ")

	// whatevr this reader actually reads, i want to store it in a variable

	// comma ok syntax, or error ok syntax (we don't have try catch in golang,

	input, err := reader.ReadString('\n')
	fmt.Println("Thanks for reading", input)
	print(err)

}

/*
bufio package: stands for buffered I/O, it is used to read and write data effeciently by using a buffer,
instead of performing an I/O operation for every smalll piece of data.

*/
