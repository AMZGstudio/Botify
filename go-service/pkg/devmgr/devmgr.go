package devmgr

func Action(name string, params map[string]interface{}) error {

	if name == "start" {

		programName := params["programPath"].(string)
		return LaunchProgram(programName)
	}

	if name == "minimizeAllWindows" {
		return minimizeAllWindows()
	}
	return nil
}

func Query(name string, params map[string]interface{}) (string, error) {
	return "", nil
}


