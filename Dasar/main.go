package main

import (
	"fmt"
	"pertama/calculation"
)

func main(){
	fmt.Println("Halo, semangat belajar golang")
	sentence := TestAja()
	result:=calculation.Add(8, 9)
	multiple:=calculation.Multiple(7,5)

	fmt.Println(sentence)
	fmt.Println(result)
	fmt.Println(multiple)
}