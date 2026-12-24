package main

import "fmt"

func main() {
	scores := [8]int{100, 80, 75, 92, 70, 93, 88, 67}

	var total int
	var goodScores []int

	// hitung total
	for _, score := range scores {
		total = total + score
	}

	// hitung rata2
	length := len(scores)
	average := float64(total) / float64(length)

	// tampilkan nilai tertinggi
	for _, score := range scores {
		if score >= 90 {
			goodScores = append(goodScores, score)
		}
	}

	fmt.Println(average)
	fmt.Println(goodScores)
}
