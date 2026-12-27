package main

import "fmt"

func main() {
	number := 5
	fmt.Println("Alamat memory :", &number)
	fmt.Println("Nilai Awal :", number)

	// ini me reference ke function, jadi alamat memorynya sama kalau tidak maka kodenya berbeda
	change(&number, 100)

	// ini jadi berubah juga karna diatas sudah fungsi change
	fmt.Println("Nilai Akhir 2 :", number)
	fmt.Println("Alamat Memory 2 :", &number)

	Lulus()
}

func change(old *int, new int) {
	*old = new
	fmt.Println("Didalam Function :", *old)
	fmt.Println("Alamat memory :", old)
}
