package servercontrol

import (
	"fmt"
)

func RunUserCommands() {
	var input string

	for {
		fmt.Println("Enter a command ('exit' to quit):")
		fmt.Scanln(&input)

		if input == "exit" {
			break
		}

		switch input {
		case "hello":
			fmt.Println("Hello! You entered 'hello'.")
		case "bye":
			fmt.Println("Goodbye! You entered 'bye'.")
		default:
			fmt.Println("Unknown command.")
		}
	}
}
