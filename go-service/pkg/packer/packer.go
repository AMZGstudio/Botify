package packer

import (
	"encoding/json"
	"go-service/pkg/logger"
)

type Packet struct {
	Code int                    `json:"code"`
	Data map[string]interface{} `json:"data"`
}

func Serialize(response Packet) (data []byte, err error) {
	// Create a json map with the header and the data
	jsonMap := map[string]interface{}{
		"code": response.Code,
		"data": response.Data,
	}

	// Marshal the json map
	return json.Marshal(jsonMap)
}

func Deserialize(data []byte) (request Packet, err error) {
	// Get the data
	jsonData := data[:] // with the new version we dont need to remove the length

	// Unmarshal the data
	var jsonMap map[string]interface{}
	err = json.Unmarshal(jsonData, &jsonMap)
	if err != nil {
		logger.Error(err.Error())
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
