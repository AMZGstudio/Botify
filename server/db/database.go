package db

import (
	"botify/main/logger"
	obj "botify/main/objects"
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
	_, err = d.db.Exec("CREATE TABLE IF NOT EXISTS scripts (id INTEGER PRIMARY KEY, uid INTEGER, name TEXT, enabled BOOLEAN, description TEXT, path TEXT, FOREIGN KEY(uid) REFERENCES user(id))")
	if err != nil {
		logger.Error(err)
	}
	_, err = d.db.Exec("CREATE TABLE IF NOT EXISTS script_output (id INTEGER PRIMARY KEY, script_id INTEGER, output TEXT, FOREIGN KEY(script_id) REFERENCES scripts(id))")
	if err != nil {
		logger.Error(err)
	}

	_, err = d.db.Exec("CREATE TABLE IF NOT EXISTS services (id INTEGER PRIMARY KEY, uid INTEGER, name TEXT, connection_code TEXT UNIQUE, FOREIGN KEY(uid) REFERENCES user(id))")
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

	_, err = d.db.Exec("CREATE TABLE IF NOT EXISTS queries (id INTEGER PRIMARY KEY, service_id INTEGER, name TEXT, return_type TEXT, FOREIGN KEY(service_id) REFERENCES services(id))")
	if err != nil {
		logger.Error(err)
	}

	_, err = d.db.Exec("CREATE TABLE IF NOT EXISTS query_param (query_id INTEGER, name TEXT, FOREIGN KEY(query_id) REFERENCES queries(id))")
	if err != nil {
		logger.Error(err)
	}

	_, err = d.db.Exec("CREATE TABLE IF NOT EXISTS triggers (id INTEGER PRIMARY KEY, service_id INTEGER, name TEXT, FOREIGN KEY(service_id) REFERENCES services(id))")
	if err != nil {
		logger.Error(err)
	}

	_, err = d.db.Exec("CREATE TABLE IF NOT EXISTS trigger_value (trigger_id, value_type, FOREIGN KEY(trigger_id) REFERENCES triggers(id))")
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

// get a user by id
func (d *Database) GetUserById(id int) obj.User {
	var u obj.User
	u.Id = id
	u.Username = d.GetFieldById(id, "name", "user")
	u.Password = d.GetFieldById(id, "password", "user")
	u.Email = d.GetFieldById(id, "email", "user")

	return u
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

func (d *Database) IsServiceNameAvailable(serviceName string) bool {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	// check if the user is valid
	rows, err := d.db.Query("SELECT * FROM services WHERE name = ?", serviceName)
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

func (d *Database) CreateScript(uid int, name string, description string, path string) obj.Script {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	// by default, is the script enabled or disabled
	isEnabled := true

	result, err := d.db.Exec("INSERT INTO scripts (uid, name, enabled, description, path) VALUES (?, ?, ?, ?, ?)", uid, name, isEnabled, description, path)
	if err != nil {
		panic(err)
	}

	id, _ := result.LastInsertId()
	return obj.Script{
		Uid:         uid,
		Name:        name,
		Description: description,
		Path:        path,
		IsEnabled:   isEnabled,
		Id:          int(id),
	}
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

func (d *Database) GetServicesConnectionCodesFromUID(uid int) []string {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	rows, err := d.db.Query("SELECT connection_code FROM services WHERE uid = ?", uid)
	if err != nil {
		logger.Error(err)
	}

	var codes []string
	var code string
	for rows.Next() {
		rows.Scan(&code)
		codes = append(codes, code)
	}

	rows.Close()
	return codes
}

func (d *Database) GetServiceConnectionCode(serviceName string) string {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		return ""
	}

	var code string
	err := d.db.QueryRow("SELECT connection_code FROM services WHERE name = ?", serviceName).Scan(&code)
	if err != nil {
		logger.Error(err)
		return ""
	}

	return code
}

func (d *Database) GetScript(id int) (obj.Script, error) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	var script obj.Script

	if !d.open {
		return script, errors.New("failed to get script: database hasn't opened")
	}

	rows, err := d.db.Query("SELECT * FROM scripts WHERE id = ?", id)

	if err != nil {
		logger.Error(err)
		return script, errors.New("failed to get script: ID doesn't exist")
	}

	var scriptID int
	var uid int
	var name string
	var description string
	var path string
	var enabled bool

	for rows.Next() {
		rows.Scan(&scriptID, &uid, &name, &enabled, &description, &path)
	}

	script = obj.Script{
		Id:          id,
		Uid:         uid,
		Name:        name,
		Description: description,
		Path:        path,
		IsEnabled:   enabled,
	}

	rows.Close()
	return script, nil
}

func (d *Database) DeleteScript(id int) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	_, err := d.db.Exec("DELETE FROM scripts WHERE id = ?", id)
	if err != nil {
		logger.Error(err)
	}

	_, err2 := d.db.Exec("DELETE FROM script_output WHERE script_id = ?", id)
	if err2 != nil {
		logger.Error(err)
	}
}

func (d *Database) GetNextAvailableScriptID() int {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	// Get the maximum ID from the scripts table
	var maxID int
	err := d.db.QueryRow("SELECT COALESCE(MAX(id), 0) FROM scripts").Scan(&maxID)
	if err != nil && err != sql.ErrNoRows {
		logger.Error(err)
		return -1
	}

	// Increment the maximum ID to get the next available ID
	nextID := maxID + 1

	return nextID
}

func (d *Database) GetScriptOutput(scriptId int) string {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	rows, err := d.db.Query("SELECT output FROM script_output WHERE script_id = ?", scriptId)
	if err != nil {
		logger.Error(err)
	}

	var output string = "No output"
	for rows.Next() {
		rows.Scan(&output)
	}

	rows.Close()
	return output
}

func (d *Database) RenameScript(scriptId int, newName string) bool {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	_, err := d.db.Exec("UPDATE scripts SET name = ? WHERE id = ?", newName, scriptId)
	if err != nil {
		logger.Error(err)
		return false
	}

	return true
}

func (d *Database) SetScriptOutput(scriptId int, output string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	_, err := d.db.Exec("INSERT INTO script_output (script_id, output) VALUES (?, ?)", scriptId, output)
	if err != nil {
		logger.Error(err)
	}
}

func (d *Database) SetScriptEnabeldStatus(scriptId int, isEnabled bool) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	_, err := d.db.Exec("UPDATE scripts SET enabled = ? WHERE id = ?", isEnabled, scriptId)
	if err != nil {
		logger.Error(err)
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

// returns: id in database, and connection code
func (d *Database) AddService(username string, password string, serviceName string) (int, string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	codeString := generateRandomString(40)

	result, err := d.db.Exec("INSERT INTO services (uid, name, connection_code) VALUES ((SELECT id FROM user WHERE name = ?), ?, ?) ", username, serviceName, codeString)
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
			panic(err2)
		}
	}
}

