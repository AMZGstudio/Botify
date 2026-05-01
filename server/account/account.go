package account

import (
	db "botify/main/db"
	obj "botify/main/objects"
	"botify/main/pkg/logger"
	"errors"
	"fmt"
	"os"
	"strconv"
)

type Account struct {
	user obj.User

	scripts  []obj.Script
	services []obj.Service
}

// ------ Account functions ------

func (a *Account) GetUser() *obj.User {
	return &a.user
}

func (a *Account) GetScripts() []obj.Script {
	return a.scripts
}

func (a *Account) GetScriptFromID(scriptId int) (*obj.Script, error) {
	for _, script := range a.scripts {
		if script.Id == scriptId {
			return &script, nil
		}
	}
	return nil, errors.New("script not found")
}

func (a *Account) GetScriptNames() []string {
	var names []string
	for _, s := range a.scripts {
		names = append(names, s.Name)
	}
	return names
}

func LoadAccount(userId int) Account {
	var a Account
	a.user = LoadUserFromID(userId)
	a.user.Id = userId

	ids := db.SharedDatabase.GetScriptIdsFromUid(a.user.Id)

	for _, id := range ids {
		script, err := db.SharedDatabase.GetScript(id)

		if err != nil {
			logger.Error(err)
		} else {
			a.scripts = append(a.scripts, script)
		}
	}

	serviceCodes := db.SharedDatabase.GetServicesConnectionCodesFromUID(a.user.Id)
	for _, code := range serviceCodes {
		service, _ := db.SharedDatabase.GetServiceFromConnectionID(code)
		a.services = append(a.services, service)
	}

	return a
}

// ------ Script functions ------

func (a *Account) AddScript(name string, description string, path string) {
	script := db.SharedDatabase.CreateScript(a.user.Id, name, description, path)
	a.scripts = append(a.scripts, script)
}

func (a *Account) DeleteScript(id int) {
	name := db.SharedDatabase.GetFieldById(id, "scripts", "name")
	strId := strconv.FormatInt(int64(id), 10)

	logger.Info("deleting script: " + name + " with id: " + strId + " from user: " + a.user.Username)
	var scriptPath = fmt.Sprintf("userdata/%d/scripts/%d.lua", a.user.Id, id)
	os.Remove(scriptPath)
	var logPath = fmt.Sprintf("userdata/%d/logs/%d.log", a.user.Id, id)
	os.Remove(logPath)

	db.SharedDatabase.DeleteScript(id)

	var scripts []obj.Script
	for _, s := range a.scripts {
		if s.Id != id {
			scripts = append(scripts, s)
		}
	}
	a.scripts = scripts
}

func (a *Account) GetAllScripts() []obj.Script {
	return a.scripts

}

func (a *Account) GetAllServices() []obj.Service {
	return a.services
}

func (a *Account) DeleteService(connectionCode string) {
	logger.Info("deleting service: " + connectionCode + " from user: " + a.user.Username)

	db.SharedDatabase.DeleteService(connectionCode)

	var services []obj.Service
	for _, s := range a.services {
		if s.ConnectionCode != connectionCode {
			services = append(services, s)
		}
	}
	a.services = services
}
