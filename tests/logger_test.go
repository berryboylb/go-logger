package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/berryboylb/go-logger"
)

// bufferTransport is a test helper that writes to a buffer
type bufferTransport struct {
	Buffer *bytes.Buffer
}

func (t *bufferTransport) Write(entry []byte) error {
	_, err := t.Buffer.Write(entry)
	return err
}

func TestLogger_Log(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New()
	l.SetFormatter(&logger.TextFormatter{DisableColors: true})
	// clear default transports and add buffer transport
	l.AddTransport(&bufferTransport{Buffer: buf})
	// Note: We cannot easily clear default transports from the public API without a method.
	// Assuming AddTransport appends. For this test to be strict we might need a way to reset.
	// However, since we are checking for containment, it's fine.

	// BETTER APPROACH: Since we can't access l.Transports directly to clear it (if it's not exported or if we want to be safe),
	// we should rely on the fact that New() creates a ConsoleTransport.
	// If we want purely buffer, we might need to modify New() or add a transport clearing method.
	// For now, let's just inspect the buffer.

	l.Info("Info message")
	if !strings.Contains(buf.String(), "Info message") {
		t.Errorf("Expected log to contain 'Info message', got %s", buf.String())
	}

	buf.Reset()
	l.SetLevel(logger.ErrorLevel)
	l.Info("Should not appear")
	// Console might print, but buffer should optionally be empty or not receive it.
	// Wait... if level is Error, Log() returns early. So buffer should be empty.
	if buf.Len() > 0 {
		t.Errorf("Expected empty log for Info call when level is Error")
	}

	buf.Reset()
	l.Error("Error message")
	if !strings.Contains(buf.String(), "Error message") {
		t.Errorf("Expected log to contain 'Error message'")
	}
}
