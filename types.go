package logger

import (
	"time"
)

// Level represents the severity of the log
type Level int

const (
	DebugLevel Level = iota
	InfoLevel
	WarnLevel
	ErrorLevel
	FatalLevel
)

func (l Level) String() string {
	switch l {
	case DebugLevel:
		return "DEBUG"
	case InfoLevel:
		return "INFO"
	case WarnLevel:
		return "WARN"
	case ErrorLevel:
		return "ERROR"
	case FatalLevel:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// Fields is a map of key-value pairs to add context to logs
type Fields map[string]interface{}

// Entry represents a single log entry
type Entry struct {
	Level     Level
	Message   string
	Fields    Fields
	Timestamp time.Time
}

func NewEntry(level Level, msg string, fields Fields) *Entry {
	return &Entry{
		Level:     level,
		Message:   msg,
		Fields:    fields,
		Timestamp: time.Now(),
	}
}
