package userinteraction

import (
	"fmt"
	"sync"
	"time"
)

var (
	InputAvailable bool
	Mu             sync.Mutex
)

func GetUserVals() (string, string) {
	var username, password string
	fmt.Print("Enter your username: ")
	fmt.Scanln(&username)
	fmt.Print("Enter your password: ")
	fmt.Scanln(&password)

	return username, password
}

func GetServerVal() string {
	var address string

	fmt.Print("Enter the server address: ")
	fmt.Scanln(&address)

	return address
}

func GetServiceName(needNew bool) string {
	var name string

	if needNew {
		fmt.Print("Enter a new service name (make sure it is unique): ")
	} else {
		fmt.Print("Enter the service name (make sure it is unique): ")
	}

	fmt.Scanln(&name)

	return name
}

func ListenForCommands() {
	for {

		// Wait for input to be available
		Mu.Lock()
		for !InputAvailable {
			Mu.Unlock()
			time.Sleep(100 * time.Millisecond) // Wait for the flag to change
			Mu.Lock()
		}
		Mu.Unlock()

		fmt.Println("Enter any command or (help): ")

		var command string
		fmt.Scanln(&command)

		switch command {
		case "exit":
			return

		case "help":
			fmt.Println("Available commands:")
			fmt.Println("  exit - exit the program")
			fmt.Println("  help - show this help")

		case "triggers":
			fmt.Println("TODO")

		case "actions":
			fmt.Println("TODO")

		case "queries":
			fmt.Println("TODO")

		default:
			fmt.Printf("Unknown command: %s\n", command)
		}
	}
}
