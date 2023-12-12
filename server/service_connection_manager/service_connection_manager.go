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

var (
	allSignedInServices []string
	serviceMutex        sync.Mutex
)

func ManageConnections(database *db.Database) {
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
		go HandleConnection(conn, database)
	}
}

func HandleConnection(conn net.Conn, database *db.Database) {
	defer conn.Close()

	for {
		length := networking.ReadLength(conn)
		if length == -1 {
			logger.ServiceLog("Service disconnected. Closing connection.")
			break
		}

		buffer := networking.ReadSize(conn, length)
		//logger.ServiceLog("Received data: " + string(buffer))

		data, _ := packer.Deserialize(buffer)

		switch data.Code {
		case REGISTRATION:
			address := strings.Split(conn.RemoteAddr().String(), ":")
			ip := address[0]
			port, _ := strconv.Atoi(address[1])

			username := fmt.Sprint(data.Data["user"])
			password := fmt.Sprint(data.Data["pass"])
			serviceName := fmt.Sprint(data.Data["service_name"])

			logger.ServiceLog("Trying to register to user (" + username + ", " + password + ")")
			logger.ServiceLog("Service name: " + serviceName)

			var response packer.Response

			if !account.CheckUserCredentials(username, password, false, *database) {
				logger.ServiceLog("Incorrect username and password! Not registering service.")

				response.Data = make(map[string]interface{})
				response.Data["message"] = "Incorrect username and password!"
				response.Code = ERROR

			} else {

				_, connectionCode := database.AddService(ip, port, username, password, serviceName)

				actions := data.Data["available_actions"]
				fmt.Println(actions)

				// TODO: loop through the actions and add the action to the service
				//database.AddActionToService(connectionCode, )

				logger.ServiceLog("Connection Code: " + connectionCode)
				response.Code = 3

				response.Data = make(map[string]interface{})
				response.Data["communication_id"] = connectionCode

			}

			data, _ := packer.Serialize(response)
			// send the response
			conn.Write(data)

		case SERVICE_LOGIN:
			address := strings.Split(conn.RemoteAddr().String(), ":")
			ip := address[0]
			port, _ := strconv.Atoi(address[1])

			connectionCode := fmt.Sprint(data.Data["communication_id"])
			database.UpdateService(connectionCode, ip, port)

			serviceMutex.Lock()
			allSignedInServices = append(allSignedInServices, connectionCode)
			serviceMutex.Unlock()

			name := database.GetServiceNameFromConnectionID(connectionCode)
			logger.ServiceLog("The service: (" + name + ", " + connectionCode + ") has logged in.")
		}
	}
}
