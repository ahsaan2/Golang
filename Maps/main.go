package main

import "fmt"

func main() {

	fmt.Println("Maps in Golang")

	hashMap := make(map[string]int)
	hashMap["alice"] = 23
	hashMap["Bob"] = 24

	fmt.Println(hashMap)
	// accessing the values
	fmt.Println(hashMap["alice"])

	for key, value := range hashMap {
		fmt.Println(key, value)
	}
	delete(hashMap, "alice")
	fmt.Println(hashMap)
	hashMap["alice"] = 43
	fmt.Println(hashMap)

	// go maps do not maintain insertion order
	
}

/*
A map is a data structure that stores data as key-value pairs, similar to a HashMap in java

creating a map ==>> make()

Method 1
hashMap := map[string]int

.. string is the key type
int is the value type
make() initialize the map so you can insert entries

Method 2

Using a map literal
hashMap := map[string]int

Accessing values done via key


*/
