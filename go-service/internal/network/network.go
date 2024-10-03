package network

import (
	"errors"
	capabilites "go-service/consts"
	userinteraction "go-service/internal/user_interaction"
	"go-service/pkg/configs"
	"go-service/pkg/devmgr"
	"go-service/pkg/logger"
	"go-service/pkg/packer"
	"os"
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

type ServerConnection struct {
	addr            string
	serviceName     string
	username        string
	password        string
	connectionCode  string
	isAuthenticated bool
	conn            socket
}

var Conn ServerConnection = ServerConnection{}

func (sc *ServerConnection) initVals(address string, serviceName string, username string, password string, connectionCode string) {
	sc.addr = address
	sc.serviceName = serviceName
	sc.username = username
	sc.password = password
	sc.connectionCode = connectionCode
	sc.isAuthenticated = false
}

func (sc *ServerConnection) shutdown(err error) {
	if err != nil {
		logger.Error(err.Error())
	}
	sc.conn.close()
	if err != nil {
		os.Exit(1)
	} else {
		os.Exit(0)
	}
}

func (sc *ServerConnection) StartNetworking(address string, serviceName, username string, password string, connectionCode string) {

	// step 0: initialize values
	sc.initVals(address, serviceName, username, password, connectionCode)

	// step 1: connect to the server
	if err := sc.conn.connect(sc.addr); err != nil {
		sc.shutdown(err)
	}

	// step 2: Make sure service is registered
	if err := sc.initializeService(); err != nil {
		sc.shutdown(err)
	}

	// step 3: Listen for queries/actions/triggers
	if err := sc.webSocketListen(); err != nil {
		sc.shutdown(err)
	}

	// step 4: shutdown the service
	sc.shutdown(nil)
}

func (sc *ServerConnection) register(username string, password string, service_name string, available_actions interface{}, available_queries interface{}, available_triggers interface{}) error {

	for {
		user_info := map[string]interface{}{
			"user":               username,
			"pass":               password,
			"service_name":       service_name,
			"available_actions":  available_actions,
			"available_queries":  available_queries,
			"available_triggers": available_triggers,
		}

		var request packer.Packet
		request.Code = Registration
		request.Data = user_info

		sc.conn.sendPacket(request)
		response, err := sc.conn.receivePacket()

		if err != nil {
			return err
		}

		if response.Code == ErrorInvalidCredentials {
			return errors.New(response.Data["message"].(string))
		}

		if response.Code == ErrorInvalidServiceName {
			logger.Error(response.Data["message"].(string))
			logger.Info("Enter a new unique service name: ")
			service_name = userinteraction.GetServiceName(true)
			configs.SaveServiceName(service_name)
			logger.Info("Reregistering service.")
			continue
		}

		sc.connectionCode = response.Data["communication_id"].(string)
		configs.SaveConnectionCode(sc.connectionCode)
		return nil
	}
}

func (sc *ServerConnection) signIn() error {
	info := map[string]interface{}{
		"communication_id": sc.connectionCode,
	}

	var request packer.Packet = packer.Packet{
		Code: ServiceLogin,
		Data: info,
	}

	sc.conn.sendPacket(request)
	response, err := sc.conn.receivePacket()

	if err != nil {
		return err
	}

	if response.Code == Error {
		return errors.New("sign in failed")
	}

	return nil
}

func (sc *ServerConnection) initializeService() error {
	// register service
	if sc.connectionCode == "" {
		logger.Info("Service isn't registered. Registering now.")

		err := sc.register(sc.username, sc.password, sc.serviceName,
			capabilites.AllSupportedActions,
			capabilites.AllSupportedQueries,
			capabilites.AllSupportedTriggers,
		)

		if err != nil {
			return err
		}
	}

	logger.Info("Signing in now.")
	if err := sc.signIn(); err != nil {
		return err
	}

	userinteraction.Mu.Lock()
	userinteraction.InputAvailable = true
	userinteraction.Mu.Unlock()

	sc.isAuthenticated = true
	return nil
}

func (sc *ServerConnection) webSocketListen() error {

	for {
		packet, err := sc.conn.receivePacket()
		if err != nil {
			logger.Error(err.Error())
			break
		}
		if packet.Code == Error {
			logger.Error(packet.Data["message"].(string))
		}

		switch packet.Code {

		case Action:
			name := packet.Data["action"].(string)
			params := packet.Data["params"].(map[string]interface{})

			logger.Info("Action received: " + name + " performing now")
			err := devmgr.Action(name, params)

			if err != nil {
				logger.Error(err.Error())
				sc.conn.SendErrorPacket(err.Error())

			} else {
				response := packer.Packet{
					Code: Success,
					Data: map[string]interface{}{},
				}
				sc.conn.sendPacket(response)
			}

		case Query:
			name := packet.Data["query"].(string)
			params := packet.Data["params"].(map[string]interface{})

			logger.Info("Query received: " + name + " performing now")
			result, err := devmgr.Query(name, params)

			if err != nil {
				logger.Error(err.Error())
				sc.conn.SendErrorPacket(err.Error())

			} else {

				response := packer.Packet{
					Code: Query,
					Data: map[string]interface{}{"value": result},
				}
				sc.conn.sendPacket(response)
			}
		}
	}

	return nil
}
