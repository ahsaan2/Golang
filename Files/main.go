package main

import (
	"fmt"
	"io"
	"os"
)

// You can work with the files in golang using the packages
// such as os, io, bufio.

// You can create files, read their contents , write data , append content
// and delete files

// Reading a file
func main() {
	readfile()

	// write content to a file
	content := "this should be a new file"
	file, err := os.Create("./newFile.txt") // create a new file, or give error
	if err != nil {
		// fmt.Println("Error", err)
		// return
		panic(err)
	}
	// write the content to the file
	len, err := io.WriteString(file, content)
	checkNillError(err)

	fmt.Println("File created!", len)
	defer file.Close()
}

func readfile() {
	data, err := os.ReadFile("data.txt")
	checkNillError(err)
	fmt.Println(string(data))
}

func checkNillError(err error) {
	if err != nil {
		panic(err)
	}
}
