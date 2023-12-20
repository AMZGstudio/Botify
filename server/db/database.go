package db

import (
	"botify/main/logger"
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Database struct {
	// the database
	db    *sql.DB
	path  string
	open  bool
	mutex sync.Mutex
}

var SharedDatabase Database

// ------ Database functions ------

func (d *Database) CreateDatabase(path string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	d.path = path
	var err error

	d.db, err = sql.Open("sqlite3", path)
	if err != nil {
		logger.Error(err)
	}
	d.open = true

	_, err = d.db.Exec("CREATE TABLE IF NOT EXISTS user (id INTEGER PRIMARY KEY, name TEXT UNIQUE, password TEXT, email TEXT)")
	if err != nil {
		logger.Error(err)
	}
	_, err = d.db.Exec("CREATE TABLE IF NOT EXISTS scripts (id INTEGER PRIMARY KEY, uid INTEGER, name TEXT, description TEXT, path TEXT, FOREIGN KEY(uid) REFERENCES user(id))")
	if err != nil {
		logger.Error(err)
	}

	_, err = d.db.Exec("CREATE TABLE IF NOT EXISTS services (id INTEGER PRIMARY KEY, uid INTEGER, name TEXT, connection_code TEXT UNIQUE, ip TEXT, port INTEGER, FOREIGN KEY(uid) REFERENCES user(id))")
	if err != nil {
		logger.Error(err)
	}

	_, err = d.db.Exec("CREATE TABLE IF NOT EXISTS actions (id INTEGER PRIMARY KEY, service_id INTEGER, name TEXT, FOREIGN KEY(service_id) REFERENCES services(id))")
	if err != nil {
		logger.Error(err)
	}

	_, err = d.db.Exec("CREATE TABLE IF NOT EXISTS action_param (action_id INTEGER, name TEXT, FOREIGN KEY(action_id) REFERENCES actions(id))")
	if err != nil {
		logger.Error(err)
	}

}

func (d *Database) Close() {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	// close the database
	d.db.Close()
	d.open = false
}

func (d *Database) GetIdFromName(name string, table string) int {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	// get the id from the name
	rows, err := d.db.Query(fmt.Sprintf("SELECT id FROM %s WHERE name = ?", table), name)
	if err != nil {
		logger.Error(err)
		return -1
	}

	// check if the id exists
	var id int = -1
	exists := rows.Next()
	if exists {
		rows.Scan(&id)
	}
	rows.Close()
	return id
}

// get the name from the id
func (d *Database) GetFieldById(id int, field string, table string) string {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	// get the name from the id
	rows, err := d.db.Query(fmt.Sprintf("SELECT %s FROM %s WHERE id = ?", field, table), id)
	if err != nil {
		logger.Error(err)
		return ""
	}

	// check if the id exists
	var name string = ""
	exists := rows.Next()
	if exists {
		rows.Scan(&name)
	}
	rows.Close()
	return name
}

// get all the ids from a table
func (d *Database) GetAllIds(table string) []int {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	rows, err := d.db.Query(fmt.Sprintf("SELECT id FROM %s", table))
	if err != nil {
		logger.Error(err)
	}

	var ids []int
	var id int
	for rows.Next() {
		rows.Scan(&id)
		ids = append(ids, id)
	}

	rows.Close()
	return ids
}

// ------ User functions ------

func (d *Database) AddUser(username string, password string, email string) int {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	// check if the database is open
	if !d.open {
		panic("Database wasn't created!")
	}

	// add the user to the database
	result, err := d.db.Exec("INSERT INTO user (name, password, email) VALUES (?, ?, ?)", username, password, email)
	if err != nil {
		logger.Error(err)
	}

	id, _ := result.LastInsertId()

	return int(id)
}

func (d *Database) IsValidUser(username string, password string) bool {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	// check if the database is open
	if !d.open {
		panic("Database wasn't created!")
	}

	// check if the user is valid
	rows, err := d.db.Query("SELECT * FROM user WHERE name = ? AND password = ?", username, password)
	if err != nil {
		logger.Error(err)
	}

	exists := rows.Next()
	rows.Close()
	return exists
}

func (d *Database) IsUsernameAvailable(username string) bool {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	// check if the user is valid
	rows, err := d.db.Query("SELECT * FROM user WHERE name = ?", username)
	if err != nil {
		logger.Error(err)
	}

	exists := rows.Next()
	rows.Close()
	return !exists
}

func (d *Database) DeleteUser(id int) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	_, err := d.db.Exec("DELETE FROM user WHERE id = ?", id)
	if err != nil {
		panic(err)
	}
}

// ------ Script functions ------

func (d *Database) AddScript(uid int, name string, description string, path string) int {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	result, err := d.db.Exec("INSERT INTO scripts (uid, name, description, path) VALUES (?, ?, ?, ?)", uid, name, description, path)
	if err != nil {
		panic(err)
	}

	id, _ := result.LastInsertId()
	return int(id)
}

func (d *Database) GetScriptIdsFromUid(uid int) []int {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	rows, err := d.db.Query("SELECT id FROM scripts WHERE uid = ?", uid)
	if err != nil {
		logger.Error(err)
	}

	var ids []int
	var id int
	for rows.Next() {
		rows.Scan(&id)
		ids = append(ids, id)
	}

	rows.Close()
	return ids
}

