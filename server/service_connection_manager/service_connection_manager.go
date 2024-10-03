package service_connection_manager

// this file will handle new connections to the server

import (
	"botify/main/account"
	"botify/main/db"
	"botify/main/logger"
	obj "botify/main/objects"
	"botify/main/packer"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	Success                 = 0
	Error                   = 1
	ErrorInvalidCredentials = 2
	ErrorInvalidServiceName = 3

	Registration = 4
	ServiceLogin = 5
	Action       = 6
	Query        = 7
	Trigger      = 8
)

type ConnectedService struct {
	Service obj.Service

	// outgoing messages (Responses to the client)
	queueOut []packer.Packet
	// incoming messages (Requests to the server)
	queueIn []packer.Packet
}

var (
	SignedInServices = make(map[*websocket.Conn]ConnectedService)
	ServiceMutex     sync.Mutex
)

func RemoveService(conn *websocket.Conn) {
	ServiceMutex.Lock()         // Lock the mutex to ensure thread-safe access to SignedInServices
	defer ServiceMutex.Unlock() // Ensure the mutex is unlocked after the function finishes

	// Check if the service exists before deleting
	if _, exists := SignedInServices[conn]; exists {
		delete(SignedInServices, conn) // Remove the service from the map
	}
}

func GetServiceByConn(conn *websocket.Conn) (ConnectedService, error) {
	ServiceMutex.Lock()         // Lock the mutex to ensure thread-safe access to SignedInServices
	defer ServiceMutex.Unlock() // Ensure the mutex is unlocked after the function finishes

	service, exists := SignedInServices[conn]
	if !exists {
		return ConnectedService{}, errors.New("service not found") // Return an empty ConnectedService and the error
	}

	return service, nil // Return the found service and no error
}

func GetServiceByCode(connectionCode string) (*ConnectedService, error) {
	ServiceMutex.Lock()
	defer ServiceMutex.Unlock()

	for _, service := range SignedInServices {
		if service.Service.ConnectionCode == connectionCode {
			return &service, nil
		}
	}

	return nil, errors.New("failed to find service")
}

func UpdateServiceByConn(conn *websocket.Conn, service ConnectedService) {
	ServiceMutex.Lock()         // Lock the mutex to ensure thread-safe access to SignedInServices
	defer ServiceMutex.Unlock() // Ensure the mutex is unlocked after the function finishes

	SignedInServices[conn] = service
}

func UpdateServiceByCode(connectionCode string, service ConnectedService) error {
	ServiceMutex.Lock()
	defer ServiceMutex.Unlock()

	for conn, service := range SignedInServices {
		if service.Service.ConnectionCode == connectionCode {
			SignedInServices[conn] = service
			return nil
		}
	}

	return errors.New("failed to find service")
}

func ManageConnections() {
	logger.ServiceLog("Listing for Service connections")

	// Create a new ServeMux for this server
	mux := http.NewServeMux()

	// Set up a handler for incoming HTTP requests
	mux.HandleFunc("/", HandleConnection)

	// Start the HTTP server on port 9090
	err := http.ListenAndServe(":9090", mux)
	if err != nil {
		logger.Error(err)
		return
	}
}

func handleRegistration(conn *websocket.Conn, service *obj.Service, data *packer.Packet) {
	username := fmt.Sprint(data.Data["user"])
	password := fmt.Sprint(data.Data["pass"])
	service.Name = fmt.Sprint(data.Data["service_name"])

	logger.ServiceLog("Trying to register to user (" + username + ", " + password + ")")
	logger.ServiceLog("Service name: " + service.Name)

	// check if the service name already exists
	if !db.SharedDatabase.IsServiceNameAvailable(service.Name) {
		logger.ServiceLog("Service name already exists! Not registering service.")

		responseSerialized, _ := packer.Serialize(packer.Packet{
			Code: ErrorInvalidServiceName,
			Data: map[string]interface{}{
				"message": "Service name already exists!",
			},
		})

		// send the response
		conn.WriteMessage(websocket.TextMessage, responseSerialized)
		return
	}

	if success, _ := account.CheckUserCredentials(username, password, false); !success {
		logger.ServiceLog("Incorrect username and password! Not registering service.")

		responseSerialized, _ := packer.Serialize(packer.Packet{
			Code: ErrorInvalidCredentials,
			Data: map[string]interface{}{
				"message": "Incorrect username and password!",
			},
		})

		// send the response
		conn.WriteMessage(websocket.TextMessage, responseSerialized)
		return
	}

	service.ID, service.ConnectionCode = db.SharedDatabase.AddService(username, password, service.Name)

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

	responseSerialized, _ := packer.Serialize(packer.Packet{
		Code: Success,
		Data: map[string]interface{}{
			"communication_id": service.ConnectionCode,
		},
	})

	conn.WriteMessage(websocket.TextMessage, responseSerialized)

}

