package logger

import (
	"fmt"
	"os"
	"sync"
)

// Logger is the main logger, it holds the transports and formatters
type Logger struct {
	mu         sync.Mutex
	Level      Level
	Formatter  Formatter
	Transports []Transport
}

// New creates a new Logger with default settings (InfoLevel, TextFormatter, ConsoleTransport)
func New() *Logger {
	return &Logger{
		Level:     InfoLevel,
		Formatter: &TextFormatter{},
		Transports: []Transport{
			&ConsoleTransport{},
		},
	}
}

// SetLevel sets the minimum log level
func (l *Logger) SetLevel(level Level) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Level = level
}

// AddTransport adds a new transport to the logger
func (l *Logger) AddTransport(t Transport) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Transports = append(l.Transports, t)
}

// SetFormatter sets the formatter for the logger
func (l *Logger) SetFormatter(f Formatter) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Formatter = f
}

// Log is the internal method to write the log
func (l *Logger) Log(level Level, msg string, fields Fields) {
	if level < l.Level {
		return
	}

	entry := NewEntry(level, msg, fields)

	// Format the entry once
	formattedLog, err := l.Formatter.Format(entry)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to format log: %v\n", err)
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	for _, t := range l.Transports {
		if err := t.Write(formattedLog); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to write to transport: %v\n", err)
		}
	}
}

// Info logs a message at InfoLevel
func (l *Logger) Info(msg string, fields ...Fields) {
	l.Log(InfoLevel, msg, mergeFields(fields...))
}

// Debug logs a message at DebugLevel
func (l *Logger) Debug(msg string, fields ...Fields) {
	l.Log(DebugLevel, msg, mergeFields(fields...))
}

// Warn logs a message at WarnLevel
func (l *Logger) Warn(msg string, fields ...Fields) {
	l.Log(WarnLevel, msg, mergeFields(fields...))
}

// Error logs a message at ErrorLevel
func (l *Logger) Error(msg string, fields ...Fields) {
	l.Log(ErrorLevel, msg, mergeFields(fields...))
}

// Fatal logs a message at FatalLevel and exits the program
func (l *Logger) Fatal(msg string, fields ...Fields) {
	l.Log(FatalLevel, msg, mergeFields(fields...))
	os.Exit(1)
}

// Helper to merge optional fields
func mergeFields(fields ...Fields) Fields {
	if len(fields) == 0 {
		return nil
	}
	// For simplicity, just take the first one if multiple are passed, or merge them.
	// Let's merge them properly.
	final := make(Fields)
	for _, f := range fields {
		for k, v := range f {
			final[k] = v
		}
	}
	return final
}
