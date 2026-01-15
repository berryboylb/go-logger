package logger

import (
	"fmt"
	"os"
)

// Transport represents a destination for logs
type Transport interface {
	Write(entry []byte) error
}

// ConsoleTransport writes logs to os.Stdout
type ConsoleTransport struct{}

func (t *ConsoleTransport) Write(entry []byte) error {
	_, err := fmt.Fprint(os.Stdout, string(entry))
	return err
}
