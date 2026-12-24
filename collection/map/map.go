package main

import "fmt"

func AdvanceMap() {
	advanceMap := map[string]string{
		"Ruby":       "is beautiful",
		"Go":         "is super fast",
		"JavaScript": "is hype",
	}

	for key, value := range advanceMap {
		fmt.Println("key :", key, " value: ", value)
	}

	fmt.Println("=============")

	// delete
	delete(advanceMap, "JavaScript")

	// find
	for key, value := range advanceMap {
		fmt.Println("key :", key, " value: ", value)
	}

	value, isAvailable := advanceMap["Python"]
	fmt.Println(isAvailable)
	fmt.Println(value)

}
