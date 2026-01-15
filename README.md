# go-logger

A customizable, intuitive, and colorful logger for Go, inspired by Winston (Node.js).

## Features

- 🌈 **Colorful**: Beautiful ANSI color output for terminal logging (fully customizable).
- 🏷️ **Structured**: Built-in support for structured logging with fields.
- 💾 **File Support**: Write logs to files with automatic rotation support (basic).
- ⚙️ **Customizable**: Easy-to-use API for custom levels, formatters (JSON/Text), and transports.
- 🚀 **Zero Config Defaults**: Works out of the box with sensible defaults.

## Installation

```bash
go get github.com/berryboylb/go-logger
```

## Quick Start

```go
package main

import (
    "github.com/berryboylb/go-logger"
)

func main() {
    // Basic usage (defaults to Info level, Text format, Console output)
    logger.Info("Hello, World!")
    logger.Warn("This is a warning", logger.Fields{"component": "api"})
    logger.Error("Database error", logger.Fields{"retry": 3})
}
```

## Running the Demo

```bash
go run cmd/demo/main.go
```

## Advanced Usage

### Structured Logging

Add context to your logs using `logger.Fields` (alias for `map[string]interface{}`).

```go
logger.Info("User login", logger.Fields{
    "username": "jdoe",
    "ip": "192.168.1.1",
    "success": true,
})
```

### Logging to Files

You can log to multiple destinations (Transports) simultaneously, such as console and file.

```go
// Create a file transport
fileTransport, err := logger.NewFileTransport("app.log")
if err != nil {
    panic(err)
}
defer fileTransport.Close()

// Add it to the global logger
logger.AddGlobalTransport(fileTransport)

logger.Info("This goes to console AND file!")
```

### JSON Formatting (Production)

Switch to JSON format for easy parsing in production environments (e.g., Logstash, Splunk).

```go
logger.SetGlobalFormatter(&logger.JSONFormatter{})

logger.Info("Structured log", logger.Fields{"env": "prod"})
// Output: {"level":"INFO","message":"Structured log","env":"prod","time":"..."}
```

### Custom Colors

You can override the default colors for each log level.

```go
logger.SetGlobalFormatter(&logger.TextFormatter{
    LevelColors: map[logger.Level]string{
        logger.InfoLevel: logger.ColorBlue,
        logger.ErrorLevel: logger.ColorRed,
    },
})
```

### Custom Logger Instance

For more control, create your own logger instance instead of using the global one.

```go
log := logger.New()
log.SetLevel(logger.DebugLevel)
log.Debug("Custom logger debug message")
```

## Levels

- `Debug`
- `Info`
- `Warn`
- `Error`
- `Fatal` (calls `os.Exit(1)`)

## License

MIT
