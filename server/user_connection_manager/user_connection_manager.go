package user_connection_manager

// this file will handle new connections to the server

import (
	acc "botify/main/account"
	"botify/main/db"
	"botify/main/logger"
	"botify/main/packer"
	"botify/main/service_connection_manager"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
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

	PING = 500
)

func ManageConnections() {
	logger.UserLog("Listening for User connections... (HTTP)")

	// Create a new ServeMux for this server
	mux := http.NewServeMux()

	// Set up a handler for incoming HTTP requests
	mux.HandleFunc("/", HandleConnection)

	// Start the HTTP server on port 8080
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		logger.Error(err)
		return
	}
}

func SendTokenPacket(w http.ResponseWriter, userId string) {

	token, err := GenerateJWT(userId)
	if err != nil {
		logger.Error(err)
	}

	packet := packer.Packet{
		Code: SUCCESS,
		Data: map[string]interface{}{
			"token": token,
		},
	}

	SendPacket(w, packet)
}

func SendErrorPacket(w http.ResponseWriter, message string) {
	packet := packer.Packet{
		Code: FAIL,
		Data: map[string]interface{}{
			"message": message,
		},
	}

	SendPacket(w, packet)
}

func SendSuccessPacket(w http.ResponseWriter) {
	// Define the success packet
	packet := packer.Packet{
		Code: SUCCESS,
		Data: map[string]interface{}{
			"message": "Login successful",
		},
	}

	SendPacket(w, packet)
}

func SendPacket(w http.ResponseWriter, packet packer.Packet) {
	// Send the packet as a JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	var encoder = json.NewEncoder(w)
	encoder.Encode(packet)
}

func unauthorizedAccess(w http.ResponseWriter) {
	logger.Warn("Client attempted to access account while not signed in.")
	// Send an error packet as an HTTP response
	SendErrorPacket(w, "Client attempted to access account while not signed in.")
}

func VerifyRequestAuth(r *http.Request) (UserID int, err error) {
	token := r.Header.Get("auth-token")
	claims, err := VerifyJWT(token)
	if err != nil {
		logger.UserLog("Invalid user token")
		return -1, err
	}
	if val, err := strconv.Atoi(claims.UserID); err != nil {
		return -1, errors.New("Invalid User ID Type")
	} else {
		return val, nil
	}
}

func GetAndVerifyPacket(w http.ResponseWriter, r *http.Request) (packer.Packet, error) {

	if r.Header.Get("Ping") == "true" {
		return packer.Packet{Code: PING, Data: nil}, nil
	}

	// Ensure Content-Type is application/json
	if r.Header.Get("Content-Type") != "" && !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		http.Error(w, "Content-Type is not application/json", http.StatusUnsupportedMediaType)
		return packer.Packet{}, errors.New("Request Content-Type is not json")
	}

	// Parse request body to retrieve packet
	var request packer.Packet
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&request)
	if err != nil {
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return packer.Packet{}, errors.New("Request format is invalid")
	}
	defer r.Body.Close()

	return request, nil
}

