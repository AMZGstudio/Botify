package servercontrol

import (
	"botify/main/db"
	"botify/main/logger"
	"botify/main/service_connection_manager"
	cm "botify/main/service_connection_manager"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func RunUserCommands() {
	fmt.Println("Enter a command ('exit' to quit, 'help' for info):\n")
	var input string

	for {
		fmt.Scanln(&input)

		if input == "exit" {
			break // TODO: actually disconnect all the services, instead of causing an error on the service side because of a bad disconnection
		}

		switch input {
		case "help":
			fmt.Printf("These are the available commands:\n- users  : this displays all the existing accounts with their scripts.\n- services: this displays all the connected services.\n- services-signed: prints all the currently logged in services.\n- service: Displays details about the service\n- toggle  : will toggle one of the logging streams\n- clear: will clear the log.\n\n")
		case "users":
			fmt.Println("Displaying list of users: TODO")
		case "services":
			services := db.SharedDatabase.GetAllServices()
			for _, service := range services {
				fmt.Println(service.ToString())
			}
		case "services-signed":
			cm.ServiceMutex.Lock()
			services := cm.SignedInServices
			cm.ServiceMutex.Unlock()

			if len(services) == 0 {
				fmt.Println("There are no currently signed in services.")
			}

			for _, service := range services {
				fmt.Println(service.Service.ToString())
			}
		case "service":
			fmt.Printf("Enter the connection code of the service: ")
			var connectionCode string
			fmt.Scanln(&connectionCode)

			service, err := db.SharedDatabase.GetServiceFromConnectionID(connectionCode)
			if err != nil {
				logger.Error(err)
				break
			}
			fmt.Println(service.ToString())

			actions := db.SharedDatabase.GetServicesActions(connectionCode, "")
			fmt.Println("Actions: ")

			if len(actions) == 0 {
				fmt.Println("This service has no actions.")
			}
			for _, action := range actions {
				fmt.Println(" - " + action.ToString())
			}

			queries := db.SharedDatabase.GetServicesQueries(connectionCode, "")
			fmt.Println("Queries: ")

			if len(queries) == 0 {
				fmt.Println("This service has no queries.")
			}
			for _, query := range queries {
				fmt.Println(" - " + query.ToString())
			}

			triggers := db.SharedDatabase.GetServicesTriggers(connectionCode, "")
			fmt.Println("Triggers: ")

			if len(triggers) == 0 {
				fmt.Println("This service has no triggers.")
			}
			for _, trigger := range triggers {
				fmt.Println(" - " + trigger.ToString())
			}

		case "send":
			fmt.Printf("Enter the connection code of the service to send an action to: ")
			var connectionCode string
			fmt.Scanln(&connectionCode)

			fmt.Println("Select one of the following actions: ")

			actions := db.SharedDatabase.GetServicesActions(connectionCode, "")

			for i, action := range actions {
				fmt.Printf("%d. %s\n", i, action.Name)
			}

			var actionIndex int
			fmt.Scanln(&actionIndex)

			var paramsWithValues map[string]string = make(map[string]string)

			for _, param := range actions[actionIndex].Params {
				fmt.Printf("Enter value for parameter %s: ", param)
				var value string
				fmt.Scanln(&value)

				paramsWithValues[param] = value
			}

			service_connection_manager.SendActionToService(actions[actionIndex], paramsWithValues, connectionCode)

			fmt.Println("Sent.")
		case "toggle":
			fmt.Printf("Enter \"userlog\", \"scriptlog\", \"servicelog\", or \"lualog\": ")
			var whichLog string
			fmt.Scanln(&whichLog)

			whichLog = strings.ToLower(whichLog)
			if whichLog == "userlog" {
				logger.ShowUserLog = !logger.ShowUserLog
			}
			if whichLog == "scriptlog" {
				logger.ShowScriptLog = !logger.ShowScriptLog
			}
			if whichLog == "servicelog" {
				logger.ShowServiceLog = !logger.ShowServiceLog
			}
			if whichLog == "luaLog" {
				logger.ShowLuaLog = !logger.ShowLuaLog
			}

		case "clear":
			switch runtime.GOOS {
			case "windows":
				cmd := exec.Command("cmd", "/c", "cls")
				cmd.Stdout = os.Stdout
				cmd.Run()
			default:
				cmd := exec.Command("clear")
				cmd.Stdout = os.Stdout
				cmd.Run()
			}

			fmt.Println("Botify console!\nEnter a command ('exit' to quit, 'help' for info):")

		default:
			fmt.Println("Unknown command.")
		}
	}
}
