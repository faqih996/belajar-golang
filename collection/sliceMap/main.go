package main

import "fmt"

func main() {
	students := []map[string]string{
		{"name": "Cindy", "score": "A"},
		{"name": "Nami", "score": "B"},
		{"name": "Vito", "score": "E"},
	}

	for _, student := range students {
		fmt.Println(student["name"], " - ", student["score"])
	}
}
