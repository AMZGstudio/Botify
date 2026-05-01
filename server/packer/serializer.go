package packer

import (
	"botify/main/pkg/logger"
	"encoding/json"
)

// These are the packet codes used both for the client and service
const (
	Success                 = 0
	Error                   = 1
	ErrorInvalidCredentials = 2
	ErrorInvalidName        = 3

	Registration = 4
	Login        = 5
	Action       = 6
	Query        = 7
	Trigger      = 8

	GetAllScripts  = 10
	UploadScript   = 11
	RemoveScript   = 12
	ActivateScript = 13
	DisableScript  = 14
	EditScript     = 15
	RenameScript   = 16

	GetServices     = 17
	GetScriptOutput = 18
	GetServiceData  = 19
	RemoveService   = 20

	Ping = 500
)

// Deserialize a request
// TODO: Remove
func Deserialize(data []byte) (request Packet, err error) {
	// Get the data
	jsonData := data[:] // with the new version we dont need to remove the length

	// Unmarshal the data
	var jsonMap map[string]interface{}
	err = json.Unmarshal(jsonData, &jsonMap)
	if err != nil {
		logger.Error(err)
		return
	}

	// Get the header and the data from the json map
	request.Code = int(jsonMap["code"].(float64))
	if data, ok := jsonMap["data"].(map[string]interface{}); ok {
		request.Data = data
	} else {
		request.Data = nil
		logger.Warn("Request data is nil")
	}

	return
}

// Serialize a response
func Serialize(response Packet) (data []byte, err error) {
	// Create a json map with the header and the data
	jsonMap := map[string]interface{}{
		"code": response.Code,
		"data": response.Data,
	}

	// Marshal the json map
	return json.Marshal(jsonMap)
}

func SerializeAction(actionName string, parameters map[string]string) Packet {
	var response Packet
	response.Code = Action
	response.Data = make(map[string]interface{})
	response.Data["action"] = actionName
	response.Data["params"] = make(map[string]interface{})

	for key, value := range parameters {
		response.Data["params"].(map[string]interface{})[key] = value
	}

	return response
}

func SerializeQuery(queryName string, parameters map[string]string) Packet {
	var response Packet
	response.Code = Query
	response.Data = make(map[string]interface{})
	response.Data["query"] = queryName
	response.Data["params"] = make(map[string]interface{})

	for key, value := range parameters {
		response.Data["params"].(map[string]interface{})[key] = value
	}

	return response
}
