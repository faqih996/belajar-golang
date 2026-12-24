package main

import (
	"errors"
	"fmt"
)

func main() {
	// luas, keliling := hitungLuas(10, 2)
	// fmt.Println(luas)
	// fmt.Println(keliling)

	// scores := []int{10, 8, 9, 7, 5}
	// total := sum(scores)
	// fmt.Println(total)

	// quiz
	result, err := calculate(10, 2, "=")
	if err != nil {
		fmt.Println("Terjadi kesalahan")
		fmt.Println(err.Error())
	}

	fmt.Println(result)

}

// cara 1
// func calculate(panjang int, lebar int) (int, int) {
// 	luas := panjang * lebar
// 	keliling := 2 * (panjang + lebar)

// 	return luas, keliling
// }

// variabelnya langsung di atas disebut predefined return value
func hitungLuas(panjang int, lebar int) (luas int, keliling int) {
	luas = panjang * lebar
	keliling = 2 * (panjang + lebar)

	return
}

// quiz
func sum(numbers []int) int {
	var total int
	for _, number := range numbers {
		total = total + number
	}

	return total
}

// quiz
func calculate(number, numberTwo int, operation string) (int, error) {
	var result int
	var errorResult error

	switch operation {
	case "+":
		result = number + numberTwo
	case "-":
		result = number - numberTwo
	case "*":
		result = number * numberTwo
	case "/":
		result = number / numberTwo
	default:
		errorResult = errors.New("Unknow Operation")
	}

	return result, errorResult
}
