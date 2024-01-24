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
	Params []string
}

type Query struct {
	ID        int
	ServiceID int

	Name       string
	returnType string
	Params     []string
}

type Trigger struct {
	ID        int
	ServiceID int

	Name       string
	ValueTypes []string
}

func (service *Service) ToString() string {
	return fmt.Sprintf("(ID: %d, UserID: %d, Name: %s, ConnectionCode: %s, IP: %s, Port: %d)", service.ID, service.UserID, service.Name, service.ConnectionCode, service.IP, service.Port)
}

func (action *Action) ToString() string {
	return fmt.Sprintf("(ID: %d, Name: %s, Parameters: %v)", action.ID, action.Name, action.Params)
}

func (query *Query) ToString() string {
	return fmt.Sprintf("(ID: %d, Name: %s, ReturnType: %s, Parameters: %v)", query.ID, query.Name, query.returnType, query.Params)
}

func (trigger *Trigger) ToString() string {
	return fmt.Sprintf("(ID: %d, Name: %s, ReturnValueTypes: %v)", trigger.ID, trigger.Name, trigger.ValueTypes)
}
