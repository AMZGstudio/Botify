package user_connection_manager

// this file will handle new connections to the server

import (
	acc "botify/main/account"
	"botify/main/db"
	"botify/main/logger"
	"botify/main/networking"
	obj "botify/main/objects"
	"botify/main/packer"
	"botify/main/service_connection_manager"
	"fmt"
	"net"
	"os"
	"strconv"
)

const (
	SUCCESS = iota
	FAIL

	ACTION
	TRIGGER

	LOGIN
	SIGNUP

	GET_ALL_SCRIPTS
	UPLOAD_SCRIPT
	REMOVE_SCRIPT
	ACTIVATE_SCRIPT
	DISABLE_SCRIPT
	EDIT_SCRIPT
	RENAME_SCRIPT

	GET_SERVICES
	GET_SCRIPT_OUTPUT
	GET_SERVICE_DATA
	REMOVE_SERVICE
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

func SendErrorPacket(conn net.Conn, message string) {
	packet := packer.CreateEmptyPacket()
	packet.Code = FAIL
	packet.Data["message"] = message

	SendPacket(conn, packet)
}

func SendSuccessPacket(conn net.Conn) {
	packet := packer.CreateEmptyPacket()
	packet.Code = SUCCESS

	SendPacket(conn, packet)
}

func SendPacket(conn net.Conn, packet packer.Packet) {
	// serialize the response
	data, _ := packer.Serialize(packet)

	// send the response
	conn.Write(data)
}

func unauthorizedAccess(conn net.Conn) {
	logger.Warn("Client attempted to access account while signed in.")

	// send back "unauthorized access"
	SendErrorPacket(conn, "Client attempted to access account while signed in")
}

func HandleConnection(conn net.Conn) {
	defer conn.Close()

	// create a user
	var user obj.User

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
			if user.IsConfirmed {
				HandleUploadScript(request, conn, acc.LoadAccount(user))
			} else {
				unauthorizedAccess(conn)
			}

		case EDIT_SCRIPT:
			if user.IsConfirmed {
				HandleEditScript(request, conn, acc.LoadAccount(user))
			} else {
				unauthorizedAccess(conn)
			}

		case REMOVE_SCRIPT:
			if user.IsConfirmed {
				HandleRemoveScript(request, conn, acc.LoadAccount(user))
			} else {
				unauthorizedAccess(conn)
			}

		case ACTIVATE_SCRIPT:
			if user.IsConfirmed {
				HandleChangeScriptEnableStatus(true, request, conn, acc.LoadAccount(user))
			} else {
				unauthorizedAccess(conn)
			}

		case DISABLE_SCRIPT:
			if user.IsConfirmed {
				HandleChangeScriptEnableStatus(false, request, conn, acc.LoadAccount(user))
			} else {
				unauthorizedAccess(conn)
			}

		case GET_ALL_SCRIPTS:
			if user.IsConfirmed {
				HandleGetAllScripts(conn, acc.LoadAccount(user))
			} else {
				unauthorizedAccess(conn)
			}

		case GET_SCRIPT_OUTPUT:
			if user.IsConfirmed {
				HandleGetScriptOutput(request, conn, acc.LoadAccount(user))
			} else {
				unauthorizedAccess(conn)
			}

		case RENAME_SCRIPT:
			if user.IsConfirmed {
				HandleRenameScript(request, conn, acc.LoadAccount(user))
			} else {
				unauthorizedAccess(conn)
			}

		case GET_SERVICES:
			if user.IsConfirmed {
				HandleGetAllServices(conn, acc.LoadAccount(user))
			} else {
				unauthorizedAccess(conn)
			}

		case GET_SERVICE_DATA:
			if user.IsConfirmed {
				HandleGetServiceData(request, conn, acc.LoadAccount(user))
			} else {
				unauthorizedAccess(conn)
			}

		case REMOVE_SERVICE:
			if user.IsConfirmed {
				HandleRemoveService(request, conn, acc.LoadAccount(user))
			} else {
				unauthorizedAccess(conn)
			}
		}

	}
}

func HandleLogin(request packer.Packet, conn net.Conn, user *obj.User) {
	// get the username and the password
	var username = request.Data["username"]
	var password = request.Data["password"]

	strUsername := fmt.Sprint(username)
	strPassword := fmt.Sprint(password)

	logger.UserLog("handling login of user: " + strUsername + " with password: " + strPassword)

	var message string
	*user, message = acc.Login(strUsername, strPassword)

	if user.IsConfirmed {
		SendSuccessPacket(conn)
	} else {
		SendErrorPacket(conn, message)
	}
}

