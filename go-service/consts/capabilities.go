package capabilites

const AllSupportedQueries = `
{
    "currentlyPlaying": {
        "params": [],
        "return": "bool"
    },
    "getBatteryLevel": {
        "params": [],
        "return": "int"
    },
    "getCpuUsage": {
        "params": [],
        "return": "int"
    },
    "getRamUsage": {
        "params": [],
        "return": "int"
    },
    "isRunning": {
        "params": ["programName"],
        "return": "bool"
    }
}
`

const AllSupportedActions = `
{
    "start": {
        "params": ["programPath"]
    },
    "createImage": {
        "params": ["path", "text", "width", "height"]
    },
    "openUrl": {
        "params": ["link"]
    },
    "minimizeAllWindows": {
        "params": []
    },
    "changeBackground": {
        "params": ["path"]
    },
    "showMessage": {
        "params": ["title", "message"]
    },
    "powerOff": {
        "params": []
    },
    
}
`

const AllSupportedTriggers = `
{
	"onKeyPressed": {
		"params": ["keyCode"],
		"values": []
	},
	"onProgramStart": {
		"params": ["programName"],
		"values": []
	}
}
`