func (d *Database) GetScriptData(id int) (int, int, string, string, string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	rows, err := d.db.Query("SELECT * FROM scripts WHERE id = ?", id)
	if err != nil {
		logger.Error(err)
	}

	var uid int
	var name string
	var description string
	var path string
	for rows.Next() {
		rows.Scan(&id, &uid, &name, &description, &path)
	}

	rows.Close()
	return id, uid, name, description, path
}

func (d *Database) DeleteScript(id int) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	_, err := d.db.Exec("DELETE FROM scripts WHERE id = ?", id)
	if err != nil {
		panic(err)
	}
}

// ------ Service functions ------

func generateRandomString(length int) string {

	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	var seededRand *rand.Rand = rand.New(rand.NewSource(time.Now().UnixNano()))

	b := make([]byte, length)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(b)
}

// TODO: add available queries

// returns: id in database, and connection code
func (d *Database) AddService(ip string, port int, username string, password string, serviceName string) (int, string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	rand.Seed(time.Now().UnixNano())
	codeString := generateRandomString(15)

	result, err := d.db.Exec("INSERT INTO services (uid, name, connection_code, ip, port) VALUES ((SELECT id FROM user WHERE name = ?), ?, ?, ?, ?) ", username, serviceName, codeString, ip, port)
	if err != nil {
		panic(err)
	}

	id, _ := result.LastInsertId()
	return int(id), codeString
}

func (d *Database) UpdateService(code string, ip string, port int) bool {
	// return true if it was able to update a service, otherwise false

	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	result, err := d.db.Exec("UPDATE services SET ip = ?, port = ? WHERE connection_code = ?", ip, port, code)
	if err != nil {
		panic(err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		panic(err)
	}

	return rowsAffected > 0 // Return true if rows were affected, false otherwise
}

func (d *Database) AddActionToService(serviceCode string, actionName string, actionParameters []string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	result, err := d.db.Exec("INSERT INTO actions (service_id, name) VALUES ((SELECT id FROM services WHERE connection_code = ?), ?)", serviceCode, actionName)
	if err != nil {
		panic(err)
	}

	id, _ := result.LastInsertId()

	for _, param := range actionParameters {
		_, err2 := d.db.Exec("INSERT INTO action_param (action_id, name) VALUES (?, ?)", id, param)
		if err2 != nil {
			panic(err)
		}
	}
}

func (d *Database) GetServicesActions(serviceCode string) []Action {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	rows, err := d.db.Query("SELECT * FROM actions WHERE service_id = (SELECT id FROM services WHERE connection_code = ?)", serviceCode)
	if err != nil {
		logger.Error(err)
	}

	var actions []Action

	// loop through all the results, and append then to the array
	for rows.Next() {
		var action Action

		rows.Scan(&action.ID, &action.ServiceID, &action.Name)
		actions = append(actions, action)
	}

	// loop through array of actions, and get the parameters for that action
	// then put that value in the array
	for i := range actions {

		rows2, err2 := d.db.Query("SELECT name FROM action_param WHERE action_id = ?", actions[i].ID)
		if err2 != nil {
			logger.Error(err2)
		}

		var parameters []string
		for rows2.Next() {
			var param string
			rows2.Scan(&param)
			parameters = append(parameters, param)
		}

		actions[i].Params = parameters
		rows2.Close()
	}

	rows.Close()
	return actions
}

func (d *Database) GetServiceActionByName(serviceCode string, actionName string) Action {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	rows, err := d.db.Query("SELECT * FROM actions WHERE service_id = (SELECT id FROM services WHERE connection_code = ?) AND name = ?", serviceCode, actionName)
	if err != nil {
		logger.Error(err)
	}

	var action Action

	if rows.Next() {
		rows.Scan(&action.ID, &action.ServiceID, &action.Name)
	}

	rows2, err2 := d.db.Query("SELECT name FROM action_param WHERE action_id = ?", action.ID)
	if err2 != nil {
		logger.Error(err2)
	}

	var parameters []string
	for rows2.Next() {
		var param string
		rows2.Scan(&param)
		parameters = append(parameters, param)
	}

	action.Params = parameters
	rows2.Close()
	rows.Close()

	return action
}

func (d *Database) GetAllServices() []Service {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	rows, err := d.db.Query("SELECT * FROM services")
	if err != nil {
		logger.Error(err)
	}

	var services []Service

	for rows.Next() {
		var service Service

		rows.Scan(&service.ID, &service.UserID, &service.Name, &service.ConnectionCode, &service.IP, &service.Port)
		services = append(services, service)
	}

	rows.Close()
	return services
}

func (d *Database) GetServiceFromConnectionID(code string) (Service, error) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	// get the name from the id
	rows, err := d.db.Query("SELECT * FROM services WHERE connection_code = ?", code)
	if err != nil {
		return Service{}, err
	}

	// check if the id exists
	var service Service

	exists := rows.Next()
	if exists {
		rows.Scan(&service.ID, &service.UserID, &service.Name, &service.ConnectionCode, &service.IP, &service.Port)
	} else {
		return Service{}, errors.New("Service doesn't exist")
	}
	rows.Close()
	return service, nil
}
