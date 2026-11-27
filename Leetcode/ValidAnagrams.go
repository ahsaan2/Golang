package main
import "fmt"

// Anagrams: An anagram is a word or phrase formed by rearranging the letters of different
// words or phrases, typically using all the original letters exactly once.

// Valid Anagram: 2 Strings are valid anagrams if they contain the same characters in the same frequence.
func  main()  {
 string1 := "anagram"
 string2 := "nagaram"
 fmt.Println("Are the two strings valid anagrams?", isAnagram(string1, string2))

}

func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}
	// keep the track of the characters in the first string using a hashmap
	hashmap := map[string]int{}
	for i:= 0; i < len(s); i++ {
		character := string(s[i])
		fmt.Println("Character:", hashmap[character])
		hashmap[character]++ 	// increment the count of the character in the hashmap

	}
	// we iterate through the second string and decrement the count of the character in the hashmap
	for i:= 0; i < len(t); i++ {
		character := string(t[i])
		if hashmap[character] >= 1 {
			hashmap[character]-- 	// decrement the count of the character in the hashmap
		} else {
			return false
		}

	}
	return true


}