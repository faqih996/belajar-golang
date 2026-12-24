package main

import "fmt"

func main() {
	var myMap map[string]int
	myMap = map[string]int{}

	myMap["Ruby"] = 9
	myMap["Java"] = 10
	myMap["JavaScript"] = 8
	myMap["Go"] = 7

	fmt.Println(myMap["Go"])
	AdvanceMap()
}
