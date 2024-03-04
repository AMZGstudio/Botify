package networking

import (
	"botify/main/logger"
	"encoding/binary"
	"io"
	"net"
)

// length is 4 bytes in this case
func ReadLength(conn net.Conn) int {
	//const maxMessageSize = 1024 * 1024 // 1 MB
	var buffer [4]byte
	_, err := io.ReadFull(conn, buffer[:])
	if err != nil {
		return -1
	}

	size := int(binary.LittleEndian.Uint32(buffer[:]))

	// Check that the size is within the valid range
	if size < 0 {
		return -1
	}

	return size
}

/*
	func ReadSize(conn net.Conn, sizeToRead int) []byte {
		data := make([]byte, sizeToRead)

		totalRead := 0
		for totalRead < sizeToRead {
			n, err := conn.Read(data[totalRead:])
			if err != nil {
				if err == io.EOF {
					return nil
				}
				return nil
			}

			totalRead += n
		}

		return data
	}
*/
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
