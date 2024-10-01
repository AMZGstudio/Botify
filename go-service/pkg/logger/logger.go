package logger

import (
	"fmt"
	"log"
	"os"
	"sync"
)

// LogLevel represents the severity of a log message
type LogLevel uint8

const (
	// InfoLevel is for informational messages
	InfoLevel LogLevel = iota
	// WarnLevel is for warning messages
	WarnLevel
	// ErrorLevel is for error messages
	ErrorLevel
)

// Logger is a basic logger struct
type Logger struct {
	*log.Logger
	level   LogLevel
	verbose bool
	mu      sync.RWMutex
}

// NewLogger returns a new logger instance
func NewLogger() *Logger {
	return &Logger{
		Logger: log.New(os.Stdout, "", log.Ldate|log.Ltime),
		level:  InfoLevel,
	}
}

// SetLevel sets the log level for the logger
func (l *Logger) SetLevel(level LogLevel) {
	l.level = level
}

// SetVerbose sets the verbosity of the logger
func (l *Logger) SetVerbose(verbose bool) {
	l.mu.Lock()
	l.verbose = verbose
	l.mu.Unlock()
}

// Info logs an informational message
func (l *Logger) Info(msg string) {
	if l.level <= InfoLevel {
		l.Printf(fmt.Sprintf("[INFO] %s", msg))
	}
}

// Warn logs a warning message
func (l *Logger) Warn(msg string) {
	if l.level <= WarnLevel {
		l.Printf(fmt.Sprintf("[WARN] %s", msg))
	}
}

// Error logs an error message
func (l *Logger) Error(msg string) {
	if l.level <= ErrorLevel {
		l.Printf(fmt.Sprintf("[ERROR] %s", msg))
	}
}

// Verbose logs a message only if verbose mode is enabled
func (l *Logger) Verbose(msg string) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if l.verbose {
		l.Printf(fmt.Sprintf("[VERBOSE] %s", msg))
	}
}

// SetVerbose sets the verbosity of the default logger
func SetVerbose(verbose bool) {
	DefaultLogger.SetVerbose(verbose)
}

// DefaultLogger is a global default logger instance
var DefaultLogger = NewLogger()

// Info logs an informational message using the default logger
func Info(msg string) {
	DefaultLogger.Info(msg)
}

// Warn logs a warning message using the default logger
func Warn(msg string) {
	DefaultLogger.Warn(msg)
}

// Error logs an error message using the default logger
func Error(msg string) {
	DefaultLogger.Error(msg)
}

// Verbose logs a message using the default logger only if verbose mode is enabled
func Verbose(msg string) {
	DefaultLogger.Verbose(msg)
}
