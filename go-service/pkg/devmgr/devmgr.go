package devmgr

func Action(name string, params map[string]interface{}) error {

	if name == "start" {

		programName := params["programPath"].(string)
		return LaunchProgram(programName)
	}

	return nil
}

func Query(name string, params map[string]interface{}) (string, error) {
	return "", nil
}
