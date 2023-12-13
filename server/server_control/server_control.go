package servercontrol

import (
	"botify/main/db"
	cm "botify/main/service_connection_manager"
	"fmt"
)

func RunUserCommands(database *db.Database) {
	var input string

	for {
		fmt.Println("Enter a command ('exit' to quit, 'help' for info):")
		fmt.Scanln(&input)

		if input == "exit" {
			break
		}

		switch input {
		case "help":
			fmt.Printf("These are the available commands:\n- users  : this displays all the existing accounts with their scripts.\n- services: this displays all the connected services.\n- service [connection_code]: Displays details about the service\n\n")
		case "users":
			fmt.Println("Displaying list of users: TODO")
		case "services":
			services := database.GetAllServices()
			for _, service := range services {
				fmt.Println(service.ToString())
			}
			// get names, IDs, and connection codes for each service from the database
			// get belonging user for service
		case "signedservices":
			cm.ServiceMutex.Lock()
			services := cm.SignedInServices
			cm.ServiceMutex.Unlock()

			for _, service := range services {
				fmt.Println(service.ToString())
			}

		default:
			fmt.Println("Unknown command.")
		}
	}
}
