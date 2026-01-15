package logger

import (
	"os"
	"path/filepath"
	"sync"
)

// FileTransport writes logs to a file
type FileTransport struct {
	mu       sync.Mutex
	Filename string
	file     *os.File
}

// NewFileTransport creates a new FileTransport
func NewFileTransport(filename string) (*FileTransport, error) {
	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		return nil, err
	}

	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	return &FileTransport{
		Filename: filename,
		file:     f,
	}, nil
}

func (t *FileTransport) Write(entry []byte) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.file == nil {
		return os.ErrClosed
	}

	_, err := t.file.Write(entry)
	return err
}

// Close closes the underlying file
func (t *FileTransport) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.file.Close()
}
