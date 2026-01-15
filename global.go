package logger

var std = New()

// SetGlobalLevel sets the level of the global logger
func SetGlobalLevel(level Level) {
	std.SetLevel(level)
}

// SetGlobalFormatter sets the formatter of the global logger
func SetGlobalFormatter(formatter Formatter) {
	std.SetFormatter(formatter)
}

// AddGlobalTransport adds a transport to the global logger
func AddGlobalTransport(transport Transport) {
	std.AddTransport(transport)
}

// Global Logging Functions

func Info(msg string, fields ...Fields) {
	std.Info(msg, fields...)
}

func Debug(msg string, fields ...Fields) {
	std.Debug(msg, fields...)
}

func Warn(msg string, fields ...Fields) {
	std.Warn(msg, fields...)
}

func Error(msg string, fields ...Fields) {
	std.Error(msg, fields...)
}

func Fatal(msg string, fields ...Fields) {
	std.Fatal(msg, fields...)
}