func (d *Database) AddQueryToService(serviceCode string, queryName string, queryReturnType string, queryParameters []string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	if queryReturnType != "string" && queryReturnType != "int" && queryReturnType != "bool" {
		logger.Warn("The Query return type is not one of the allowed! Not adding query. it is: " + queryReturnType)
		return
	}

	result, err := d.db.Exec("INSERT INTO queries (service_id, return_type, name) VALUES ((SELECT id FROM services WHERE connection_code = ?), ?, ?)", serviceCode, queryReturnType, queryName)
	if err != nil {
		panic(err)
	}

	id, _ := result.LastInsertId()

	for _, param := range queryParameters {
		_, err2 := d.db.Exec("INSERT INTO query_param (query_id, name) VALUES (?, ?)", id, param)
		if err2 != nil {
			panic(err)
		}
	}
}

func (d *Database) AddTriggerToService(serviceCode string, triggerName string, triggerReturnValueTypes []string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	for _, value := range triggerReturnValueTypes {
		if value != "string" && value != "int" && value != "bool" {
			logger.Warn("One of the return values of the trigger is not one of the allowed! Not adding trigger. it is: " + value)
			return
		}
	}

	result, err := d.db.Exec("INSERT INTO triggers (service_id, name) VALUES ((SELECT id FROM services WHERE connection_code = ?), ?)", serviceCode, triggerName)
	if err != nil {
		panic(err)
	}

	id, _ := result.LastInsertId()

	for _, valueType := range triggerReturnValueTypes {
		_, err2 := d.db.Exec("INSERT INTO trigger_value (trigger_id, value_type) VALUES (?, ?)", id, valueType)
		if err2 != nil {
			panic(err)
		}
	}
}

