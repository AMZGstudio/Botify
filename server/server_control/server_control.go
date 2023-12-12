package servercontrol

import (
	"fmt"
)

func RunUserCommands() {
	var input string

	for {
		fmt.Println("Enter a command ('exit' to quit, 'help' for info):")
		fmt.Scanln(&input)

		if input == "exit" {
			break
		}

		switch input {
		case "help":
			fmt.Println("These are the available commands:\n-users -> this displays all the existing accounts with their scripts.\n-services -> this displays all the connected services.")
		case "users":
			fmt.Println("Displaying list of users: TODO")
		case "services":
			fmt.Println("Displaying list of users: TODO")
		default:
			fmt.Println("Unknown command.")
		}
	}
}
