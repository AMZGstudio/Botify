package obj

import "fmt"

// so the script is just a lua file which is kept in the userdata/username/scripts folder
// the script is named by the id of the script in the database
// the script is also kept in the database an a table called scripts

type Script struct {
	Id          int
	Uid         int
	Name        string
	Description string
	Path        string
	IsEnabled   bool
}

func (s *Script) GetIDStr() string {
	return fmt.Sprint(s.Id)
}
