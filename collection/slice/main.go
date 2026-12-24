package main

import "fmt"

func main() {
	var gamingConsoles []string

	gamingConsoles = append(gamingConsoles, "Playstation 4")
	gamingConsoles = append(gamingConsoles, "Nintendo Switch")
	gamingConsoles = append(gamingConsoles, "Xbox One")
	gamingConsoles = append(gamingConsoles, "Gaming PC")

	for _, console := range gamingConsoles {
		fmt.Println(console)
	}
}
