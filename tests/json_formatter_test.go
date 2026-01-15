package tests

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/berryboylb/go-logger"
)

func TestJSONFormatter_Format(t *testing.T) {
	entry := &logger.Entry{
		Level:     logger.ErrorLevel,
		Message:   "JSON error",
		Timestamp: time.Now(),
		Fields:    logger.Fields{"id": 123},
	}

	f := &logger.JSONFormatter{}
	out, err := f.Format(entry)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	var decoded map[string]interface{}
	if err := json.Unmarshal(out, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	if decoded["level"] != "ERROR" {
		t.Errorf("Expected level ERROR, got %v", decoded["level"])
	}
	if decoded["message"] != "JSON error" {
		t.Errorf("Expected message 'JSON error', got %v", decoded["message"])
	}
	// json unmarshals numbers as float64
	if decoded["id"] != 123.0 {
		t.Errorf("Expected field id 123, got %v", decoded["id"])
	}
}
