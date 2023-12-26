package packer

type Response struct {
	Code int
	Data map[string]interface{}
}

type Request struct {
	Code int
	Data map[string]interface{}
}

type RequestAction struct {
	Code       int
	ActionName string
	Parameters map[string]string
}

type RequestQuery struct {
	Code       int
	QueryName  string
	Parameters map[string]string
}
