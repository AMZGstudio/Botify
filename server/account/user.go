package account

import (
	"botify/main/db"
	obj "botify/main/objects"
	"botify/main/pkg/logger"
	"crypto/sha256"
	"encoding/hex"

	"os"
)

func LoadUserFromID(userId int) obj.User {
	var u obj.User
	u.Id = userId
	u.Username = db.SharedDatabase.GetFieldById(userId, "name", "user")
	u.Password = db.SharedDatabase.GetFieldById(userId, "password", "user")
	//TODO: email

	return u
}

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

func Login(username string, password string) (success bool, userId int, message string) {

	success, message = CheckUserCredentials(username, password, true)
	userId = db.SharedDatabase.GetIdFromName(username, "user")

	if !success {
		logger.Warn("Sign in of " + username + " with " + password + " failed!")
		return false, -1, message
	}

	return true, userId, ""
}

// create a user
func Signup(username string, password string, email string, phone string) (success bool, userId int, message string) {

	// check if the username is available
	if !db.SharedDatabase.IsUsernameAvailable(username) {
		return false, -1, "That username is not available"
	}

	// hash the password
	hasher := sha256.New()
	hasher.Write([]byte(password))
	hashedPassword := hex.EncodeToString(hasher.Sum(nil))

	userId = db.SharedDatabase.AddUser(username, hashedPassword, email)

	// if id is -1, the user was not added
	if userId == -1 {
		return false, -1, "Failed to create account"
	}

	return true, userId, ""
}

func Logout(u *obj.User) {
	// reset everything
	u.Username = ""
	u.Password = ""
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
	u.Id = -1
}
