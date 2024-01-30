package account

import (
	"botify/main/db"
	"botify/main/logger"
	obj "botify/main/objects"
	"os"
	"strconv"
)

type Account struct {
	user User

	scripts  []obj.Script
	services []obj.Service
}

// ------ Account functions ------

func (a *Account) GetUser() *User {
	return &a.user
}

func (a *Account) GetScripts() []obj.Script {
	return a.scripts
}

func (a *Account) GetScriptNames() []string {
	var names []string
	for _, s := range a.scripts {
		names = append(names, s.Name)
	}
	return names
}

func LoadAccount(user User) Account {
	var a Account
	a.user = user
	a.user.id = user.GetId()

	ids := db.SharedDatabase.GetScriptIdsFromUid(a.user.id)

	for _, id := range ids {
		service := db.SharedDatabase.GetScript(id)
		a.scripts = append(a.scripts, service)
	}

	var services []obj.Service

	serviceCodes := db.SharedDatabase.GetServicesConnectionCodesFromUID(a.user.id)
	for _, code := range serviceCodes {
		service, _ := db.SharedDatabase.GetServiceFromConnectionID(code)
		services = append(services, service)
	}

	return a
}

// ------ Script functions ------

func (a *Account) AddScript(name string, description string, path string) {
	script := db.SharedDatabase.CreateScript(a.user.id, name, description, path)
	a.scripts = append(a.scripts, script)
}

func (a *Account) DeleteScript(id int) {
	name := db.SharedDatabase.GetFieldById(id, "scripts", "name")
	strId := strconv.FormatInt(int64(id), 10)

	logger.Info("deleting script: " + name + " with id: " + strId + " from user: " + a.user.GetUsername())
	var path string = a.user.GetUsername() + "/scripts/" + name + ".lua"
	os.Remove("userdata/" + path)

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
	return nil
}
