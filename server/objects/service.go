package obj

import "fmt"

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
	ReturnType string
	Params     []string
}

type Trigger struct {
	ID        int
	ServiceID int

	Name       string
	ValueTypes []string
}

type Service struct {
	ID     int
	UserID int
	Name   string

	ConnectionCode string
	IP             string
	Port           int
}

func (service *Service) getID() int {
	return service.ID
}

func (service *Service) getUserID() int {
	return service.UserID
}

func (service *Service) getName() string {
	return service.Name
}

func (service *Service) getConnectionCode() string {
	return service.ConnectionCode
}

func (service *Service) getIP() string {
	return service.IP
}

func (service *Service) getPort() int {
	return service.Port
}

func (service *Service) ToString() string {
	return fmt.Sprintf("(ID: %d, UserID: %d, Name: %s, ConnectionCode: %s, IP: %s, Port: %d)", service.ID, service.UserID, service.Name, service.ConnectionCode, service.IP, service.Port)
}

func (action *Action) ToString() string {
	return fmt.Sprintf("(ID: %d, Name: %s, Parameters: %v)", action.ID, action.Name, action.Params)
}

func (query *Query) ToString() string {
	return fmt.Sprintf("(ID: %d, Name: %s, ReturnType: %s, Parameters: %v)", query.ID, query.Name, query.ReturnType, query.Params)
}

func (trigger *Trigger) ToString() string {
	return fmt.Sprintf("(ID: %d, Name: %s, ReturnValueTypes: %v)", trigger.ID, trigger.Name, trigger.ValueTypes)
}
