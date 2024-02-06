package user_connection_manager

// this file will handle new connections to the server

import (
	acc "botify/main/account"
	"botify/main/db"
	"botify/main/logger"
	"botify/main/networking"
	"botify/main/packer"
	"fmt"
	"net"
	"os"
	"strconv"
)

const (
	LOGIN = iota
	SIGNUP
	AUTHENTICATE
	UPLOAD_SCRIPT
	GET_ALL_SCRIPTS
	EDIT_SCRIPT
	REMOVE_SCRIPT
	ACTIVATE_SCRIPT
	DISABLE_SCRIPT
	GET_SERVICES
	TRIGGER
	ACTION
	GET_SCRIPT_OUTPUT
)

func ManageConnections() {
	logger.UserLog("Listening for User connections...")
	// wait for a new connection
	listen, err := net.Listen("tcp", ":8080")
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

		logger.UserLog("New connection from " + conn.RemoteAddr().String())
		go HandleConnection(conn)
	}
}

func HandleConnection(conn net.Conn) {
	defer conn.Close()

	// create a user
	var user acc.User

	for {

		length := networking.ReadLength(conn)
		if length == -1 {
			logger.UserLog("User disconnected. Closing connection.")
			break
		}

		buffer := networking.ReadSize(conn, length)
		logger.UserLog("Received data: " + string(buffer))

		request, _ := packer.Deserialize(buffer)

		switch request.Code {
		case LOGIN:
			HandleLogin(request, conn, &user)

		case SIGNUP:
			HandleSignup(request, conn, &user)

		case UPLOAD_SCRIPT:
			account := acc.LoadAccount(user)
			if account.GetUser().IsConfirmed() {
				HandleUploadScript(request, conn, &account)
			} else {
				logger.Warn("Client attempted to upload script while not signed in.")
				unauthorizedAccess(conn)
			}

		case EDIT_SCRIPT:
			account := acc.LoadAccount(user)
			if account.GetUser().IsConfirmed() {
				HandleEditScript(request, conn, &account)
			} else {
				logger.Warn("Client attempted to edit script while not signed in.")
				unauthorizedAccess(conn)
			}

		case REMOVE_SCRIPT:
			account := acc.LoadAccount(user)
			if account.GetUser().IsConfirmed() {
				HandleRemoveScript(request, conn, &account)
			} else {
				logger.Warn("Client attempted to remove a script while not signed in.")
				unauthorizedAccess(conn)
			}

		case GET_ALL_SCRIPTS:
			account := acc.LoadAccount(user)
			if account.GetUser().IsConfirmed() {
				HandleGetAllScripts(conn, &account)
			} else {
				logger.Warn("Client attempted to view scripts while not signed in.")
				unauthorizedAccess(conn)
			}

		case GET_SCRIPT_OUTPUT:
			account := acc.LoadAccount(user)
			if account.GetUser().IsConfirmed() {
				HandleGetScriptOutput(request, conn, &account)
			}
		case GET_SERVICES:
			account := acc.LoadAccount(user)
			if account.GetUser().IsConfirmed() {
				HandleGetAllServices(conn, &account)
			} else {
				logger.Warn("Client attempted to view services while not signed in.")
				unauthorizedAccess(conn)
			}

		}
	}
}

func HandleLogin(request packer.Packet, conn net.Conn, user *acc.User) {
	// get the username and the password
	var username = request.Data["username"]
	var password = request.Data["password"]

	strUsername := fmt.Sprint(username)
	strPassword := fmt.Sprint(password)

	logger.UserLog("handling login of user: " + strUsername + " with password: " + strPassword)

	// create a user
	//var user acc.User

	*user = acc.Login(strUsername, strPassword)

	account := acc.LoadAccount(*user)

	// serialize the response
	var response packer.Packet
	response.Code = LOGIN
	response.Data = make(map[string]interface{})
	response.Data["success"] = user.IsConfirmed()
	response.Data["id"] = account.GetUser().GetId()
	response.Data["scripts"] = account.GetScriptNames()
	response.Data["username"] = user.GetUsername()

	// if login was successful, start chrome
	// if user.IsConfirmed() {
	//	go startChrome(conn, account)
	// }

	// serialize the response
	data, _ := packer.Serialize(response)

	// send the response
	conn.Write(data)
}

