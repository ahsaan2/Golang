package main

import (
	"fmt"
	"time"
)

// time package
// time.Time -> specific point in time (time.Now())

// creating a specific utc time

func main() {
	t := time.Date(2026, time.September, 28, 10, 30, 0, 0, time.UTC)

	fmt.Println("Specific UTC time:", t)

}

// Go gives you the tools which can help you to build exec executable files for windows, the linux executable files and for mac files 