// action name is optional
func (d *Database) GetServicesActions(serviceCode string, nameOptional string) []obj.Action {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	queryString := ""

	if nameOptional == "" {
		queryString = fmt.Sprintf("SELECT * FROM actions WHERE service_id = (SELECT id FROM services WHERE services.connection_code = \"%s\")", serviceCode)
	}
	if nameOptional != "" {
		queryString = fmt.Sprintf("SELECT * FROM actions WHERE service_id = (SELECT id FROM services WHERE services.connection_code = \"%s\") AND name = \"%s\"", serviceCode, nameOptional)
	}

	rows, err := d.db.Query(queryString)
	if err != nil {
		logger.Error(err)
	}

	var actions []obj.Action

	// loop through all the results, and append then to the array
	for rows.Next() {
		var action obj.Action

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

func (d *Database) GetServicesQueries(serviceCode string, nameOptional string) []obj.Query {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	queryString := ""

	if nameOptional == "" {
		queryString = fmt.Sprintf("SELECT * FROM queries WHERE service_id = (SELECT id FROM services WHERE services.connection_code = \"%s\")", serviceCode)
	}
	if nameOptional != "" {
		queryString = fmt.Sprintf("SELECT * FROM queries WHERE service_id = (SELECT id FROM services WHERE services.connection_code = \"%s\") AND name = \"%s\"", serviceCode, nameOptional)
	}

	rows, err := d.db.Query(queryString)
	if err != nil {
		logger.Error(err)
	}

	var queries []obj.Query

	// loop through all the results, and append then to the array
	for rows.Next() {
		var query obj.Query

		rows.Scan(&query.ID, &query.ServiceID, &query.Name, &query.ReturnType)
		queries = append(queries, query)
	}

	// loop through array of actions, and get the parameters for that action
	// then put that value in the array
	for i := range queries {

		rows2, err2 := d.db.Query("SELECT name FROM query_param WHERE query_id = ?", queries[i].ID)
		if err2 != nil {
			logger.Error(err2)
		}

		var parameters []string
		for rows2.Next() {
			var param string
			rows2.Scan(&param)
			parameters = append(parameters, param)
		}

		queries[i].Params = parameters
		rows2.Close()
	}

	rows.Close()
	return queries
}

func (d *Database) GetServicesTriggers(serviceCode string, nameOptional string) []obj.Trigger {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	queryString := ""

	if nameOptional == "" {
		queryString = fmt.Sprintf("SELECT * FROM triggers WHERE service_id = (SELECT id FROM services WHERE services.connection_code = \"%s\")", serviceCode)
	}
	if nameOptional != "" {
		queryString = fmt.Sprintf("SELECT * FROM triggers WHERE service_id = (SELECT id FROM services WHERE services.connection_code = \"%s\") AND name = \"%s\"", serviceCode, nameOptional)
	}

	rows, err := d.db.Query(queryString)
	if err != nil {
		logger.Error(err)
	}

	var triggers []obj.Trigger

	// loop through all the results, and append then to the array
	for rows.Next() {
		var trigger obj.Trigger

		rows.Scan(&trigger.ID, &trigger.ServiceID, &trigger.Name)
		triggers = append(triggers, trigger)
	}

	// loop through array of actions, and get the parameters for that action
	// then put that value in the array
	for i := range triggers {

		rows2, err2 := d.db.Query("SELECT value_type FROM trigger_value WHERE trigger_id = ?", triggers[i].ID)
		if err2 != nil {
			logger.Error(err2)
		}

		var valueTypes []string
		for rows2.Next() {
			var valueType string
			rows2.Scan(&valueType)
			valueTypes = append(valueTypes, valueType)
		}

		triggers[i].ValueTypes = valueTypes
		rows2.Close()
	}

	rows.Close()
	return triggers
}

func (d *Database) GetAllServices() []obj.Service {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	rows, err := d.db.Query("SELECT * FROM services")
	if err != nil {
		logger.Error(err)
	}

	var services []obj.Service

	for rows.Next() {
		var service obj.Service

		rows.Scan(&service.ID, &service.UserID, &service.Name, &service.ConnectionCode)
		services = append(services, service)
	}

	rows.Close()
	return services
}

func (d *Database) GetServiceFromConnectionID(code string) (obj.Service, error) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	// get the name from the id
	rows, err := d.db.Query("SELECT * FROM services WHERE connection_code = ?", code)
	if err != nil {
		return obj.Service{}, err
	}

	// check if the id exists
	var service obj.Service

	exists := rows.Next()
	if exists {
		rows.Scan(&service.ID, &service.UserID, &service.Name, &service.ConnectionCode)
	} else {
		return obj.Service{}, errors.New("Service doesn't exist")
	}
	rows.Close()
	return service, nil
}

func (d *Database) DeleteService(serviceCode string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.open {
		panic("Database wasn't created!")
	}

	_, err := d.db.Exec("DELETE FROM services WHERE connection_code = ?", serviceCode)
	if err != nil {
		logger.Error(err)
	}
}
