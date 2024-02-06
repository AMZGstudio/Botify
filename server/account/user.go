package account

import (
	"botify/main/db"
	"botify/main/logger"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
)

type User struct {
	id        int
	username  string // unique
	password  string // hash
	email     string // if null, no email
	confirmed bool
}

func CheckUserCredentials(username string, password string, log bool) bool {
	hasher := sha256.New()
	hasher.Write([]byte(password))
	hashedPassword := hex.EncodeToString(hasher.Sum(nil))

	// check if user exists
	if id := db.SharedDatabase.GetIdFromName(username, "user"); id == -1 {
		if log {
			logger.Warn("User: " + username + " does not exist!")
		}
		return false
	}

	// check if password is correct
	if !db.SharedDatabase.IsValidUser(username, hashedPassword) {
		if log {
			logger.Warn("Incorrect password for user: " + username)
		}
		return false
	}

	return true
}

func Login(username string, password string) User {
	hasher := sha256.New()
	hasher.Write([]byte(password))
	hashedPassword := hex.EncodeToString(hasher.Sum(nil))

	var u User

	u.username = username
	u.password = hashedPassword
	u.confirmed = CheckUserCredentials(username, password, true)

	if !u.confirmed {
		logger.Warn("Sign in of " + username + " with " + password + " failed!")
	}

	u.id = db.SharedDatabase.GetIdFromName(username, "user")
	return u
}

// create a user
func Signup(username string, password string, email string, phone string, connectionType string) User {

	var u User

	// check if the username is available
	if !db.SharedDatabase.IsUsernameAvailable(username) {
		u.confirmed = false
		return u
	}

	// hash the password
	hasher := sha256.New()
	hasher.Write([]byte(password))
	hashedPassword := hex.EncodeToString(hasher.Sum(nil))

	u.username = username
	u.password = hashedPassword
	u.email = email
	u.confirmed = true
	u.id = db.SharedDatabase.AddUser(u.username, u.password, u.email)

	// if id is -1, the user was not added
	if u.id == -1 {
		u.confirmed = false
	}

	return u
}

func (u *User) Logout() {
	// reset everything
	u.username = ""
	u.password = ""
	u.confirmed = false
	u.id = -1
}

// create folders for the user
func (u *User) CreateFolders() {
	// check if userdata exists
	if _, err := os.Stat("userdata"); os.IsNotExist(err) {
		os.Mkdir("userdata", 0777)
	}

	// check if userdata/<username> exists
	if _, err := os.Stat("userdata/" + u.GetIdStr()); os.IsNotExist(err) {
		os.Mkdir("userdata/"+u.GetIdStr(), 0777)
	}

	// check if userdata/<username>/scripts exists
	if _, err := os.Stat("userdata/" + u.GetIdStr() + "/scripts"); os.IsNotExist(err) {
		os.Mkdir("userdata/"+u.GetIdStr()+"/scripts", 0777)
	}
}

// delete a user
func (u *User) Delete(db *db.Database) {
	// use the database
	db.DeleteUser(u.id)

	u.username = ""
	u.password = ""
	u.confirmed = false
	u.id = -1
}

// create getters for the user
func (u *User) GetId() int {
	return u.id
}

func (u *User) GetIdStr() string {
	return fmt.Sprint(u.id)
}

func (u *User) GetUsername() string {
	return u.username
}

func (u *User) GetPassword() string {
	return u.password
}

func (u *User) GetEmail() string {
	return u.email
}

func (u *User) IsConfirmed() bool {
	return u.confirmed
}

// get a user by id
func GetUserById(id int) User {
	var u User
	u.id = id
	u.username = db.SharedDatabase.GetFieldById(id, "name", "user")
	u.password = db.SharedDatabase.GetFieldById(id, "password", "user")
	u.email = db.SharedDatabase.GetFieldById(id, "email", "user")

	// try to login the user
	// u.Login(u.username, u.password, db)

	return u
}
