package main

import (
	"time"

	"github.com/berryboylb/go-logger"
)

func main() {
	// 1. Create a new logger (defaults to InfoLevel, TextFormatter, ConsoleTransport)
	log := logger.New()

	log.Info("Starting the application...")
	log.Warn("This is a warning message")
	log.Error("Something went wrong!", logger.Fields{
		"error_code": 500,
		"user_id":    12345,
	})

	// 2. Add File Transport
	fileTransport, err := logger.NewFileTransport("app.log")
	if err != nil {
		log.Fatal("Failed to create file transport", logger.Fields{"error": err})
	}
	defer fileTransport.Close()
	log.AddTransport(fileTransport)

	log.Info("Now logging to both console and file!")

	// 3. Structured Logging
	log.Info("User logged in", logger.Fields{
		"username": "jdoe",
		"ip":       "192.168.1.1",
		"attempt":  1,
	})

	// 4. Change Formatter to JSON (useful for production)
	log.Info("Switching to JSON format...")
	log.SetFormatter(&logger.JSONFormatter{})

	log.Info("This is a JSON log entry", logger.Fields{
		"structured": true,
		"timestamp":  time.Now().Unix(),
	})

	// 5. Change Level
	log.SetLevel(logger.DebugLevel)
	log.Debug("This is a debug message (visible now)")

	// 6. Global Logger Convenience
	logger.SetGlobalLevel(logger.InfoLevel)
	logger.Info("This is using the global logger convenience function!")

	// 7. Custom Colors
	log.SetFormatter(&logger.TextFormatter{
		LevelColors: map[logger.Level]string{
			logger.InfoLevel: logger.ColorBlue,   // Override Info to Blue
			logger.WarnLevel: logger.ColorPurple, // Override Warn to Purple
		},
	})
	log.SetLevel(logger.InfoLevel)
	log.Info("This Info message should be BLUE now!")
	log.Warn("This Warn message should be PURPLE now!")
}
