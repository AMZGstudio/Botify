package capabilities

var AllSupportedQueries = map[string]interface{}{
	"currentlyPlaying": map[string]interface{}{
		"params": []interface{}{},
		"return": "bool",
	},
	"getBatteryLevel": map[string]interface{}{
		"params": []interface{}{},
		"return": "int",
	},
	"getCpuUsage": map[string]interface{}{
		"params": []interface{}{},
		"return": "int",
	},
	"getRamUsage": map[string]interface{}{
		"params": []interface{}{},
		"return": "int",
	},
	"isRunning": map[string]interface{}{
		"params": []interface{}{"programName"},
		"return": "bool",
	},
}

var AllSupportedActions = map[string]interface{}{
	"start": map[string]interface{}{
		"params": []interface{}{"programPath"},
	},
	"createImage": map[string]interface{}{
		"params": []interface{}{"path", "text", "width", "height"},
	},
	"openUrl": map[string]interface{}{
		"params": []interface{}{"link"},
	},
	"minimizeAllWindows": map[string]interface{}{
		"params": []interface{}{},
	},
	"changeBackground": map[string]interface{}{
		"params": []interface{}{"path"},
	},
	"showMessage": map[string]interface{}{
		"params": []interface{}{"title", "message"},
	},
	"powerOff": map[string]interface{}{
		"params": []interface{}{},
	},
}

var AllSupportedTriggers = map[string]interface{}{
	"onKeyPressed": map[string]interface{}{
		"params": []interface{}{"keyCode"},
		"values": []interface{}{},
	},
	"onProgramStart": map[string]interface{}{
		"params": []interface{}{"programName"},
		"values": []interface{}{},
	},
}