func HandleSignup(request packer.Packet, conn net.Conn, user *acc.User) {
	// get the username and the password
	var username = request.Data["username"]
	var password = request.Data["password"]
	var email = request.Data["email"]
	var phone = request.Data["phone"]

	strUsername := fmt.Sprint(username)
	strPassword := fmt.Sprint(password)
	strEmail := fmt.Sprint(email)
	strPhone := fmt.Sprint(phone)
	strConnectionType := "control"

	logger.UserLog("handling signup of user: " + strUsername + " with password: " + strPassword)

	// create a user

	*user = acc.Signup(strUsername, strPassword, strEmail, strPhone, strConnectionType)

	account := acc.LoadAccount(*user)

	// serialize the response
	var response packer.Packet
	response.Code = SIGNUP
	response.Data = make(map[string]interface{})
	response.Data["success"] = user.IsConfirmed()
	response.Data["id"] = account.GetUser().GetId()
	response.Data["scripts"] = account.GetScriptNames()
	response.Data["username"] = user.GetUsername()

	// serialize the response
	data, _ := packer.Serialize(response)

	// send the response
	conn.Write(data)
}

func HandleUploadScript(request packer.Packet, conn net.Conn, account *acc.Account) {
	// get the script name and the script
	var scriptName = request.Data["scriptName"]
	var scriptCode = request.Data["scriptCode"]

	// serialize the response
	var response packer.Packet
	response.Code = UPLOAD_SCRIPT
	response.Data = make(map[string]interface{})

	if scriptName != nil && scriptCode != nil {

		strScriptName := fmt.Sprint(scriptName)
		strScriptCode := fmt.Sprint(scriptCode)

		scriptID := db.SharedDatabase.GetNextAvailableScriptID()

		logger.UserLog(fmt.Sprintf("handling upload of script with ID: %d, by user: %s", scriptID, account.GetUser().GetUsername()))

		account.GetUser().CreateFolders()
		var path = fmt.Sprintf("userdata/%d/scripts/%d.lua", account.GetUser().GetId(), scriptID)

		// open file and write the script
		file, err := os.Create(path)
		if err != nil {
			logger.Error(err)
			return
		}
		// write the script to the file
		file.WriteString(strScriptCode)

		defer file.Close()

		// now add the script to the database
		account.AddScript(strScriptName, "", path)

		response.Data["success"] = true

	} else {
		logger.Warn("Can't upload a script without a name or code")
		response.Data["success"] = false
	}

	// serialize the response
	data, _ := packer.Serialize(response)

	// send the response
	conn.Write(data)
}

func HandleEditScript(request packer.Packet, conn net.Conn, account *acc.Account) {
	// get the script name and the script
	var scriptID = request.Data["scriptId"]
	var scriptCode = request.Data["scriptCode"]

	strScriptID := fmt.Sprint(scriptID)
	strScriptCode := fmt.Sprint(scriptCode)

	logger.UserLog("handling editing of script: " + strScriptID + " by user: " + account.GetUser().GetUsername())

	var path = fmt.Sprintf("userdata/%d/scripts/%s.lua", account.GetUser().GetId(), strScriptID)

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		logger.Error(err)
		return
	}
	defer file.Close()

	// write the script to the file
	_, err = file.WriteString(strScriptCode)
	if err != nil {
		logger.Error(err)
		return
	}
	defer file.Close()

	// serialize the response
	var response packer.Packet
	response.Code = EDIT_SCRIPT
	response.Data = make(map[string]interface{})
	response.Data["success"] = true

	// serialize the response
	data, _ := packer.Serialize(response)

	// send the response
	conn.Write(data)
}

func unauthorizedAccess(conn net.Conn) {
	// send back "unauthorized access"
	var response packer.Packet
	response.Code = 0
	response.Data = make(map[string]interface{})
	response.Data["error"] = "unauthorized access"
	response.Data["success"] = false

	// serialize the response
	data, _ := packer.Serialize(response)

	// send the response
	conn.Write(data)
}

