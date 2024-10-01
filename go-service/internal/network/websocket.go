package network

import (
	"errors"
	"go-service/pkg/logger"
	"go-service/pkg/packer"
	"time"

	"github.com/gorilla/websocket"
)

type socket struct {
	_conn *websocket.Conn
}

func (s *socket) connect(address string) error {

	// Ensure the address uses the WebSocket protocol (ws or wss)
	if len(address) >= 7 && address[:7] == "http://" {
		address = "ws://" + address[7:]
	} else if len(address) >= 8 && address[:8] == "https://" {
		address = "wss://" + address[8:]
	}

	var err error
	// Dial the websocket server
	s._conn, _, err = websocket.DefaultDialer.Dial(address, nil)
	if err != nil {
		return errors.New("error connecting to websocket")
	}

	// these make sure that the connection stays open and doesn't time out
	s._conn.SetReadDeadline(time.Time{})
	s._conn.SetWriteDeadline(time.Time{})

	// Ensure the WebSocket subprotocol matches the server's expected protocol (if any)
	logger.Info("Connected to websocket server")
	return nil
}

func (s *socket) close() {
	if s._conn != nil {
		err := s._conn.Close()
		if err != nil {
			logger.Error("Error while closing websocket connection: " + err.Error())
		} else {
			logger.Info("WebSocket connection closed.")
		}
	}
}

// sendJson sends a JSON-encoded map over the WebSocket connection
func (s *socket) sendPacket(packet packer.Packet) {
	jsonData, err := packer.Serialize(packet)

	if err != nil {
		logger.Error("Error serializing JSON data: " + err.Error())
		return
	}

	if s._conn == nil {
		logger.Error("WebSocket connection is nil")
		return
	}

	// Send the JSON data as a text message
	err = s._conn.WriteMessage(websocket.TextMessage, jsonData)
	if err != nil {
		logger.Error("Error sending message: " + err.Error())
	}
}

// receiveJson receives and decodes a JSON message from the WebSocket connection
func (s *socket) receivePacket() (packer.Packet, error) {
	if s._conn == nil {
		return packer.Packet{}, errors.New("WebSocket connection is nil")
	}

	// Read message from WebSocket
	_, message, err := s._conn.ReadMessage()
	if err != nil {
		return packer.Packet{}, errors.New("Error reading message: " + err.Error())
	}

	// Unmarshal the received JSON data into a map
	packet, err := packer.Deserialize(message)
	if err != nil {
		return packer.Packet{}, errors.New("Error unmarshalling JSON data: " + err.Error())
	}

	return packet, nil
}

func (s *socket) SendErrorPacket(errmsg string) {
	packet := packer.Packet{
		Code: Error,
		Data: map[string]interface{}{
			"message": errmsg,
		},
	}

	s.sendPacket(packet)
}
