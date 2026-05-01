package logger

import (
	"fmt"
	"log"
	"os"
	"time"
)

var (
	ShowUserLog    = false
	ShowServiceLog = true
	ShowScriptLog  = false
	ShowLuaLog     = true
)

// create a logger for error, warning, and info
var errorL = log.New(newLogWriter("[ERROR]"), "", 0)
var warnL = log.New(newLogWriter("[WARNING]"), "", 0)
var infL = log.New(newLogWriter("[INFO]"), "", 0)

var userL = log.New(newLogWriter("[USER]"), "", 0)
var scriptL = log.New(newLogWriter("[SCRIPT]"), "", 0)
var serviceL = log.New(newLogWriter("[SERVICE]"), "", 0)
var luaL = log.New(newLogWriter("[LUA]"), "", 0)

// a function that logs an error
func Error(err error) {
	errorL.Println(err)
}

// a function that logs a warning
func Warn(warning string) {
	warnL.Println(warning)
}

// a function that logs info
func Info(info string) {
	infL.Println(info)
}

func UserLog(info string) {
	if ShowUserLog {
		userL.Println(info)
	}
}

func ServiceLog(info string) {
	if ShowServiceLog {
		serviceL.Println(info)
	}
}

func ScriptLog(info string) {
	if ShowScriptLog {
		scriptL.Println(info)
	}
}

func LuaLog(info string) {
	if ShowLuaLog {
		luaL.Println(info)
	}
}

// create a logFile for versions that will get the message and the log file
func ErrorFile(err error, logFile *os.File) {
	errorL.SetOutput(logFile)
	errorL.Println(err)
	errorL.SetOutput(newLogWriter("[ERROR]"))
}

func WarnFile(warning string, logFile *os.File) {
	warnL.SetOutput(logFile)
	warnL.Println(warning)
	warnL.SetOutput(newLogWriter("[WARNING]"))
}

func InfoFile(info string, logFile *os.File) {
	log := log.New(logFile, "[INFO]", 0)
	log.Println(info)
}

// a custom writer that formats the log messages
type logWriter struct {
	prefix string // the prefix to add before the message
}

// a function that creates a new logWriter with the given prefix
func newLogWriter(prefix string) *logWriter {
	return &logWriter{prefix: prefix}
}

func (writer *logWriter) Write(bytes []byte) (int, error) {
	time := time.Now().Format("15:04:05 02.01.2006") // this is for some reason the golang way to format time
	output := fmt.Sprintf("%s %s %s", time, writer.prefix, string(bytes))
	return os.Stderr.Write([]byte(output))
}
