package servercontrol

import (
	"botify/main/db"
	cm "botify/main/service_connection_manager"
	"fmt"
)

func RunUserCommands(database *db.Database) {
	fmt.Println("Enter a command ('exit' to quit, 'help' for info):")
	var input string

	for {
		fmt.Scanln(&input)

		if input == "exit" {
			break
		}

		switch input {
		case "help":
			fmt.Printf("These are the available commands:\n- users  : this displays all the existing accounts with their scripts.\n- services: this displays all the connected services.\nservices-signed: prints all the currently logged in services.\n- service: Displays details about the service\n\n")
		case "users":
			fmt.Println("Displaying list of users: TODO")
		case "services":
			services := database.GetAllServices()
			for _, service := range services {
				fmt.Println(service.ToString())
			}
			// get names, IDs, and connection codes for each service from the database
			// get belonging user for service
		case "services-signed":
			cm.ServiceMutex.Lock()
			services := cm.SignedInServices
			cm.ServiceMutex.Unlock()

			if len(services) == 0 {
				fmt.Println("There are no currently signed in services.")
			}

			for _, service := range services {
				fmt.Println(service.ToString())
			}

		case "service":
			fmt.Printf("Enter the connection code of the service: ")
			var connectionCode string
			fmt.Scanln(&connectionCode)

			service := database.GetServiceFromConnectionID(connectionCode)
			actions := database.GetServicesActions(connectionCode)
			fmt.Println(service.ToString())
			fmt.Println("Actions: ")

			if len(actions) == 0 {
				fmt.Println("This service has no actions.")
			}
			for _, action := range actions {
				fmt.Println(" - " + action.ToString())
			}
		default:
			fmt.Println("Unknown command.")
		}
	}
}
