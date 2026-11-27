package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("If else statement!")
	loginCount := 23
	var result string

	if loginCount < 10 {
		result = "Less than 10!"
		fmt.Println(result)
	} else if loginCount > 10 {
		result = "Greater than 10"
		fmt.Println(result)
	} else {
		fmt.Println("Watch Out!")
	}

	// initialize a variable and put up a value in it

	if num := 11; num < 10 {
		fmt.Println("Num is less than 10")
	} else {
		fmt.Println("Num is not less than 10")
	}

	// LOOPS
	fmt.Println("Loops in GoLang!")
	days := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Friday", "Saturday"}
	fmt.Println(days)

	// for i := 0; i < len(days); i++ {
	// 	fmt.Println(days[i])
	// }

	// for i := range days {
	// 	fmt.Println(days[i])
	// }

	// for each loop

	for index, day := range days {
		fmt.Printf("index is %v and value is %v\n", index, day)
	}

	// Switch case
	fmt.Println("Switch case statements!")
	// generate the random number
	rand.Seed(int64(time.Now().Nanosecond()))
	diceNumber := rand.Intn(6)
	fmt.Println("value of dice is", diceNumber)

	switch diceNumber {
	case 1:
		fmt.Println("Dice value is 1")
	case 2:
		fmt.Println("Dice value is 2")
	case 3:
		fmt.Println("Dice value is 3")
		fallthrough
	case 4:
		fmt.Println("Dice value is 4")
		fallthrough
	case 5:
		fmt.Println("Dice value is 5")
	case 6:
		fmt.Println("Dice value is 6")
	default:
		fmt.Println("Moving to default")
	}
}
