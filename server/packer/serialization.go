package packer

import (
	"botify/main/logger"
	"encoding/json"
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

func SerializeAction(actionRequest RequestAction) Packet {
	var response Packet
	response.Code = actionRequest.Code
	response.Data = make(map[string]interface{})
	response.Data["action"] = actionRequest.ActionName
	response.Data["params"] = make(map[string]interface{})

	for key, value := range actionRequest.Parameters {
		response.Data["params"].(map[string]interface{})[key] = value
	}

	return response
}

func SerializeQuery(queryRequest RequestQuery) Packet {
	var response Packet
	response.Code = queryRequest.Code
	response.Data = make(map[string]interface{})
	response.Data["query"] = queryRequest.QueryName
	response.Data["params"] = make(map[string]interface{})

	for key, value := range queryRequest.Parameters {
		response.Data["params"].(map[string]interface{})[key] = value
	}

	return response
}
