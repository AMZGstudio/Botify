package service_connection_manager

// this file will handle new connections to the server

import (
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
	REGISTRATION  = 3
	SERVICE_LOGIN = 4
	TRIGGER       = 5
)

var (
	allSignedInServices []string
	serviceMutex        sync.Mutex
)

func ManageConnections(database *db.Database) {
	logger.Info("Listing for Service connections")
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

		logger.Info("Service connection from " + conn.RemoteAddr().String())
		go HandleConnection(conn, database)
	}
}

func HandleConnection(conn net.Conn, database *db.Database) {
	defer conn.Close()

	for {
		length := networking.ReadLength(conn)
		logger.Info("Size = " + strconv.Itoa(length))
		buffer := networking.ReadSize(conn, length)
		logger.Info(string(buffer))

		data, _ := packer.Deserialize(buffer)

		switch data.Code {
		case REGISTRATION:
			address := strings.Split(conn.RemoteAddr().String(), ":")
			ip := address[0]
			port, _ := strconv.Atoi(address[1])

			logger.Info("IP: " + ip)
			logger.Info("PORT: " + address[1])

			username := fmt.Sprint(data.Data["user"])
			password := fmt.Sprint(data.Data["pass"])
			serviceName := fmt.Sprint(data.Data["service_name"])

			logger.Info("username: " + username)
			logger.Info("password: " + password)
			logger.Info("serviceName: " + serviceName)

			_, connectionCode := database.AddService(ip, port, username, password, serviceName)
			var response packer.Response

			logger.Info("Connection Code: " + connectionCode)
			response.Code = 3

			response.Data = make(map[string]interface{})
			response.Data["communication_id"] = connectionCode

			data, _ := packer.Serialize(response)

			// send the response
			conn.Write(data)

		case SERVICE_LOGIN:
			connectionCode := fmt.Sprint(data.Data["communication_id"])

			serviceMutex.Lock()
			allSignedInServices = append(allSignedInServices, connectionCode)
			serviceMutex.Unlock()

			name := database.GetServiceNameFromConnectionID(connectionCode)
			logger.Info("The service: (" + name + ", " + connectionCode + ") has logged in.")
		}
	}
}