func handleSignIn(conn *websocket.Conn, service *obj.Service, data *packer.Packet) {

	service.ConnectionCode = fmt.Sprint(data.Data["communication_id"])
	fetchedService, err := db.SharedDatabase.GetServiceFromConnectionID(service.ConnectionCode)

	if err != nil {
		responseSerialized, _ := packer.Serialize(packer.Packet{
			Code: Error,
			Data: map[string]interface{}{
				"message": "Can't login to a non-existant service.",
			},
		})
		conn.WriteMessage(websocket.TextMessage, responseSerialized)
		logger.Warn("Can't login to a non-existant service.")
		return
	}
	service = &fetchedService

	var connectedService ConnectedService
	connectedService.Service = *service
	connectedService.queueOut = make([]packer.Packet, 0)
	connectedService.queueIn = make([]packer.Packet, 0)

	ServiceMutex.Lock()
	SignedInServices[conn] = connectedService
	ServiceMutex.Unlock()

	go sendOutgoingPacketsToService(conn, service.ConnectionCode)

	responseSerialized, _ := packer.Serialize(packer.Packet{
		Code: Success,
		Data: map[string]interface{}{},
	})
	conn.WriteMessage(websocket.TextMessage, responseSerialized)

	logger.ServiceLog("The service: (" + service.ToString() + ") has logged in.")
}

// either trigger or query being sent to the server
func addIncomingData(conn *websocket.Conn, packet packer.Packet) {
	logger.LuaLog("Received some packet (query/trigger)")

	service, err := GetServiceByConn(conn)
	if err != nil {
		logger.Warn("Received a packet for a service that is not signed in.")

	} else {
		// enqueue the response
		service.queueIn = append(service.queueIn, packet)
		UpdateServiceByConn(conn, service)
	}

	ServiceMutex.Unlock()
}

// this will turn a normal HTTP connection into a websocket
// It is important to make it a websocket, so that the server client communications can be 2 ways
var upgrader = websocket.Upgrader{
	// Allow all connections by skipping origin checks (use carefully in production)
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func HandleConnection(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil) // upgrades the connection to a websocket

	if err != nil {
		fmt.Println("Upgrade error:", err)
		return
	}

	// this makes sure the connection doesn't close
	conn.SetReadDeadline(time.Time{})
	conn.SetWriteDeadline(time.Time{})
	defer conn.Close()

	var service obj.Service

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			logger.ServiceLog("Service disconnected. Closing connection and removing from list of connected services.")
			RemoveService(conn)
			break
		}

		packet, _ := packer.Deserialize(message)

		switch packet.Code {

		case Registration:
			handleRegistration(conn, &service, &packet)

		case ServiceLogin:
			handleSignIn(conn, &service, &packet)

		case Trigger:
			addIncomingData(conn, packet)

		case Query:
			addIncomingData(conn, packet)
		}

	}
}

