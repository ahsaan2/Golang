package main

import "fmt"

func main() {
	fmt.Println("functions in golang!")
	Sum(12, 2)

	proResult := proAdder(12, 12, 12, 14, 40, 10)
	fmt.Println("result is ", proResult)

	fmt.Println("Methods in GoLang!") // functions go into the structs (since we don't have classes here), called as methods
	ahsaan := User{"ahsaan", 25, "ahsaan@gmail.com", "Active"}
	fmt.Println(ahsaan)
	ahsaan.GetStatus()
	ahsaan.SetEmail()
}

func add() {
	fmt.Println("This is an add function")
}
func Sum(a int, b int) {
	fmt.Println("Value of a + b is:", a+b)
}

func proAdder(values ...int) int {
	result := 0
	for _, value := range values {
		result += value
	}
	return result
}

// Methods

type User struct {
	Name   string
	Age    int
	Email  string
	Status string
}

func (u User) GetStatus() {
	fmt.Println("user status is", u.Status)
}
func (u User) SetEmail() { // manipulates the email, but passes as the copy only. Does not really change the org object
	u.Email = "ahsaan1234@gmail.com"
	fmt.Println("Email of the user is", u.Email)
}