func HandleRemoveScript(request packer.Packet, conn net.Conn, account *acc.Account) {
	// get the script id
	var scriptID = request.Data["scriptId"]
	var strScriptID = fmt.Sprint(scriptID)
	var intScriptID, _ = strconv.Atoi(strScriptID)

	// TODO: Remove
	if scriptID == -1 {
		logger.Warn("script with ID: " + strScriptID + " was not found")

		var response packer.Packet
		response.Code = 0
		response.Data = make(map[string]interface{})
		response.Data["error"] = "script not found"

		data, _ := packer.Serialize(response)
		conn.Write(data)

		return
	}

	logger.UserLog("handling remove of script: " + fmt.Sprint(scriptID) + " by user: " + account.GetUser().GetUsername())

	// remove the script from the database
	account.DeleteScript(intScriptID)

	// serialize the response
	var response packer.Packet
	response.Code = REMOVE_SCRIPT
	response.Data = make(map[string]interface{})
	response.Data["success"] = true

	// serialize the response
	data, _ := packer.Serialize(response)

	// send the response
	conn.Write(data)
}

func HandleGetScriptOutput(request packer.Packet, conn net.Conn, account *acc.Account) {
	// get the script id
	var scriptID = request.Data["scriptId"]
	var strScriptID = fmt.Sprint(scriptID)
	var intScriptID, _ = strconv.Atoi(strScriptID)

	//strScriptName := fmt.Sprint(scriptName)
	//scriptId := db.SharedDatabase.GetIdFromName(strScriptName, "scripts")

	if scriptID == -1 {
		logger.Warn("script with ID: " + fmt.Sprint(scriptID) + " was not found")

		var response packer.Packet
		response.Code = 0
		response.Data = make(map[string]interface{})
		response.Data["error"] = "script not found"

		data, _ := packer.Serialize(response)
		conn.Write(data)

		return
	}

	logger.UserLog("Getting script output of script with ID: " + fmt.Sprint(scriptID) + " by user: " + account.GetUser().GetUsername())

	// remove the script from the database
	output := db.SharedDatabase.GetScriptOutput(intScriptID)

	// serialize the response
	var response packer.Packet
	response.Code = GET_SCRIPT_OUTPUT
	response.Data = make(map[string]interface{})
	response.Data["success"] = true
	response.Data["output"] = output

	// serialize the response
	data, _ := packer.Serialize(response)

	// send the response
	conn.Write(data)

}

func getCodeFromFile(filePath string) string {
	// Add error handling as needed
	fileData, err := os.ReadFile(filePath)
	if err != nil {
		// Handle error (e.g., log it or return a default value)
		return "Error: Unable to read file"
	}
	return string(fileData)
}

func HandleGetAllScripts(conn net.Conn, account *acc.Account) {
	var response packer.Packet
	response.Data = make(map[string]interface{}) // Initialize response.Data as a map
	scripts := account.GetAllScripts()

	var scriptData []map[string]interface{}

	for _, s := range scripts {

		scriptInfo := map[string]interface{}{
			"id":          s.Id,
			"name":        s.Name,
			"description": s.Description,
			"code":        getCodeFromFile(s.Path),
		}
		scriptData = append(scriptData, scriptInfo)
	}

	response.Data["scripts"] = scriptData

	// serialize the response
	data, _ := packer.Serialize(response)

	// send the response
	conn.Write(data)
}

func HandleGetAllServices(conn net.Conn, account *acc.Account) {
	var response packer.Packet
	response.Data = make(map[string]interface{}) // Initialize response.Data as a map
	services := account.GetAllServices()

	var servicesData []map[string]interface{}

	for _, s := range services {

		scriptInfo := map[string]interface{}{
			"id":             s.ID,
			"uid":            s.UserID,
			"port":           s.Port,
			"ip":             s.IP,
			"name":           s.Name,
			"connectionCode": s.ConnectionCode,
		}
		servicesData = append(servicesData, scriptInfo)
	}

	response.Data["services"] = servicesData

	// serialize the response
	data, _ := packer.Serialize(response)

	// send the response
	conn.Write(data)
}

// a function for the poc that will get a connection to the server and send to it: {"command":"start chrome"}
/*func startChrome(conn net.Conn, acc *acc.Account) {
	for {
		time.Sleep(5 * time.Second)

		// send a command to the server
		var response packer.Response
		response.Code = ACTION
		response.Data = make(map[string]interface{})
		response.Data["command"] = "start chrome"

		// serialize the response
		data, _ := packer.Serialize(response)

		// send the response
		conn.Write(data)
	}
}
*/
