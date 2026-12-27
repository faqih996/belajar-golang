package management

import "fmt"

type User struct {
	ID        int
	FirstName string
	LastName  string
	Email     string
	IsActive  bool
}

// ini method
func (user User) Display() string {
	return fmt.Sprintf("Name : %s %s, Email : %s", user.FirstName, user.LastName, user.Email)
}

type Group struct {
	Name        string
	Admin       User
	Users       []User
	IsAvailable bool
}

// ini method
func (group Group) DisplayGroup() {
	fmt.Println("Name : ", group.Name)
	fmt.Println("")
	fmt.Println("Member count : ", len(group.Users))
	fmt.Println("")

	fmt.Println("Users name :")
	for _, User := range group.Users {
		fmt.Println(User.Display())
	}
}