func HandleSignup(request packer.Packet, conn net.Conn, user *obj.User) {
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

	var message string
	*user, message = acc.Signup(strUsername, strPassword, strEmail, strPhone, strConnectionType)

	if user.IsConfirmed {
		SendSuccessPacket(conn)
	} else {
		SendErrorPacket(conn, message)
	}
}

func HandleUploadScript(request packer.Packet, conn net.Conn, account acc.Account) {
	// get the script name and the script
	var scriptName = request.Data["scriptName"]
	var scriptCode = request.Data["scriptCode"]

	if scriptName == nil || scriptCode == nil {
		SendErrorPacket(conn, "Can't upload a script without a name or code")
		logger.Warn("Can't upload a script without a name or code")
		return
	}

	strScriptName := fmt.Sprint(scriptName)
	strScriptCode := fmt.Sprint(scriptCode)

	scriptID := db.SharedDatabase.GetNextAvailableScriptID()

	logger.UserLog(fmt.Sprintf("handling upload of script with ID: %d, by user: %s", scriptID, account.GetUser().Username))

	acc.CreateFolders(account.GetUser())
	var path = fmt.Sprintf("userdata/%d/scripts/%d.lua", account.GetUser().Id, scriptID)

	// open file and write the script
	file, err := os.Create(path)
	if err != nil {
		logger.Error(err)
		SendErrorPacket(conn, "Failed to upload new script")
		return
	}

	// write the script to the file
	file.WriteString(strScriptCode)
	defer file.Close()

	// now add the script to the database
	account.AddScript(strScriptName, "", path)

	SendSuccessPacket(conn)
}

func HandleEditScript(request packer.Packet, conn net.Conn, account acc.Account) {

	// get the script name and the script
	var scriptID = request.Data["scriptId"]
	var scriptCode = request.Data["scriptCode"]

	strScriptID := fmt.Sprint(scriptID)
	strScriptCode := fmt.Sprint(scriptCode)
	var scriptIDint, _ = strconv.Atoi(strScriptID)

	logger.UserLog("handling editing of script: " + strScriptID + " by user: " + account.GetUser().Username)

	// check if the script exists in the database:
	if _, err := db.SharedDatabase.GetScript(scriptIDint); err != nil {
		logger.Error(err)
		SendErrorPacket(conn, err.Error())
		return
	}

	var path = fmt.Sprintf("userdata/%d/scripts/%s.lua", account.GetUser().Id, strScriptID)

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		logger.Error(err)
		SendErrorPacket(conn, "Failed to edit script")
		return
	}

	defer file.Close()

	// write the script to the file
	if _, err = file.WriteString(strScriptCode); err != nil {
		logger.Error(err)
		SendErrorPacket(conn, "Failed to write to new script")
		return
	}
	defer file.Close()

	SendSuccessPacket(conn)
}

func HandleRemoveScript(request packer.Packet, conn net.Conn, account acc.Account) {
	// get the script id
	var scriptID = request.Data["scriptId"]
	var strScriptID = fmt.Sprint(scriptID)
	var intScriptID, _ = strconv.Atoi(strScriptID)

	// check if the script exists in the database:
	if _, err := db.SharedDatabase.GetScript(intScriptID); err != nil {
		logger.Error(err)
		SendErrorPacket(conn, "Can't find that script")
		return
	}

	logger.UserLog("handling remove of script: " + fmt.Sprint(scriptID) + " by user: " + account.GetUser().Username)

	// remove the script from the database
	account.DeleteScript(intScriptID)

	SendSuccessPacket(conn)
}

func HandleRemoveService(request packer.Packet, conn net.Conn, account acc.Account) {
	// get the script id
	var serviceCode = request.Data["serviceCode"]
	var strServiceCode = fmt.Sprint(serviceCode)

	// check if the script exists in the database:
	if _, err := db.SharedDatabase.GetServiceFromConnectionID(strServiceCode); err != nil {
		logger.Error(err)
		SendErrorPacket(conn, "Can't find that service")
		return
	}

	logger.UserLog("handling remove of service: " + strServiceCode + " by user: " + account.GetUser().Username)

	// remove the script from the database
	account.DeleteService(strServiceCode)

	SendSuccessPacket(conn)
}

func HandleGetScriptOutput(request packer.Packet, conn net.Conn, account acc.Account) {
	// get the script id
	var strScriptID = fmt.Sprint(request.Data["scriptId"])
	var intScriptID, _ = strconv.Atoi(strScriptID)

	// check if the script exists in the database:
	if _, err := db.SharedDatabase.GetScript(intScriptID); err != nil {
		logger.Error(err)
		SendErrorPacket(conn, "Failed to find the script")
		return
	}

	logger.UserLog("Getting script output of script with ID: " + strScriptID + " by user: " + account.GetUser().Username)

	// remove the script from the database
	output := db.SharedDatabase.GetScriptOutput(intScriptID)

	// serialize the response
	response := packer.CreateEmptyPacket()
	response.Code = SUCCESS
	response.Data["output"] = output

	SendPacket(conn, response)
}

