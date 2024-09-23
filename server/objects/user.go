package obj

import "fmt"

type User struct {
	Id       int
	Username string // unique
	Password string // hash
	Email    string // if null, no email
}

func (u *User) GetIdStr() string {
	return fmt.Sprint(u.Id)
}