func IsServiceConnected(connectionCode string) bool {
	if _, err := GetServiceByCode(connectionCode); err != nil {
		return true
	}
	return false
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
func sendOutgoingPacketsToService(conn *websocket.Conn, connectionCode string) {
	logger.ServiceLog("Outgoing packets sender for (" + connectionCode + ") started")

	for {
		connectedService, err := GetServiceByConn(conn)
		if err != nil {
			logger.Error(err)
			break // if the service is not connected, break the loop and exit the function
		}

		if len(connectedService.queueOut) > 0 {

			// dequeue
			packet := connectedService.queueOut[0]                    // The first element is the one to be dequeued.
			connectedService.queueOut = connectedService.queueOut[1:] // Slice off the element once it is dequeued.
			UpdateServiceByConn(conn, connectedService)

			// send
			data, _ := packer.Serialize(packet)
			// send the response
			conn.WriteMessage(websocket.TextMessage, data)

			// We don't need to worry about if we are sending out an action or a query
			// since we will listen for all incoming packets in the handleConnection() function,
			// including incoming query responses.
		}
	}

	logger.Info("Outgoing packets sender for (" + connectionCode + ") has ended.")
}

// type is either TRIGGER or QUERY
// the name parameter can be empty (""), but otherwise it will only take out from the incoming packets if the name
// matches the name passed as the parameter.

func receiveFromIncomingPackets(connectionCode string, TriggerOrQuery int, name string) (packer.Packet, error) {
	//logger.ServiceLog("Receiving from incoming packets")

	// do forever
	for {
		service, err := GetServiceByCode(connectionCode)
		if err != nil {
			return packer.Packet{}, errors.New("tried to receive an incoming packet from a non-connected service")
		}

		ServiceMutex.Lock()
		// go through all the packets in incoming, and see if any of them are of the same type as TriggerOrQuery
		for i := 0; i < len(service.queueIn); i++ {
			packet := service.queueIn[i]

			// in the case we only want to receive from the incoming packets if it is a trigger
			// in the case that we want to receive an incoming only if it is a query response
			if (TriggerOrQuery == Trigger && packet.Code == Trigger) || (TriggerOrQuery == Query && packet.Code == Query) {
				if TriggerOrQuery == Trigger && name != "" {
					if packet.Data["triggerName"] != name {
						continue
					}
				}

				logger.LuaLog("Removing found packet from queue")
				// remove the packet from the queue, while keeping all other packets
				service.queueIn = append(service.queueIn[:i], service.queueIn[i+1:]...)
				ServiceMutex.Unlock()

				UpdateServiceByCode(connectionCode, *service)
				logger.Info(packet.ToString())
				return packet, nil
			}
		}
		ServiceMutex.Unlock()
	}
}

func SendActionToService(action obj.Action, parameters map[string]string, serviceCode string) {
	var request packer.RequestAction

	request.Code = Action
	request.ActionName = action.Name
	request.Parameters = parameters

	response := packer.SerializeAction(request)

	ServiceMutex.Lock()
	defer ServiceMutex.Unlock()

	// TODO: rewrite to use GetServiceByCode and updateservicebycode
	for conn, service := range SignedInServices {
		if service.Service.ConnectionCode == serviceCode {

			// enqueue the response: Update the queueOut by copying the service, modifying it, and putting it back in the map
			service.queueOut = append(service.queueOut, response)
			SignedInServices[conn] = service
		}
	}
}

// it will return a string for now, but that string will be converted into an int/bool/string on the other side
func SendQueryToService(query obj.Query, parameters map[string]string, serviceConnectionCode string) (string, bool) {
	var request packer.RequestQuery

	request.Code = Query
	request.QueryName = query.Name
	request.Parameters = parameters

	response := packer.SerializeQuery(request)

	ServiceMutex.Lock()

	// TODO: rewrite to use GetServiceByCode and updateservicebycode
	for conn, service := range SignedInServices {
		if service.Service.ConnectionCode == serviceConnectionCode {

			// enqueue the response
			service.queueOut = append(service.queueOut, response)
			SignedInServices[conn] = service
		}
	}
	ServiceMutex.Unlock()

	packet, err := receiveFromIncomingPackets(serviceConnectionCode, Query, query.Name)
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
		packet, err := receiveFromIncomingPackets(serviceConnectionCode, Trigger, trigger.Name)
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
