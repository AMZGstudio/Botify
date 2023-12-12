package scripts_manager

import (
	"botify/main/account"
	"botify/main/db"
	"botify/main/logger"
	"botify/main/script"
	"io"
	"os"
	"time"

	lua "github.com/yuin/gopher-lua"
)

func CleanLogFiles(database *db.Database) {
	var acc []account.Account
	updateAccounts(&acc, *database)

	for _, a := range acc {
		// remove the log from the path
		os.RemoveAll("userdata/" + a.GetUser().GetUsername() + "/logs")
	}
}

func RunScripts(database *db.Database) {

	CleanLogFiles(database)

	var acc []account.Account
	var running []script.Script

	// every half second, check if any scripts need to be run

	for {
		logger.ScriptLog("Updating list of accounts")

		// before trying to run any scripts, first update the accounts
		updateAccounts(&acc, *database)

		for _, a := range acc {
			// print the username for debugging
			for _, s := range a.GetScripts() {
				var found bool
				for _, r := range running {
					if s.GetId() == r.GetId() {
						found = true
						break
					}
				}
				if !found {
					// run the script

					running = append(running, s)
					go runScript(s, a, &running, database)
				}
			}
		}

		logger.ScriptLog("Waiting 0.5 seconds to update list again.")
		time.Sleep(500 * time.Millisecond)
	}
}

// this function will add and remove accounts from a given list
func updateAccounts(accPtr *[]account.Account, db db.Database) {
	acc := *accPtr
	ids := db.GetAllIds("user")

	// check if any accounts need to be removed
	var reAdd []account.Account
	for _, a := range acc {
		for _, id := range ids {
			if a.GetId() == id {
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
			if a.GetId() == id {
				found = true
				break
			}
		}
		if !found {
			// add the account
			user := account.GetUserById(id, db)
			a := account.CreateAccount(user, db)
			acc = append(acc, a)
		}
	}

	// now remake all the accounts to make sure they are up to date
	for i, a := range acc {
		acc[i] = account.CreateAccount(*a.GetUser(), db)
	}

	*accPtr = acc
}

func runScript(sc script.Script, acc account.Account, running *[]script.Script, db *db.Database) {
	// print for debugging
	logger.ScriptLog("Running script: " + sc.GetName() + " by " + acc.GetUser().GetUsername())
	defer removeScriptFiles(sc, db, acc)
	defer removeScript(sc, running)

	// open or create the log file
	// if this file does not exist, create it
	if _, err := os.Stat("userdata/" + acc.GetUser().GetUsername() + "/logs"); os.IsNotExist(err) {
		os.Mkdir("userdata/"+acc.GetUser().GetUsername()+"/logs", 0755)
	}
	logFile, err := os.OpenFile("userdata/"+acc.GetUser().GetUsername()+"/logs/"+sc.GetName()+".log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		logger.Error(err)
		return
	}
	// get the time now
	now := time.Now()
	for {
		username := acc.GetUser().GetUsername()

		logger.ScriptLog("executing script: " + sc.GetName() + " by " + username)
		logger.InfoFile("executing script: "+sc.GetName()+" by "+username, logFile)

		L := lua.NewState()
		defer L.Close()

		L.SetGlobal("username", lua.LString(username))
		L.SetGlobal("script_name", lua.LString(sc.GetName()))

		L.SetGlobal("print", L.NewFunction(func(L *lua.LState) int { io.WriteString(logFile, L.ToString(1)+"\n"); return 0 }))
		L.SetGlobal("file_create", L.NewFunction(LuaFileCreate))
		L.SetGlobal("perform_action", L.NewFunction(LuaPerformAction))
		// TODO: run only 100ms of the script

		if err := L.DoFile("userdata/" + username + "/scripts/" + sc.GetName() + ".lua"); err != nil {
			return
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
func removeScript(sc script.Script, running *[]script.Script) {
	var newRunning []script.Script
	for _, s := range *running {
		if s.GetId() != sc.GetId() {
			newRunning = append(newRunning, s)
		}
	}
	*running = newRunning
}

// remove script from path and log from path
func removeScriptFiles(sc script.Script, db *db.Database, acc account.Account) {
	// get a list of all script ids
	ids := db.GetScriptIdsFromUid(acc.GetUser().GetId())
	var remove bool = true

	for _, id := range ids {
		if id == sc.GetId() {
			remove = false
			break
		}
	}

	if remove {
		// remove the script from the path
		os.Remove("userdata/" + acc.GetUser().GetUsername() + "/scripts/" + sc.GetName() + ".lua")
		// remove the log from the path
		os.Remove("userdata/" + acc.GetUser().GetUsername() + "/logs/" + sc.GetName() + ".log")
	}
}
