package scripts_manager

import (
	"botify/main/db"
	"botify/main/pkg/logger"
	service_conn_mgr "botify/main/service_connection_manager"
	"os"

	lua "github.com/yuin/gopher-lua"
)

// Parameters:
// action_perform(serviceName, actionName, numberParameteters, params...)
// Returns:
// bool (if succeeded or not)

func LuaPerformAction(L *lua.LState) int {
	// Call a Go function from Lua
	logger.LuaLog("Performing action")

	serviceName := L.CheckString(1) // Retrieve the first argument as a string
	actionName := L.CheckString(2)  // Retrieve the second argument as a string

	serviceCode := db.SharedDatabase.GetServiceConnectionCode(serviceName)
	action := db.SharedDatabase.GetServicesActions(serviceCode, actionName)[0]

	// Check if the number of provided parameters matches the expected length of action.Params
	expectedParamsCount := len(action.Params)
	providedParamsCount := L.GetTop() - 2 // Number of parameters excluding the first two

	if providedParamsCount != expectedParamsCount {
		logger.Warn("The amount of inputted parameters is not correct for the action (" + actionName + "). ")
		L.Push(lua.LBool(false))
		return 1
	}

	// Extract parameters and their values
	var paramsWithValues = make(map[string]string)
	for i, value := range action.Params {
		paramsWithValues[value] = L.CheckString(3 + i)
	}

	service_conn_mgr.SendActionToService(action, paramsWithValues, serviceCode)

	// Push the result to the Lua stack
	L.Push(lua.LBool(true))

	// Return the number of return values
	return 1
}

// Parameters:
// query_send(serviceName, query, params...)
// Returns:
// bool (if succeeded or not), string/int/bool (data)

func LuaPerformQuery(L *lua.LState) int {
	// Call a Go function from Lua
	logger.LuaLog("Performing query")

	serviceName := L.CheckString(1) // Retrieve the first argument as a string
	queryName := L.CheckString(2)   // Retrieve the second argument as a string

	serviceCode := db.SharedDatabase.GetServiceConnectionCode(serviceName)
	query := db.SharedDatabase.GetServicesQueries(serviceCode, queryName)[0]

	expectedParamsCount := len(query.Params)
	providedParamsCount := L.GetTop() - 2 // Number of parameters excluding the first two

	if providedParamsCount != expectedParamsCount {
		logger.Warn("The amount of inputted parameters is not correct for the query (" + queryName + "). ")
		L.Push(lua.LBool(false))
		L.Push(lua.LString(""))
		return 2
	}

	var paramsWithValues = make(map[string]string)
	for i, value := range query.Params {
		paramsWithValues[value] = L.CheckString(3 + i)
	}

	value, success := service_conn_mgr.SendQueryToService(query, paramsWithValues, serviceCode)

	if success {
		logger.LuaLog("Query Response Value: " + value)
	}

	L.Push(lua.LBool(success))
	L.Push(lua.LString(value))

	// Return the number of return values
	return 2
}

// Parameters:
// trigger_wait(serviceName, triggerName, triggerParams)
// Returns: success (bool), values (string)

func LuaWaitForTrigger(L *lua.LState) int {
	/*// Call a Go function from Lua
	logger.Info("Waiting for trigger")

	serviceName := L.CheckString(1) // Retrieve the first argument as a string
	triggerName := L.CheckString(2) // Retrieve the second argument as a string

	serviceCode := db.SharedDatabase.GetServiceConnectionCode(serviceName)
	trigger := db.SharedDatabase.GetServicesTriggers(serviceCode, triggerName)[0]

	// Check if the number of provided parameters matches the expected length of trigger.Params
	expectedParamsCount := len(trigger.Params)
	providedParamsCount := L.GetTop() - 2 // Number of parameters excluding the first two

	if providedParamsCount != expectedParamsCount {
		logger.Warn("The amount of inputted parameters is not correct for the trigger (" + triggerName + "). ")
		L.Push(lua.LBool(false))
		return 1
	}

	// Extract parameters and their values
	var paramsWithValues = make(map[string]string)
	for i, value := range action.Params {
		paramsWithValues[value] = L.CheckString(3 + i)
	}

	success := true
	logger.LuaLog("Listening to this Trigger: " + trigger.ToString())
	values, err := service_connection_manager.WaitForTriggerFromService(trigger, serviceCode)

	if err != nil {
		logger.Error(err)
		success = false
		logger.LuaLog("Failed to listen to this trigger.")
	}

	L.Push(lua.LBool(success))

	for _, value := range values {
		// TODO: Make this not push everything as a string
		// rather, make it push the values as their original type
		// such as, BOOL, INT, STRING, etc.
		// to do this, call from the database to get the types
		// of the trigger return values.
		logger.LuaLog("Returning: " + value)
		L.Push(lua.LString(value))
	}

	if success {
		logger.LuaLog("Successfully listened for the trigger.")
	}
	// Return the number of return values
	return 1 + len(values) // the reason there is a 1, is because we also push the success value
	*/
	return 0 // REMOVE
}

// this function will be embedded into the lua script and they will be able to create files with it
func LuaFileCreate(L *lua.LState) int {
	// get the file name
	fileName := L.ToString(1)
	// get the file contents
	fileContents := L.ToString(2)

	// create the file in a poc folder (if it doesnt exist, create it)
	if _, err := os.Stat("poc"); os.IsNotExist(err) {
		os.Mkdir("poc", 0755)
	}
	file, err := os.Create("poc/" + fileName)
	if err != nil {
		logger.Error(err)
		return 0
	}
	defer file.Close()

	// write the contents to the file
	_, err = file.WriteString(fileContents)
	if err != nil {
		logger.Error(err)
		return 0
	}

	return 0
}
