package main

import (
	"fmt"
)

func main() {

	// cara 1 - definisikan terlebih dahulu
	// var languages [5]string
	// languages[0] = "Go"
	// languages[1] = "Ruby"
	// languages[2] = "PHP"
	// languages[3] = "Javascript"
	// languages[4] = "Java"

	// cara 2 - definisi langsung
	// languages := [5]string{"Ruby", "Php", "Javascript", "Rust", "Go"}

	// kalo vertikal harus ada koma di akhir
	languages := [...]string{
		"Ruby",
		"Php",
		"Javascript",
		"Rust",
		"Go",
		"C#",
		"Java",
	}

	fmt.Println(languages)
	length := len(languages)
	fmt.Println(length)

	for index, lang := range languages {
		fmt.Println("Index : ", index, " Language : ", lang)
	}

}
