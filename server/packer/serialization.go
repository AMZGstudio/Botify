package packer

import (
	"botify/main/logger"
	"encoding/binary"
	"encoding/json"
)

// Deserialize a request
func Deserialize(data []byte) (request Request, err error) {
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
	request.Header = int(jsonMap["header"].(float64))
	if data, ok := jsonMap["data"].(map[string]interface{}); ok {
		request.Data = data
	} else {
		request.Data = nil
		logger.Warn("Request data is nil")
	}

	return
}

// Serialize a response
func Serialize(response Response) (data []byte, err error) {
	// Create a json map with the header and the data
	jsonMap := map[string]interface{}{
		"header": response.Header,
		"data":   response.Data,
	}

	// Marshal the json map
	jsonData, err := json.Marshal(jsonMap)
	if err != nil {
		return
	}

	// Get the length of the data
	length := len(jsonData)

	// Convert the length to bytes
	lengthBytes := make([]byte, 4)
	binary.LittleEndian.PutUint32(lengthBytes, uint32(length))

	// Append the length and the data
	data = append(lengthBytes, jsonData...)

	return
}
