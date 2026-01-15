package tests

import (
	"strings"
	"testing"
	"time"

	"github.com/berryboylb/go-logger"
)

func TestTextFormatter_Format(t *testing.T) {
	entry := &logger.Entry{
		Level:     logger.InfoLevel,
		Message:   "Test message",
		Timestamp: time.Now(),
		Fields:    logger.Fields{"key": "value"},
	}

	// Test with colors disabled
	f := &logger.TextFormatter{DisableColors: true}
	out, err := f.Format(entry)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	str := string(out)
	if !strings.Contains(str, "[INFO]") {
		t.Errorf("Expected [INFO], got %s", str)
	}
	if !strings.Contains(str, "key=value") {
		t.Errorf("Expected key=value, got %s", str)
	}

	// Test with custom colors
	fColor := &logger.TextFormatter{
		LevelColors: map[logger.Level]string{
			logger.InfoLevel: logger.ColorBlue,
		},
	}
	outColor, err := fColor.Format(entry)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	strColor := string(outColor)
	if !strings.Contains(strColor, logger.ColorBlue) {
		t.Errorf("Expected blue color code %q, got %q", logger.ColorBlue, strColor)
	}
}
