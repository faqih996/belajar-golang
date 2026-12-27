package main

import (
	"fmt"
	"learnStruct/management"
)

// type User struct {
// 	ID        int
// 	FirstName string
// 	LastName  string
// 	Email     string
// 	IsActive  bool
// }

// // ini method
// func (user User) display() string {
// 	return fmt.Sprintf("Name : %s %s, Email : %s", user.FirstName, user.LastName, user.Email)
// }

// type Group struct {
// 	Name        string
// 	Admin       User
// 	Users       []User
// 	isAvailable bool
// }

// // ini method
// func (group Group) DisplayGroup() {
// 	fmt.Println("Name : ", group.Name)
// 	fmt.Println("")
// 	fmt.Println("Member count : ", len(group.Users))
// 	fmt.Println("")

// 	fmt.Println("Users name :")
// 	for _, user := range group.Users {
// 		fmt.Println(user.display())
// 	}
// }

func main() {
	user := management.User{}
	user.ID = 1
	user.FirstName = "Zahira"
	user.LastName = "Anggraeni"
	user.Email = "zahira@cilik.com"
	user.IsActive = true

	user2 := management.User{2, "Faqih", "Syakir", "faqih@cilik.com", true}
	user3 := management.User{3, "Linda", "Andini", "linda@cilik.com", true}

	// cara panggil method 1
	result := user.Display()
	fmt.Println(result)

	// cara panggil method 2
	fmt.Println(user2.Display())
	fmt.Println("===========")

	// cara panggil function 1
	// display1 := displayUser(user)
	// display2 := displayUser(user2)
	// display3 := displayUser(user3)

	Users := []management.User{user, user2, user3}

	group := management.Group{"Gamer", user, Users, true}

	// fmt.Println(display1)
	// fmt.Println(display2)
	// fmt.Println(display3)

	// cara panggil parameter group
	// displayGroup(group)

	// cara panggil method group
	group.DisplayGroup()
}

// ini parameter / embedded struct
// func displayUser(User User) string {
// 	return fmt.Sprintf("Name : %s %s, Email : %s", User.FirstName, User.LastName, User.Email)
// }

// ini parameter / embedded struct
// func displayGroup(group Group) {
// 	fmt.Println("Group Name : ", group.Name)
// 	fmt.Println("")
// 	fmt.Println("Member count : ", len(group.Users))
// 	fmt.Println("")

// 	fmt.Println("Users name :")
// 	for _, user := range group.Users {
// 		fmt.Println(user.FirstName)
// 	}
// }
