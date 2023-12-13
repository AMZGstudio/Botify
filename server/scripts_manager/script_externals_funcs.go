package scripts_manager

import (
	"botify/main/logger"
	"os"

	lua "github.com/yuin/gopher-lua"
)

// A Go function that can be called from Lua
func performAction(actionName string) bool {
	//logger.Info("The script called for Action: " + actionName + " to be performed.")
	return false
}

func LuaPerformAction(L *lua.LState) int {
	// Call a Go function from Lua
	param := L.CheckString(1) // Retrieve the first argument as a string

	result := performAction(param)

	// Push the result to the Lua stack
	L.Push(lua.LBool(result))

	// Return the number of return values
	return 1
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