func HandleConnection(w http.ResponseWriter, r *http.Request) {
	request, err := GetAndVerifyPacket(w, r)
	if err != nil {
		logger.Error(err)
		return
	}

	switch request.Code {
	case LOGIN:
		HandleLogin(w, request)

	case SIGNUP:
		HandleSignup(w, request)

	case UPLOAD_SCRIPT:
		if userId, err := VerifyRequestAuth(r); err == nil {
			HandleUploadScript(request, w, acc.LoadAccount(userId))
		} else {
			unauthorizedAccess(w)
		}

	case EDIT_SCRIPT:
		if userId, err := VerifyRequestAuth(r); err == nil {
			HandleEditScript(request, w, acc.LoadAccount(userId))
		} else {
			unauthorizedAccess(w)
		}

	case REMOVE_SCRIPT:
		if userId, err := VerifyRequestAuth(r); err == nil {
			HandleRemoveScript(request, w, acc.LoadAccount(userId))
		} else {
			unauthorizedAccess(w)
		}

	case ACTIVATE_SCRIPT:
		if userId, err := VerifyRequestAuth(r); err == nil {
			HandleChangeScriptEnableStatus(true, request, w, acc.LoadAccount(userId))
		} else {
			unauthorizedAccess(w)
		}

	case DISABLE_SCRIPT:
		if userId, err := VerifyRequestAuth(r); err == nil {
			HandleChangeScriptEnableStatus(false, request, w, acc.LoadAccount(userId))
		} else {
			unauthorizedAccess(w)
		}

	case GET_ALL_SCRIPTS:
		if userId, err := VerifyRequestAuth(r); err == nil {
			HandleGetAllScripts(w, acc.LoadAccount(userId))
		} else {
			unauthorizedAccess(w)
		}

	case GET_SCRIPT_OUTPUT:
		if userId, err := VerifyRequestAuth(r); err == nil {
			HandleGetScriptOutput(request, w, acc.LoadAccount(userId))
		} else {
			unauthorizedAccess(w)
		}

	case RENAME_SCRIPT:
		if userId, err := VerifyRequestAuth(r); err == nil {
			HandleRenameScript(request, w, acc.LoadAccount(userId))
		} else {
			unauthorizedAccess(w)
		}

	case GET_SERVICES:
		if userId, err := VerifyRequestAuth(r); err == nil {
			HandleGetAllServices(w, acc.LoadAccount(userId))
		} else {
			unauthorizedAccess(w)
		}

	case GET_SERVICE_DATA:
		if userId, err := VerifyRequestAuth(r); err == nil {
			HandleGetServiceData(request, w, acc.LoadAccount(userId))
		} else {
			unauthorizedAccess(w)
		}

	case REMOVE_SERVICE:
		if userId, err := VerifyRequestAuth(r); err == nil {
			HandleRemoveService(request, w, acc.LoadAccount(userId))
		} else {
			unauthorizedAccess(w)
		}

	case PING:
		HandlePing(w)

	default:
		http.Error(w, "Invalid request code", http.StatusBadRequest)
		logger.Error(fmt.Errorf("Invalid request code: %d", request.Code))
	}
}

func HandleLogin(w http.ResponseWriter, request packer.Packet) {

	// Extract the username and password
	username := fmt.Sprint(request.Data["username"])
	password := fmt.Sprint(request.Data["password"])

	logger.UserLog("Handling login of user: " + username + " with password: " + password)
	success, userId, message := acc.Login(username, password)

	// Respond based on login confirmation
	if success {
		SendTokenPacket(w, fmt.Sprint(userId))
	} else {
		SendErrorPacket(w, message)
	}
}

func HandleSignup(w http.ResponseWriter, request packer.Packet) {
	// get the username and the password
	var username = request.Data["username"]
	var password = request.Data["password"]
	var email = request.Data["email"]
	var phone = request.Data["phone"]

	strUsername := fmt.Sprint(username)
	strPassword := fmt.Sprint(password)
	strEmail := fmt.Sprint(email)
	strPhone := fmt.Sprint(phone)

	logger.UserLog("handling signup of user: " + strUsername + " with password: " + strPassword)

	success, userId, message := acc.Signup(strUsername, strPassword, strEmail, strPhone)

	if success {
		SendTokenPacket(w, fmt.Sprint(userId))
	} else {
		SendErrorPacket(w, message)
	}
}

func HandleUploadScript(request packer.Packet, w http.ResponseWriter, account acc.Account) {
	// get the script name and the script
	var scriptName = request.Data["scriptName"]
	var scriptCode = request.Data["scriptCode"]

	if scriptName == nil || scriptCode == nil {
		SendErrorPacket(w, "Can't upload a script without a name or code")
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
		SendErrorPacket(w, "Failed to upload new script")
		return
	}

	// write the script to the file
	file.WriteString(strScriptCode)
	defer file.Close()

	// now add the script to the database
	account.AddScript(strScriptName, "", path)

	SendSuccessPacket(w)
}

func HandleEditScript(request packer.Packet, w http.ResponseWriter, account acc.Account) {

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
		SendErrorPacket(w, err.Error())
		return
	}

	var path = fmt.Sprintf("userdata/%d/scripts/%s.lua", account.GetUser().Id, strScriptID)

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		logger.Error(err)
		SendErrorPacket(w, "Failed to edit script")
		return
	}

	defer file.Close()

	// write the script to the file
	if _, err = file.WriteString(strScriptCode); err != nil {
		logger.Error(err)
		SendErrorPacket(w, "Failed to write to new script")
		return
	}
	defer file.Close()

	SendSuccessPacket(w)
}

