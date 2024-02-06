package scripts_manager

import (
	"botify/main/account"
	"botify/main/db"
	"botify/main/logger"
	obj "botify/main/objects"
	"io"
	"os"
	"time"

	lua "github.com/yuin/gopher-lua"
)

func CleanLogFiles() {
	var acc []account.Account = getAccounts()

	for _, a := range acc {
		// remove the log from the path
		os.RemoveAll("userdata/" + a.GetUser().GetIdStr() + "/logs")
	}
}

func RunScripts() {

	CleanLogFiles()
	var running []obj.Script

	// every half second, check if any scripts need to be run

	for {
		logger.ScriptLog("Updating list of accounts")

		// before trying to run any scripts, first update the accounts

		accounts := getAccounts()

		for _, a := range accounts {
			// print the username for debugging
			for _, s := range a.GetScripts() {
				var found bool
				for _, r := range running {
					if s.Id == r.Id {
						found = true
						break
					}
				}
				if !found {
					// run the script
					running = append(running, s)
					go runScript(s, a, &running)
				}
			}
		}

		logger.ScriptLog("Waiting 0.5 seconds to update list again.")
		time.Sleep(500 * time.Millisecond)
	}
}

// this function will add and remove accounts from a given list
func getAccounts() []account.Account {
	//acc := *accPtr

	ids := db.SharedDatabase.GetAllIds("user")
	accounts := make([]account.Account, 0)

	for _, id := range ids {
		user := db.SharedDatabase.GetUserById(id)
		acc := account.LoadAccount(user)
		accounts = append(accounts, acc)
	}

	return accounts

	// check if any accounts need to be removed
	/*var reAdd []account.Account

	for _, a := range acc {
		for _, id := range ids {
			if a.GetUser().GetId() == id {
				reAdd = append(reAdd, a)
				break
			}
		}
	}
	acc = reAdd
	// check if any accounts need to be added
	for _, id := range ids {
		var found bool
		for _, a := range acc {
			if a.GetUser().GetId() == id {
				found = true
				break
			}
		}
		if !found {
			// add the account
			user := account.GetUserById(id)
			a := account.LoadAccount(user)
			acc = append(acc, a)
		}
	}*/

	//account.GetUserById()
	// now remake all the accounts to make sure they are up to date
	//for id, a := range ids {

	//	accounts[i] = account.LoadAccount(*a.GetUser())
	//}

	//*accPtr = acc
}

func runScript(sc obj.Script, acc account.Account, running *[]obj.Script) {
	// print for debugging
	logger.ScriptLog("Running script: " + sc.Name + " by " + acc.GetUser().Username)
	defer removeScriptFiles(sc, acc)
	defer removeScript(sc, running)

	// open or create the log file
	// if this file does not exist, create it
	if _, err := os.Stat("userdata/" + acc.GetUser().GetIdStr() + "/logs"); os.IsNotExist(err) {
		os.Mkdir("userdata/"+acc.GetUser().GetIdStr()+"/logs", 0755)
	}
	logFile, err := os.OpenFile("userdata/"+acc.GetUser().GetIdStr()+"/logs/"+sc.GetIDStr()+".log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		logger.Error(err)
		return
	}
	// get the time now
	now := time.Now()
	for {
		//print("running again\n")
		username := acc.GetUser().Username

		logger.ScriptLog("executing script: " + sc.Name + " by " + username)
		logger.InfoFile("executing script: "+sc.Name+" by "+username, logFile)

		L := lua.NewState()
		defer L.Close()

		L.SetGlobal("username", lua.LString(username))
		L.SetGlobal("script_name", lua.LString(sc.Name))

		L.SetGlobal("print", L.NewFunction(func(L *lua.LState) int {
			io.WriteString(logFile, L.ToString(1)+"\n")
			db.SharedDatabase.SetScriptOutput(sc.Id, L.ToString(1))
			return 0
		}))
		L.SetGlobal("file_create", L.NewFunction(LuaFileCreate))
		L.SetGlobal("query_send", L.NewFunction(LuaPerformQuery))
		L.SetGlobal("action_perform", L.NewFunction(LuaPerformAction))
		L.SetGlobal("trigger_wait", L.NewFunction(LuaWaitForTrigger))
		// TODO: run only 100ms of the script

		if err := L.DoFile("userdata/" + acc.GetUser().GetIdStr() + "/scripts/" + sc.GetIDStr() + ".lua"); err != nil {
			logger.ScriptLog(err.Error())
		}

		logger.ScriptLog("Waiting 0.5 seconds before executing it again.")
		time.Sleep(500 * time.Millisecond)

		// check if it has been 10 seconds since the script started
		if time.Since(now).Seconds() >= 10 {
			logger.ScriptLog("Started executing more than 10 seconds ago, exiting this session.")
			break
		}
	}
}

// remove script from running
func removeScript(sc obj.Script, running *[]obj.Script) {
	var newRunning []obj.Script
	for _, s := range *running {
		if s.Id != sc.Id {
			newRunning = append(newRunning, s)
		}
	}
	*running = newRunning
}

// remove script from path and log from path
func removeScriptFiles(sc obj.Script, acc account.Account) {
	// get a list of all script ids
	ids := db.SharedDatabase.GetScriptIdsFromUid(acc.GetUser().Id)
	var remove bool = true

	for _, id := range ids {
		if id == sc.Id {
			remove = false
			break
		}
	}

	if remove {
		// remove the script from the path
		os.Remove("userdata/" + acc.GetUser().GetIdStr() + "/scripts/" + sc.GetIDStr() + ".lua")
		// remove the log from the path
		os.Remove("userdata/" + acc.GetUser().GetIdStr() + "/logs/" + sc.GetIDStr() + ".log")
	}
}
