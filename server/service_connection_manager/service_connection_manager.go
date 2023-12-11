package service_connection_manager

// this file will handle new connections to the server

import (
	"botify/main/db"
	"botify/main/logger"
	"botify/main/networking"
	"net"
	"strconv"
)

func ManageConnections(database *db.Database) {
	logger.Info("Listing for Service connections")
	// wait for a new connection
	listen, err := net.Listen("tcp", ":9090")
	if err != nil {
		logger.Error(err)
		return
	}
	for {
		// accept the connection
		conn, err := listen.Accept()
		if err != nil {
			logger.Error(err)
			continue
		}

		logger.Info("Service connection from " + conn.RemoteAddr().String())
		go HandleConnection(conn, database)
	}
}

func HandleConnection(conn net.Conn, database *db.Database) {
	defer conn.Close()

	length := networking.ReadLength(conn)
	logger.Info("Size = " + strconv.Itoa(length))
	buffer := networking.ReadSize(conn, length)
	logger.Info(string(buffer))

	for {

	}

	//for {

	/*var length int32
	err := binary.Read(conn, binary.BigEndian, &length)
	if err != nil {
		logger.Info("connection closed by " + conn.RemoteAddr().String())
		conn.Close()
		return
	}

	buf := make([]byte, length)
	n, err := conn.Read(buf)
	if err != nil {
		return
	}

	fullBuf := buf[:n]

	request, _ := packer.Deserialize(fullBuf)

	switch request.Header {
	case LOGIN:
		HandleLogin(request, conn, &account, database)

	case SIGNUP:
		HandleSignup(request, conn, &account, database)

	case UPLOAD_SCRIPT:
		if account.GetUser().IsConfirmed() && account.GetUser().GetConnectionType() == "control" {
			HandleUploadScript(request, conn, &account, database)
		} else {
			unauthorizedAccess(conn)
		}

	// edit a script
	case EDIT_SCRIPT:
		if account.GetUser().IsConfirmed() && account.GetUser().GetConnectionType() == "control" {
			HandleUploadScript(request, conn, &account, database)
		} else {
			unauthorizedAccess(conn)
		}

	case REMOVE_SCRIPT:
		if account.GetUser().IsConfirmed() && account.GetUser().GetConnectionType() == "control" {
			HandleRemoveScript(request, conn, &account, database)
		} else {
			unauthorizedAccess(conn)
		}

	default:
		// send back "hello world"
		var response packer.Response
		response.Header = 0
		response.Data = make(map[string]interface{})
		response.Data["hello"] = "world"

		// serialize the response
		data, _ := packer.Serialize(response)

		// send the response
		conn.Write(data)
	}*/
	//}
}
