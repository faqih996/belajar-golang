package main

import "fmt"

type User struct {
	ID        int
	FirstName string
	LastName  string
	Email     string
	IsActive  bool
}

func main() {
	user := User{}
	user.ID = 1
	user.FirstName = "Zahira"
	user.LastName = "Anggraeni"
	user.Email = "zahira@cilik.com"
	user.IsActive = true

	user2 := User{2, "Faqih", "Syakir", "faqih@cilik.com", true}

	fmt.Println(user)
	fmt.Println(user2)
}
