package main

import "fmt"

const LoginToken string = "Cjdsnak" // this now becomes a public const because of capital L

func main() {
	var variableName string = "this is a variable"
	fmt.Println(variableName)
	fmt.Printf("Variable is of type: %T  \n", variableName)

	var isLoggedIn bool = true
	if isLoggedIn {
		fmt.Println("User is logged in")
		fmt.Printf("Variable is of type: %T \n", isLoggedIn)
	}

	var smallValue uint8 = 255
	fmt.Println("Small value is: ", smallValue)
	fmt.Printf("Variable is of type: %T \n", smallValue)

	var smallFloat float32 = 255.455
	fmt.Println("Small float value is: ", smallFloat)
	fmt.Printf("Variable is of type: %T \n", smallFloat)

	// Default values and some aliases:

	var anotherVariable int // default value is 0
	fmt.Println("Default value of anotherVariable is: ", anotherVariable)

	var anotherVariable2 string // default value is empty string
	fmt.Println("Default value of anotherVariable2 is: ", anotherVariable2)

	// implicit type

	// lexer checks and decided based on the value assigned to the vairable
	var website = "google.com" // type string is inferred
	fmt.Println("Website is: ", website)
	fmt.Printf("Variable is of type: %T \n", website)
	// website = 4

	// no var style, these are not allowed outside of a function

	numberOfUsers := 3000 // type int is inferred
	fmt.Println("Number of users is: ", numberOfUsers)
	fmt.Printf("Variable is of type: %T \n", numberOfUsers)
	fmt.Println("Login token is: ", LoginToken)
}
