package db

import "fmt"

type Service struct {
	ID     int
	UserID int
	Name   string

	ConnectionCode string
	IP             string
	Port           int
}

type Action struct {
	ID        int
	ServiceID int

	Name   string
	params []string
}

type Query struct {
	params []string
}

func (service *Service) ToString() string {
	return fmt.Sprintf("(ID: %d, UserID: %d, Name: %s, ConnectionCode: %s, IP: %s, Port: %d)", service.ID, service.UserID, service.Name, service.ConnectionCode, service.IP, service.Port)
}

func (action *Action) ToString() string {
	return fmt.Sprintf("(ID: %d, Name: %s, Parameters: %v)", action.ID, action.Name, action.params)
}
