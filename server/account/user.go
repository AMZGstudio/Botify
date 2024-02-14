package account

import (
	"botify/main/db"
	"botify/main/logger"
	obj "botify/main/objects"
	"crypto/sha256"
	"encoding/hex"

	"os"
)

func CheckUserCredentials(username string, password string, log bool) (bool, string) {
	hasher := sha256.New()
	hasher.Write([]byte(password))
	hashedPassword := hex.EncodeToString(hasher.Sum(nil))

	// check if user exists
	if id := db.SharedDatabase.GetIdFromName(username, "user"); id == -1 {
		if log {
			logger.Warn("User: " + username + " does not exist!")
		}
		return false, "User with that name does not exist!"
	}

	// check if password is correct
	if !db.SharedDatabase.IsValidUser(username, hashedPassword) {
		if log {
			logger.Warn("Incorrect password for user: " + username)
		}
		return false, "Incorrect password!"
	}

	return true, ""
}

func Login(username string, password string) (obj.User, string) {
	hasher := sha256.New()
	hasher.Write([]byte(password))
	hashedPassword := hex.EncodeToString(hasher.Sum(nil))

	var u obj.User

	success, msg := CheckUserCredentials(username, password, true)
	u.Username = username
	u.Password = hashedPassword
	u.IsConfirmed = success
	u.Id = db.SharedDatabase.GetIdFromName(username, "user")

	if !u.IsConfirmed {
		logger.Warn("Sign in of " + username + " with " + password + " failed!")
		return u, msg
	}

	u.Id = db.SharedDatabase.GetIdFromName(username, "user")
	return u, ""
}

// create a user
func Signup(username string, password string, email string, phone string, connectionType string) (obj.User, string) {

	var u obj.User

	// check if the username is available
	if !db.SharedDatabase.IsUsernameAvailable(username) {
		u.IsConfirmed = false
		return u, "That username is not available"
	}

	// hash the password
	hasher := sha256.New()
	hasher.Write([]byte(password))
	hashedPassword := hex.EncodeToString(hasher.Sum(nil))

	u.Username = username
	u.Password = hashedPassword
	u.Email = email
	u.IsConfirmed = true
	u.Id = db.SharedDatabase.AddUser(u.Username, u.Password, u.Email)

	// if id is -1, the user was not added
	if u.Id == -1 {
		u.IsConfirmed = false
		return u, "Failed to create account"
	}

	return u, ""
}

func Logout(u *obj.User) {
	// reset everything
	u.Username = ""
	u.Password = ""
	u.IsConfirmed = false
	u.Id = -1
}

// create folders for the user
func CreateFolders(u *obj.User) {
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
func Delete(db *db.Database, u *obj.User) {
	// use the database
	db.DeleteUser(u.Id)

	u.Username = ""
	u.Password = ""
	u.IsConfirmed = false
	u.Id = -1
}
