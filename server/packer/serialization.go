package packer

import (
	"botify/main/logger"
	"encoding/json"
)

// deserialize a request
func Deserialize(data []byte) (request Request, err error) {
	var length [4]byte

	var intLENGTH int

	// get the length of the data
	length[0] = data[0]
	length[1] = data[1]
	length[2] = data[2]
	length[3] = data[3]

	// convert the length to int
	intLENGTH = int(length[0])*256*256*256 + int(length[1])*256*256 + int(length[2])*256 + int(length[3])

	// get the data
	var jsonData []byte
	for i := 0; i < intLENGTH; i++ {
		jsonData = append(jsonData, data[i+4])
	}

	// unmarshal the data
	var jsonMap map[string]interface{}
	err = json.Unmarshal(jsonData, &jsonMap)
	if err != nil {
		logger.Error(err)
		return
	}

	// get the header and the data from the json map
	request.Header = int(jsonMap["header"].(float64))
	if data, ok := jsonMap["data"].(map[string]interface{}); ok {
		request.Data = data
	} else {
		request.Data = nil
		logger.Warn("Request data is nil")
	}

	return
}

// serialize a response
func Serialize(response Response) (data []byte, err error) {
	// convert the length to byte
	var length [4]byte
	var intLENGTH int

	// create a json map with the header and the data
	jsonMap := map[string]interface{}{
		"header": response.Header,
		"data":   response.Data,
	}

	// marshal the json map
	jsonData, err := json.Marshal(jsonMap)
	if err != nil {
		return
	}

	// get the length of the data
	intLENGTH = len(jsonData)

	length[0] = byte(intLENGTH / 256 / 256 / 256)
	length[1] = byte(intLENGTH / 256 / 256 % 256)
	length[2] = byte(intLENGTH / 256 % 256)
	length[3] = byte(intLENGTH % 256)

	// append the length to the data
	data = append(data, length[0])
	data = append(data, length[1])
	data = append(data, length[2])
	data = append(data, length[3])
	data = append(data, jsonData...)

	return
}
