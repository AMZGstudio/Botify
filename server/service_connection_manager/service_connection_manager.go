package service_connection_manager

// this file will handle new connections to the server

import (
	"botify/main/account"
	"botify/main/db"
	"botify/main/logger"
	"botify/main/networking"
	obj "botify/main/objects"
	"botify/main/packer"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
)

const (
	SUCCESS = 0
	ERROR   = 1

	ACTION        = 0
	QUERY         = 1
	TRIGGER       = 2
	REGISTRATION  = 3
	SERVICE_LOGIN = 4
)

type ConnectedService struct {
	Service    obj.Service
	connection net.Conn

	// outgoing messages (Responses to the client)
	queueOut []packer.Packet
	// incoming messages (Requests to the server)
	queueIn []packer.Packet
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

func getIPandPORT(conn net.Conn) (ip string, port int) {
	address := strings.Split(conn.RemoteAddr().String(), ":")
	ip = address[0]
	port, _ = strconv.Atoi(address[1])
	return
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

func RemoveServiceFromConnectedServices(conn net.Conn) {
	logger.ServiceLog("Service disconnected. Closing connection.")
	ip, port := getIPandPORT(conn)

	ServiceMutex.Lock()
	index := FindServiceIndex(SignedInServices, ip, port)

	if index != -1 { // assuming it exists in the array
		logger.ServiceLog("Removing service from list of connected services.")
		SignedInServices = RemoveIndex(SignedInServices, index)
	}
	ServiceMutex.Unlock()
}

func handleRegistration(conn net.Conn, service *obj.Service, data *packer.Packet) {
	address := strings.Split(conn.RemoteAddr().String(), ":")
	service.IP = address[0]
	service.Port, _ = strconv.Atoi(address[1])

	username := fmt.Sprint(data.Data["user"])
	password := fmt.Sprint(data.Data["pass"])
	service.Name = fmt.Sprint(data.Data["service_name"])

	logger.ServiceLog("Trying to register to user (" + username + ", " + password + ")")
	logger.ServiceLog("Service name: " + service.Name)

	var response packer.Packet
	success, _ := account.CheckUserCredentials(username, password, false)

	if !success {
		logger.ServiceLog("Incorrect username and password! Not registering service.")

		response.Data = make(map[string]interface{})
		response.Data["message"] = "Incorrect username and password!"
		response.Code = ERROR

	} else {

		service.ID, service.ConnectionCode = db.SharedDatabase.AddService(service.IP, service.Port, username, password, service.Name)

		// Assuming data is an instance of the Response struct
		actions := data.Data["available_actions"]
		queries := data.Data["available_queries"]
		triggers := data.Data["available_triggers"]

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

		// Check if queries is a map[string]interface{}
		if queriesMap, ok := queries.(map[string]interface{}); ok {
			// Loop through the available queries
			for queryName, queryDetails := range queriesMap {
				// Convert the queriesDetails to a map[string]interface{}
				if detailsMap, ok := queryDetails.(map[string]interface{}); ok {
					// Assuming params is always present

					var returnType string = detailsMap["return"].(string)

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
						db.SharedDatabase.AddQueryToService(service.ConnectionCode, queryName, returnType, params)
					}
				}
			}
		}

		// Check if triggers is a map[string]interface{}
		if triggersMap, ok := triggers.(map[string]interface{}); ok {
			// Loop through the available triggers
			for triggerName, triggerDetails := range triggersMap {
				// Convert the triggerDetails to a map[string]interface{}
				if detailsMap, ok := triggerDetails.(map[string]interface{}); ok {
					// Assuming params is always present

					if valuesInterface, ok := detailsMap["values"].([]interface{}); ok {
						// Convert interface{} slice to []string
						values := make([]string, len(valuesInterface))
						for i, value := range valuesInterface {
							if v, ok := value.(string); ok {
								values[i] = v
							} else {
								// Handle if the parameter isn't a string
								logger.Warn("Invalid parameter type")
							}
						}
						db.SharedDatabase.AddTriggerToService(service.ConnectionCode, triggerName, values)
					}
				}
			}
		}

		logger.ServiceLog("Connection Code: " + service.ConnectionCode)
		response.Code = 3

		response.Data = make(map[string]interface{})
		response.Data["communication_id"] = service.ConnectionCode

	}

	responseSerialized, _ := packer.Serialize(response)
	// send the response
	conn.Write(responseSerialized)
}

func handleSignIn(conn net.Conn, service *obj.Service, data *packer.Packet) {
	service.IP, service.Port = getIPandPORT(conn)
	service.ConnectionCode = fmt.Sprint(data.Data["communication_id"])
	success := db.SharedDatabase.UpdateService(service.ConnectionCode, service.IP, service.Port)

	if !success {
		logger.Warn("Can't login to a non-existant service.")
		return
	}

	// it doesn't matter we are overriding it, since we just updated it with
	// the new IP and PORT
	fetchedService, err := db.SharedDatabase.GetServiceFromConnectionID(service.ConnectionCode)
	service = &fetchedService

	if err != nil {
		logger.Error(err)
		return
	}

	var connectedService ConnectedService
	connectedService.connection = conn
	connectedService.Service = *service
	connectedService.queueOut = make([]packer.Packet, 0)
	connectedService.queueIn = make([]packer.Packet, 0)

	ServiceMutex.Lock()
	SignedInServices = append(SignedInServices, connectedService)
	ServiceMutex.Unlock()

	go sendOutgoingPacketsToService(service.ConnectionCode)

	//name := database.GetServiceNameFromConnectionID(connectionCode)
	logger.ServiceLog("The service: (" + service.ToString() + ") has logged in.")

}

// either trigger or query being sent to the server
func addIncomingData(conn net.Conn, packet packer.Packet) {
	logger.LuaLog("Received some packet (query/trigger)")
	ip, port := getIPandPORT(conn)
	//print("2: got to lock...\n")

	ServiceMutex.Lock()
	i := FindServiceIndex(SignedInServices, ip, port)

	// FindServiceIndex will return -1, if that service can't be found in the signed in services
	if i == -1 {
		logger.Warn("Received a packet before signed in.")

	} else {
		// enqueue the response
		SignedInServices[i].queueIn = append(SignedInServices[i].queueIn, packet)
	}
	//print("2: got to unlock...\n")

	ServiceMutex.Unlock()
}

func HandleConnection(conn net.Conn) {
	defer conn.Close()

	var service obj.Service

	for {
		length := networking.ReadLength(conn)
		if length == -1 {
			RemoveServiceFromConnectedServices(conn)
			break
		}
		buffer := networking.ReadSize(conn, length)
		packet, _ := packer.Deserialize(buffer)

		switch packet.Code {

		case REGISTRATION:
			handleRegistration(conn, &service, &packet)

		case SERVICE_LOGIN:
			handleSignIn(conn, &service, &packet)

		case TRIGGER:
			addIncomingData(conn, packet)

		case QUERY:
			addIncomingData(conn, packet)
		}

	}
}

func IsServiceConnected(connectionCode string) bool {
	ServiceMutex.Lock()

	var isConnected bool = false
	for i := 0; i < len(SignedInServices); i++ {
		if SignedInServices[i].Service.ConnectionCode == connectionCode {
			isConnected = true
		}
	}

	ServiceMutex.Unlock()
	return isConnected
}

func getConnectedServiceFromCode(connectionCode string) (*ConnectedService, error) {
	ServiceMutex.Lock()

	var result *ConnectedService = nil
	for i := 0; i < len(SignedInServices); i++ {
		if SignedInServices[i].Service.ConnectionCode == connectionCode {
			result = &SignedInServices[i]
		}
	}

	ServiceMutex.Unlock()

	if result == nil {
		return nil, errors.New("failed to find service")
	}

	return result, nil
}

/*
	func sendOutgoingPacketsToService(connectedService *ConnectedService) {
		logger.ServiceLog("Outgoing packets sender started.")

		for {
			var existsInList bool

			ServiceMutex.Lock()
			for _, service := range SignedInServices {
				if service.Service.ConnectionCode == connectedService.Service.ConnectionCode {
					existsInList = true
				}
			}
			ServiceMutex.Unlock()

			if !existsInList {
				logger.ServiceLog("Outgoing packets sender stopped.")
				break
			}
			ServiceMutex.Lock()
			if len(connectedService.queueOut) > 0 {

				// dequeue
				packet := connectedService.queueOut[0]                    // The first element is the one to be dequeued.
				connectedService.queueOut = connectedService.queueOut[1:] // Slice off the element once it is dequeued.

				// send
				data, _ := packer.Serialize(packet)
				// send the response
				connectedService.connection.Write(data)

				// We don't need to worry about if we are sending out an action or a query
				// since we will listen for all incoming packets in the handleConnection() function,
				// including incoming query responses.
			}
			ServiceMutex.Unlock()
		}
	}
*/
func sendOutgoingPacketsToService(connectionCode string) {
	logger.ServiceLog("Outgoing packets sender for " + connectionCode + " started")

	for {
		connectedService, err := getConnectedServiceFromCode(connectionCode)
		if err != nil {
			logger.Error(err)
			return
		}

		var existsInList bool

		ServiceMutex.Lock()
		for _, service := range SignedInServices {
			if service.Service.ConnectionCode == connectionCode {
				existsInList = true
			}
		}
		ServiceMutex.Unlock()

		if !existsInList {
			break
		}

		ServiceMutex.Lock()
		if len(connectedService.queueOut) > 0 {

			// dequeue
			packet := connectedService.queueOut[0]                    // The first element is the one to be dequeued.
			connectedService.queueOut = connectedService.queueOut[1:] // Slice off the element once it is dequeued.

			// send
			data, _ := packer.Serialize(packet)
			// send the response
			connectedService.connection.Write(data)

			// We don't need to worry about if we are sending out an action or a query
			// since we will listen for all incoming packets in the handleConnection() function,
			// including incoming query responses.
		}
		ServiceMutex.Unlock()
	}

	logger.Info("Outgoing packets sender for " + connectionCode + " has ended.")
}

// type is either TRIGGER or QUERY
// the name parameter can be empty (""), but otherwise it will only take out from the incoming packets if the name
// matches the name passed as the parameter.
func receiveFromIncomingPackets(connectionCode string, TriggerOrQuery int, name string) (packer.Packet, error) {
	//logger.ServiceLog("Receiving from incoming packets")

	// do forever
	for {
		var service *ConnectedService

		var existsInList bool
		ServiceMutex.Lock()
		for i := range SignedInServices {
			if SignedInServices[i].Service.ConnectionCode == connectionCode {
				service = &SignedInServices[i]
				existsInList = true
				break
			}
		}
		ServiceMutex.Unlock()
		if !existsInList {
			return packer.Packet{}, errors.New("tried to receive an incoming packet from a non-connected service")
		} else {
			//logger.Info("The service is connected indeed!")
		}

		//print("1: got to lock...\n")

		ServiceMutex.Lock()
		// go through all the packets in incoming, and see if any of them are of the same type as TriggerOrQuery
		for i := 0; i < len(service.queueIn); i++ {
			packet := service.queueIn[i]

			// in the case we only want to receive from the incoming packets if it is a trigger
			// in the case that we want to receive an incoming only if it is a query response
			if (TriggerOrQuery == TRIGGER && packet.Code == TRIGGER) || (TriggerOrQuery == QUERY && packet.Code == QUERY) {
				if TriggerOrQuery == TRIGGER && name != "" {
					if packet.Data["triggerName"] != name {
						continue
					}
				}

				logger.LuaLog("Removing found packet from queue")

				// remove the packet from the queue, while keeping all other packets
				service.queueIn = append(service.queueIn[:i], service.queueIn[i+1:]...)

				// return
				//print("1: got to unlocked...\n")

				ServiceMutex.Unlock()
				logger.Info(packet.ToString())
				return packet, nil
			}
		}
		ServiceMutex.Unlock()
		//print("1: got to unlocked...\n")

	}
}

func SendActionToService(action obj.Action, parameters map[string]string, serviceConnectionCode string) {
	var request packer.RequestAction

	request.Code = ACTION
	request.ActionName = action.Name
	request.Parameters = parameters

	response := packer.SerializeAction(request)

	ServiceMutex.Lock()
	for i, service := range SignedInServices {
		if service.Service.ConnectionCode == serviceConnectionCode {
			// enqueue the response
			SignedInServices[i].queueOut = append(SignedInServices[i].queueOut, response)
		}
	}
	ServiceMutex.Unlock()
}

// it will return a string for now, but that string will be converted into an int/bool/string on the other side
func SendQueryToService(query obj.Query, parameters map[string]string, serviceConnectionCode string) (string, bool) {
	var request packer.RequestQuery

	request.Code = QUERY
	request.QueryName = query.Name
	request.Parameters = parameters

	response := packer.SerializeQuery(request)

	ServiceMutex.Lock()
	for i, service := range SignedInServices {
		if service.Service.ConnectionCode == serviceConnectionCode {
			// enqueue the response
			SignedInServices[i].queueOut = append(SignedInServices[i].queueOut, response)
		}
	}
	ServiceMutex.Unlock()

	packet, err := receiveFromIncomingPackets(serviceConnectionCode, QUERY, query.Name)
	if err != nil {
		logger.Error(err)
	}

	//logger.Info("Recieved packet: " + packet.ToString())
	if packet.Data["value"] != nil {
		return packet.Data["value"].(string), true
	}
	return "", false
}

func WaitForTriggerFromService(trigger obj.Trigger, serviceConnectionCode string) ([]string, error) {

	for {
		packet, err := receiveFromIncomingPackets(serviceConnectionCode, TRIGGER, trigger.Name)
		if err != nil {
			return make([]string, 0), err
		} else {
			logger.LuaLog("Found packet: " + packet.ToString())

			// Use type assertion to get the values as []string
			if values, ok := packet.Data["values"].([]interface{}); ok {
				result := make([]string, len(values))
				for i, v := range values {
					if str, isString := v.(string); isString {
						result[i] = str
					} else {
						return make([]string, 0), errors.New("invalid value type in 'values' slice")
					}
				}
				return result, nil
			} else {
				return make([]string, 0), errors.New("unable to type assert 'values' to []interface{}")
			}

		}
	}
}
