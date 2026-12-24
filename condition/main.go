package main

import "fmt"

func main() {

	title := "Golang is the best language"

	// menampilkan huruf di index genap
	// for index, letter := range title {
	// 	if index%2 == 0 {
	// 		fmt.Println("Index : ", index, " letter : ", string(letter))
	// 	}
	// }

	for index, letter := range title {
		letterString := string(letter)

		switch letterString {
		case "a", "i", "u", "e", "o":
			fmt.Println("index : ", index, "letter :", string(letter))
		}
	}
}
