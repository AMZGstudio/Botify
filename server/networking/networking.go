package networking

import (
	"botify/main/logger"
	"encoding/binary"
	"io"
	"net"
)

// length is 4 bytes in this case
func ReadLength(conn net.Conn) int {
	var receivedInt int32

	var buffer [4]byte // create an array to store it
	// Read the length prefix
	_, err := io.ReadFull(conn, buffer[:])
	if err != nil {
		logger.Error(err)
	}

	receivedInt = int32(binary.LittleEndian.Uint32(buffer[:]))
	return int(receivedInt)
}

func ReadSize(conn net.Conn, sizeToRead int) []byte {
	// Read the remaining data based on the length received
	data := make([]byte, sizeToRead)
	_, err := io.ReadFull(conn, data)
	if err != nil {
		logger.Error(err)
		return nil
	}
	return data
}
