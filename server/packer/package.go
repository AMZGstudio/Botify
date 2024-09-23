package packer

import (
	"fmt"
	"strings"
)

type Packet struct {
	Code int                    `json:"code"`
	Data map[string]interface{} `json:"data"`
}

type RequestAction struct {
	Code       int
	ActionName string
	Parameters map[string]string
}

type RequestQuery struct {
	Code       int
	QueryName  string
	Parameters map[string]string
}

func CreateEmptyPacket() Packet {
	var pack Packet
	pack.Data = make(map[string]interface{})
	return pack
}
func (packet *Packet) ToString() string {
	var sb strings.Builder

	// Append Packet information in the specified format
	sb.WriteString(fmt.Sprintf("(Code: %d, Data: {", packet.Code))

	// Append Data key-value pairs
	for key, value := range packet.Data {
		sb.WriteString(fmt.Sprintf("%s: %v, ", key, value))
	}

	// Remove the trailing comma and space if there are key-value pairs
	result := strings.TrimSuffix(sb.String(), ", ")

	// Close the Data section and the overall format
	result += "})"

	return result
}
