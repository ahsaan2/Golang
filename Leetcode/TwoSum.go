/*
You are given an array of integers nums and an integer target, 
return indices of the two numbers such that they add up to target.
*/

package main

import "fmt"

func main() {
	nums := []int{2, 7, 11, 15}
	target := 9
	fmt.Println("Indices of the two numbers that add up to target:", twoSum(nums, target))
}
func twoSum(nums [] int, target int) [] int {
	hashMap:= map[int]int{}
	    for i, num := range nums {
			diff := target - num
			if value, ok := hashMap[diff]; ok {
				return []int{value, i}
			}
			hashMap[num] = i	
		}	
	return []int{}
}