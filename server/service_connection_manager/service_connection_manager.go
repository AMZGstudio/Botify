package service_connection_manager

// this file will handle new connections to the server

import (
	"botify/main/account"
	"botify/main/db"
	"botify/main/logger"
	"botify/main/networking"
	"botify/main/packer"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
)

const (
	ERROR         = 0
	REGISTRATION  = 3
	SERVICE_LOGIN = 4
	TRIGGER       = 5
)

type ConnectedService struct {
	Service    db.Service
	connection net.Conn
	queue      []packer.Response
}

var (
	SignedInServices []ConnectedService
	ServiceMutex     sync.Mutex
)

func RemoveIndex(s []ConnectedService, index int) []ConnectedService {
	return append(s[:index], s[index+1:]...)
}

func FindServiceIndex(s []ConnectedService, ip string, port int) int {
	for i, service := range s {
		if service.Service.IP == ip && service.Service.Port == port {
			return i // Return the index if the element is found
		}
	}
	return -1 // Return -1 if the element is not found
}

func ManageConnections() {
	logger.ServiceLog("Listing for Service connections")
	// wait for a new connection
	listen, err := net.Listen("tcp", ":9090")
	if err != nil {
		logger.Error(err)
		return
	}
	for {
		// accept the connection
		conn, err := listen.Accept()
		if err != nil {
			logger.Error(err)
			continue
		}

		logger.ServiceLog("Service connection from " + conn.RemoteAddr().String())
		go HandleConnection(conn)
	}
}

func HandleConnection(conn net.Conn) {
	defer conn.Close()

	var service db.Service

	for {
		length := networking.ReadLength(conn)
		if length == -1 {
			logger.ServiceLog("Service disconnected. Closing connection.")

			address := strings.Split(conn.RemoteAddr().String(), ":")
			ip := address[0]
			port, _ := strconv.Atoi(address[1])

			ServiceMutex.Lock()
			index := FindServiceIndex(SignedInServices, ip, port)

			// assuming it exists in the array
			if index != -1 {
				logger.ServiceLog("Removing service from list of connected services.")
				SignedInServices = RemoveIndex(SignedInServices, index)
			}
			ServiceMutex.Unlock()

			break
		}

		buffer := networking.ReadSize(conn, length)
		logger.ServiceLog("Received data: " + string(buffer))

		data, _ := packer.Deserialize(buffer)

		switch data.Code {
		case REGISTRATION:
			address := strings.Split(conn.RemoteAddr().String(), ":")
			service.IP = address[0]
			service.Port, _ = strconv.Atoi(address[1])

			username := fmt.Sprint(data.Data["user"])
			password := fmt.Sprint(data.Data["pass"])
			service.Name = fmt.Sprint(data.Data["service_name"])

			logger.ServiceLog("Trying to register to user (" + username + ", " + password + ")")
			logger.ServiceLog("Service name: " + service.Name)

			var response packer.Response

			if !account.CheckUserCredentials(username, password, false) {
				logger.ServiceLog("Incorrect username and password! Not registering service.")

				response.Data = make(map[string]interface{})
				response.Data["message"] = "Incorrect username and password!"
				response.Code = ERROR

			} else {

				service.ID, service.ConnectionCode = db.SharedDatabase.AddService(service.IP, service.Port, username, password, service.Name)

				// Assuming data is an instance of the Response struct
				actions := data.Data["available_actions"]

				// Check if actions is a map[string]interface{}
				if actionsMap, ok := actions.(map[string]interface{}); ok {
					// Loop through the available actions
					for actionName, actionDetails := range actionsMap {
						// Convert the actionDetails to a map[string]interface{}
						if detailsMap, ok := actionDetails.(map[string]interface{}); ok {
							// Assuming params is always present

							if paramsInterface, ok := detailsMap["params"].([]interface{}); ok {
								// Convert interface{} slice to []string
								params := make([]string, len(paramsInterface))
								for i, param := range paramsInterface {
									if p, ok := param.(string); ok {
										params[i] = p
									} else {
										// Handle if the parameter isn't a string
										logger.Warn("Invalid parameter type")
									}
								}

								db.SharedDatabase.AddActionToService(service.ConnectionCode, actionName, params)
							}
						}
					}
				}

				logger.ServiceLog("Connection Code: " + service.ConnectionCode)
				response.Code = 3

				response.Data = make(map[string]interface{})
				response.Data["communication_id"] = service.ConnectionCode

			}

			data, _ := packer.Serialize(response)
			// send the response
			conn.Write(data)

		case SERVICE_LOGIN:
			address := strings.Split(conn.RemoteAddr().String(), ":")
			service.IP = address[0]
			service.Port, _ = strconv.Atoi(address[1])

			service.ConnectionCode = fmt.Sprint(data.Data["communication_id"])
			success := db.SharedDatabase.UpdateService(service.ConnectionCode, service.IP, service.Port)

			if !success {
				logger.Warn("Can't login to a non-existant service.")
				break
			}

			// it doesn't matter we are overriding it, since we just updated it with
			// the new IP and PORT
			service, err := db.SharedDatabase.GetServiceFromConnectionID(service.ConnectionCode)
			if err != nil {
				logger.Error(err)
				break
			}
			var connectedService ConnectedService
			connectedService.connection = conn
			connectedService.Service = service
			connectedService.queue = make([]packer.Response, 0)

			ServiceMutex.Lock()

			var index int
			SignedInServices = append(SignedInServices, connectedService)
			for i, value := range SignedInServices {
				if value.Service.ID == service.ID {
					index = i
				}
			}
			go sendOutgoingPacketsToService(&SignedInServices[index])

			ServiceMutex.Unlock()

			//name := database.GetServiceNameFromConnectionID(connectionCode)
			logger.ServiceLog("The service: (" + service.ToString() + ") has logged in.")
		}
	}
}

func sendOutgoingPacketsToService(connectedService *ConnectedService) {
	logger.ServiceLog("Outgoing packets sender started.")

	for {
		var existsInList bool
		for _, service := range SignedInServices {
			if service.Service.ConnectionCode == connectedService.Service.ConnectionCode {
				existsInList = true
			}
		}
		if !existsInList {
			logger.ServiceLog("Outgoing packets sender stopped.")
			break
		}
		if len(connectedService.queue) > 0 {

			// dequeue
			packet := connectedService.queue[0]                 // The first element is the one to be dequeued.
			connectedService.queue = connectedService.queue[1:] // Slice off the element once it is dequeued.

			// send
			data, _ := packer.Serialize(packet)
			// send the response
			connectedService.connection.Write(data)
		}
	}
}

func SendActionToService(action db.Action, parameters map[string]string, serviceConnectionCode string) {
	var request packer.RequestAction

	request.Code = 0
	request.ActionName = action.Name
	request.Parameters = parameters

	response := packer.SerializeAction(request)

	ServiceMutex.Lock()
	for i, service := range SignedInServices {
		if service.Service.ConnectionCode == serviceConnectionCode {
			// enqueue the response
			SignedInServices[i].queue = append(SignedInServices[i].queue, response)
		}
	}
	ServiceMutex.Unlock()
}