func HandleRemoveScript(request packer.Packet, w http.ResponseWriter, account acc.Account) {
	// get the script id
	var scriptID = request.Data["scriptId"]
	var strScriptID = fmt.Sprint(scriptID)
	var intScriptID, _ = strconv.Atoi(strScriptID)

	// check if the script exists in the database:
	if _, err := db.SharedDatabase.GetScript(intScriptID); err != nil {
		logger.Error(err)
		SendErrorPacket(w, "Can't find that script")
		return
	}

	logger.UserLog("handling remove of script: " + fmt.Sprint(scriptID) + " by user: " + account.GetUser().Username)

	// remove the script from the database
	account.DeleteScript(intScriptID)

	SendSuccessPacket(w)
}

func HandleRemoveService(request packer.Packet, w http.ResponseWriter, account acc.Account) {
	// get the script id
	var serviceCode = request.Data["serviceCode"]
	var strServiceCode = fmt.Sprint(serviceCode)

	// check if the script exists in the database:
	if _, err := db.SharedDatabase.GetServiceFromConnectionID(strServiceCode); err != nil {
		logger.Error(err)
		SendErrorPacket(w, "Can't find that service")
		return
	}

	logger.UserLog("handling remove of service: " + strServiceCode + " by user: " + account.GetUser().Username)

	// remove the script from the database
	account.DeleteService(strServiceCode)

	SendSuccessPacket(w)
}

func HandleGetScriptOutput(request packer.Packet, w http.ResponseWriter, account acc.Account) {
	// get the script id
	var strScriptID = fmt.Sprint(request.Data["scriptId"])
	var intScriptID, _ = strconv.Atoi(strScriptID)

	// check if the script exists in the database:
	if _, err := db.SharedDatabase.GetScript(intScriptID); err != nil {
		logger.Error(err)
		SendErrorPacket(w, "Failed to find the script")
		return
	}

	logger.UserLog("Getting script output of script with ID: " + strScriptID + " by user: " + account.GetUser().Username)

	// remove the script from the database
	output := db.SharedDatabase.GetScriptOutput(intScriptID)

	// serialize the response
	response := packer.CreateEmptyPacket()
	response.Code = SUCCESS
	response.Data["output"] = output

	SendPacket(w, response)
}

func HandleRenameScript(request packer.Packet, w http.ResponseWriter, account acc.Account) {
	var newName = fmt.Sprint(request.Data["name"])

	var strScriptID = fmt.Sprint(request.Data["scriptId"])
	var intScriptID, _ = strconv.Atoi(strScriptID)

	// check if the script exists in the database:
	if _, err := db.SharedDatabase.GetScript(intScriptID); err != nil {
		logger.Error(err)
		SendErrorPacket(w, "Failed to find the script")
		return
	}

	logger.UserLog("Renaming script " + strScriptID + " to: " + newName)

	success := db.SharedDatabase.RenameScript(intScriptID, newName)
	if success {
		SendSuccessPacket(w)
	} else {
		SendErrorPacket(w, "Failed to rename script")
	}
}

func HandleChangeScriptEnableStatus(enabled bool, request packer.Packet, w http.ResponseWriter, account acc.Account) {
	var strScriptID = fmt.Sprint(request.Data["scriptId"])
	var intScriptID, _ = strconv.Atoi(strScriptID)

	// check if the script exists in the database:
	if _, err := db.SharedDatabase.GetScript(intScriptID); err != nil {
		logger.Error(err)
		SendErrorPacket(w, "Failed to find the script")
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
		SendErrorPacket(w, err.Error())
		return
	} else {
		SendSuccessPacket(w)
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

func HandleGetAllScripts(w http.ResponseWriter, account acc.Account) {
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

	SendPacket(w, response)
}

func HandleGetAllServices(w http.ResponseWriter, account acc.Account) {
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
			"name":           s.Name,
			"connectionCode": s.ConnectionCode,
			"is_connected":   isServiceConnected,
		}
		servicesData = append(servicesData, scriptInfo)
	}

	response.Data["services"] = servicesData
	response.Code = SUCCESS
	SendPacket(w, response)
}

func HandleGetServiceData(request packer.Packet, w http.ResponseWriter, account acc.Account) {
	// get the script id
	var connectionCode = request.Data["serviceCode"]
	var strConnectionCode = fmt.Sprint(connectionCode)

	logger.UserLog("getting data of service: " + strConnectionCode)

	// check if the script exists in the database:
	_, err := db.SharedDatabase.GetServiceFromConnectionID(strConnectionCode)
	if err != nil {
		logger.Error(err)
		SendErrorPacket(w, "Can't find that service: "+strConnectionCode)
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

	SendPacket(w, response)
}

func HandlePing(w http.ResponseWriter) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "Server running")
}