func HandleRenameScript(request packer.Packet, conn net.Conn, account acc.Account) {
	var newName = fmt.Sprint(request.Data["name"])

	var strScriptID = fmt.Sprint(request.Data["scriptId"])
	var intScriptID, _ = strconv.Atoi(strScriptID)

	// check if the script exists in the database:
	if _, err := db.SharedDatabase.GetScript(intScriptID); err != nil {
		logger.Error(err)
		SendErrorPacket(conn, "Failed to find the script")
		return
	}

	logger.UserLog("Renaming script " + strScriptID + " to: " + newName)

	success := db.SharedDatabase.RenameScript(intScriptID, newName)
	if success {
		SendSuccessPacket(conn)
	} else {
		SendErrorPacket(conn, "Failed to rename script")
	}
}

func HandleChangeScriptEnableStatus(enabled bool, request packer.Packet, conn net.Conn, account acc.Account) {
	var strScriptID = fmt.Sprint(request.Data["scriptId"])
	var intScriptID, _ = strconv.Atoi(strScriptID)

	// check if the script exists in the database:
	if _, err := db.SharedDatabase.GetScript(intScriptID); err != nil {
		logger.Error(err)
		SendErrorPacket(conn, "Failed to find the script")
		return
	}
	if enabled {
		logger.UserLog("Activating script " + strScriptID)
	} else {
		logger.UserLog("Deactivating script " + strScriptID)
	}

	script, err := account.GetScriptFromID(intScriptID)
	if err != nil {
		logger.Error(err)
		SendErrorPacket(conn, err.Error())
		return
	}

	script.IsEnabled = enabled
	db.SharedDatabase.SetScriptEnabeldStatus(intScriptID, enabled)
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

func HandleGetAllScripts(conn net.Conn, account acc.Account) {
	response := packer.CreateEmptyPacket()
	scripts := account.GetAllScripts()

	var scriptData []map[string]interface{}

	for _, s := range scripts {

		scriptInfo := map[string]interface{}{
			"id":          s.Id,
			"name":        s.Name,
			"description": s.Description,
			"enabled":     s.IsEnabled,
			"code":        getCodeFromFile(s.Path),
		}
		scriptData = append(scriptData, scriptInfo)
	}

	response.Data["scripts"] = scriptData
	response.Code = SUCCESS

	SendPacket(conn, response)
}

func HandleGetAllServices(conn net.Conn, account acc.Account) {
	response := packer.CreateEmptyPacket()
	services := account.GetAllServices()

	var servicesData []map[string]interface{}

	for _, s := range services {
		isServiceConnected := "false"
		if service_connection_manager.IsServiceConnected(s.ConnectionCode) {
			isServiceConnected = "true"
		}

		scriptInfo := map[string]interface{}{
			"id":             s.ID,
			"uid":            s.UserID,
			"port":           s.Port,
			"ip":             s.IP,
			"name":           s.Name,
			"connectionCode": s.ConnectionCode,
			"is_connected":   isServiceConnected,
		}
		servicesData = append(servicesData, scriptInfo)
	}

	response.Data["services"] = servicesData
	response.Code = SUCCESS
	SendPacket(conn, response)
}

func HandleGetServiceData(request packer.Packet, conn net.Conn, account acc.Account) {
	// get the script id
	var connectionCode = request.Data["serviceCode"]
	var strConnectionCode = fmt.Sprint(connectionCode)

	logger.UserLog("getting data of service: " + strConnectionCode)

	// check if the script exists in the database:
	_, err := db.SharedDatabase.GetServiceFromConnectionID(strConnectionCode)
	if err != nil {
		logger.Error(err)
		SendErrorPacket(conn, "Can't find that service: "+strConnectionCode)
		return
	}

	// get actions, then queries, then triggers
	actions := db.SharedDatabase.GetServicesActions(strConnectionCode, "")
	queries := db.SharedDatabase.GetServicesQueries(strConnectionCode, "")
	triggers := db.SharedDatabase.GetServicesTriggers(strConnectionCode, "")

	response := packer.CreateEmptyPacket()
	response.Code = SUCCESS

	// Add actions, queries, and triggers to the response data
	response.Data["values"] = map[string]interface{}{
		"actions":  actions,
		"queries":  queries,
		"triggers": triggers,
	}

	SendPacket(conn, response)
}
